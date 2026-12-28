package httpapi

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

// isLoopbackHost diz se host ("localhost:8080", "127.0.0.1", "[::1]:3000") aponta
// para a própria máquina.
func isLoopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// allowedOrigin aceita só páginas servidas da própria máquina (o app embutido
// ou o Vite em dev).
func allowedOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return isLoopbackHost(u.Host)
}

// withGuard protege a API local: o app só escuta em 127.0.0.1, mas um site
// aberto no navegador ainda poderia chamar http://127.0.0.1:8080 (CSRF) ou
// apontar um domínio próprio para 127.0.0.1 (DNS rebinding). Então:
//   - Host precisa ser localhost/loopback;
//   - Origin, quando vier, precisa ser localhost/loopback;
//   - requisições cross-site sem Origin (ex.: <img src>) são recusadas na /api.
//
// O CORS só é liberado para as origens locais (o Vite em dev roda em :3000).
func withGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !allowedOrigin(origin) {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Add("Vary", "Origin")
		} else if strings.HasPrefix(r.URL.Path, "/api/") && r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
