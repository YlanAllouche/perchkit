package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Exercise Run -> HTTP -> management -> AWS SDK without AWS or Tailscale.
// Only the network peers and AWS responses are simulated.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestManagementLifecycle(t *testing.T) {
	type row map[string]map[string]any
	table := map[string]row{}
	key := func(r row) string { return r["pk"]["S"].(string) + "/" + r["sk"]["S"].(string) }
	transport := fakeHTTP(func(r *http.Request) (*http.Response, error) {
		if r.Method == "PUT" && strings.Contains(r.URL.Host, ".s3.") {
			if !strings.HasSuffix(r.URL.Path, "/index.html") {
				t.Fatalf("unexpected object %s", r.URL)
			}
			return response(200, ""), nil
		}
		var in struct {
			Key, Item, ExpressionAttributeValues row
			ExpressionAttributeNames             map[string]string
			ConditionExpression                  string
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		switch r.Header.Get("X-Amz-Target") {
		case "DynamoDB_20120810.GetItem":
			if v := table[key(in.Key)]; v != nil {
				out["Item"] = v
			}
		case "DynamoDB_20120810.UpdateItem":
			k := key(in.Key)
			current := table[k]
			if current == nil {
				current = in.Key
			}
			attrs := in.ExpressionAttributeValues
			if field := in.ExpressionAttributeNames["#permission"]; field != "" {
				if in.ConditionExpression != "attribute_exists(pk)" {
					t.Fatal("unconditional user grant")
				}
				current[field] = attrs[":value"]
			} else {
				current["ID"] = attrs[":id"]
				current["Login"] = attrs[":login"]
				current["DisplayName"] = attrs[":name"]
				current["ProfilePicURL"] = attrs[":pic"]
			}
			table[k] = current
			out["Attributes"] = current
		case "DynamoDB_20120810.Query":
			prefix := in.ExpressionAttributeValues[":p"]
			if prefix == nil {
				prefix = in.ExpressionAttributeValues[":users"]
			}
			rows := []row{}
			for k, item := range table {
				if strings.HasPrefix(k, prefix["S"].(string)+"/") {
					if sk := in.ExpressionAttributeValues[":s"]; sk != nil && !strings.HasPrefix(item["sk"]["S"].(string), sk["S"].(string)) {
						continue
					}
					rows = append(rows, item)
				}
			}
			out["Items"] = rows
		case "DynamoDB_20120810.PutItem":
			k := key(in.Item)
			if strings.HasPrefix(k, "CREATOR_CLAIMS/") && in.ConditionExpression == "" {
				t.Fatal("unguarded name reservation")
			}
			table[k] = in.Item
		case "DynamoDB_20120810.DeleteItem":
			delete(table, key(in.Key))
		default:
			t.Fatalf("unexpected AWS request %s %s", r.Method, r.URL)
		}
		body, _ := json.Marshal(out)
		return response(200, string(body)), nil
	})
	cfg := aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}, HTTPClient: transport, RetryMaxAttempts: 1}
	c := &client{Store: store.New(cfg, "test"), db: dynamodb.NewFromConfig(cfg), files: s3.NewFromConfig(cfg), profile: profile{
		Table: "test", Bucket: "sample-bucket", TailnetURL: "https://private.example.ts.net", MixedURL: "https://gateway.example.ts.net", AppRoles: map[string]string{"reserved": "role"},
	}}
	peer := Principal{ID: "123", Login: "creator"}
	m := &management{client: c, admins: map[string]bool{"456": true}, upload: make(chan struct{}, 1), identify: func(*http.Request) (Principal, error) { return peer, nil }}
	old := remoteHTTP
	t.Cleanup(func() { remoteHTTP = old })
	remoteHTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "manage.example.ts.net" {
			t.Fatal("unexpected management endpoint")
		}
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		return w.Result(), nil
	})}
	dir := t.TempDir()
	config := filepath.Join(dir, "profile.json")
	t.Setenv("PERCHKIT_CONFIG", config)
	site := filepath.Join(dir, "app.html")
	if err := os.WriteFile(site, []byte("<h1>hello</h1>"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(want string, args ...string) string {
		t.Helper()
		var result bytes.Buffer
		err := Run(t.Context(), append(args, "--json"), &result)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Fatalf("%v: want error %q, got %v (%s)", args, want, err, result.String())
		}
		return result.String()
	}
	run("", "connect", "manage.example.ts.net")
	if strings.Contains(run("", "whoami"), `"canCreate":true`) {
		t.Fatal("granted on discovery")
	}
	run("403", "deploy", site)
	run("403", "users")
	run("403", "grant", "123", "--trust-shared-origin")
	peer = Principal{ID: "456", Login: "admin"}
	run("400", "grant", "123")
	run("", "grant", "123", "--trust-shared-origin")
	peer = Principal{ID: "123", Login: "renamed"}
	run("409", "deploy", site, "--name", "reserved")
	var app model.App
	if err := json.Unmarshal([]byte(run("", "deploy", site)), &app); err != nil {
		t.Fatal(err)
	}
	if app.OwnerID != "123" || app.Access != "me" || app.URL != "https://private.example.ts.net/app/" {
		t.Fatalf("bad app: %+v", app)
	}
	run("", "deploy", site, "--access", "mixed")
	run("403", "access", "app", "--access", "mixed", "--host", "events")
	if !strings.Contains(run("", "status", "app"), "https://gateway.example.ts.net/app/") {
		t.Fatal("wrong mixed URL")
	}
	var invite shareLink
	if err := json.Unmarshal([]byte(run("", "share", "app", "--display-name", "Alex")), &invite); err != nil {
		t.Fatal("invalid invitation response")
	}
	token, ok := strings.CutPrefix(invite.URL, "https://gateway.example.ts.net/app/i#")
	if !ok || len(token) != 22 || invite.ID == "" || invite.DisplayName != "Alex" ||
		strings.Contains(run("", "shares", "app"), token) || strings.Contains(run("", "audit", "app"), token) {
		t.Fatal("expected compact invitation with secret omitted from shares and audit")
	}
	run("", "pause", "app")
	run("", "resume", "app")
	run("403", "remove", "app")
	peer = Principal{ID: "789", Login: "other", Admin: true, CanCreate: true}
	if strings.TrimSpace(run("", "list")) != "[]" {
		t.Fatal("listed someone else's app")
	}
	for _, cmd := range []string{"status", "activity", "audit", "stats", "logs", "shares", "releases", "pause", "rollback", "resume"} {
		run("404", cmd, "app")
	}
	run("403", "deploy", site)
	peer = Principal{ID: "456", Login: "admin"}
	run("", "grant", "789", "--trust-shared-origin")
	run("", "revoke-creator", "123")
	peer = Principal{ID: "123", Login: "renamed"}
	run("", "deploy", site)
	run("403", "deploy", site, "--name", "other")
	peer = Principal{ID: "456", Login: "admin"}
	run("", "pause", "app")
	peer = Principal{ID: "123", Login: "renamed"}
	run("403", "resume", "app")
	run("403", "deploy", site)
	peer = Principal{ID: "456", Login: "admin"}
	run("", "resume", "app")
	run("", "transfer", "app", "--id", "789")
	peer = Principal{ID: "123", Login: "renamed"}
	run("404", "status", "app")
	peer = Principal{ID: "789", Login: "other"}
	run("", "status", "app")
	peer = Principal{ID: "456", Login: "admin"}
	run("", "disable-user", "789")
	peer = Principal{ID: "789", Login: "other"}
	run("403", "status", "app")
	peer = Principal{ID: "456", Login: "admin"}
	run("", "enable-user", "789")
	run("", "remove", "app")
	peer = Principal{ID: "789", Login: "other"}
	run("409", "deploy", site)
}

