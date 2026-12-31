package cli

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Serialize control-plane writes per slug. The lease outlives the CLI timeout.
// Expired leases can be replaced even before DynamoDB TTL cleanup.
func (c *client) lock(ctx context.Context, slug string) (func() error, error) {
	key := map[string]ddb.AttributeValue{"pk": &ddb.AttributeValueMemberS{Value: "LOCKS"}, "sk": &ddb.AttributeValueMemberS{Value: slug}}
	now := time.Now()
	id := &ddb.AttributeValueMemberS{Value: rand.Text()}
	item := map[string]ddb.AttributeValue{"pk": key["pk"], "sk": key["sk"], "holder": id, "ttl": &ddb.AttributeValueMemberN{Value: fmt.Sprint(now.Add(20 * time.Minute).Unix())}}
	_, err := c.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &c.Table, Item: item, ConditionExpression: aws.String("attribute_not_exists(pk) OR #t < :now"),
		ExpressionAttributeNames: map[string]string{"#t": "ttl"}, ExpressionAttributeValues: map[string]ddb.AttributeValue{":now": &ddb.AttributeValueMemberN{Value: fmt.Sprint(now.Unix())}},
	})
	var conflict *ddb.ConditionalCheckFailedException
	if errors.As(err, &conflict) {
		return nil, errors.New("another operation has the app locked; interrupted leases expire after 20 minutes")
	}
	if err != nil {
		return nil, err
	}
	return func() error {
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, err := c.db.DeleteItem(cleanup, &dynamodb.DeleteItemInput{TableName: &c.Table, Key: key, ConditionExpression: aws.String("holder = :h"), ExpressionAttributeValues: map[string]ddb.AttributeValue{":h": id}})
		return err
	}, nil
}

func (p profile) defaultFunnelHost() string {
	u, err := url.Parse(p.MixedURL)
	if err != nil {
		return ""
	}
	label, _, _ := strings.Cut(u.Hostname(), ".")
	return label
}

func (p profile) funnelHost(host string) bool {
	return p.MixedURL != "" && deploy.ValidSlug(host) && (host == p.defaultFunnelHost() || slices.Contains(p.FunnelHosts, host))
}

func (p profile) location(a model.App) (string, error) {
	switch a.Access {
	case "mixed", "public", "link":
		if a.Host != "" {
			_, suffix, ok := strings.Cut(p.MixedURL, ".")
			if !ok || !p.funnelHost(a.Host) {
				return "", errors.New("--host must name a configured Funnel node")
			}
			return "https://" + a.Host + "." + suffix + "/" + a.Slug + "/", nil
		}
		if p.MixedURL != "" {
			return p.MixedURL + "/" + a.Slug + "/", nil
		}
		if a.Access == "mixed" {
			return "", errors.New("mixed requires a configured mixedUrl")
		}
		if p.URL == "" {
			return "", errors.New("profile requires a public url")
		}
		if a.Access == "link" {
			return p.URL + "/s/" + a.Slug + "/", nil
		}
		if a.ExpiresAt != 0 {
			return "", errors.New("public S3 assets do not expire automatically, use link access instead")
		}
		return p.URL + "/" + a.Slug + "/", nil
	case "me", "team", "tailnet", "tailnet-link":
		if p.TailnetURL == "" {
			return "", errors.New("profile requires tailnetUrl for private apps")
		}
		if a.Access == "team" && len(a.Allowed) == 0 {
			return "", errors.New("team access requires --allow user1,user2")
		}
		if a.Host != "" {
			u, err := url.Parse(p.TailnetURL)
			if err != nil {
				return "", err
			}
			_, domain, ok := strings.Cut(u.Hostname(), ".")
			if !ok || !deploy.ValidSlug(a.Host) || p.funnelHost(a.Host) {
				return "", errors.New("dedicated host requires a private node name and a full tailnetUrl")
			}
			return "https://" + a.Host + "." + domain + "/", nil
		}
		return p.TailnetURL + "/" + a.Slug + "/", nil
	default:
		return "", fmt.Errorf("unknown access mode %q", a.Access)
	}
}

