package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func TestPeople(t *testing.T) {
	type row map[string]map[string]string
	var added, audit int
	db := fakeHTTP(func(r *http.Request) (*http.Response, error) {
		var input struct {
			Key, ExpressionAttributeValues row
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Fatal(err)
		}
		id := input.Key["sk"]["S"]
		item := row{"sk": {"S": id}, "ID": {"S": id}, "Login": {"S": "user" + id}}
		var out = map[string]any{}
		switch r.Header.Get("X-Amz-Target") {
		case "DynamoDB_20120810.GetItem":
			if id != "3" || added > 0 {
				out["Item"] = item
			}
		case "DynamoDB_20120810.UpdateItem":
			attrs := input.ExpressionAttributeValues
			if id != "3" || attrs[":login"]["S"] != "user3" || len(attrs) != 4 {
				t.Fatalf("unexpected registration %v", attrs)
			}
			added++
			out["Attributes"] = item
		case "DynamoDB_20120810.PutItem":
			audit++
		default:
			t.Fatalf("unexpected AWS request %s", r.Header.Get("X-Amz-Target"))
		}
		b, _ := json.Marshal(out)
		return response(200, string(b)), nil
	})
	cfg := aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}, HTTPClient: db}
	c := &client{Store: store.New(cfg, "test"), db: dynamodb.NewFromConfig(cfg), profile: profile{Table: "test"}}
	viewer := "2"
	lookups := 0
	m := &management{
		client:   c,
		admins:   map[string]bool{"1": true},
		identify: func(*http.Request) (Principal, error) { return Principal{ID: viewer, Login: "user" + viewer}, nil },
		directory: func(context.Context) ([]Principal, error) {
			lookups++
			return []Principal{{ID: "3", Login: "user3"}}, nil
		},
	}
	call := func(method, path string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, nil)
		r.Header.Set("X-Perchkit", "1")
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s %s returned %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	call("GET", "directory", 403)
	call("POST", "add-user/3", 403)
	viewer = "1"
	call("POST", "add-user/1", 403)
	call("POST", "add-user/3?login=forged", 400)
	call("GET", "add-user/3", 403)
	if lookups != 0 {
		t.Fatal("directory accessed before authorization")
	}
	call("GET", "directory", 200)
	if added != 0 {
		t.Fatal("listing should not register users")
	}
	call("POST", "add-user/4", 404)
	var p Principal
	if err := json.Unmarshal([]byte(call("POST", "add-user/3", 200)), &p); err != nil || p.ID != "3" || p.Login != "user3" || p.CanCreate || p.Admin || p.Disabled || added != 1 || audit != 1 || lookups != 3 {
		t.Fatalf("bad member %+v, added %d, audit %d, lookups %d", p, added, audit, lookups)
	}
	c.admins = m.admins
	app := model.App{Slug: "sample"}
	if _, err := c.transfer(t.Context(), app, "3"); err != errForbidden {
		t.Fatalf("member transfer: %v", err)
	}
	if result, err := c.transfer(t.Context(), app, "1"); err != nil || result.OwnerID != "1" {
		t.Fatalf("admin transfer: %v", err)
	}
}
