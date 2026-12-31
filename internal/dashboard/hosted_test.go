package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManagementOrigin(t *testing.T) {
	const host = "apps.example.ts.net:9443"
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	h := hosted(host, api, http.NotFoundHandler())
	for _, tt := range []struct {
		host, origin, site string
		code               int
	}{
		{host, "", "", 204}, {host, "https://" + host, "same-origin", 204},
		{"apps.example.ts.net", "", "", 403}, {host, "https://apps.example.ts.net", "same-site", 403}, {host, "", "cross-site", 403},
	} {
		r := httptest.NewRequest("GET", "https://"+tt.host+"/api/whoami", nil)
		r.Header.Set("Origin", tt.origin)
		r.Header.Set("Sec-Fetch-Site", tt.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tt.code {
			t.Errorf("%+v got %d", tt, w.Code)
		}
	}
}
