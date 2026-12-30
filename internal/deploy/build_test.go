package deploy

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, path, text string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStaticAndDynamic(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "perchkit.json", `{"name":"example","access":"link"}`)
	for _, path := range []string{"index.html", "public/.env", "public/.git/a.json", "public/index.html", "public/assets/app.css", "public/credentials.json", "public/token.pem", "public/node_modules/foo/app.js"} {
		writeFile(t, root, path, "must never appear in the plan")
	}
	writeFile(t, root, "api/index.ts", "export const handler=async(event: unknown)=>({statusCode:200,body:'ok'})")
	b, err := Build(root, Manifest{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if b.Name != "example" || b.Access != "link" || len(b.Files) != 2 || b.Files[0].Path != "assets/app.css" || b.Files[1].Path != "index.html" {
		t.Fatalf("unexpected plan: %+v", b.Manifest)
	}
	if !strings.HasPrefix(b.Files[1].ContentType, "text/html") {
		t.Fatal(b.Files[1].ContentType)
	}
	z, err := zip.NewReader(bytes.NewReader(b.Code), int64(len(b.Code)))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 1 || z.File[0].Name != "index.js" {
		t.Fatal("invalid lambda zip")
	}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("must never")) || bytes.Contains(raw, []byte("Code")) {
		t.Fatal("bundle bytes leaked in dry run")
	}
}

func TestSingleFileDoesNotPublishSiblings(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "test.html", "site")
	writeFile(t, root, "private.json", "secret")
	b, err := Build(filepath.Join(root, "test.html"), Manifest{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Files) != 1 || b.Files[0].Path != "index.html" || b.Name != "test" {
		t.Fatal(b.Manifest)
	}
}

func TestBuildRejectsUnsafePaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "index.html", "x")
	if err := os.Symlink(filepath.Join(root, "index.html"), filepath.Join(root, "bad.html")); err != nil {
		t.Skip(err)
	}
	for _, out := range []string{"", ".", "bad.html", "../outside", "/tmp/elsewhere"} {
		if _, err := Build(root, Manifest{Name: "test", Output: out}, true); err == nil {
			t.Errorf("accepted %q", out)
		}
	}
}

func TestSlugs(t *testing.T) {
	for _, slug := range []string{"s", "api", "./x", "X", "x--", "-t", "a/b", "public", "releases", strings.Repeat("a", 51)} {
		if ValidSlug(slug) {
			t.Errorf("accepted invalid slug %q", slug)
		}
	}
	for _, slug := range []string{"a", "my-test", "app-1", strings.Repeat("a", 50)} {
		if !ValidSlug(slug) {
			t.Errorf("rejected %q", slug)
		}
	}
}
