package webclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"meumanga/internal/domain"
)

func testClient() *Client {
	c := New()
	c.pause = time.Millisecond
	c.stall = 200 * time.Millisecond
	return c
}

// A conexão cai (ou trava) a cada pedaço: o arquivo tem que chegar inteiro.
func TestOpenResumes(t *testing.T) {
	want := bytes.Repeat([]byte("0123456789"), 5000)
	for _, mode := range []string{"cai", "trava"} {
		t.Run(mode, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				off := 0
				if h := r.Header.Get("Range"); h != "" {
					fmt.Sscanf(h, "bytes=%d-", &off)
					w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", off, len(want)-1, len(want)))
				}
				w.Header().Set("Content-Length", fmt.Sprint(len(want)-off))
				if off > 0 {
					w.WriteHeader(http.StatusPartialContent)
				}
				end := min(off+20000, len(want))
				_, _ = w.Write(want[off:end])
				w.(http.Flusher).Flush()
				if hits.Add(1); end < len(want) {
					if mode == "trava" {
						<-r.Context().Done()
					}
					panic(http.ErrAbortHandler)
				}
			}))
			defer srv.Close()
			got, err := testClient().Get(context.Background(), srv.URL)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("veio %d de %d bytes: %v", len(got), len(want), err)
			}
			if hits.Load() < 3 {
				t.Fatalf("devia ter retomado, só %d conexões", hits.Load())
			}
		})
	}
}

func TestStatuses(t *testing.T) {
	var code atomic.Int32
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(int(code.Load()))
	}))
	defer srv.Close()
	get := func(c int) error {
		code.Store(int32(c))
		hits.Store(0)
		_, err := testClient().Get(context.Background(), srv.URL)
		return err
	}
	if be, ok := domain.AsBlocked(get(429)); !ok || time.Until(be.Until) < time.Minute {
		t.Error("429 devia virar BlockedError com o Retry-After")
	}
	if err := get(404); !errors.Is(err, domain.ErrNotFound) || hits.Load() != 1 {
		t.Errorf("404: %v, %d tentativas", err, hits.Load())
	}
	if err := get(503); err == nil || hits.Load() != maxRetries {
		t.Errorf("503: %v, %d tentativas", err, hits.Load())
	}
}

// Sem Range, recomeça e descarta o que já veio; se o arquivo mudou, é erro.
func TestResumeWithoutRange(t *testing.T) {
	want := bytes.Repeat([]byte("abcdefg"), 9000)
	serve := func(changes bool) error {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			n, body := int(hits.Add(1)), want
			if changes && n > 1 {
				body = want[1:]
			}
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			_, _ = w.Write(body[:min(n*25000, len(body))])
			w.(http.Flusher).Flush()
			if n*25000 < len(body) {
				panic(http.ErrAbortHandler)
			}
		}))
		defer srv.Close()
		got, err := testClient().Get(context.Background(), srv.URL)
		if err == nil && !bytes.Equal(got, want) {
			t.Fatalf("conteúdo errado: %d de %d bytes", len(got), len(want))
		}
		return err
	}
	if err := serve(false); err != nil {
		t.Fatal(err)
	}
	if serve(true) == nil {
		t.Fatal("emendou dois arquivos diferentes")
	}
}

func TestCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := testClient().Get(ctx, srv.URL); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancelar não parou: %v", err)
	}
}
