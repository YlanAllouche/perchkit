package deploy

import (
	"archive/tar"
	"bytes"
	"testing"
)

func TestUploadRoundTrip(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "perchkit.json", `{"name":"hello","build":["never-run"]}`)
	writeFile(t, root, "public/index.html", "hi")
	writeFile(t, root, "public/.env", "never-send")
	writeFile(t, root, "api/index.ts", "export const handler=()=>({statusCode:200})")
	original, err := Build(root, Manifest{}, false)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := original.Upload()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(wire, []byte("never-")) {
		t.Fatal("leaked local build or source")
	}
	got, err := ReadUpload(bytes.NewReader(wire), "hello", "me")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 1 || len(got.Build) != 0 || got.Files[0].SHA256 != original.Files[0].SHA256 || got.APIHash != original.APIHash || got.Name != "hello" || got.Access != "me" {
		t.Fatal("invalid decoded bundle")
	}
}
func TestUploadRejectsUntrustedEntries(t *testing.T) {
	for _, p := range []string{"site/index.html", "site/../index.html", "site/.env", "site/node_modules/a.js", "site/perchkit.json", "site/asset%2Ffile.css", "site/a\\b.js", "api/index.ts", "api/index.js", "build.sh", "site/asset.html"} {
		var archive bytes.Buffer
		tw := tar.NewWriter(&archive)
		if err := tw.WriteHeader(&tar.Header{Name: "site/index.html", Mode: 0600}); err != nil {
			t.Fatal(err)
		}
		h := &tar.Header{Name: p, Mode: 0600}
		if p == "site/asset.html" {
			h.Typeflag = tar.TypeSymlink
			h.Linkname = "site/index.html"
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadUpload(&archive, "hello", ""); err == nil {
			t.Errorf("accepted invalid entry %q", p)
		}
	}
	if _, err := ReadUpload(bytes.NewReader(nil), "hello", ""); err == nil {
		t.Error("accepted empty upload")
	}
}
