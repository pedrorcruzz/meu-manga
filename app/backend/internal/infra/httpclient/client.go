package httpclient

import (
	"context"
	"io"
	"sort"
	"strings"
	"sync"

	"meumanga/internal/domain"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

// invalidator é implementado pelo gerenciador de sessão: um 403 real faz ele
// reprovar o cookie na próxima chamada, em vez de esperar o cache vencer.
type invalidator interface{ Invalidate() }

// Client is a Chrome-fingerprinted HTTP client that replays the browser session.
type Client struct {
	host  string
	inner tls_client.HttpClient

	mu      sync.RWMutex
	session domain.SessionProvider
}

// New builds a Client for the given host. The session provider can be set later
// with SetSession (o gerenciador de sessão usa este client no próprio probe).
func New(host string, session domain.SessionProvider) (*Client, error) {
	inner, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(),
		tls_client.WithTimeoutSeconds(30),
		tls_client.WithClientProfile(profiles.Chrome_150),
	)
	if err != nil {
		return nil, err
	}
	return &Client{host: host, session: session, inner: inner}, nil
}

// SetSession troca o provedor de sessão usado por Get.
func (c *Client) SetSession(p domain.SessionProvider) {
	c.mu.Lock()
	c.session = p
	c.mu.Unlock()
}

// Get fetches url with the current session cookies + user-agent applied.
func (c *Client) Get(ctx context.Context, url string) ([]byte, int, error) {
	c.mu.RLock()
	provider := c.session
	c.mu.RUnlock()
	if provider == nil {
		return nil, 0, domain.ErrNoSession
	}
	sess, err := provider.Session(ctx, c.host)
	if err != nil {
		return nil, 0, err
	}
	body, status, err := c.Do(ctx, sess, url)
	if err == nil && status == 403 {
		if inv, ok := provider.(invalidator); ok {
			inv.Invalidate()
		}
	}
	return body, status, err
}

// Do fetches url with an explicit session (usado pelo probe da sessão).
func (c *Client) Do(ctx context.Context, sess domain.Session, url string) ([]byte, int, error) {
	req, err := fhttp.NewRequestWithContext(ctx, fhttp.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header = fhttp.Header{
		"accept":           {"*/*"},
		"accept-language":  {"pt-BR,pt;q=0.9,en;q=0.8"},
		"cookie":           {cookieHeader(sess.Cookies)},
		"user-agent":       {sess.UserAgent},
		"x-requested-with": {"XMLHttpRequest"},
		"referer":          {"https://" + c.host + "/"},
		fhttp.HeaderOrderKey: {
			"accept", "accept-language", "cookie", "user-agent", "x-requested-with", "referer",
		},
	}
	resp, err := c.inner.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return body, resp.StatusCode, err
}

func cookieHeader(cookies map[string]string) string {
	parts := make([]string, 0, len(cookies))
	for name, value := range cookies {
		parts = append(parts, name+"="+value)
	}
	sort.Strings(parts)
	return strings.Join(parts, "; ")
}
