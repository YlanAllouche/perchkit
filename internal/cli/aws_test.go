package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Use the real SDK request encoders without any network or credentials.
type fakeHTTP func(*http.Request) (*http.Response, error)

func (f fakeHTTP) Do(r *http.Request) (*http.Response, error) { return f(r) }

func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestPromotionAndRestore(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprint("dynamo-failure=", fail), func(t *testing.T) {
			var actions []string
			transport := fakeHTTP(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("X-Amz-Target") == "DynamoDB_20120810.PutItem" {
					var put struct{ Item map[string]map[string]any }
					if err := json.NewDecoder(r.Body).Decode(&put); err != nil {
						t.Fatal(err)
					}
					if put.Item["pk"]["S"] != "APPS" || put.Item["version"]["S"] != "v2" {
						t.Fatalf("app update: %v", put.Item)
					}
					actions = append(actions, "promote")
					if fail {
						return response(400, `{"__type":"ConditionalCheckFailedException"}`), nil
					}
					return response(200, "{}"), nil
				}
				switch r.Method {
				case "GET":
					prefix := r.URL.Query().Get("prefix")
					keys := []string{"index.html", "assets/logo.svg"}
					if prefix == "public/test/" {
						keys = []string{"index.html", "obsolete.txt"}
					}
					body := "<ListBucketResult><IsTruncated>false</IsTruncated>"
					for _, name := range keys {
						body += "<Contents><Key>" + prefix + name + "</Key></Contents>"
					}
					return response(200, body+"</ListBucketResult>"), nil
				case "PUT":
					actions = append(actions, "copy "+r.Header.Get("X-Amz-Copy-Source"))
					return response(200, `<CopyObjectResult><ETag>"abc"</ETag></CopyObjectResult>`), nil
				case "DELETE":
					actions = append(actions, "delete "+r.URL.Path)
					return response(204, ""), nil
				}
				t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				return nil, nil
			})
			cfg := aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}, HTTPClient: transport, RetryMaxAttempts: 1}
			c := client{Store: store.New(cfg, "test"), files: s3.NewFromConfig(cfg), profile: profile{Bucket: "sample-bucket"}}
			prev := model.App{Slug: "test", Access: "public", Version: "v1"}
			next := prev
			next.Version = "v2"
			err := c.activate(context.Background(), prev, next)
			if (err != nil) != fail {
				t.Fatalf("activate failed unexpectedly: %v", err)
			}
			want := []string{"copy sample-bucket/releases/test/v2/assets/logo.svg", "copy sample-bucket/releases/test/v2/index.html", "delete /public/test/obsolete.txt", "promote"}
			if fail {
				want = append(want, "copy sample-bucket/releases/test/v1/assets/logo.svg", "copy sample-bucket/releases/test/v1/index.html", "delete /public/test/obsolete.txt")
			}
			if fmt.Sprint(actions) != fmt.Sprint(want) {
				t.Fatalf("actions %q, expected %q", actions, want)
			}
		})
	}
}