func TestManagementBoundaries(t *testing.T) {
	m := &management{identify: func(*http.Request) (Principal, error) { return Principal{}, nil }}
	for _, tc := range []struct {
		method, target, origin, header string
		code                           int
	}{
		{"GET", "/api/v1/whoami", "", "", 403},
		{"GET", "/api/list", "https://other.example.ts.net", "", 403},
		{"GET", "/api/v1/revoke/hello", "", "", 403},
		{"POST", "/api/pause/hello", "", "", 403},
		{"POST", "/api/v1/grant/123?trust-shared-origin=false", "", "1", 400},
		{"POST", "/api/v1/deploy/hello?ownerId=123", "", "1", 400},
		{"POST", "/api/v1/deploy/hello?access=me&access=public", "", "1", 400},
		{"GET", "/api/v1/status/../hello", "", "", 404},
		{"GET", "/api/v1/open/hello", "", "", 404},
		{"POST", "/api/v1/grant/123", "https://untrusted.example.ts.net", "1", 403},
	} {
		req := httptest.NewRequest(tc.method, tc.target, nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Perchkit", tc.header)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, req)
		if w.Code != tc.code {
			t.Errorf("%v got %v", tc, w.Code)
		}
	}
	for _, s := range []string{"https://localhost", "http://host.example.ts.net", "user@host.example.ts.net", "host.example.ts.net/path", "host.example.ts.net:8000", "host.example.ts.net:9443"} {
		if _, err := managementOrigin(s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	path := filepath.Join(t.TempDir(), "operator.json")
	if err := os.WriteFile(path, []byte(`{"bucket":"example","region":"region","table":"test"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := connectRemote(t.Context(), path, "host.example.ts.net", io.Discard, nil); err == nil {
		t.Fatal("overwrote recovery profile")
	}
}

func TestPublicPauseWithdrawsAssetsAndKeepsVersion(t *testing.T) {
	var actions []string
	cfg := aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}, RetryMaxAttempts: 1, HTTPClient: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		switch r.Method {
		case "GET":
			prefix := r.URL.Query().Get("prefix")
			actions = append(actions, "list:"+prefix)
			return response(200, "<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>"+prefix+"index.html</Key></Contents></ListBucketResult>"), nil
		case "DELETE":
			actions = append(actions, "delete:"+r.URL.Path)
			return response(204, ""), nil
		case "PUT":
			actions = append(actions, "restore:"+r.URL.Path)
			return response(200, "<CopyObjectResult><ETag>abc</ETag></CopyObjectResult>"), nil
		case "POST":
			if r.Header.Get("X-Amz-Target") != "DynamoDB_20120810.PutItem" {
				t.Fatal("should not revoke grants")
			}
			var put struct{ Item map[string]map[string]any }
			if err := json.NewDecoder(r.Body).Decode(&put); err != nil {
				t.Fatal(err)
			}
			if put.Item["version"]["S"] != "v1" {
				t.Fatal("lost version")
			}
			actions = append(actions, "publish")
			return response(200, "{}"), nil
		default:
			t.Fatal(r.Method)
			return nil, nil
		}
	})}
	c := client{Store: store.New(cfg, "test"), files: s3.NewFromConfig(cfg), profile: profile{Bucket: "sample-bucket"}}
	live := model.App{Slug: "site", Access: "public", Version: "v1"}
	paused := live
	paused.Paused = true
	if err := c.activate(t.Context(), live, paused); err != nil {
		t.Fatal(err)
	}
	if err := c.activate(t.Context(), paused, live); err != nil {
		t.Fatal(err)
	}
	want := "list:public/site/,delete:/public/site/index.html,publish,list:public/site/,list:releases/site/v1/,restore:/public/site/index.html,publish"
	if strings.Join(actions, ",") != want {
		t.Fatal(actions)
	}
}
