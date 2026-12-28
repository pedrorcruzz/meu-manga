package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuard(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	h := withGuard(ok)
	cases := []struct {
		name, host, origin, site, method, path string
		want                                   int
	}{
		{"local sem origin", "localhost:8080", "", "", "GET", "/api/ping", 200},
		{"127", "127.0.0.1:8080", "", "", "GET", "/api/ping", 200},
		{"ipv6", "[::1]:8080", "", "", "GET", "/api/ping", 200},
		{"vite dev", "localhost:8080", "http://localhost:3000", "", "POST", "/api/quit", 200},
		{"origin externa", "localhost:8080", "https://evil.com", "", "POST", "/api/quit", 403},
		{"dns rebinding", "evil.com:8080", "", "", "GET", "/api/ping", 403},
		{"img cross-site", "localhost:8080", "", "cross-site", "GET", "/api/downloads", 403},
		{"ui cross-site ok", "localhost:8080", "", "cross-site", "GET", "/", 200},
		{"preflight", "localhost:8080", "http://127.0.0.1:3000", "", "OPTIONS", "/api/quit", 204},
		{"origin lixo", "localhost:8080", "file://x", "", "GET", "/api/ping", 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if c.site != "" {
			r.Header.Set("Sec-Fetch-Site", c.site)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: got %d want %d", c.name, w.Code, c.want)
		}
		if c.want == 200 && c.origin != "" && w.Header().Get("Access-Control-Allow-Origin") != c.origin {
			t.Errorf("%s: CORS ausente", c.name)
		}
	}
}
