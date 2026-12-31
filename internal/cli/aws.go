package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cf "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	lt "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
)

type client struct {
	admins map[string]bool
	*store.Store
	profile
	cfg       aws.Config
	files     *s3.Client
	db        *dynamodb.Client
	fn        *lambda.Client
	principal *Principal
	actor     string
	account   string
}

func connect(ctx context.Context, p profile) (*client, error) {
	settings := []func(*config.LoadOptions) error{config.WithRegion(p.Region)}
	if p.AWSProfile != "" {
		settings = append(settings, config.WithSharedConfigProfile(p.AWSProfile))
	}
	cfg, err := config.LoadDefaultConfig(ctx, settings...)
	if err != nil {
		return nil, err
	}
	id, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, fmt.Errorf("AWS session unavailable: %w", err)
	}
	return &client{Store: store.New(cfg, p.Table), profile: p, cfg: cfg, files: s3.NewFromConfig(cfg), db: dynamodb.NewFromConfig(cfg), fn: lambda.NewFromConfig(cfg), actor: aws.ToString(id.Arn), account: aws.ToString(id.Account)}, nil
}

func (c *client) record(ctx context.Context, a model.App, kind, shareID string) error {
	err := c.Record(ctx, model.Event{Slug: a.Slug, Actor: c.actor, Version: a.Version, ReleaseNumber: a.ReleaseNumber, At: time.Now().Unix(), Kind: "audit." + kind, ShareID: shareID})
	if err != nil {
		return fmt.Errorf("operation completed but audit recording failed: %w", err)
	}
	return nil
}

func (c *client) storeRelease(ctx context.Context, a model.App) error {
	item, err := attributevalue.MarshalMap(a)
	if err != nil {
		return err
	}
	item["pk"] = &ddb.AttributeValueMemberS{Value: "APP#" + a.Slug}
	item["sk"] = &ddb.AttributeValueMemberS{Value: "RELEASE#" + a.Version}
	_, err = c.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: &c.Table, Item: item, ConditionExpression: aws.String("attribute_not_exists(pk)")})
	return err
}

