package browser

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-rod/rod/lib/launcher"
)

// browsersForTest: no Windows roda em CADA navegador instalado, Edge
// primeiro (o runner do CI tem Edge e Chrome; o bug era no Edge). Fora dele
// só roda com MM_REAL_BROWSER_TEST=1 (Chromium do rod).
func browsersForTest(t *testing.T) map[string]string {
	out := map[string]string{}
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
			if base == "" {
				continue
			}
			for name, rel := range map[string]string{
				"edge":   `Microsoft\Edge\Application\msedge.exe`,
				"chrome": `Google\Chrome\Application\chrome.exe`,
			} {
				p := filepath.Join(base, rel)
				if _, ok := out[name]; !ok {
					if _, err := os.Stat(p); err == nil {
						out[name] = p
					}
				}
			}
		}
		if len(out) == 0 {
			t.Skip("sem Edge/Chrome instalado")
		}
		return out
	}
	if os.Getenv("MM_REAL_BROWSER_TEST") != "1" {
		t.Skip("defina MM_REAL_BROWSER_TEST=1 para rodar com um navegador de verdade")
	}
	bin, err := launcher.NewBrowser().Get()
	if err != nil {
		t.Skip(err)
	}
	out["chromium"] = bin
	return out
}

// pressDoneWhenOpen "clica" em Pronto alguns segundos depois da janela abrir.
func pressDoneWhenOpen(profile string, wait time.Duration) chan struct{} {
	done := make(chan struct{})
	go func() {
		for i := 0; i < 120 && !profileInUse(profile); i++ {
			time.Sleep(500 * time.Millisecond)
		}
		time.Sleep(wait)
		close(done)
	}()
	return done
}

// A mecânica inteira da janela de verificação num navegador de verdade, com um
// site local fazendo o papel do Cloudflare (grava um cf_clearance
// persistente). Prova: a janela abre, "Pronto" fecha o navegador SEM forçar
// (forçar pode perder o cookie), o cookie vai para o disco, e a reabertura
// escondida consegue ler e descriptografar (App-Bound do Edge/Chrome no
// Windows) o mesmo valor, com o User-Agent do navegador. Roda duas vezes:
// a 2ª com o perfil já usado.
func TestSolveReadsCookieFromRealBrowser(t *testing.T) {
	for name, bin := range browsersForTest(t) {
		t.Run(name, func(t *testing.T) { solveReadsCookie(t, bin) })
	}
}

func solveReadsCookie(t *testing.T, bin string) {
	t.Logf("navegador: %s", bin)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "cf_clearance", Value: "valor-de-teste-123", Path: "/", MaxAge: 3600})
		_, _ = w.Write([]byte("<title>Sakura de teste</title>ok"))
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	url := "http://" + ln.Addr().String() + "/"

	profile := filepath.Join(t.TempDir(), "verificacao")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	forcedCloses.Store(0)
	for round := 1; round <= 2; round++ {
		start := time.Now()
		got, err := SolveChallenge(ctx, bin, profile, url, "127.0.0.1",
			pressDoneWhenOpen(profile, 6*time.Second), 2*time.Minute)
		if err != nil {
			t.Fatalf("rodada %d: %v", round, err)
		}
		if got.Clearance != "valor-de-teste-123" {
			t.Fatalf("rodada %d: cookie errado: %q", round, got.Clearance)
		}
		if got.UserAgent == "" || strings.Contains(got.UserAgent, "Headless") {
			t.Fatalf("rodada %d: UA ruim: %q", round, got.UserAgent)
		}
		if profileInUse(profile) {
			t.Fatalf("rodada %d: navegador continuou aberto", round)
		}
		t.Logf("rodada %d ok em %v (UA %s)", round, time.Since(start), got.UserAgent)
	}
	if n := forcedCloses.Load(); n > 0 {
		t.Fatalf("precisou forçar o fechamento %d vez(es): o cookie pode se perder", n)
	}
}

// Sem cookie (desafio não passou), o erro é o certo, sem travar.
func TestSolveWithoutCookieRealBrowser(t *testing.T) {
	for name, bin := range browsersForTest(t) {
		t.Run(name, func(t *testing.T) { solveWithoutCookie(t, bin) })
	}
}

func solveWithoutCookie(t *testing.T, bin string) {
	profile := filepath.Join(t.TempDir(), "verificacao")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err := SolveChallenge(ctx, bin, profile, "about:blank", "example.invalid",
		pressDoneWhenOpen(profile, 3*time.Second), time.Minute)
	if !errors.Is(err, ErrNoClearance) {
		t.Fatalf("esperava ErrNoClearance, veio: %v", err)
	}
}
