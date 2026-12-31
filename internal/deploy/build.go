// Package deploy packages static and dynamic releases before any cloud mutation.
package deploy

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/evanw/esbuild/pkg/api"
)

type Manifest struct {
	Name   string   `json:"name"`
	Access string   `json:"access"`
	Output string   `json:"output"`
	API    string   `json:"api"`
	Build  []string `json:"build,omitempty"`
}

type File struct {
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	SHA256      string `json:"sha256"`
	Data        []byte `json:"-"`
}

type Bundle struct {
	Manifest
	Files   []File `json:"files"`
	APIHash string `json:"apiHash,omitempty"`
	Code    []byte `json:"-"`
}

var slugPattern = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,48}[a-z0-9])?$")

func ValidSlug(s string) bool {
	return slugPattern.MatchString(s) && s != "s" && s != "api" && s != "public" && s != "releases"
}

func Build(path string, overrides Manifest, runBuild bool) (*Bundle, error) {
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	b := new(Bundle)
	if st.Mode().IsRegular() {
		if !strings.EqualFold(filepath.Ext(root), ".html") {
			return nil, errors.New("single-file deployments require an HTML file")
		}
		b.Name = strings.TrimSuffix(st.Name(), filepath.Ext(root))
		b.Output = st.Name()
		root = filepath.Dir(root)
	} else if st.IsDir() {
		if err := safePath(root, "perchkit.json"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if raw, err := os.ReadFile(filepath.Join(root, "perchkit.json")); err == nil {
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if !json.Valid(raw) {
				return nil, errors.New("invalid perchkit.json")
			}
			if err := dec.Decode(&b.Manifest); err != nil {
				return nil, fmt.Errorf("perchkit.json: %w", err)
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if b.Name == "" {
			b.Name = st.Name()
		}
		if runBuild && len(b.Build) > 0 {
			cmd := exec.Command(b.Build[0], b.Build[1:]...)
			cmd.Dir = root
			cmd.Stdout = os.Stderr
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return nil, fmt.Errorf("build: %w", err)
			}
		}
		if b.Output == "" {
			for _, p := range []string{"dist", "build", "public", "."} {
				if f, err := os.Stat(filepath.Join(root, p, "index.html")); err == nil && f.Mode().IsRegular() {
					b.Output = p
					break
				}
			}
		}
		if b.API == "" {
			for _, p := range []string{"api/index.ts", "api/index.js", "api/index.mjs"} {
				if _, err := os.Stat(filepath.Join(root, p)); err == nil {
					b.API = p
					break
				}
			}
		}
	} else {
		return nil, errors.New("path must be a directory or regular file")
	}
	if overrides.Name != "" {
		b.Name = overrides.Name
	}
	if overrides.API != "" {
		b.API = overrides.API
	}
	if overrides.Output != "" {
		b.Output = overrides.Output
	}
	if overrides.Access != "" {
		b.Access = overrides.Access
	}
	if !ValidSlug(b.Name) {
		return nil, errors.New("pass --name with a lowercase slug (1–50 alphanumeric characters or internal hyphens, excluding s, api, public and releases)")
	}
	if b.Output == "" {
		return nil, errors.New("no static index.html found, build the project first or specify --output")
	}
	if err := collect(root, b); err != nil {
		return nil, err
	}
	if b.API != "" {
		if err := safePath(root, b.API); err != nil {
			return nil, err
		}
		b.Code, err = packAPI(filepath.Join(root, b.API))
		if err != nil {
			return nil, err
		}
		b.APIHash = fmt.Sprintf("%x", sha256.Sum256(b.Code))
	}
	return b, nil
}

func safePath(root, p string) error {
	if !filepath.IsLocal(p) {
		return fmt.Errorf("expected a project-relative path, got %q", p)
	}
	for _, name := range strings.Split(filepath.Clean(p), string(filepath.Separator)) {
		root = filepath.Join(root, name)
		st, err := os.Lstat(root)
		if err != nil {
			return err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink %s", p)
		}
	}
	return nil
}

func collect(root string, b *Bundle) error {
	if err := safePath(root, b.Output); err != nil {
		return err
	}
	base := filepath.Join(root, b.Output)
	var hasIndex bool
	var total int64
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != "." {
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "vendor" || d.Name() == "api" || d.Name() == "infra" || d.Name() == "src" {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.ContainsAny(rel, "\\?#%\x00\r\n") || !utf8.ValidString(rel) {
				return fmt.Errorf("unsupported output path %q", rel)
			}
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("refusing symlink or special file: %s", rel)
		}
		if rel == "." {
			if !strings.EqualFold(filepath.Ext(path), ".html") {
				return errors.New("expected an HTML file")
			}
			rel = "index.html"
		}
		if path == filepath.Join(root, b.API) {
			return nil
		}
		ct, ok := outputType(rel)
		if !ok {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		if total > 256<<20 || len(b.Files) >= 5000 {
			return errors.New("deployment exceeds 256 MiB or 5,000 files")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		b.Files = append(b.Files, File{Path: rel, Data: data, ContentType: ct, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
		if rel == "index.html" {
			hasIndex = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !hasIndex {
		return errors.New("missing index.html in static output")
	}
	return nil
}

func outputType(rel string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(rel))
	switch strings.ToLower(filepath.Base(rel)) {
	case "perchkit.json", "package.json", "package-lock.json", "tsconfig.json", "credentials.json", "secrets.json", "config.json", "id_rsa", "id_ed25519":
		return "", false
	}
	switch ext {
	case ".html", ".css", ".js", ".mjs", ".cjs", ".json", ".webmanifest", ".webp", ".avif", ".gif", ".png", ".jpg", ".jpeg", ".svg", ".ico", ".woff", ".woff2", ".eot", ".otf", ".ttf", ".mp3", ".ogg", ".mp4", ".webm", ".wav", ".wasm", ".xml", ".txt", ".pdf", ".csv", ".vtt", ".glb", ".gltf", ".bin", ".jsonl":
	default:
		return "", false
	}
	ct := mime.TypeByExtension(ext)
	switch ext {
	case ".mjs", ".js", ".cjs":
		ct = "text/javascript; charset=utf-8"
	case ".webmanifest":
		ct = "application/manifest+json"
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	return ct, true
}

func packAPI(path string) ([]byte, error) {
	result := api.Build(api.BuildOptions{EntryPoints: []string{path}, Bundle: true, Write: false, Platform: api.PlatformNode, Target: api.ES2022, Format: api.FormatCommonJS, External: []string{"@aws-sdk/*"}})
	if len(result.Errors) > 0 {
		return nil, errors.New(strings.Join(api.FormatMessages(result.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}), "\n"))
	}
	if len(result.OutputFiles) != 1 {
		return nil, errors.New("API should output one JavaScript file")
	}
	return zipAPI(result.OutputFiles[0].Contents)
}

func zipAPI(script []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("index.js")
	if err != nil {
		return nil, err
	}
	if _, err = f.Write(script); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > 50<<20 {
		return nil, errors.New("compressed API exceeds 50 MiB")
	}
	return buf.Bytes(), nil
}