func (c *client) configure(a *model.App, access string, o options) error {
	if access != "" {
		a.Access = access
	}
	if a.Access == "" {
		a.Access = c.DefaultAccess
	}
	// Preserve the node on updates within the same audience family.
	internet := a.Access == "public" || a.Access == "link" || a.Access == "mixed"
	if o["host"] != "" {
		a.Host = o["host"]
		if internet && a.Host == c.defaultFunnelHost() {
			a.Host = ""
		}
	} else if internet != a.Funnel {
		a.Host = ""
	}
	if o["allow"] != "" {
		if a.Access != "team" {
			return errors.New("--allow requires team access")
		}
		a.Allowed = strings.Split(o["allow"], ",")
		for i, id := range a.Allowed {
			a.Allowed[i] = strings.TrimSpace(id)
			if a.Allowed[i] == "" {
				return errors.New("--allow contains an empty identity")
			}
		}
	}
	if a.Access != "team" {
		a.Allowed = nil
	}
	if o["expires"] == "never" {
		a.ExpiresAt = 0
	} else if o["expires"] != "" {
		t, err := relativeTime(o["expires"], true)
		if err != nil {
			return err
		}
		a.ExpiresAt = t
	}
	// Delivery route and visitor audience are independent.
	a.Funnel = c.MixedURL != "" && internet
	if cloudFrontFiles(*a) {
		if o["spa"] != "" {
			return errors.New("SPA fallback requires gateway access, use a hash router for a public static build")
		}
		a.SPA = false
	} else if o["spa"] != "" {
		a.SPA = true
	}
	loc, err := c.location(*a)
	if err != nil {
		return err
	}
	a.URL = loc
	return nil
}

func cloudFrontFiles(a model.App) bool { return a.Access == "public" && !a.Funnel }

// Keep the previous immutable release addressable until the static projection
// is complete. Failed updates restore the old public files before returning.
func (c *client) activate(ctx context.Context, old, next model.App) error {
	var version string
	if cloudFrontFiles(next) && !next.Paused {
		version = next.Version
	}
	var err error
	change := cloudFrontFiles(old) || cloudFrontFiles(next)
	if change {
		err = c.syncPublic(ctx, next.Slug, version)
	}
	if err == nil {
		err = c.PutApp(ctx, next)
	}
	if err != nil && change {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
		defer cancel()
		var restore string
		if cloudFrontFiles(old) && !old.Paused {
			restore = old.Version
		}
		if restoreErr := c.syncPublic(cleanup, next.Slug, restore); restoreErr != nil {
			return fmt.Errorf("promotion failed (%v), and public restore failed: %w", err, restoreErr)
		}
	}
	return err
}

func (c *client) publish(ctx context.Context, b *deploy.Bundle, o options) (model.App, error) {
	old, err := c.App(ctx, b.Name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return model.App{}, err
	}
	if err == nil && (old.Version == "" || old.Slug != b.Name) {
		return model.App{}, errReserved
	}
	if old.Version != "" && (!c.manages(old) || old.Suspended && !c.admin()) {
		return model.App{}, errForbidden
	}
	a := old
	if old.Version == "" && c.principal != nil {
		a.OwnerID = c.principal.ID
	}
	a.Slug = b.Name
	a.Version = time.Now().UTC().Format("20060102T150405") + "-" + rand.Text()[:10]
	a.Function = ""
	a.UpdatedAt = time.Now().Unix()
	if old.Version != "" && b.Access != "" && old.Access != b.Access && o["access"] == "" {
		return a, inputError("manifest changes the audience; pass --access to confirm")
	}
	if err := c.configure(&a, b.Access, o); err != nil {
		return a, inputError(err.Error())
	}
	if !cloudFrontFiles(a) {
		for _, f := range b.Files {
			if len(f.Data) > 4<<20 {
				return a, inputError("a file exceeds the protected gateway limit of 4 MiB")
			}
		}
	}
	// The per-slug lease serializes publishers. Use retained history so that
	// rolling back or retiring an app never recycles a release number.
	a.ReleaseNumber = 1
	if old.Version == "" && !c.admin() {
		// reserve also checks that the slug has no prior releases.
		if err := c.reserve(ctx, a.Slug); err != nil {
			return a, err
		}
	} else {
		history, err := c.releases(ctx, a.Slug)
		if err != nil {
			return a, err
		}
		if len(history) > 0 {
			a.ReleaseNumber = history[0].ReleaseNumber + 1
		}
	}
	if err := c.stage(ctx, b, a); err != nil {
		return a, err
	}
	if b.API != "" {
		a.Function, err = c.publishAPI(ctx, b)
		if err != nil {
			return a, err
		}
	}
	if err := c.storeRelease(ctx, a); err != nil {
		return a, err
	}
	if err := c.activate(ctx, old, a); err != nil {
		return a, err
	}
	return a, c.record(ctx, a, "deploy", "")
}

