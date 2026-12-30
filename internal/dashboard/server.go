// Package dashboard serves the embedded read-only operator dashboard on loopback.
package dashboard

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// dist.stub keeps source-only CLI builds usable before the frontend is compiled.
//
//go:embed dist*
var assets embed.FS

var slug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func Run() error {
	if _, err := assets.Open("dist/index.html"); err != nil {
		return errors.New("dashboard assets missing: run npm ci && npm run build in dashboard/, then rebuild perchkit")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(key[:])
	host := listener.Addr().String()
	root, err := fs.Sub(assets, "dist")
	if err != nil {
		return err
	}
	server := http.Server{
		Handler: dashboard(host, token, root, func(ctx context.Context, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, exe, args...).Output()
		}),
		ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 60 * time.Second,
	}
	fmt.Printf("Open this private URL in a browser on this computer. Press Ctrl+C to stop.\nhttp://%s/#%s\n", host, token)
	return server.Serve(listener)
}

type query func(context.Context, ...string) ([]byte, error)

func dashboard(host, token string, root fs.FS, run query) http.Handler {
	files := http.FileServerFS(root)
	limit := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) || r.Method != "GET" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/assets/") {
			files.ServeHTTP(w, r)
			return
		}
		if subtle.ConstantTimeCompare([]byte("Bearer "+token), []byte(r.Header.Get("Authorization"))) != 1 {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		command, app, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
		args := []string{command}
		switch command {
		case "list", "activity", "audit":
			if app != "" {
				http.NotFound(w, r)
				return
			}
		case "shares", "releases":
			if !slug.MatchString(app) {
				http.NotFound(w, r)
				return
			}
			args = append(args, app)
		default:
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		select {
		case limit <- struct{}{}:
			defer func() { <-limit }()
		case <-ctx.Done():
			http.Error(w, "Busy", http.StatusServiceUnavailable)
			return
		}
		data, err := run(ctx, append(args, "--json")...)
		if err != nil || !json.Valid(data) {
			http.Error(w, "Could not read records", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})
}
