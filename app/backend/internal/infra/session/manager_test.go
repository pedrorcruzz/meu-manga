package session

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"meumanga/internal/domain"
	"meumanga/internal/infra/cookies"
)

type fakeFinder struct {
	found cookies.Found
	diag  cookies.Diagnosis
	calls int
}

func (f *fakeFinder) Find(context.Context, string) (cookies.Found, cookies.Diagnosis) {
	f.calls++
	return f.found, f.diag
}

type memKV struct {
	mu sync.Mutex
	m  map[string]string
}

func (k *memKV) GetSetting(key string) (string, bool, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	v, ok := k.m[key]
	return v, ok, nil
}

func (k *memKV) SetSetting(key, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.m == nil {
		k.m = map[string]string{}
	}
	k.m[key] = value
	return nil
}

// fakeProbe aceita só as combinações (cookie, UA) marcadas em ok.
type fakeProbe struct {
	ok    map[string]bool // clearance+"|"+ua
	err   error
	tried []string
}

func (p *fakeProbe) fn(_ context.Context, s domain.Session) (int, error) {
	p.tried = append(p.tried, s.UserAgent)
	if p.err != nil {
		return 0, p.err
	}
	if p.ok[s.Cookies["cf_clearance"]+"|"+s.UserAgent] {
		return 200, nil
	}
	return 403, nil
}

func found(clearance string, uas ...string) cookies.Found {
	return cookies.Found{
		Browser:    cookies.Browser{Name: "Brave"},
		Cookies:    map[string]string{"cf_clearance": clearance},
		UserAgents: uas,
	}
}

var okDiag = cookies.Diagnosis{Reason: cookies.ReasonOK, Browser: "Brave"}

func newMgr(f *fakeFinder, p *fakeProbe, kv KV) *Manager {
	return New(Options{Host: "h", Finder: f, KV: kv, Probe: p.fn, GOOS: "windows"})
}

func TestSession_TriesUACandidatesUntilOneWorks(t *testing.T) {
	reported := "Mozilla/5.0 reported"
	f := &fakeFinder{found: found("abc", "Mozilla/5.0 disk"), diag: okDiag}
	p := &fakeProbe{ok: map[string]bool{"abc|" + reported: true}}
	m := newMgr(f, p, nil)
	m.ReportUserAgent(reported)

	s, err := m.Session(context.Background(), "h")
	if err != nil || s.UserAgent != reported {
		t.Fatalf("got %+v, %v (tried %v)", s, err, p.tried)
	}
	if len(p.tried) != 2 || p.tried[0] != "Mozilla/5.0 disk" {
		t.Fatalf("ordem dos candidatos: %v", p.tried)
	}
	// cache: não reprova de novo
	if _, err := m.Session(context.Background(), "h"); err != nil || len(p.tried) != 2 {
		t.Fatalf("deveria usar o cache (tried %v)", p.tried)
	}
	if st := m.Status(context.Background()); !st.Valid || st.Browser != "Brave" {
		t.Fatalf("status %+v", st)
	}
}

func TestSession_RejectedWhenNoUAWorks(t *testing.T) {
	f := &fakeFinder{found: found("abc", "Mozilla/5.0 disk"), diag: okDiag}
	p := &fakeProbe{}
	m := newMgr(f, p, nil)
	if _, err := m.Session(context.Background(), "h"); !errors.Is(err, domain.ErrNoSession) {
		t.Fatalf("err %v", err)
	}
	st := m.Status(context.Background())
	if st.Valid || st.Reason != cookies.ReasonRejected {
		t.Fatalf("status %+v", st)
	}
	// UA novo informado: testa de novo na hora
	m.ReportUserAgent("Mozilla/5.0 novo")
	p.ok = map[string]bool{"abc|Mozilla/5.0 novo": true}
	if _, err := m.Session(context.Background(), "h"); err != nil {
		t.Fatalf("depois do UA novo: %v", err)
	}
}

func TestSession_NetworkErrorDoesNotBlock(t *testing.T) {
	f := &fakeFinder{found: found("abc", "Mozilla/5.0 disk"), diag: okDiag}
	m := newMgr(f, &fakeProbe{err: errors.New("offline")}, nil)
	if s, err := m.Session(context.Background(), "h"); err != nil || s.UserAgent != "Mozilla/5.0 disk" {
		t.Fatalf("got %+v %v", s, err)
	}
}

