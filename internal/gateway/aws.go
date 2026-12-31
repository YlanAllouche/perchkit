package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"io"
	"strings"
)

type backend struct {
	s3     *s3.Client
	fn     *lambda.Client
	bucket string
}

func New(cfg aws.Config, table, bucket string) *Gateway {
	return &Gateway{Repo: store.New(cfg, table), Backend: &backend{s3.NewFromConfig(cfg), lambda.NewFromConfig(cfg), bucket}}
}
func (b *backend) Asset(ctx context.Context, key string) ([]byte, error) {
	r, err := b.s3.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.bucket, Key: &key})
	if err != nil {
		var noKey *types.NoSuchKey
		var resp interface{ HTTPStatusCode() int }
		if errors.As(err, &noKey) || errors.As(err, &resp) && (resp.HTTPStatusCode() == 403 || resp.HTTPStatusCode() == 404) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	defer r.Body.Close()
	const max = 4 * 1024 * 1024
	if aws.ToInt64(r.ContentLength) > max {
		return nil, errors.New("asset exceeds gateway limit")
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if len(data) > max {
		return nil, errors.New("asset exceeds gateway limit")
	}
	return data, err
}
func (b *backend) Invoke(ctx context.Context, name string, r Request) (out Response, err error) {
	p, err := json.Marshal(r)
	if err != nil {
		return out, err
	}
	if len(p) > 6*1024*1024 {
		return status(413), nil
	}
	result, err := b.fn.Invoke(ctx, &lambda.InvokeInput{FunctionName: &name, Payload: p})
	if err != nil {
		return out, err
	}
	if result.FunctionError != nil {
		return out, errors.New("function failed")
	}
	err = json.Unmarshal(result.Payload, &out)
	return
}

// Construct a fresh event at the trust boundary. Origin secrets, grant cookies,
// proxy-added headers and client-provided identity assertions stay out of apps.
func (g *Gateway) invoke(ctx context.Context, r Request, a model.App, rel string, sh model.Share, id *Identity) Response {
	v := Request{Version: "2.0", RawPath: "/" + rel, RawQueryString: r.RawQueryString, Body: r.Body, IsBase64Encoded: r.IsBase64Encoded, Headers: map[string]string{}, QueryStringParameters: r.QueryStringParameters}
	for _, k := range []string{"accept", "content-type", "user-agent", "accept-language", "idempotency-key", "authorization"} {
		if value, ok := r.Headers[k]; ok {
			v.Headers[k] = value
		}
	}
	v.RequestContext.HTTP.Method = r.RequestContext.HTTP.Method
	v.RequestContext.HTTP.Path = v.RawPath
	v.RequestContext.RequestID = r.RequestContext.RequestID
	// Retain the login for pre-existing private modes. A mixed app only
	// receives a pseudonymous subject scoped to that app.
	actor := ""
	if id != nil && a.Access != "mixed" {
		actor = id.Login
	}
	visitor, err := g.visitor(ctx, a, id, sh, appBackend)
	if err != nil {
		return fail(err)
	}
	v.RequestContext.Authorizer = &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{Lambda: map[string]any{
		"slug": a.Slug, "actor": actor, "shareId": sh.ID, "recipient": sh.Recipient, "displayName": sh.DisplayName,
		"visitor": visitor,
	}}
	result, err := g.Backend.Invoke(ctx, a.Function, v)
	if err != nil {
		return fail(err)
	}
	if result.StatusCode < 200 || result.StatusCode > 599 {
		return status(502)
	}
	out := status(result.StatusCode)
	out.Body = result.Body
	out.IsBase64Encoded = result.IsBase64Encoded
	for k, val := range result.Headers {
		switch key := strings.ToLower(k); key {
		case "content-type", "content-disposition", "retry-after":
			out.Headers[key] = val
		}
	}
	return out
}
