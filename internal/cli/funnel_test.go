package cli

import (
	"testing"

	"github.com/YlanAllouche/perchkit/internal/model"
)

func TestFunnelLocation(t *testing.T) {
	for _, mode := range []string{"public", "link", "mixed", "tailnet-link", "me"} {
		c := client{profile: profile{URL: "https://cdn.example", MixedURL: "https://apps.example.ts.net", TailnetURL: "https://private.example.ts.net"}}
		a := model.App{Slug: "site"}
		if err := c.configure(&a, mode, options{}); err != nil {
			t.Fatal(err)
		}
		funnel := mode != "tailnet-link" && mode != "me"
		want := c.MixedURL
		if !funnel {
			want = c.TailnetURL
		}
		if a.URL != want+"/site/" || a.Funnel != funnel || cloudFrontFiles(a) {
			t.Fatal(a)
		}
		c.MixedURL = ""
		if mode == "mixed" {
			continue
		}
		if err := c.configure(&a, mode, options{}); err != nil {
			t.Fatal(err)
		}
		if a.Funnel || cloudFrontFiles(a) != (mode == "public") || mode == "link" && a.URL != "https://cdn.example/s/site/" {
			t.Fatal(a)
		}
	}
}

func TestFunnelNodeSelection(t *testing.T) {
	c := client{profile: profile{MixedURL: "https://apps.example.ts.net", TailnetURL: "https://private.example.ts.net", FunnelHosts: []string{"events"}, AppRoles: map[string]string{"party": "role"}}}
	a := model.App{Slug: "party", Function: "handler"}
	for _, mode := range []string{"public", "link", "mixed"} {
		if err := c.configure(&a, mode, options{"host": "events"}); err != nil {
			t.Fatal(err)
		}
		if err := c.configure(&a, "", nil); err != nil {
			t.Fatal(err)
		}
		if a.Host != "events" || !a.Funnel || a.URL != "https://events.example.ts.net/party/" || c.describe(a).Warning == "" {
			t.Fatal(a)
		}
	}
	if err := c.configure(&a, "mixed", options{"host": "apps"}); err != nil || a.Host != "" || a.URL != c.MixedURL+"/party/" {
		t.Fatal(a, err)
	}
	for _, host := range []string{"unknown", "private", "events.example.ts.net"} {
		if c.configure(&a, "link", options{"host": host}) == nil {
			t.Fatal(host)
		}
	}
	if c.configure(&a, "me", options{"host": "events"}) == nil {
		t.Fatal("private access through Funnel")
	}
	if err := c.configure(&a, "mixed", options{"host": "events"}); err != nil {
		t.Fatal(err)
	}
	if err := c.configure(&a, "me", nil); err != nil || a.Host != "" || a.URL != c.TailnetURL+"/party/" {
		t.Fatal(a, err)
	}
}
