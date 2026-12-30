package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, method, path string) (*httptest.ResponseRecorder, string) {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	b, _ := io.ReadAll(w.Body)
	return w, string(b)
}

func TestHandler(t *testing.T) {
	files := fstest.MapFS{
		"index.html":        {Data: []byte("<html>app</html>")},
		"assets/app-123.js": {Data: []byte("js")},
		"favicon.svg":       {Data: []byte("<svg/>")},
	}
	h := Handler(files)

	if w, body := get(h, "GET", "/"); w.Code != 200 || body != "<html>app</html>" {
		t.Fatalf("raiz: %d %q", w.Code, body)
	}
	if w, body := get(h, "GET", "/obra/archive/ubunchu"); w.Code != 200 || !strings.Contains(body, "app") {
		t.Fatalf("rota da SPA: %d %q", w.Code, body)
	}
	w, body := get(h, "GET", "/assets/app-123.js")
	if w.Code != 200 || body != "js" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset: %d %q %v", w.Code, body, w.Header())
	}
	if w, _ := get(h, "GET", "/assets/nao-existe.js"); w.Code != 404 {
		t.Fatalf("asset ausente: %d", w.Code)
	}
	if w, _ := get(h, "POST", "/"); w.Code != 405 {
		t.Fatalf("POST: %d", w.Code)
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	if w, _ := get(Handler(fstest.MapFS{}), "GET", "/"); w.Code != 503 {
		t.Fatalf("sem build: %d", w.Code)
	}
}

func TestEmbeddedFS(t *testing.T) {
	if FS() == nil {
		t.Fatal("FS nil")
	}
}
