package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
)

type fixture struct {
	creatorCheck func(string) (bool, error)
	app          model.App
	sessions     int
	redeemed     int
	revoked      bool
	capped       bool
	recorded     []model.Event
	invoked      Request
	key          string
}

func (f *fixture) IsCreator(_ context.Context, id string) (bool, error) {
	return f.creatorCheck(id)
}
func (f *fixture) App(_ context.Context, slug string) (model.App, error) {
	if slug != f.app.Slug {
		return model.App{}, store.ErrNotFound
	}
	return f.app, nil
}
func (f *fixture) Session(_ context.Context, slug, secret string) (model.Share, error) {
	f.sessions++
	if f.revoked || slug != "party" || secret != "session-value" {
		return model.Share{}, store.ErrNotFound
	}
	return model.Share{Slug: slug, ID: "grant-id", Recipient: "guest-id"}, nil
}

const testFragment = "AAECAwQFBgcICQoLDA0ODw"

func (f *fixture) Redeem(_ context.Context, slug, token string, confirmed bool) (string, string, error) {
	if f.capped && !confirmed {
		return "", "", store.ErrConfirmationRequired
	}
	f.redeemed++
	if f.revoked || slug != "party" || token != testFragment {
		return "", "", store.ErrNotFound
	}
	return "session-value", "grant-id", nil
}
func (f *fixture) Record(_ context.Context, e model.Event) error {
	f.recorded = append(f.recorded, e)
	return nil
}
func (f *fixture) Asset(_ context.Context, key string) ([]byte, error) {
	f.key = key
	if key != "releases/party/v1/index.html" {
		return nil, store.ErrNotFound
	}
	return []byte("<h1>Hello</h1>"), nil
}
func (f *fixture) Invoke(_ context.Context, name string, r Request) (Response, error) {
	f.invoked = r
	return Response{StatusCode: 201, Headers: map[string]string{"Set-Cookie": "spoof", "Cache-Control": "public", "Content-Type": "application/json"}, Cookies: []string{"spoof=1"}, Body: "{}"}, nil
}
func sample(mode string) (*Gateway, *fixture) {
	f := &fixture{app: model.App{Access: mode, Slug: "party", Version: "v1", Function: "fn:1", URL: "https://example.com/s/party/"}}
	return &Gateway{Secret: "origin-only", Repo: f, Backend: f, Owners: []string{"admin@example.com", "node-owner"}}, f
}
func request(method, path string) Request {
	var r Request
	r.RawPath = path
	r.RequestContext.HTTP.Method = method
	r.Headers = map[string]string{"x-perchkit-origin": "origin-only", "content-type": "application/json", "origin": "https://example.com"}
	return r
}

func TestAnonymousCannotInvokeOriginOrPrivateModes(t *testing.T) {
	g, f := sample("public")
	r := request("GET", "/party/api/hello")
	delete(r.Headers, "x-perchkit-origin")
	if out, err := g.Public(t.Context(), r); err != nil || out.StatusCode != 403 {
		t.Fatal("missing origin key accepted")
	}
	g.Secret = ""
	if out, _ := g.Public(t.Context(), r); out.StatusCode != 403 {
		t.Fatal("empty secret accepted")
	}
	r.Headers["tailscale-user-login"] = "admin@example.com"
	for _, mode := range []string{"me", "team", "tailnet", "tailnet-link", "link", "unknown"} {
		f.app.Access = mode
		if g.Serve(t.Context(), r, nil).StatusCode != 404 {
			t.Errorf("access to %s", mode)
		}
	}
	f.app.Access = "public"
	f.app.ExpiresAt = time.Now().Unix()
	if g.Serve(t.Context(), r, nil).StatusCode != 404 {
		t.Fatal("expired app accessible")
	}
}

func TestCompactInvitation(t *testing.T) {
	for _, mode := range []string{"link", "mixed", "tailnet-link"} {
		t.Run(mode, func(t *testing.T) {
			g, f := sample(mode)
			path := "/party/i"
			var id *Identity
			serve := g.Serve
			switch mode {
			case "link":
				path = "/s/party/i"
			case "mixed":
				g, f = mixedSample()
				serve = g.ServeMixed
			case "tailnet-link":
				id = &Identity{Node: "guest"}
			}
			if got := serve(t.Context(), request("GET", path), id); got.StatusCode != 200 || f.redeemed != 0 || got.Body != landing {
				t.Fatal("preview failed or spent a use")
			}
			req := request("POST", path)
			req.Body = `{"token":"` + testFragment + `"}`
			if got := serve(t.Context(), req, id); got.StatusCode != 204 || len(got.Cookies) != 1 || f.redeemed != 1 {
				t.Fatal("failed to open invitation")
			}
			e := f.recorded[len(f.recorded)-1]
			if e.ShareID != "grant-id" || e.Route != "/i" || e.Kind != "redeemed" {
				t.Fatal("redemption must use the grant ID from the store")
			}
			if data, err := json.Marshal(f.recorded); err != nil || strings.Contains(string(data), testFragment) {
				t.Fatal("fragment in activity")
			}
		})
	}
}

