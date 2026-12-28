// Package session escolhe a sessão Cloudflare que o app reaproveita: o cookie
// colado à mão (se houver) ou o cf_clearance mais recente dos navegadores, sempre
// com o User-Agent que o site aceita junto desse cookie.
//
// O cf_clearance fica preso ao User-Agent de quem resolveu o desafio. Como não dá
// pra saber com certeza o UA exato de cada navegador, o Manager testa uma lista
// curta de candidatos com uma requisição leve (probe) e memoriza o que passou.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"meumanga/internal/domain"
	"meumanga/internal/infra/cookies"
)

// Finder acha o cookie do Cloudflare nos navegadores (cookies.Provider).
type Finder interface {
	Find(ctx context.Context, host string) (cookies.Found, cookies.Diagnosis)
}

// KV persiste o cookie colado à mão (jobstore.Store).
type KV interface {
	GetSetting(key string) (string, bool, error)
	SetSetting(key, value string) error
}

// ProbeFunc faz uma requisição real leve com a sessão e devolve o status HTTP.
type ProbeFunc func(ctx context.Context, s domain.Session) (int, error)

// Status é o estado da sessão mostrado na UI.
type Status struct {
	Valid   bool
	Reason  cookies.Reason
	Browser string // navegador de onde veio o cookie ("manual" se colado)
	Manual  bool   // há um cookie colado à mão salvo
}

const (
	manualKey   = "session:manual"
	maxReported = 3
	okTTL       = 90 * time.Second
	badTTL      = 15 * time.Second
	findTTL     = 3 * time.Second
)

// ErrManualRejected: o site recusou o cookie colado com o UA informado.
var ErrManualRejected = errors.New("o site recusou esse cookie com este navegador — confira se copiou o cf_clearance inteiro do mesmo navegador")

type manualSession struct {
	Clearance string `json:"cf_clearance"`
	UserAgent string `json:"userAgent"`
}

type state struct {
	key     string // identifica o cookie + candidatos testados
	sess    domain.Session
	status  Status
	checked time.Time
}

// Manager implementa domain.SessionProvider em cima dos navegadores + manual.
type Manager struct {
	host     string
	finder   Finder
	kv       KV
	probe    ProbeFunc
	override string // MM_USER_AGENT: usa só esse UA
	goos     string
	now      func() time.Time

	mu        sync.Mutex
	reported  []string // UAs informados pelo navegador que abriu o app
	cached    *state
	found     cookies.Found
	diag      cookies.Diagnosis
	foundAt   time.Time
	probeLock sync.Mutex // um probe por vez
}

// Options configura o Manager.
type Options struct {
	Host     string
	Finder   Finder
	KV       KV
	Probe    ProbeFunc
	Override string
	GOOS     string
}

// New cria o Manager.
func New(o Options) *Manager {
	return &Manager{
		host: o.Host, finder: o.Finder, kv: o.KV, probe: o.Probe,
		override: strings.TrimSpace(o.Override), goos: o.GOOS, now: time.Now,
	}
}

// Session devolve a sessão válida para host, ou domain.ErrNoSession.
func (m *Manager) Session(ctx context.Context, host string) (domain.Session, error) {
	st := m.resolve(ctx)
	if !st.status.Valid {
		return domain.Session{}, domain.ErrNoSession
	}
	return st.sess, nil
}

// Status checa (com cache) e descreve a sessão atual.
func (m *Manager) Status(ctx context.Context) Status { return m.resolve(ctx).status }

// Invalidate força a próxima chamada a reprovar a sessão (ex.: um 403 real).
func (m *Manager) Invalidate() {
	m.mu.Lock()
	m.cached = nil
	m.foundAt = time.Time{}
	m.mu.Unlock()
}

// ReportUserAgent registra o UA do navegador que abriu o app: é o candidato mais
// provável quando o usuário resolveu o desafio nesse mesmo navegador.
func (m *Manager) ReportUserAgent(ua string) {
	ua = strings.TrimSpace(ua)
	if !strings.HasPrefix(ua, "Mozilla/5.0") || len(ua) > 512 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []string{ua}
	for _, r := range m.reported {
		if r != ua && len(out) < maxReported {
			out = append(out, r)
		}
	}
	changed := len(m.reported) == 0 || m.reported[0] != ua
	m.reported = out
	if changed && m.cached != nil && !m.cached.status.Valid {
		m.cached = nil // há um candidato novo: vale testar de novo
	}
}

// SetManual testa e salva um cf_clearance colado à mão. Se o site recusar,
// nada é salvo e volta ErrManualRejected.
func (m *Manager) SetManual(ctx context.Context, clearance, ua string) error {
	clearance = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(clearance), "cf_clearance="))
	ua = strings.TrimSpace(ua)
	if clearance == "" {
		return errors.New("cole o valor do cookie cf_clearance")
	}
	if ua == "" {
		ua = cookies.DefaultUA(m.goos)
	}
	sess := domain.Session{Cookies: map[string]string{"cf_clearance": clearance}, UserAgent: ua}
	if code, err := m.probeOnce(ctx, sess); err == nil && rejected(code) {
		return ErrManualRejected
	}
	raw, _ := json.Marshal(manualSession{Clearance: clearance, UserAgent: ua})
	if m.kv != nil {
		if err := m.kv.SetSetting(manualKey, string(raw)); err != nil {
			return err
		}
	}
	m.Invalidate()
	return nil
}

