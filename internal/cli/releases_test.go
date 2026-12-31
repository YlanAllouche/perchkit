package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func TestNumberedReleases(t *testing.T) {
	const history = `{"Items":[
		{"Version":{"S":"old"},"ReleaseNumber":{"N":"1"},"UpdatedAt":{"N":"1"},"Function":{"S":"site:1"}},
		{"Version":{"S":"new"},"ReleaseNumber":{"N":"2"},"UpdatedAt":{"N":"2"},"Function":{"S":"site:2"}}
	]}`
	app := `{"slug":{"S":"site"},"access":{"S":"me"},"version":{"S":"new"},"releaseNumber":{"N":"2"}}`
	queries := 0
	transport := fakeHTTP(func(r *http.Request) (*http.Response, error) {
		var in struct {
			Item                      json.RawMessage
			ExpressionAttributeValues map[string]struct{ S string }
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Fatal(err)
		}
		switch r.Header.Get("X-Amz-Target") {
		case "DynamoDB_20120810.Query":
			if in.ExpressionAttributeValues[":p"].S == "APPS" {
				return response(200, `{"Items":[`+app+`]}`), nil
			}
			if in.ExpressionAttributeValues[":s"].S != "RELEASE#" {
				t.Fatal("unexpected query")
			}
			queries++
			return response(200, history), nil
		case "DynamoDB_20120810.GetItem":
			return response(200, `{"Item":`+app+`}`), nil
		case "DynamoDB_20120810.PutItem":
			if strings.Contains(string(in.Item), `"S":"APPS"`) {
				app = string(in.Item)
			}
			return response(200, "{}"), nil
		default:
			t.Fatal("unexpected operation", r.Header.Get("X-Amz-Target"))
			return nil, nil
		}
	})
	cfg := aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}, HTTPClient: transport, RetryMaxAttempts: 1}
	c := client{Store: store.New(cfg, "test"), db: dynamodb.NewFromConfig(cfg), profile: profile{Table: "test", TailnetURL: "https://private.example.ts.net"}}
	ctx := t.Context()
	list, err := c.execute(ctx, "list", "", nil, nil)
	if err != nil || list.([]model.App)[0].ReleaseNumber != 2 {
		t.Fatalf("list: %v %v", list, err)
	}
	status, err := c.execute(ctx, "status", "site", nil, nil)
	if err != nil || status.(model.App).ReleaseNumber != 2 {
		t.Fatalf("status: %v %v", status, err)
	}
	if queries != 0 {
		t.Fatal("list and status queried release history")
	}
	rows, err := c.releases(ctx, "site")
	if err != nil || len(rows) != 2 || rows[0].ReleaseNumber != 2 || rows[1].ReleaseNumber != 1 {
		t.Fatalf("releases: %+v %v", rows, err)
	}
	for _, target := range []string{"old", "#1", "1"} {
		got, err := c.rollback(ctx, status.(model.App), target)
		if err != nil || got.Version != "old" || got.ReleaseNumber != 1 || got.Function != "site:1" || got.Access != "me" {
			t.Fatalf("rollback %q: %+v %v", target, got, err)
		}
	}
	next, err := c.publish(ctx, &deploy.Bundle{Manifest: deploy.Manifest{Name: "site"}}, nil)
	if err != nil || next.ReleaseNumber != 3 || next.Version == "old" || next.Version == "new" {
		t.Fatalf("publish after rollback: %+v %v", next, err)
	}
}
