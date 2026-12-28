package cookies

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// toChrome converte para o tempo do Chromium (µs desde 1601).
func toChrome(t time.Time) int64 { return (t.Unix() + 11644473600) * 1_000_000 }

type row struct {
	host, name, value string
	enc               []byte
	created, expires  time.Time
}

// makeDB cria um banco de cookies no formato do Chromium em dir/rel.
func makeDB(t *testing.T, path string, meta int, rows ...row) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	stmts := []string{
		`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT)`,
		`CREATE TABLE cookies (host_key TEXT, name TEXT, value TEXT, encrypted_value BLOB, creation_utc INTEGER, expires_utc INTEGER)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO meta VALUES ('version', ?)`, meta); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		var exp int64
		if !r.expires.IsZero() {
			exp = toChrome(r.expires)
		}
		if _, err := db.Exec(`INSERT INTO cookies VALUES (?,?,?,?,?,?)`,
			r.host, r.name, r.value, r.enc, toChrome(r.created), exp); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeDecrypt: "enc:<valor>" abre; "v20…" é App-Bound; o resto falha.
func fakeDecrypter(failKey map[string]bool) func(Browser, func(string) (string, error)) (decryptFunc, error) {
	return func(b Browser, _ func(string) (string, error)) (decryptFunc, error) {
		if failKey[b.Name] {
			return nil, errNoKey
		}
		return func(enc []byte, _ int) ([]byte, error) {
			s := string(enc)
			switch {
			case len(s) > 4 && s[:4] == "enc:":
				return []byte(s[4:]), nil
			case detectScheme(enc) == schemeV20:
				return nil, ErrAppBound
			}
			return nil, errors.New("bad")
		}, nil
	}
}

func newTestProvider(browsers []Browser, now time.Time, failKey map[string]bool) *Provider {
	p := New(browsers)
	p.now = func() time.Time { return now }
	p.decrypter = fakeDecrypter(failKey)
	p.goos = "windows"
	return p
}

const host = "sakuramangas.org"

func TestFind_PicksNewestValidAcrossBrowsers(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	base := t.TempDir()
	chrome := Browser{Name: "Chrome", DataDir: filepath.Join(base, "chrome"), Kind: KindChrome}
	brave := Browser{Name: "Brave", DataDir: filepath.Join(base, "brave"), Kind: KindChrome}
	os.MkdirAll(brave.DataDir, 0o755)
	os.WriteFile(filepath.Join(brave.DataDir, "Last Version"), []byte("140.1.80.1"), 0o644)

	makeDB(t, filepath.Join(chrome.DataDir, "Default", "Network", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("enc:old"), created: now.Add(-48 * time.Hour), expires: now.Add(time.Hour)})
	makeDB(t, filepath.Join(brave.DataDir, "Profile 1", "Network", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("enc:new"), created: now.Add(-time.Hour), expires: now.Add(time.Hour)},
		row{host: host, name: "PHPSESSID", value: "sess"},
		row{host: "outro.org", name: "cf_clearance", enc: []byte("enc:x"), created: now})

	f, d := newTestProvider([]Browser{chrome, brave}, now, nil).Find(context.Background(), host)
	if d.Reason != ReasonOK {
		t.Fatalf("reason %s", d.Reason)
	}
	if f.Browser.Name != "Brave" || f.Cookies["cf_clearance"] != "new" || f.Cookies["PHPSESSID"] != "sess" {
		t.Fatalf("found %+v", f)
	}
	if len(f.UserAgents) != 1 || f.UserAgents[0] != BuildUA("windows", KindChrome, "140") {
		t.Fatalf("UAs %v", f.UserAgents)
	}
}

