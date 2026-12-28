// Package cookies descobre e descriptografa o cookie do Cloudflare (cf_clearance)
// no navegador Chromium real do usuário, em macOS, Windows e Linux.
package cookies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Browser descreve um navegador Chromium: onde ficam seus perfis e a referência
// da chave de criptografia (serviço de Keychain no macOS / Secret Service no
// Linux; no Windows a chave vem do arquivo Local State).
type Browser struct {
	Name     string
	DataDir  string // pasta com os perfis (Default, Profile 1, …)
	Keychain string
	Kind     Kind
}

// DefaultBrowsers lista os navegadores Chromium do sistema atual (por-OS).
func DefaultBrowsers(home string) []Browser { return osBrowsers(home) }

// decryptFunc abre um encrypted_value; metaVersion diz se há hash de domínio.
type decryptFunc func(enc []byte, metaVersion int) ([]byte, error)

// Reason explica por que nenhuma sessão foi encontrada (mostrado na UI).
type Reason string

const (
	ReasonOK        Reason = "ok"
	ReasonNoCookie  Reason = "no_cookie"  // nenhum navegador tem cf_clearance do host
	ReasonExpired   Reason = "expired"    // só achou cookie vencido
	ReasonAppBound  Reason = "app_bound"  // só achou cookie v20 (Chrome/Edge no Windows)
	ReasonLocked    Reason = "locked"     // banco de cookies travado (navegador aberto)
	ReasonNoKey     Reason = "no_key"     // não deu pra obter a chave do navegador
	ReasonDecrypt   Reason = "decrypt"    // chave obtida, mas o valor não abriu
	ReasonRejected  Reason = "rejected"   // cookie lido, mas o site recusou (403)
	ReasonManualBad Reason = "manual_bad" // cookie colado à mão recusado pelo site
)

// Found é o cookie do Cloudflare achado num navegador.
type Found struct {
	Browser Browser
	Cookies map[string]string
	Created time.Time
	Expires time.Time // zero = cookie de sessão
	// UserAgents são os UAs que esse navegador provavelmente usou (melhor primeiro).
	UserAgents []string
}

// Diagnosis resume uma varredura sem sucesso.
type Diagnosis struct {
	Reason  Reason
	Browser string // navegador relacionado ao motivo, quando houver
}

// Provider varre os navegadores e devolve o cf_clearance mais recente.
type Provider struct {
	browsers []Browser
	goos     string
	now      func() time.Time
	// passwordFn busca a senha "Safe Storage" (Keychain/Secret Service); injetável
	// para testes. No Windows não é usada (a chave vem do Local State).
	passwordFn func(service string) (string, error)
	// decrypter permite trocar a criptografia por-OS nos testes.
	decrypter func(b Browser, passwordFn func(string) (string, error)) (decryptFunc, error)

	mu   sync.Mutex
	keys map[string]decryptFunc // chave por navegador (evita pedir o Keychain toda hora)
}

// New builds a Provider over the given candidate browsers.
func New(browsers []Browser) *Provider {
	return &Provider{
		browsers:   browsers,
		goos:       currentOS,
		now:        time.Now,
		passwordFn: defaultPasswordFn,
		decrypter:  newDecrypter,
		keys:       map[string]decryptFunc{},
	}
}

// candidate é uma linha cf_clearance ainda não descriptografada.
type candidate struct {
	browser Browser
	rows    []cookieRow
	meta    int
	created time.Time
	expires time.Time
}

type cookieRow struct {
	name    string
	value   string
	enc     []byte
	created int64
	expires int64
}

// Find devolve o cf_clearance mais recente e não vencido de host. Na falha,
// Diagnosis diz o motivo mais útil para mostrar ao usuário.
func (p *Provider) Find(ctx context.Context, host string) (Found, Diagnosis) {
	now := p.now()
	var cands []candidate
	diag := Diagnosis{Reason: ReasonNoCookie}
	worse := func(r Reason, browser string) {
		if rank(r) > rank(diag.Reason) {
			diag = Diagnosis{Reason: r, Browser: browser}
		}
	}

	for _, b := range p.browsers {
		for _, dbPath := range findCookieDBs(b.DataDir) {
			rows, meta, err := readRows(ctx, dbPath, host)
			if err != nil {
				if errors.Is(err, errLocked) {
					worse(ReasonLocked, b.Name)
				}
				continue
			}
			c, ok := toCandidate(b, rows, meta)
			if !ok {
				continue
			}
			if !c.expires.IsZero() && c.expires.Before(now) {
				worse(ReasonExpired, b.Name)
				continue
			}
			cands = append(cands, c)
		}
	}

	sort.SliceStable(cands, func(i, j int) bool { return cands[i].created.After(cands[j].created) })

	for _, c := range cands {
		dec, err := p.key(c.browser)
		if err != nil {
			worse(ReasonNoKey, c.browser.Name)
			continue
		}
		cookies, err := decryptRows(c.rows, c.meta, dec)
		if errors.Is(err, ErrAppBound) {
			worse(ReasonAppBound, c.browser.Name)
			continue
		}
		if err != nil {
			worse(ReasonDecrypt, c.browser.Name)
			continue
		}
		return Found{
			Browser:    c.browser,
			Cookies:    cookies,
			Created:    c.created,
			Expires:    c.expires,
			UserAgents: p.userAgents(c.browser),
		}, Diagnosis{Reason: ReasonOK, Browser: c.browser.Name}
	}
	return Found{}, diag
}

