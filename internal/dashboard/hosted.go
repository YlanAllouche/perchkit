package dashboard

import (
	"errors"
	"io/fs"
	"net/http"
	"strings"
)

// Hosted serves the embedded UI on a private, authenticated management origin.
// The local dashboard's process token and command runner are never exposed here.
func Hosted(host string, api http.Handler) (http.Handler, error) {
	if _, err := fs.Stat(assets, "dist/index.html"); err != nil {
		return nil, errors.New("build the dashboard before the management gateway")
	}
	root, err := fs.Sub(assets, "dist")
	if err != nil {
		return nil, err
	}
	return hosted(host, api, http.FileServerFS(root)), nil
}

func hosted(host string, api, files http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		if !strings.EqualFold(r.Host, host) || origin != "" && origin != "https://"+host ||
			site != "" && site != "same-origin" && site != "none" && r.URL.Path != "/" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		if r.Method == "GET" && (r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/assets/")) {
			files.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}
