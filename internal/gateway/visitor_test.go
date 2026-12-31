package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
)

func mixedSample() (*Gateway, *fixture) {
	g, f := sample("mixed")
	g.FunnelHost = "example.com"
	f.creatorCheck = func(string) (bool, error) { return false, nil }
	f.app.Funnel = true
	g.SubjectKey = []byte(strings.Repeat("k", 32))
	g.Organizers = map[string][]string{"party": {"42"}}
	f.app.URL = "https://example.com/party/"
	f.app.OwnerID = "99"
	return g, f
}

func TestMixedListenerIsExplicit(t *testing.T) {
	g, f := mixedSample()
	direct := &Identity{Node: "direct", UserID: "99"}
	r := request("GET", "/party/api/hello")
	for _, id := range []*Identity{nil, direct} {
		if got := g.Serve(t.Context(), r, id); got.StatusCode != 404 {
			t.Fatal("mixed app available on CloudFront or private service")
		}
		for _, path := range []string{"/party", "/party/", "/party/api/hello"} {
			want := map[string]int{"/party": 308, "/party/": 200, "/party/api/hello": 201}[path]
			out := g.ServeMixed(t.Context(), request("GET", path), id)
			if out.StatusCode != want || out.Headers["cache-control"] != "private, no-store" {
				t.Errorf("mixed %s: %+v", path, out)
			}
		}
	}
	for _, id := range []*Identity{{UserID: "99"}, {Node: "n", Mount: "party"}, {Node: "n", Host: "private"}} {
		if got := g.ServeMixed(t.Context(), r, id); got.StatusCode != 404 {
			t.Fatal("accepted incomplete or private service identity on mixed ingress")
		}
	}
	for _, p := range []string{"/", "/s/party/", "/party/../party/", "/party/%2fapi", "/party//i", "/party/%2e./_perchkit/viewer"} {
		if got := g.ServeMixed(t.Context(), request("GET", p), nil); got.StatusCode != 404 {
			t.Errorf("unexpected path allowed: %s", p)
		}
	}
	f.app.Host = "private"
	if g.ServeMixed(t.Context(), r, nil).StatusCode != 404 {
		t.Fatal("dedicated host leaked")
	}
	f.app.Host = ""
	f.app.ExpiresAt = time.Now().Unix()
	if g.ServeMixed(t.Context(), r, direct).StatusCode != 404 {
		t.Fatal("expired mixed app accessible")
	}
	f.app.ExpiresAt = 0
	f.app.Funnel = false
	open := request("POST", "/party/i")
	for _, mode := range []string{"public", "link", "me", "team", "tailnet", "tailnet-link", "unknown"} {
		f.app.Access = mode
		for _, id := range []*Identity{nil, direct} {
			for _, req := range []Request{r, open, request("GET", "/party/")} {
				if got := g.ServeMixed(t.Context(), req, id); got.StatusCode != 404 {
					t.Errorf("mixed listener leaked %s app at %s", mode, req.RawPath)
				}
			}
		}
	}
	if f.redeemed != 0 {
		t.Fatal("redeemed non-mixed invitation")
	}
}

func TestMixedIdentity(t *testing.T) {
	g, f := mixedSample()
	api := request("GET", "/party/api/blog")
	api.Headers["tailscale-user-login"] = "spoof"
	api.Headers["x-perchkit-user-id"] = "99"
	api.Headers["x-share-id"] = "spoof"
	api.Headers["x-forwarded-for"] = "100.64.0.1"
	api.QueryStringParameters = map[string]string{"role": "organizer"}
	view := request("GET", "/party/_perchkit/viewer")
	invoke := func(id *Identity) visitorContext {
		t.Helper()
		if got := g.ServeMixed(t.Context(), api, id); got.StatusCode != 201 {
			t.Fatal(got)
		}
		auth := f.invoked.RequestContext.Authorizer.Lambda
		if auth["actor"] != "" || auth["slug"] != "party" || len(f.invoked.Headers) != 1 {
			t.Fatalf("untrusted headers or raw login forwarded: %v %v", auth, f.invoked.Headers)
		}
		return auth["visitor"].(visitorContext)
	}
	user := &Identity{UserID: "42", Login: "organizer@example.com", Node: "laptop"}
	me := invoke(user)
	if me.Subject == nil || me.Subject.Provider != "tailscale" || me.Subject.ID == "42" || me.Subject.ID == "" || me.Grant != nil || len(me.Roles) != 1 || me.Roles[0] != "organizer" {
		t.Fatal("missing organizer")
	}
	wire, err := json.Marshal(f.invoked.RequestContext.Authorizer.Lambda)
	if err != nil || !strings.Contains(string(wire), `"roles":["organizer"]`) || strings.Contains(string(wire), user.Login) {
		t.Fatalf("unexpected lambda context: %s", wire)
	}
	if body := g.ServeMixed(t.Context(), view, user).Body; body != `{"identity":"tailscale","hasInvitation":false,"roles":["organizer"]}` {
		t.Fatalf("organizer view %s", body)
	}
	if owner := invoke(&Identity{Node: "other", UserID: "99"}); len(owner.Roles) != 1 || owner.Subject.ID == me.Subject.ID {
		t.Fatal("wrong owner roles or subject")
	}
	delete(g.Organizers, "party")
	user.Login = "renamed@example.com"
	user.Node = "phone"
	if next := invoke(user); next.Subject.ID != me.Subject.ID || len(next.Roles) > 0 {
		t.Fatal("role persisted after removal or identity changed with device")
	}
	if another, err := g.visitor(t.Context(), model.App{Slug: "other", Access: "mixed"}, user, model.Share{}, appBackend); err != nil || another.Subject.ID == me.Subject.ID {
		t.Fatal("shared subject across apps")
	}
	for _, id := range []*Identity{nil, {Node: "tagged"}} {
		if anon := invoke(id); anon.Subject != nil || anon.Grant != nil || len(anon.Roles) > 0 {
			t.Fatal("public connection or tagged peer gained user rights")
		}
		if got := g.ServeMixed(t.Context(), view, id); got.Body != `{"identity":"anonymous","hasInvitation":false,"roles":[]}` || got.Headers["cache-control"] != "private, no-store" {
			t.Fatal(got)
		}
	}
	g.SubjectKey = nil
	if g.ServeMixed(t.Context(), api, user).StatusCode != 503 {
		t.Fatal("failed open without subject key")
	}
}