func TestSession_DiagnosisPassesThrough(t *testing.T) {
	f := &fakeFinder{diag: cookies.Diagnosis{Reason: cookies.ReasonAppBound, Browser: "Google Chrome"}}
	m := newMgr(f, &fakeProbe{}, nil)
	st := m.Status(context.Background())
	if st.Valid || st.Reason != cookies.ReasonAppBound || st.Browser != "Google Chrome" {
		t.Fatalf("status %+v", st)
	}
}

func TestOverrideUAIsExclusive(t *testing.T) {
	f := &fakeFinder{found: found("abc", "Mozilla/5.0 disk"), diag: okDiag}
	p := &fakeProbe{ok: map[string]bool{"abc|Mozilla/5.0 forced": true}}
	m := New(Options{Host: "h", Finder: f, Probe: p.fn, Override: "Mozilla/5.0 forced"})
	if s, err := m.Session(context.Background(), "h"); err != nil || s.UserAgent != "Mozilla/5.0 forced" {
		t.Fatalf("got %+v %v", s, err)
	}
	if len(p.tried) != 1 {
		t.Fatalf("tried %v", p.tried)
	}
}

func TestManualSession(t *testing.T) {
	kv := &memKV{}
	f := &fakeFinder{diag: cookies.Diagnosis{Reason: cookies.ReasonAppBound, Browser: "Google Chrome"}}
	p := &fakeProbe{ok: map[string]bool{"colado|Mozilla/5.0 eu": true}}
	m := newMgr(f, p, kv)

	if err := m.SetManual(context.Background(), "errado", "Mozilla/5.0 eu"); !errors.Is(err, ErrManualRejected) {
		t.Fatalf("cookie recusado deveria falhar: %v", err)
	}
	if err := m.SetManual(context.Background(), "  ", ""); err == nil {
		t.Fatal("vazio deveria falhar")
	}
	if err := m.SetManual(context.Background(), "cf_clearance=colado", "Mozilla/5.0 eu"); err != nil {
		t.Fatalf("set: %v", err)
	}
	s, err := m.Session(context.Background(), "h")
	if err != nil || s.Cookies["cf_clearance"] != "colado" {
		t.Fatalf("got %+v %v", s, err)
	}
	if st := m.Status(context.Background()); !st.Manual || st.Browser != "manual" {
		t.Fatalf("status %+v", st)
	}

	// o site passou a recusar o colado: aparece como manual_bad
	p.ok = nil
	m.Invalidate()
	if st := m.Status(context.Background()); st.Valid || st.Reason != cookies.ReasonManualBad {
		t.Fatalf("status %+v", st)
	}

	if err := m.ClearManual(); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(context.Background()); st.Manual || st.Reason != cookies.ReasonAppBound {
		t.Fatalf("depois de limpar: %+v", st)
	}
}

func TestFindIsThrottled(t *testing.T) {
	f := &fakeFinder{diag: cookies.Diagnosis{Reason: cookies.ReasonNoCookie}}
	m := newMgr(f, &fakeProbe{}, nil)
	now := time.Now()
	m.now = func() time.Time { return now }
	m.Status(context.Background())
	m.Status(context.Background())
	if f.calls != 1 {
		t.Fatalf("calls %d", f.calls)
	}
	now = now.Add(findTTL + time.Second)
	m.Status(context.Background())
	if f.calls != 2 {
		t.Fatalf("calls %d", f.calls)
	}
}

func TestReportUserAgentFilters(t *testing.T) {
	m := New(Options{})
	m.ReportUserAgent("curl/8")
	m.ReportUserAgent("Mozilla/5.0 a")
	m.ReportUserAgent("Mozilla/5.0 b")
	m.ReportUserAgent("Mozilla/5.0 a")
	m.ReportUserAgent("Mozilla/5.0 c")
	m.ReportUserAgent("Mozilla/5.0 d")
	if len(m.reported) != maxReported || m.reported[0] != "Mozilla/5.0 d" {
		t.Fatalf("reported %v", m.reported)
	}
}
