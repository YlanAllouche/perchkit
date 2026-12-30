package dashboard

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDashboard(t *testing.T) {
	const host = "127.0.0.1:9182"
	const token = "Bearer local"
	var called string
	handler := dashboard(host, "local", fstest.MapFS{"index.html": {Data: []byte("operator")}}, func(_ context.Context, args ...string) ([]byte, error) {
		called = strings.Join(args, " ")
		if args[0] == "audit" {
			return []byte("secret logs"), errors.New("secret error")
		}
		return []byte("[]"), nil
	})
	cases := []struct {
		path, method, authority, origin, auth string
		code                                  int
		args                                  string
	}{
		{"/", "GET", host, "", "", 200, ""},
		{"/api/list", "GET", host, "", "", 403, ""},
		{"/api/list", "GET", "evil.test", "", token, 403, ""},
		{"/api/list", "GET", host, "https://evil.test", token, 403, ""},
		{"/api/remove", "GET", host, "", token, 404, ""},
		{"/api/shares/--help", "GET", host, "", token, 404, ""},
		{"/api/releases/../expense", "GET", host, "", token, 404, ""},
		{"/api/list", "POST", host, "", token, 403, ""},
		{"/api/activity", "GET", host, "", token, 200, "activity --json"},
		{"/api/list", "GET", host, "http://" + host, token, 200, "list --json"},
		{"/api/shares/reports", "GET", host, "", token, 200, "shares reports --json"},
		{"/api/releases/test-1", "GET", host, "", token, 200, "releases test-1 --json"},
		{"/api/audit", "GET", host, "", token, 502, "audit --json"},
	}
	for _, c := range cases {
		called = ""
		req := httptest.NewRequest(c.method, c.path, nil)
		req.Host = c.authority
		req.Header.Set("Origin", c.origin)
		req.Header.Set("Authorization", c.auth)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != c.code || called != c.args || strings.Contains(w.Body.String(), "secret") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%+v got %d %q %q", c, w.Code, called, w.Body.String())
		}
	}
}