// rank ordena os motivos do menos ao mais informativo para o usuário.
func rank(r Reason) int {
	switch r {
	case ReasonNoCookie:
		return 0
	case ReasonExpired:
		return 1
	case ReasonDecrypt:
		return 2
	case ReasonNoKey:
		return 3
	case ReasonLocked:
		return 4
	case ReasonAppBound:
		return 5
	}
	return 0
}

// userAgents monta os UAs prováveis do navegador a partir da versão em disco.
func (p *Provider) userAgents(b Browser) []string {
	var out []string
	if ua := BuildUA(p.goos, b.Kind, readVersion(b.DataDir)); ua != "" {
		out = append(out, ua)
	}
	return out
}

// key devolve (e memoriza) a função de descriptografia do navegador.
func (p *Provider) key(b Browser) (decryptFunc, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if dec, ok := p.keys[b.DataDir]; ok {
		return dec, nil
	}
	dec, err := p.decrypter(b, p.passwordFn)
	if err != nil {
		return nil, err
	}
	p.keys[b.DataDir] = dec
	return dec, nil
}

// ForgetKeys descarta as chaves memorizadas (ex.: navegador reinstalado).
func (p *Provider) ForgetKeys() {
	p.mu.Lock()
	p.keys = map[string]decryptFunc{}
	p.mu.Unlock()
}

func toCandidate(b Browser, rows []cookieRow, meta int) (candidate, bool) {
	for _, r := range rows {
		if r.name == "cf_clearance" {
			return candidate{
				browser: b, rows: rows, meta: meta,
				created: chromeTime(r.created), expires: chromeTime(r.expires),
			}, true
		}
	}
	return candidate{}, false
}

// decryptRows abre todas as linhas; o cf_clearance precisa abrir, o resto é
// opcional (um cookie que não abre só fica de fora).
func decryptRows(rows []cookieRow, meta int, dec decryptFunc) (map[string]string, error) {
	out := map[string]string{}
	for _, r := range rows {
		if r.value != "" {
			out[r.name] = r.value
			continue
		}
		v, err := dec(r.enc, meta)
		if err != nil {
			if r.name == "cf_clearance" {
				return nil, err
			}
			continue
		}
		out[r.name] = string(v)
	}
	if out["cf_clearance"] == "" {
		return nil, errors.New("empty cf_clearance")
	}
	return out, nil
}

// chromeTime converte o tempo do Chromium (µs desde 1601-01-01 UTC). 0 = zero.
func chromeTime(us int64) time.Time {
	if us <= 0 {
		return time.Time{}
	}
	const epochDelta = 11644473600 // segundos entre 1601 e 1970
	return time.Unix(us/1_000_000-epochDelta, (us%1_000_000)*1000).UTC()
}

// findCookieDBs lista os arquivos "Cookies" de todos os perfis. Inclui o caminho
// novo Network/Cookies dos Chromium recentes e a raiz da pasta de dados (o Opera
// e o Opera GX guardam o perfil direto ali, sem a subpasta Default).
func findCookieDBs(dataDir string) []string {
	profiles := map[string]bool{"": true, "Default": true}
	if entries, err := os.ReadDir(dataDir); err == nil {
		for _, e := range entries {
			if e.IsDir() && (e.Name() == "Default" || strings.HasPrefix(e.Name(), "Profile")) {
				profiles[e.Name()] = true
			}
		}
	}
	names := make([]string, 0, len(profiles))
	for prof := range profiles {
		names = append(names, prof)
	}
	sort.Strings(names)
	var out []string
	for _, prof := range names {
		for _, sub := range []string{filepath.Join("Network", "Cookies"), "Cookies"} {
			path := filepath.Join(dataDir, prof, sub)
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				out = append(out, path)
			}
		}
	}
	return out
}

// errLocked indica que o navegador está aberto e segura o arquivo (Windows).
var errLocked = errors.New("cookie db locked by the browser")

func readRows(ctx context.Context, cookieDB, host string) ([]cookieRow, int, error) {
	tmp, err := copyToTemp(cookieDB)
	if err != nil {
		if isLockErr(err) {
			return nil, 0, errLocked
		}
		return nil, 0, fmt.Errorf("copy cookie db: %w", err)
	}
	defer os.Remove(tmp)

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(tmp)+"?mode=ro&immutable=1")
	if err != nil {
		return nil, 0, err
	}
	defer db.Close()

	meta := 0
	var mv string
	if err := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'version'`).Scan(&mv); err == nil {
		fmt.Sscan(mv, &meta)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT name, value, encrypted_value, creation_utc, expires_utc FROM cookies
		 WHERE host_key = ? OR host_key = ? OR host_key LIKE ?`,
		host, "."+host, "%."+host)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []cookieRow
	for rows.Next() {
		var r cookieRow
		if err := rows.Scan(&r.name, &r.value, &r.enc, &r.created, &r.expires); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, meta, rows.Err()
}

func copyToTemp(src string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	f, err := os.CreateTemp("", "mm-cookies-*.db")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, in); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
