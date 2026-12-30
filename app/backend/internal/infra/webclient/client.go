// Package webclient é o HTTP simples dos conectores: baixa arquivos grandes
// retomando de onde parou, sem ficar preso numa conexão que travou.
package webclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"meumanga/internal/domain"
)

const (
	userAgent  = "manga-downloader/1.0"
	maxGet     = 64 << 20 // páginas e listas; arquivos maiores usam Open
	maxRetries = 4        // tentativas seguidas sem receber nenhum byte
	maxWait    = time.Hour
)

// Client satisfaz os Fetcher dos conectores.
type Client struct {
	http  *http.Client
	stall time.Duration // conexão sem dados por este tempo é refeita
	pause time.Duration // espera entre tentativas (cresce a cada uma)
}

// New builds a Client.
func New() *Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ResponseHeaderTimeout = 45 * time.Second
	tr.DisableCompression = true // o Range conta bytes do arquivo original
	return &Client{http: &http.Client{Transport: tr}, stall: time.Minute, pause: 2 * time.Second}
}

// Get baixa um recurso pequeno inteiro.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	r, err := c.Open(ctx, url)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxGet+1))
	if err == nil && len(data) > maxGet {
		err = errors.New("resposta grande demais")
	}
	return data, err
}

// Open abre um arquivo em streaming. Se a conexão cair ou travar no meio, a
// leitura retoma do byte em que parou.
func (c *Client) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	r := &resumer{c: c, ctx: ctx, url: url, size: -1}
	if err := r.retry(nil); err != nil {
		return nil, err
	}
	return r, nil
}

// errFatal embrulha o que não adianta tentar de novo (404, 429…).
type errFatal struct{ error }

func (e errFatal) Unwrap() error { return e.error }

type resumer struct {
	c      *Client
	ctx    context.Context
	url    string
	etag   string
	off    int64
	size   int64 // -1 = desconhecido
	fails  int
	skip   int64 // bytes repetidos a descartar (site sem Range)
	dead   error // falhou de vez: toda leitura devolve isto
	body   io.ReadCloser
	cancel context.CancelFunc
	timer  *time.Timer
}

func (r *resumer) Read(p []byte) (int, error) {
	for {
		if r.dead != nil {
			return 0, r.dead
		}
		if r.size >= 0 && r.off >= r.size {
			return 0, io.EOF
		}
		r.timer.Reset(r.c.stall)
		if r.skip > 0 {
			n, err := r.body.Read(p[:min(int64(len(p)), r.skip)])
			if r.skip -= int64(n); err != nil && r.skip > 0 {
				r.dead = r.retry(err)
			}
			continue
		}
		n, err := r.body.Read(p)
		r.off += int64(n)
		if n > 0 {
			r.fails = 0
			return n, nil // um erro junto dos dados reaparece na próxima leitura
		}
		if err == nil {
			continue
		}
		if err == io.EOF && r.size < 0 {
			return 0, io.EOF
		}
		r.dead = r.retry(err)
	}
}

func (r *resumer) Close() error {
	if r.body != nil {
		r.timer.Stop()
		r.cancel()
		return r.body.Close()
	}
	return nil
}

// retry (re)conecta a partir de off, com espera crescente entre as tentativas.
func (r *resumer) retry(cause error) error {
	for {
		if cause != nil {
			r.fails++
			if err := r.ctx.Err(); err != nil {
				return err
			}
			if r.fails >= maxRetries {
				return fmt.Errorf("a conexão com o site falhou: %w", cause)
			}
			select {
			case <-r.ctx.Done():
				return r.ctx.Err()
			case <-time.After(time.Duration(r.fails) * r.c.pause):
			}
		}
		err := r.connect()
		if err == nil {
			return nil
		}
		var fatal errFatal
		if errors.As(err, &fatal) {
			return fatal.error
		}
		cause = err
	}
}

func (r *resumer) connect() error {
	_ = r.Close()
	r.body, r.skip = nil, 0
	ctx, cancel := context.WithCancel(r.ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		cancel()
		return errFatal{err}
	}
	req.Header.Set("User-Agent", userAgent)
	if r.off > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", r.off))
		if r.etag != "" {
			req.Header.Set("If-Range", r.etag)
		}
	}
	res, err := r.c.http.Do(req)
	if err != nil {
		cancel()
		return err
	}
	if err := r.check(res); err != nil {
		res.Body.Close()
		cancel()
		return err
	}
	r.body, r.cancel = res.Body, cancel
	r.timer = time.AfterFunc(r.c.stall, cancel)
	return nil
}

func (r *resumer) check(res *http.Response) error {
	switch {
	case res.StatusCode == http.StatusTooManyRequests:
		wait := retryAfter(res.Header.Get("Retry-After"))
		until := time.Now().Add(wait)
		return errFatal{&domain.BlockedError{Until: until, RawTime: until.Format("15:04")}}
	case res.StatusCode == http.StatusNotFound:
		return errFatal{fmt.Errorf("o arquivo não está mais no site: %w", domain.ErrNotFound)}
	case res.StatusCode >= 500:
		return fmt.Errorf("o site respondeu %s", res.Status)
	case r.off > 0 && res.StatusCode == http.StatusPartialContent &&
		strings.HasPrefix(res.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", r.off)):
		return nil
	case r.off > 0:
		// sem Range: se for o mesmo arquivo, recomeça e pula o que já veio
		if res.StatusCode != http.StatusOK || r.size < 0 || res.ContentLength != r.size ||
			(r.etag != "" && res.Header.Get("ETag") != r.etag) {
			return errFatal{errors.New("a conexão caiu e o arquivo mudou no site; tente de novo")}
		}
		r.skip = r.off
		return nil
	case res.StatusCode != http.StatusOK:
		return errFatal{fmt.Errorf("o site respondeu %s", res.Status)}
	}
	r.size = res.ContentLength
	if e := res.Header.Get("ETag"); !strings.HasPrefix(e, "W/") {
		r.etag = e
	}
	return nil
}

// retryAfter lê o cabeçalho em segundos; sem ele (ou absurdo), 5 minutos.
func retryAfter(v string) time.Duration {
	if n, err := strconv.Atoi(v); err == nil && n > 0 {
		return min(time.Duration(n)*time.Second, maxWait)
	}
	return 5 * time.Minute
}