func TestFind_SkipsExpiredAndReportsIt(t *testing.T) {
	now := time.Now()
	b := Browser{Name: "Chrome", DataDir: t.TempDir()}
	makeDB(t, filepath.Join(b.DataDir, "Default", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("enc:v"), created: now.Add(-time.Hour), expires: now.Add(-time.Minute)})
	_, d := newTestProvider([]Browser{b}, now, nil).Find(context.Background(), host)
	if d.Reason != ReasonExpired || d.Browser != "Chrome" {
		t.Fatalf("diag %+v", d)
	}
}

func TestFind_AppBoundFallsBackToOtherBrowser(t *testing.T) {
	now := time.Now()
	base := t.TempDir()
	chrome := Browser{Name: "Google Chrome", DataDir: filepath.Join(base, "c")}
	opera := Browser{Name: "Opera GX", DataDir: filepath.Join(base, "o"), Kind: KindOpera}
	makeDB(t, filepath.Join(chrome.DataDir, "Default", "Network", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("v20bloqueado"), created: now})

	p := newTestProvider([]Browser{chrome}, now, nil)
	if _, d := p.Find(context.Background(), host); d.Reason != ReasonAppBound || d.Browser != "Google Chrome" {
		t.Fatalf("diag %+v", d)
	}

	// Opera GX guarda o perfil direto na raiz (sem Default)
	makeDB(t, filepath.Join(opera.DataDir, "Network", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("enc:opera"), created: now.Add(-time.Hour)})
	f, d := newTestProvider([]Browser{chrome, opera}, now, nil).Find(context.Background(), host)
	if d.Reason != ReasonOK || f.Cookies["cf_clearance"] != "opera" {
		t.Fatalf("found %+v diag %+v", f, d)
	}
}

func TestFind_NoKeyAndNoCookie(t *testing.T) {
	now := time.Now()
	b := Browser{Name: "Chrome", DataDir: t.TempDir()}
	p := newTestProvider([]Browser{b}, now, map[string]bool{"Chrome": true})
	if _, d := p.Find(context.Background(), host); d.Reason != ReasonNoCookie {
		t.Fatalf("sem banco: %+v", d)
	}
	makeDB(t, filepath.Join(b.DataDir, "Default", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("enc:v"), created: now})
	if _, d := p.Find(context.Background(), host); d.Reason != ReasonNoKey {
		t.Fatalf("sem chave: %+v", d)
	}
}

func TestFind_DecryptFailure(t *testing.T) {
	now := time.Now()
	b := Browser{Name: "Chrome", DataDir: t.TempDir()}
	makeDB(t, filepath.Join(b.DataDir, "Default", "Cookies"), 24,
		row{host: "." + host, name: "cf_clearance", enc: []byte("v10lixo"), created: now})
	if _, d := newTestProvider([]Browser{b}, now, nil).Find(context.Background(), host); d.Reason != ReasonDecrypt {
		t.Fatalf("%+v", d)
	}
}

func TestKeyIsCached(t *testing.T) {
	calls := 0
	p := New(nil)
	p.decrypter = func(Browser, func(string) (string, error)) (decryptFunc, error) {
		calls++
		return func(e []byte, _ int) ([]byte, error) { return e, nil }, nil
	}
	b := Browser{DataDir: "x"}
	p.key(b)
	p.key(b)
	if calls != 1 {
		t.Fatalf("calls %d", calls)
	}
	p.ForgetKeys()
	p.key(b)
	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}

func TestChromeTime(t *testing.T) {
	if !chromeTime(0).IsZero() {
		t.Fatal("zero")
	}
	want := time.Date(2026, 7, 13, 20, 50, 41, 0, time.UTC)
	if got := chromeTime(toChrome(want)); !got.Equal(want) {
		t.Fatalf("got %v", got)
	}
}

func TestDefaultBrowsersListed(t *testing.T) {
	bs := DefaultBrowsers(t.TempDir())
	if len(bs) == 0 {
		t.Fatal("nenhum navegador")
	}
	for _, b := range bs {
		if b.Name == "" || b.DataDir == "" {
			t.Fatalf("navegador incompleto: %+v", b)
		}
	}
}