func TestInvitationLifecycle(t *testing.T) {
	g, f := sample("link")
	serve := func(r Request) Response {
		t.Helper()
		out, err := g.Public(t.Context(), r)
		if err != nil || out.Headers["cache-control"] != "private, no-store" {
			t.Fatal("error or cache allowed")
		}
		return out
	}
	open := request("GET", "/s/party/i")
	if serve(open).StatusCode != 200 || f.redeemed != 0 {
		t.Fatal("preview consumed invite")
	}
	api := request("POST", "/s/party/api/rsvp")
	if serve(api).StatusCode != 404 {
		t.Fatal("no session")
	}
	open.RequestContext.HTTP.Method = "POST"
	open.Body = base64.StdEncoding.EncodeToString([]byte(`{"token":"` + testFragment + `"}`))
	open.IsBase64Encoded = true
	open.Headers["origin"] = "https://evil.example"
	if serve(open).StatusCode != 403 || f.redeemed != 0 {
		t.Fatal("cross-origin redemption")
	}
	open.Headers["origin"] = "https://example.com"
	got := serve(open)
	if got.StatusCode != 204 || f.redeemed != 1 || len(got.Cookies) != 1 {
		t.Fatalf("redeem: %+v", got)
	}
	cookie, err := http.ParseSetCookie(got.Cookies[0])
	if err != nil || cookie.Path != "/s/party/" || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("insecure cookie")
	}
	api.Cookies = []string{cookie.Name + "=" + cookie.Value}
	api.Headers["x-share-id"] = "spoof"
	api.Headers["tailscale-user-login"] = "spoof"
	api.Headers["cookie"] = "spoof"
	api.RequestContext.HTTP.SourceIP = "192.0.2.1"
	api.Body = `{"choice":"body-secret"}`
	api.RawQueryString = "query-secret"
	got = serve(api)
	if got.StatusCode != 201 || len(got.Cookies) != 0 || got.Headers["Set-Cookie"] != "" {
		t.Fatal("invalid app response filtering")
	}
	aut := f.invoked.RequestContext.Authorizer.Lambda
	if aut["shareId"] != "grant-id" || aut["recipient"] != "guest-id" || aut["slug"] != "party" || aut["actor"] != "" || f.invoked.RawPath != "/api/rsvp" || api.Body != f.invoked.Body {
		t.Fatal("missing invocation context")
	}
	checkClean := func(v any, secrets ...string) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range secrets {
			if strings.Contains(string(b), s) {
				t.Errorf("leaked %s", s)
			}
		}
	}
	checkClean(f.invoked, "origin-only", "session-value", "spoof", "192.0.2.1")
	checkClean(f.recorded, "origin-only", "session-value", "spoof", "body-secret", "query-secret", "guest-id", testFragment)
	f.revoked = true
	if serve(api).StatusCode != 404 || f.sessions != 2 {
		t.Fatal("session survived revocation")
	}
}

func TestPrivateHostAndOwner(t *testing.T) {
	g, f := sample("me")
	r := request("GET", "/party/")
	id := &Identity{Node: "other", Name: "device", OS: "linux", Host: "shared"}
	if g.Serve(t.Context(), r, id).StatusCode != 404 {
		t.Fatal("unknown node accepted")
	}
	id.Node = "node-owner"
	if g.Serve(t.Context(), r, id).StatusCode != 200 {
		t.Fatal("owner node denied")
	}
	f.app.Host = "celebrate"
	if g.Serve(t.Context(), r, id).StatusCode != 404 {
		t.Fatal("dedicated app exposed on shared listener")
	}
	id.Mount = "party"
	r.RawPath = "/"
	if g.Serve(t.Context(), r, id).StatusCode != 404 {
		t.Fatal("mismatched host accepted")
	}
	id.Host = "celebrate"
	if g.Serve(t.Context(), r, id).StatusCode != 200 || f.key != "releases/party/v1/index.html" {
		t.Fatal("dedicated app denied")
	}
	id.Node = "node-2"
	id.Login = "guest@example.com"
	f.app.Access = "team"
	f.app.Allowed = []string{id.Login}
	if g.Serve(t.Context(), r, id).StatusCode != 200 {
		t.Fatal("team access denied")
	}
	e := f.recorded[len(f.recorded)-1]
	if e.Actor != id.Login || e.DeviceID != id.Node || e.OS != "linux" || e.Device != "device" || e.Kind != "navigation" {
		t.Fatal("missing device telemetry")
	}
}
func TestNoTraversal(t *testing.T) {
	for _, p := range []string{"/a/../b", "/a/%2E./b", "/a//b", "/a/%252e/b", "/a/%5C../b", "/a%2fb/", "/a/./", "/a/%00a", "//a", "a/b"} {
		if _, _, _, _, ok := route(p, nil); ok {
			t.Errorf("accepted %q", p)
		}
	}
}

func TestLimitedInvitationWaitsForConfirmation(t *testing.T) {
	g, f := mixedSample()
	f.capped = true
	r := request("POST", "/party/i")
	r.Body = `{"token":"` + testFragment + `","confirmed":false}`
	out := g.ServeMixed(t.Context(), r, nil)
	if out.StatusCode != http.StatusPreconditionRequired || len(out.Cookies) != 0 || f.redeemed != 0 {
		t.Fatal("automatic exchange spent a limited use")
	}
	if e := f.recorded[len(f.recorded)-1]; e.Kind != "invite" || e.ShareID != "" {
		t.Fatal("confirmation prompt recorded as a redemption")
	}
	r.Body = `{"token":"` + testFragment + `","confirmed":true}`
	out = g.ServeMixed(t.Context(), r, nil)
	if out.StatusCode != 204 || len(out.Cookies) != 1 || f.redeemed != 1 {
		t.Fatal("confirmed exchange did not create a session")
	}
}
