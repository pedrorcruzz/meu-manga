// Package updates descobre se saiu uma versão nova do Meu Mangá, pela última
// release do GitHub. Vale para os três sistemas: a UI e a bandeja mostram o
// aviso com o link para baixar.
package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ReleasesURL é a página de versões (onde a pessoa baixa a nova).
const ReleasesURL = "https://github.com/pedrorcruzz/meu-manga/releases"

const latestAPI = "https://api.github.com/repos/pedrorcruzz/meu-manga/releases/latest"

// Info é o que a UI mostra.
type Info struct {
	Current   string `json:"current"`          // versão rodando ("dev" fora da release)
	Latest    string `json:"latest,omitempty"` // última release publicada (sem o "v")
	Available bool   `json:"available"`        // Latest é mais nova que Current
	URL       string `json:"url"`              // página da release (ou de todas)
}

// Checker consulta o GitHub com cache (a API pública limita a 60 pedidos/h).
type Checker struct {
	current string
	api     string
	client  *http.Client
	ttl     time.Duration

	mu      sync.Mutex
	info    Info
	checked time.Time
}

// New monta o checker para a versão rodando.
func New(current string) *Checker {
	return &Checker{
		current: strings.TrimPrefix(current, "v"),
		api:     latestAPI,
		client:  &http.Client{Timeout: 10 * time.Second},
		ttl:     6 * time.Hour,
	}
}

// Check devolve a informação (do cache, se recente). Sem rede, devolve só a
// versão atual, sem aviso.
func (c *Checker) Check(ctx context.Context) Info {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.checked.IsZero() && time.Since(c.checked) < c.ttl {
		return c.info
	}
	info := Info{Current: c.current, URL: ReleasesURL}
	tag, url, err := c.fetch(ctx)
	if err != nil {
		// tenta de novo daqui a pouco, não daqui a 6 h
		c.checked = time.Now().Add(-c.ttl + 10*time.Minute)
		c.info = info
		return info
	}
	info.Latest = strings.TrimPrefix(tag, "v")
	info.Available = Newer(info.Latest, c.current)
	if info.Available && url != "" {
		info.URL = url
	}
	c.info, c.checked = info, time.Now()
	return info
}

func (c *Checker) fetch(ctx context.Context) (tag, url string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "meu-manga/"+c.current)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("github: %s", resp.Status)
	}
	var r struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", "", err
	}
	return r.TagName, r.HTMLURL, nil
}

// Newer diz se a versão a (X.Y.Z) é mais nova que b. "dev" ou uma versão
// ilegível nunca recebe aviso.
func Newer(a, b string) bool {
	pa, okA := parse(a)
	pb, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	v, _, _ = strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), "v"), "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
