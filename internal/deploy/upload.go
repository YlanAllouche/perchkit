package deploy

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

// Bound one active upload in memory on a small gateway. The direct AWS client
// can still publish larger releases.
const MaxUpload = 32 << 20

// Upload serializes only the generated output. No local build instructions,
// config, filesystem paths or client-chosen MIME types cross the boundary.
func (b *Bundle) Upload() ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	add := func(name string, data []byte) error {
		if buf.Len()+len(data) > MaxUpload {
			return errors.New("management upload exceeds 32 MiB")
		}
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(data))}); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	for _, f := range b.Files {
		if err := add("site/"+f.Path, f.Data); err != nil {
			return nil, err
		}
	}
	if len(b.Code) > 0 {
		z, err := zip.NewReader(bytes.NewReader(b.Code), int64(len(b.Code)))
		if err != nil || len(z.File) != 1 || z.File[0].Name != "index.js" {
			return nil, errors.New("invalid local Lambda package")
		}
		file, err := z.File[0].Open()
		if err != nil {
			return nil, err
		}
		defer file.Close()
		script, err := io.ReadAll(io.LimitReader(file, MaxUpload+1))
		if err != nil {
			return nil, err
		}
		if err := add("api/index.js", script); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > MaxUpload {
		return nil, errors.New("management upload exceeds 32 MiB")
	}
	return buf.Bytes(), nil
}

func validOutput(path string) bool {
	if !fs.ValidPath(path) || len(path) > 850 || strings.ContainsAny(path, "\\?#%\x00\r\n") {
		return false
	}
	for _, name := range strings.Split(path, "/") {
		if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "api" || name == "infra" || name == "src" {
			return false
		}
	}
	return true
}

// ReadUpload validates the complete archive before staging. Never extract it
// onto the host, resolve imports or invoke a compiler on a creator's input.
func ReadUpload(r io.Reader, slug, access string) (*Bundle, error) {
	if !ValidSlug(slug) {
		return nil, errors.New("invalid app slug")
	}
	b := &Bundle{Manifest: Manifest{Name: slug, Access: access}}
	tr := tar.NewReader(io.LimitReader(r, MaxUpload+1))
	seen := map[string]bool{}
	var size int64
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg || seen[h.Name] || h.Size < 0 || h.Size > MaxUpload-size {
			return nil, errors.New("invalid or oversized archive entry")
		}
		size += h.Size
		seen[h.Name] = true
		if h.Name == "api/index.js" {
			if h.Size == 0 {
				return nil, errors.New("empty API")
			}
			raw := make([]byte, h.Size)
			if _, err := io.ReadFull(tr, raw); err != nil {
				return nil, err
			}
			b.Code, err = zipAPI(raw)
			if err != nil {
				return nil, err
			}
			b.API = h.Name
			b.APIHash = fmt.Sprintf("%x", sha256.Sum256(b.Code))
			continue
		}
		path, site := strings.CutPrefix(h.Name, "site/")
		if !site || !validOutput(path) || len(b.Files) >= 5000 {
			return nil, errors.New("invalid static file")
		}
		ct, ok := outputType(path)
		if !ok {
			return nil, errors.New("unsupported static file")
		}
		data := make([]byte, h.Size)
		if _, err := io.ReadFull(tr, data); err != nil {
			return nil, err
		}
		b.Files = append(b.Files, File{Path: path, ContentType: ct, Data: data, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	if !seen["site/index.html"] {
		return nil, errors.New("missing site/index.html")
	}
	return b, nil
}
