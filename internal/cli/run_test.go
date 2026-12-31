package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
)

func TestDryRunWithoutCredentials(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PERCHKIT_CONFIG", filepath.Join(root, "absent"))
	if err := os.WriteFile(filepath.Join(root, "hello.html"), []byte("<h1>private</h1>"), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Run(context.Background(), []string{"--json", "deploy", filepath.Join(root, "hello.html"), "--name", "test", "--dry-run", "--access=link"}, &output); err != nil {
		t.Fatal(err)
	}
	var result struct{ Name, Access string }
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Name != "test" || result.Access != "link" || bytes.Contains(output.Bytes(), []byte("private")) {
		t.Fatal(output.String())
	}
}

func TestLocations(t *testing.T) {
	p := profile{URL: "https://public.example", TailnetURL: "https://apps.example.ts.net"}
	for _, tc := range []struct {
		app  model.App
		want string
	}{
		{model.App{Access: "public"}, "https://public.example/demo/"},
		{model.App{Access: "link"}, "https://public.example/s/demo/"},
		{model.App{Access: "tailnet-link"}, "https://apps.example.ts.net/demo/"},
		{model.App{Access: "me", Host: "notes"}, "https://notes.example.ts.net/"},
		{model.App{Access: "team"}, ""},
		{model.App{Access: "other"}, ""},
		{model.App{Access: "public", ExpiresAt: 1234}, ""},
	} {
		tc.app.Slug = "demo"
		got, err := p.location(tc.app)
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("%+v got %q %v", tc.app, got, err)
		}
	}
}

func TestConfigureDefaultAndPreservation(t *testing.T) {
	c := client{profile: profile{DefaultAccess: "public", URL: "https://example.com"}}
	for _, tc := range []struct{ before, want string }{{"", "public"}, {"link", "link"}} {
		a := model.App{Slug: "demo", Access: tc.before}
		if err := c.configure(&a, "", nil); err != nil {
			t.Fatal(err)
		}
		if a.Access != tc.want {
			t.Fatal(a.Access)
		}
	}
}

func TestDuration(t *testing.T) {
	t1 := time.Now().Add(7 * 24 * time.Hour)
	d, err := relativeTime("7d", true)
	if err != nil || d < t1.Unix() || d > t1.Unix()+1 {
		t.Fatal(d, err)
	}
	for _, bad := range []string{"-5h", "-30d", "0d", "1sec", "abcd", "1ns"} {
		if _, err := relativeTime(bad, true); err == nil {
			t.Error(bad)
		}
	}
}

func TestProfile(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "in.json")
	out := filepath.Join(root, "profile", "config.json")
	if err := os.WriteFile(file, []byte(`{"url":"https://example.com/","region":"region","table":"t","bucket":"b","extraSecret":"redact me"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := initProfile(file, out); err != nil {
		t.Fatal(err)
	}
	p, err := loadProfile(out)
	if err != nil {
		t.Fatal(err)
	}
	if p.URL != "https://example.com" || p.DefaultAccess != "public" {
		t.Fatal(p)
	}
	raw, err := os.ReadFile(out)
	if err != nil || bytes.Contains(raw, []byte("redact me")) {
		t.Fatal("profile should not adopt unknown credentials")
	}
}

func TestDoNotIgnoreSecurityFlags(t *testing.T) {
	for _, tc := range []struct{ command, option string }{{"share", "access"}, {"remove", "dry-run"}, {"expire", "access"}, {"deploy", "recipient"}} {
		if err := validateOptions(tc.command, options{tc.option: "test"}); err == nil {
			t.Errorf("ignored --%s on %s", tc.option, tc.command)
		}
	}
}

func TestNavigation(t *testing.T) {
	e, ok := parseNav("request-id PK_NAV "+`{"slug":"site","releaseNumber":3,"status":200,"browser":"Firefox","os":"Linux","actor":"untrusted"}`+"\n", "id", 1000)
	if !ok || e.ReleaseNumber != 3 || e.At != 1 || e.Kind != "navigation" || e.Slug != "site" || e.Actor != "" {
		t.Fatal(e)
	}
	if _, ok := parseNav("runtime error", "", 0); ok {
		t.Fatal("accepted unrelated log")
	}
}

func TestPublicModeResetsPrivateFallback(t *testing.T) {
	c := client{profile: profile{URL: "https://example.org"}}
	a := model.App{Access: "link", Slug: "clock", SPA: true}
	if err := c.configure(&a, "public", nil); err != nil || a.SPA {
		t.Fatalf("public fallback: %+v %v", a, err)
	}
	if err := c.configure(&a, "public", options{"spa": "true"}); err == nil {
		t.Fatal("accepted unsupported public SPA fallback")
	}
}

func TestSharedStorageWarning(t *testing.T) {
	p := profile{AppRoles: map[string]string{"notes": "private-role"}}
	apps := []model.App{
		{Slug: "notes", Function: "fn:1", Access: "mixed"},
		{Slug: "notes", Function: "fn:1", Access: "me"},
		{Slug: "notes", Function: "fn:1", Access: "me", Host: "notes"},
		{Slug: "notes", Access: "public"},
		{Slug: "clock", Function: "fn:1", Access: "public"},
	}
	data, err := json.Marshal(p.output(apps))
	if err != nil || bytes.Contains(data, []byte("private-role")) {
		t.Fatal("unexpected API output")
	}
	var rows []appOutput
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) != len(apps) {
		t.Fatal("app list changed shape")
	}
	for i, a := range apps {
		want := i < 2
		if got := p.output(a).(appOutput); (got.Warning != "") != want || got.Warning != rows[i].Warning || rows[i].Slug != a.Slug {
			t.Fatalf("case %d: %+v", i, got)
		}
	}
}

func TestOfflineStorageWarning(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "profile.json")
	t.Setenv("PERCHKIT_CONFIG", file)
	if err := saveProfile(file, profile{Region: "test", Bucket: "b", Table: "t", AppRoles: map[string]string{"notes": "private-role"}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		flags []string
		warn  bool
	}{{nil, true}, {[]string{"--host", "notes"}, false}} {
		var buf bytes.Buffer
		args := []string{"deploy", "../../examples/blog", "--name", "notes", "--dry-run", "--json", "--no-build"}
		if err := Run(t.Context(), append(args, tc.flags...), &buf); err != nil {
			t.Fatal(err)
		}
		var result struct{ Name, Warning string }
		if err := json.Unmarshal(buf.Bytes(), &result); err != nil || result.Name != "notes" || (result.Warning != "") != tc.warn || bytes.Contains(buf.Bytes(), []byte("private-role")) {
			t.Fatal("unexpected dry run")
		}
	}
}
