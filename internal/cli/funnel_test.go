package cli

import (
	"github.com/YlanAllouche/perchkit/internal/model"
	"testing"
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