func TestMixedInvitation(t *testing.T) {
	g, f := mixedSample()
	r := request("POST", "/party/i")
	r.Body = `{"token":"` + testFragment + `"}`
	for _, origin := range []string{"", "null", "https://other.example.com"} {
		r.Headers["origin"] = origin
		if g.ServeMixed(t.Context(), r, nil).StatusCode != 403 || f.redeemed != 0 {
			t.Fatal("accepted invalid origin")
		}
	}
	r.Headers["origin"] = "https://example.com"
	out := g.ServeMixed(t.Context(), r, nil)
	if out.StatusCode != 204 || len(out.Cookies) != 1 || f.redeemed != 1 {
		t.Fatal("mixed redemption failed")
	}
	cookie, err := http.ParseSetCookie(out.Cookies[0])
	if err != nil || cookie.Path != "/party/" || !cookie.HttpOnly || !cookie.Secure {
		t.Fatal("bad mixed cookie")
	}
	view := request("GET", "/party/_perchkit/viewer")
	view.Cookies = []string{cookie.Name + "=" + cookie.Value}
	if got := g.ServeMixed(t.Context(), view, nil); got.Body != `{"identity":"share","hasInvitation":true,"roles":[]}` {
		t.Fatal(got)
	}
	api := request("POST", "/party/api/rsvp")
	api.Cookies = view.Cookies
	for _, id := range []*Identity{{UserID: "42", Node: "laptop"}, nil} {
		if got := g.ServeMixed(t.Context(), api, id); got.StatusCode != 201 {
			t.Fatal(got)
		}
		auth := f.invoked.RequestContext.Authorizer.Lambda
		v := auth["visitor"].(visitorContext)
		if v.Grant == nil || v.Grant.ShareID != "grant-id" || v.Grant.Recipient != "guest-id" || auth["shareId"] != v.Grant.ShareID || auth["recipient"] != v.Grant.Recipient {
			t.Fatal("missing or inconsistent grant")
		}
		if (id != nil) != (v.Subject != nil) || (id != nil) != (len(v.Roles) == 1) {
			t.Fatal("switching networks lost the account or cached user rights in the invitation session")
		}
	}
	f.revoked = true
	f.invoked = Request{}
	out = g.ServeMixed(t.Context(), api, nil)
	if out.StatusCode != 404 || len(out.Cookies) != 1 || f.invoked.RawPath != "" {
		t.Fatal("revoked grant used or silently downgraded")
	}
	deleted, err := http.ParseSetCookie(out.Cookies[0])
	if err != nil || deleted.MaxAge >= 0 || deleted.Name != cookie.Name || deleted.Path != cookie.Path {
		t.Fatal("stale cookie remained set")
	}
}

func TestOwnerAndAppState(t *testing.T) {
	g, f := sample("me")
	f.app.OwnerID = "42"
	r := request("GET", "/party/api/hello")
	user := &Identity{Node: "device", UserID: "42"}
	for _, mode := range []string{"me", "team"} {
		f.app.Access = mode
		if g.Serve(t.Context(), r, user).StatusCode != 201 || g.Serve(t.Context(), r, &Identity{Node: "device", Login: "42"}).StatusCode != 404 {
			t.Fatal("owner authorization must use the verified user ID")
		}
	}
	for _, mode := range []string{"me", "team", "tailnet", "public", "mixed"} {
		f.app.Access = mode
		for _, suspended := range []bool{true, false} {
			f.app.Paused, f.app.Suspended = !suspended, suspended
			if g.Serve(t.Context(), r, user).StatusCode != 404 || g.Serve(t.Context(), r, nil).StatusCode != 404 || g.ServeMixed(t.Context(), r, nil).StatusCode != 404 {
				t.Errorf("%s allowed access to paused/suspended app", mode)
			}
		}
	}
}

