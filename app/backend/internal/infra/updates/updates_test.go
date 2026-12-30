package updates

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.0.2", "0.0.1", true},
		{"0.1.0", "0.0.9", true},
		{"1.0.0", "0.9.9", true},
		{"0.0.1", "0.0.1", false},
		{"0.0.1", "0.2.7", false},
		{"v0.0.2", "0.0.1", true},
		{"0.0.2", "dev", false},
		{"lixo", "0.0.1", false},
		{"0.0.2-beta.1", "0.0.1", true},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, quero %v", c.a, c.b, got, c.want)
		}
	}
}

func TestCheck(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"tag_name":"v0.0.2","html_url":"https://example.test/r/v0.0.2"}`))
	}))
	defer srv.Close()
	c := New("v0.0.1")
	c.api = srv.URL
	info := c.Check(context.Background())
	if !info.Available || info.Latest != "0.0.2" || info.Current != "0.0.1" || info.URL != "https://example.test/r/v0.0.2" {
		t.Fatalf("info = %+v", info)
	}
	c.Check(context.Background())
	if calls != 1 {
		t.Fatalf("o cache devia evitar o 2º pedido (calls=%d)", calls)
	}
}

func TestCheckOffline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := New("0.0.1")
	c.api = srv.URL
	info := c.Check(context.Background())
	if info.Available || info.URL != ReleasesURL || info.Current != "0.0.1" {
		t.Fatalf("info = %+v", info)
	}
}