func (c *client) rollback(ctx context.Context, old model.App, version string) (model.App, error) {
	releases, err := c.releases(ctx, old.Slug)
	if err != nil {
		return old, err
	}
	for _, r := range releases {
		if r.Version == old.Version || version != "" && r.Version != version && strconv.Itoa(r.ReleaseNumber) != strings.TrimPrefix(version, "#") {
			continue
		}
		next := old
		next.Version = r.Version
		next.ReleaseNumber = r.ReleaseNumber
		next.Function = r.Function
		next.UpdatedAt = time.Now().Unix()
		if err := c.activate(ctx, old, next); err != nil {
			return old, err
		}
		return next, c.record(ctx, next, "rollback", "")
	}
	return old, inputError("no matching release to roll back to")
}

func (c *client) remove(ctx context.Context, a model.App) error {
	shares, err := c.Shares(ctx, a.Slug)
	if err != nil {
		return err
	}
	for _, s := range shares {
		if !s.Revoked {
			if err := c.Revoke(ctx, a.Slug, s.ID); err != nil {
				return err
			}
		}
	}
	if cloudFrontFiles(a) {
		if err := c.syncPublic(ctx, a.Slug, ""); err != nil {
			return err
		}
	}
	if err := c.DeleteApp(ctx, a.Slug); err != nil {
		return err
	}
	return c.record(ctx, a, "remove", "")
}

type shareLink struct {
	model.Share
	URL string `json:"url"`
}

func (c *client) share(ctx context.Context, a model.App, o options) (shareLink, error) {
	if a.Access != "link" && a.Access != "tailnet-link" && a.Access != "mixed" {
		return shareLink{}, inputError("sharing requires link, mixed or tailnet-link access")
	}
	if a.ExpiresAt != 0 && a.ExpiresAt <= time.Now().Unix() {
		return shareLink{}, inputError("app expired")
	}
	exp, err := relativeTime(o["expires"], true)
	if err != nil {
		return shareLink{}, err
	}
	var n int64
	if o["max-uses"] != "" {
		n, err = strconv.ParseInt(o["max-uses"], 10, 64)
		if err != nil || n < 1 {
			return shareLink{}, inputError("--max-uses must be positive")
		}
	}
	name := o["display-name"]
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return shareLink{}, inputError("display name must be at most 80 characters without control characters")
	}
	s, token, err := c.NewShare(ctx, model.Share{Slug: a.Slug, DisplayName: strings.TrimSpace(name), Label: o["label"], Recipient: o["recipient"], ExpiresAt: exp, MaxUses: n})
	if err != nil {
		return shareLink{}, err
	}
	if err := c.record(ctx, a, "share", s.ID); err != nil {
		return shareLink{}, errors.Join(err, c.Revoke(ctx, a.Slug, s.ID))
	}
	return shareLink{Share: s, URL: a.URL + "i#" + token}, nil
}
