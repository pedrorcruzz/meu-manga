package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
)

func flagName(s string) flags.Flag { return flags.Flag(s) }

// ErrNoClearance: a janela fechou sem o cookie do Cloudflare (desafio não passou).
var ErrNoClearance = errors.New("não achei a verificação — passe o desafio até o site abrir e só então clique em Pronto")

// ErrSolveTimeout: o desafio não foi resolvido dentro do prazo.
var ErrSolveTimeout = errors.New("o tempo para passar o desafio acabou — tente de novo")

// Solved é o que a janela de verificação captou: o cookie do Cloudflare e o
// User-Agent exato do navegador que o ganhou (o cookie só vale com esse UA).
type Solved struct {
	Clearance string
	UserAgent string
}

// SolveChallenge abre o navegador instalado (Chrome, Edge…) numa janela NORMAL,
// num perfil próprio do app, para o usuário passar o desafio do Cloudflare.
//
// Durante o desafio não há nenhuma automação ligada: com o navegador sob
// controle (CDP), o Cloudflare percebe e fica em loop no "Just a moment...".
// Quando o usuário fecha a janela (ou avisa por `done`), o app reabre o mesmo
// perfil escondido e pede o cookie ao PRÓPRIO navegador, que o descriptografa.
// Assim não dependemos de ler o arquivo de cookies, que o Chrome/Edge no
// Windows protegem (criptografia App-Bound) — era por isso que o Edge
// resolvia o desafio mas o app nunca "pegava".
func SolveChallenge(ctx context.Context, bin, profileDir, url, host string, done <-chan struct{}, timeout time.Duration) (Solved, error) {
	if bin == "" {
		b, err := launcher.NewBrowser().Get() // Chromium do rod (baixa na 1ª vez)
		if err != nil {
			return Solved{}, fmt.Errorf("baixar o navegador: %w", err)
		}
		bin = b
	}
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return Solved{}, err
	}

	args := append([]string{
		"--user-data-dir=" + profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--new-window",
	}, keyFlags()...)
	cmd := exec.Command(bin, append(args, url)...)
	if err := cmd.Start(); err != nil {
		return Solved{}, fmt.Errorf("abrir o navegador: %w", err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-exited: // usuário fechou o navegador
	case <-done: // usuário clicou em "Pronto" no app
		closeGracefully(cmd, exited)
	case <-ctx.Done():
		closeGracefully(cmd, exited)
		return Solved{}, ctx.Err()
	case <-timer.C:
		closeGracefully(cmd, exited)
		return Solved{}, ErrSolveTimeout
	}
	return readClearance(bin, profileDir, host)
}

// keyFlags fixa a chave que criptografa os cookies do perfil, igual nas duas
// aberturas (visível e escondida). O rod abre o escondido com o Keychain
// "falso"; se a janela visível usasse o Keychain real, o Chromium não abriria
// os cookies e os apagaria. No Windows a chave é sempre a do usuário (DPAPI).
func keyFlags() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"--use-mock-keychain"}
	case "linux":
		return []string{"--password-store=basic"}
	}
	return nil
}

// closeGracefully pede para o navegador fechar como se o usuário fechasse a
// janela (ele grava os cookies no disco ao sair); se não sair, mata.
func closeGracefully(cmd *exec.Cmd, exited <-chan struct{}) {
	if runtime.GOOS == "windows" {
		// sem /F: manda WM_CLOSE, o navegador fecha normal
		_ = exec.Command("taskkill", "/PID", fmt.Sprint(cmd.Process.Pid)).Run()
	} else {
		_ = cmd.Process.Signal(os.Interrupt)
	}
	select {
	case <-exited:
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		<-exited
	}
}

// readClearance reabre o perfil escondido e lê o cf_clearance pelo próprio
// navegador, junto com o User-Agent dele (sem o "Headless").
func readClearance(bin, profileDir, host string) (Solved, error) {
	l := launcher.New().Bin(bin).Headless(true).Leakless(false).UserDataDir(profileDir)
	for _, f := range keyFlags() {
		name, val, _ := strings.Cut(strings.TrimPrefix(f, "--"), "=")
		if val == "" {
			l = l.Set(flagName(name))
		} else {
			l = l.Set(flagName(name), val)
		}
	}
	u, err := l.Launch()
	if err != nil {
		return Solved{}, fmt.Errorf("ler a verificação: %w", err)
	}
	b := rod.New().ControlURL(u)
	if err := b.Connect(); err != nil {
		l.Kill()
		return Solved{}, fmt.Errorf("ler a verificação: %w", err)
	}
	defer func() {
		_ = b.Close()
		l.Kill()
	}()
	ver, err := proto.BrowserGetVersion{}.Call(b)
	if err != nil {
		return Solved{}, err
	}
	res, err := proto.StorageGetCookies{}.Call(b)
	if err != nil {
		return Solved{}, err
	}
	for _, c := range res.Cookies {
		if c.Name == "cf_clearance" && c.Value != "" &&
			strings.HasSuffix(strings.TrimPrefix(c.Domain, "."), host) {
			ua := strings.Replace(ver.UserAgent, "HeadlessChrome", "Chrome", 1)
			return Solved{Clearance: c.Value, UserAgent: ua}, nil
		}
	}
	return Solved{}, ErrNoClearance
}