func (c *client) releases(ctx context.Context, slug string) ([]model.App, error) {
	out := []model.App{}
	pages := dynamodb.NewQueryPaginator(c.db, &dynamodb.QueryInput{
		TableName: &c.Table, KeyConditionExpression: aws.String("pk = :p AND begins_with(sk, :s)"),
		ExpressionAttributeValues: map[string]ddb.AttributeValue{":p": &ddb.AttributeValueMemberS{Value: "APP#" + slug}, ":s": &ddb.AttributeValueMemberS{Value: "RELEASE#"}},
		ConsistentRead:            aws.Bool(true),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range page.Items {
			var a model.App
			if err := attributevalue.UnmarshalMap(row, &a); err != nil {
				return nil, err
			}
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ReleaseNumber > out[j].ReleaseNumber })
	return out, nil
}

func (c *client) publishAPI(ctx context.Context, b *deploy.Bundle) (string, error) {
	role := c.AppRoles[b.Name]
	if role == "" {
		role = strings.ReplaceAll(c.AppRoleARN, "{slug}", b.Name)
	}
	if role == "" {
		return "", errors.New("set appRoleArn or an appRoles entry in the profile before deploying an API")
	}
	name := "perchkit-app-" + b.Name
	current, err := c.fn.GetFunctionConfiguration(ctx, &lambda.GetFunctionConfigurationInput{FunctionName: &name})
	var missing *lt.ResourceNotFoundException
	wait := &lambda.GetFunctionInput{FunctionName: &name}
	if errors.As(err, &missing) {
		_, err := c.fn.CreateFunction(ctx, &lambda.CreateFunctionInput{FunctionName: &name, Role: &role, Handler: aws.String("index.handler"), Runtime: lt.RuntimeNodejs22x,
			Architectures: []lt.Architecture{lt.ArchitectureArm64}, Timeout: aws.Int32(15), MemorySize: aws.Int32(256),
			Code:        &lt.FunctionCode{ZipFile: b.Code},
			Environment: &lt.Environment{Variables: map[string]string{"PERCHKIT_TABLE": c.Table, "PERCHKIT_SLUG": b.Name}},
		})
		if err != nil {
			return "", err
		}
		if err := lambda.NewFunctionActiveV2Waiter(c.fn).Wait(ctx, wait, 2*time.Minute); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	} else {
		if aws.ToString(current.Role) != role {
			return "", errors.New("existing Lambda role differs from configured app role")
		}
		if _, err = c.fn.UpdateFunctionCode(ctx, &lambda.UpdateFunctionCodeInput{FunctionName: &name, ZipFile: b.Code, RevisionId: current.RevisionId}); err != nil {
			return "", err
		}
		if err := lambda.NewFunctionUpdatedV2Waiter(c.fn).Wait(ctx, wait, 2*time.Minute); err != nil {
			return "", err
		}
	}
	hash := sha256.Sum256(b.Code)
	released, err := c.fn.PublishVersion(ctx, &lambda.PublishVersionInput{FunctionName: &name, CodeSha256: aws.String(base64.StdEncoding.EncodeToString(hash[:]))})
	if err != nil {
		return "", err
	}
	if version := aws.ToString(released.Version); version != "" && version != "$LATEST" {
		return name + ":" + version, nil
	}
	return "", errors.New("Lambda did not return an immutable version")
}

func (c *client) stage(ctx context.Context, b *deploy.Bundle, a model.App) error {
	for _, f := range b.Files {
		key := "releases/" + a.Slug + "/" + a.Version + "/" + f.Path
		if _, err := c.files.PutObject(ctx, &s3.PutObjectInput{Bucket: &c.Bucket, Key: &key, Body: bytes.NewReader(f.Data), ContentType: &f.ContentType,
			CacheControl: aws.String("no-store"), Metadata: map[string]string{"sha256": f.SHA256, "perchkit-app": a.Slug, "perchkit-version": a.Version, "perchkit-release": fmt.Sprint(a.ReleaseNumber)}, IfNoneMatch: aws.String("*")}); err != nil {
			return err
		}
	}
	return nil
}

func (c *client) keys(ctx context.Context, prefix string) ([]string, error) {
	out := []string{}
	pages := s3.NewListObjectsV2Paginator(c.files, &s3.ListObjectsV2Input{Bucket: &c.Bucket, Prefix: &prefix})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Contents {
			out = append(out, aws.ToString(item.Key))
		}
	}
	return out, nil
}

func (c *client) syncPublic(ctx context.Context, slug, version string) error {
	dest := "public/" + slug + "/"
	stale, err := c.keys(ctx, dest)
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	if version != "" {
		src := "releases/" + slug + "/" + version + "/"
		objects, err := c.keys(ctx, src)
		if err != nil {
			return err
		}
		if len(objects) == 0 {
			return errors.New("empty release")
		}
		// Publish the entry point last so references target existing assets.
		sort.SliceStable(objects, func(i, j int) bool { return objects[j] == src+"index.html" && objects[i] != src+"index.html" })
		for _, key := range objects {
			target := dest + strings.TrimPrefix(key, src)
			escaped := strings.NewReplacer("%2F", "/", "+", "%2B").Replace(url.PathEscape(c.Bucket + "/" + key))
			if _, err := c.files.CopyObject(ctx, &s3.CopyObjectInput{Bucket: &c.Bucket, Key: &target, CopySource: &escaped}); err != nil {
				return err
			}
			keep[target] = true
		}
	}
	for _, key := range stale {
		if !keep[key] {
			if _, err := c.files.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &c.Bucket, Key: &key}); err != nil {
				return err
			}
		}
	}
	if c.DistributionID != "" {
		paths := []string{"/" + slug + "/*", "/public/" + slug + "/*"}
		_, err = cloudfront.NewFromConfig(c.cfg).CreateInvalidation(ctx, &cloudfront.CreateInvalidationInput{DistributionId: &c.DistributionID, InvalidationBatch: &cf.InvalidationBatch{
			CallerReference: aws.String(fmt.Sprintf("%s-%d", slug, time.Now().UnixNano())), Paths: &cf.Paths{Quantity: aws.Int32(int32(len(paths))), Items: paths},
		}})
	}
	return err
}