// ClearManual apaga o cookie colado à mão (volta a ler dos navegadores).
func (m *Manager) ClearManual() error {
	if m.kv != nil {
		if err := m.kv.SetSetting(manualKey, ""); err != nil {
			return err
		}
	}
	m.Invalidate()
	return nil
}

func (m *Manager) loadManual() (manualSession, bool) {
	if m.kv == nil {
		return manualSession{}, false
	}
	raw, ok, err := m.kv.GetSetting(manualKey)
	if err != nil || !ok || raw == "" {
		return manualSession{}, false
	}
	var ms manualSession
	if json.Unmarshal([]byte(raw), &ms) != nil || ms.Clearance == "" {
		return manualSession{}, false
	}
	return ms, true
}

// option é uma sessão candidata (cookie + UAs a testar).
type option struct {
	cookies map[string]string
	uas     []string
	browser string
	manual  bool
}

func (m *Manager) resolve(ctx context.Context) state {
	m.probeLock.Lock()
	defer m.probeLock.Unlock()

	manual, hasManual := m.loadManual()
	found, diag := m.find(ctx)

	var opts []option
	if hasManual {
		opts = append(opts, option{
			cookies: map[string]string{"cf_clearance": manual.Clearance},
			uas:     m.uaList(manual.UserAgent),
			browser: "manual",
			manual:  true,
		})
	}
	if diag.Reason == cookies.ReasonOK {
		opts = append(opts, option{
			cookies: found.Cookies,
			uas:     m.uaList(found.UserAgents...),
			browser: found.Browser.Name,
		})
	}

	key := cacheKey(opts)
	now := m.now()
	m.mu.Lock()
	if c := m.cached; c != nil && c.key == key {
		ttl := badTTL
		if c.status.Valid {
			ttl = okTTL
		}
		if now.Sub(c.checked) < ttl {
			m.mu.Unlock()
			return *c
		}
	}
	m.mu.Unlock()

	st := state{key: key, checked: now, status: Status{Reason: diag.Reason, Browser: diag.Browser, Manual: hasManual}}
	for _, o := range opts {
		sess, ok, conclusive := m.tryOption(ctx, o)
		if ok {
			st.sess = sess
			st.status = Status{Valid: true, Reason: cookies.ReasonOK, Browser: o.browser, Manual: hasManual}
			if !conclusive {
				st.checked = now.Add(badTTL - okTTL) // revalida logo
			}
			break
		}
		if o.manual {
			st.status.Reason = cookies.ReasonManualBad
			st.status.Browser = "manual"
		} else {
			st.status.Reason = cookies.ReasonRejected
			st.status.Browser = o.browser
		}
	}

	m.mu.Lock()
	m.cached = &st
	m.mu.Unlock()
	return st
}

// tryOption testa os UAs do candidato. ok=true com o primeiro que passa; se o
// probe nem conseguiu falar com o site (rede/bloqueio), aceita o 1º UA sem
// conclusão (não bloqueia o usuário por uma falha de rede).
func (m *Manager) tryOption(ctx context.Context, o option) (domain.Session, bool, bool) {
	for _, ua := range o.uas {
		sess := domain.Session{Cookies: o.cookies, UserAgent: ua}
		code, err := m.probeOnce(ctx, sess)
		if err != nil || (!rejected(code) && code != 200) {
			return sess, true, false
		}
		if code == 200 {
			return sess, true, true
		}
	}
	return domain.Session{}, false, true
}

func (m *Manager) probeOnce(ctx context.Context, s domain.Session) (int, error) {
	if m.probe == nil {
		return 200, nil
	}
	pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return m.probe(pctx, s)
}

// rejected: o Cloudflare recusou o cf_clearance (403 ou desafio 503).
func rejected(code int) bool { return code == 403 || code == 503 }

// find lê os navegadores, com um cache curto (copiar os bancos custa IO).
func (m *Manager) find(ctx context.Context) (cookies.Found, cookies.Diagnosis) {
	m.mu.Lock()
	if !m.foundAt.IsZero() && m.now().Sub(m.foundAt) < findTTL {
		f, d := m.found, m.diag
		m.mu.Unlock()
		return f, d
	}
	m.mu.Unlock()
	if m.finder == nil {
		return cookies.Found{}, cookies.Diagnosis{Reason: cookies.ReasonNoCookie}
	}
	f, d := m.finder.Find(ctx, m.host)
	m.mu.Lock()
	m.found, m.diag, m.foundAt = f, d, m.now()
	m.mu.Unlock()
	return f, d
}

// uaList monta a lista de UAs a testar: MM_USER_AGENT sozinho, se definido;
// senão os do próprio candidato, os informados pelo navegador do app e o padrão.
func (m *Manager) uaList(first ...string) []string {
	if m.override != "" {
		return []string{m.override}
	}
	m.mu.Lock()
	reported := append([]string(nil), m.reported...)
	m.mu.Unlock()
	seen := map[string]bool{}
	var out []string
	for _, group := range [][]string{first, reported, {cookies.DefaultUA(m.goos)}} {
		for _, ua := range group {
			if ua != "" && !seen[ua] {
				seen[ua] = true
				out = append(out, ua)
			}
		}
	}
	return out
}

func cacheKey(opts []option) string {
	var b strings.Builder
	for _, o := range opts {
		b.WriteString(o.browser)
		b.WriteByte('|')
		b.WriteString(o.cookies["cf_clearance"])
		b.WriteByte('|')
		b.WriteString(strings.Join(o.uas, "\x00"))
		b.WriteByte(';')
	}
	return b.String()
}
