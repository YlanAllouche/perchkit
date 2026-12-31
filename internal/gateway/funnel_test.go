package gateway

import "testing"

func TestFunnelAudiences(t *testing.T) {
	for _, id := range []*Identity{nil, {Node: "xps", UserID: "42", Login: "owner"}} {
		for _, mode := range []string{"public", "link"} {
			t.Run(mode, func(t *testing.T) {
				g, f := mixedSample()
				f.app.Access = mode
				f.app.Funnel = true
				f.app.OwnerID = "42"
				ctx := t.Context()
				api := request("GET", "/party/api/time")
				old := api
				if mode == "link" {
					old.RawPath = "/s/party/api/time"
				}
				old.Cookies = []string{cookieName("party") + "=session-value"}
				if got := g.Serve(ctx, old, nil); got.StatusCode != 404 {
					t.Fatal("old CloudFront route still accessible")
				}
				page := request("GET", "/party/")
				if mode == "link" {
					if g.ServeMixed(ctx, page, id).StatusCode != 404 || g.ServeMixed(ctx, api, id).StatusCode != 404 {
						t.Fatal("invitation gate bypassed")
					}
					open := request("POST", "/party/_open")
					open.Body = `{"token":"grant-id.invitation-secret"}`
					if got := g.ServeMixed(ctx, open, id); got.StatusCode != 204 || len(got.Cookies) != 1 {
						t.Fatal(got)
					}
					page.Cookies = old.Cookies
					api.Cookies = old.Cookies
				}
				if got := g.ServeMixed(ctx, page, id); got.StatusCode != 200 {
					t.Fatal(got)
				}
				if got := g.ServeMixed(ctx, api, id); got.StatusCode != 201 {
					t.Fatal(got)
				}
				auth := f.invoked.RequestContext.Authorizer.Lambda
				v := auth["visitor"].(visitorContext)
				if v.Subject != nil || len(v.Roles) != 0 || auth["actor"] != "" || (v.Grant != nil) != (mode == "link") {
					t.Fatal("wrong visitor", v)
				}
				for _, e := range f.recorded {
					if e.Actor != "" || e.DeviceID != "" {
						t.Fatal("unexpected personal identity")
					}
				}
				f.app.Paused = true
				if g.ServeMixed(ctx, page, id).StatusCode != 404 {
					t.Fatal("pause bypassed")
				}
			})
		}
	}
}