func TestOnlyGrantedDisplayNameReachesApp(t *testing.T) {
	g, f := mixedSample()
	sh := model.Share{ID: "guest", Recipient: "reference", Label: "Private label", DisplayName: "Lee"}
	req := request("GET", "/party/api/attendance")
	req.Headers["x-display-name"] = "Forged"
	g.invoke(t.Context(), req, f.app, "api/attendance", sh, nil)
	auth := f.invoked.RequestContext.Authorizer.Lambda
	v := auth["visitor"].(visitorContext)
	if v.Grant == nil || v.Grant.DisplayName != "Lee" || auth["displayName"] != "Lee" {
		t.Fatal("greeting missing from the authorized backend context")
	}
	b, err := json.Marshal(auth)
	if err != nil || strings.Contains(string(b), sh.Label) || strings.Contains(v.viewer().Body, "Lee") {
		t.Fatal("unexpected invitation disclosure")
	}
}

func TestCreatorOrganizers(t *testing.T) {
	g, f := mixedSample()
	user := &Identity{UserID: "123", Node: "phone"}
	view := request("GET", "/party/_perchkit/viewer")
	api := request("GET", "/party/api/list")
	check := func(id *Identity, want bool) {
		t.Helper()
		got := g.ServeMixed(t.Context(), view, id)
		if got.StatusCode != 200 || strings.Contains(got.Body, "organizer") != want {
			t.Fatal(got)
		}
		if res := g.ServeMixed(t.Context(), api, id); res.StatusCode != 201 {
			t.Fatal(res)
		}
		v := f.invoked.RequestContext.Authorizer.Lambda["visitor"].(visitorContext)
		if (len(v.Roles) > 0) != want {
			t.Fatal(v)
		}
	}
	g.Organizers["other"] = []string{"creators"}
	check(user, false)
	g.Organizers["party"] = []string{"creators", "42"}
	check(nil, false)
	check(&Identity{Node: "tagged"}, false)
	check(&Identity{Node: "owner", UserID: "99"}, true)
	check(&Identity{Node: "named", UserID: "42"}, true)
	enabled := true
	f.creatorCheck = func(id string) (bool, error) {
		if id != user.UserID {
			t.Fatal("unexpected user")
		}
		return enabled, nil
	}
	check(user, true)
	enabled = false
	check(user, false)
	f.creatorCheck = func(string) (bool, error) { return false, context.DeadlineExceeded }
	f.invoked = Request{}
	for _, r := range []Request{api, view} {
		if res := g.ServeMixed(t.Context(), r, user); res.StatusCode != 502 || f.invoked.RawPath != "" {
			t.Fatal("failed to block on lookup error")
		}
	}
	if res := g.ServeMixed(t.Context(), request("GET", "/party/"), user); res.StatusCode != 200 {
		t.Fatal("static file needed creator lookup")
	}
}

func TestBackendPermissions(t *testing.T) {
	for _, tt := range []struct {
		name, access, user        string
		owner, creator, organizer bool
	}{
		{"owner", "mixed", "99", true, false, true},
		{"creator", "mixed", "123", false, true, false},
		{"creator who owns the app", "mixed", "77", true, true, true},
		{"named organizer", "mixed", "42", false, false, true},
		{"ordinary account", "mixed", "88", false, false, false},
		{"tagged device", "mixed", "", false, false, false},
		{"private owner", "tailnet", "99", true, false, false},
		{"private creator", "tailnet", "123", false, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, f := mixedSample()
			if tt.user == "77" {
				f.app.OwnerID = "77"
			}
			f.app.Access = tt.access
			f.app.Funnel = tt.access == "mixed"
			calls := 0
			f.creatorCheck = func(id string) (bool, error) {
				calls++
				if id == "" || id != tt.user {
					t.Fatal("unverified lookup")
				}
				return id == "123" || id == "77", nil
			}
			peer := &Identity{Node: "device", UserID: tt.user}
			req := request("GET", "/party/api/report")
			req.Headers["x-perchkit-owner"] = "true"
			req.QueryStringParameters = map[string]string{"creator": "true"}
			serve := g.Serve
			if f.app.Funnel {
				serve = g.ServeMixed
				req.Cookies = []string{cookieName("party") + "=session-value"}
				view := serve(t.Context(), request("GET", "/party/_perchkit/viewer"), peer)
				if view.StatusCode != 200 || strings.Contains(view.Body, "owner") || strings.Contains(view.Body, "creator") || calls != 0 {
					t.Fatal(view)
				}
			}
			if res := serve(t.Context(), req, peer); res.StatusCode != 201 {
				t.Fatal(res)
			}
			v := f.invoked.RequestContext.Authorizer.Lambda["visitor"].(visitorContext)
			if v.Owner != tt.owner || v.Creator != tt.creator || (len(v.Roles) > 0) != tt.organizer || (v.Grant != nil) != f.app.Funnel {
				t.Fatalf("wrong permissions %+v", v)
			}
			if (tt.user != "" && calls != 1) || (tt.user == "" && calls != 0) {
				t.Fatal("creator reads", calls)
			}
		})
	}
}
