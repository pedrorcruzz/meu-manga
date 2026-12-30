package browser

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
)

// ErrNoClearance: o perfil não tinha o cookie do Cloudflare (desafio não passou).
var ErrNoClearance = errors.New("não achei a verificação: passe o desafio até o Sakura Mangás abrir e só então clique em Pronto")

// ErrSolveTimeout: o desafio não foi resolvido dentro do prazo.
var ErrSolveTimeout = errors.New("o tempo para passar o desafio acabou, tente de novo")

// Solved é o que a janela de verificação captou: o cookie do Cloudflare e o
// User-Agent exato do navegador que o ganhou (o cookie só vale com esse UA).
type Solved struct {
	Clearance string
	UserAgent string
}

// SolveChallenge abre o navegador instalado (Chrome, Edge…) numa janela
// NORMAL, num perfil próprio do app, para o usuário passar o desafio do
// Cloudflare.
//
// Durante o desafio o navegador não tem NENHUM controle ligado: com automação
// ou mesmo só com a porta de depuração aberta, o Cloudflare percebe e fica em
// loop no "Just a moment...".
//
// O fim é detectado pela trava do perfil (o navegador a segura enquanto está
// aberto), não pelo processo que abrimos: o Edge no Windows repassa a janela
// para outro processo e continua em segundo plano, e esperar o processo
// deixava o app preso. No "Pronto" (`done`), fechamos todos os processos que
// usam o perfil. Com o perfil livre, reabrimos escondido e pedimos o cookie
// ao PRÓPRIO navegador, que o descriptografa (o arquivo de cookies do
// Chrome/Edge no Windows é protegido e não dá para ler de fora).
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
	// sobra de uma verificação anterior (ex.: Edge preso em segundo plano)
	if profileInUse(profileDir) {
		log.Printf("verificação: fechando janela anterior")
		closeProfile(profileDir)
	}

	args := append([]string{
		"--user-data-dir=" + profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-mode", // fechou a janela = fechou o navegador
		"--new-window",
	}, keyFlags()...)
	cmd := exec.Command(bin, append(args, url)...)
	log.Printf("verificação: abrindo %s", bin)
	if err := cmd.Start(); err != nil {
		return Solved{}, fmt.Errorf("abrir o navegador: %w", err)
	}
	go func() { _ = cmd.Wait() }() // o processo pode repassar a janela e sair

	// espera o navegador assumir o perfil
	opened := false
	for i := 0; i < 60 && !opened; i++ {
		select {
		case <-ctx.Done():
			return Solved{}, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
		opened = profileInUse(profileDir)
	}
	if !opened {
		return Solved{}, errors.New("o navegador não abriu a janela de verificação: feche-o por completo e tente de novo")
	}
	log.Printf("verificação: janela aberta")

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			log.Printf("verificação: usuário clicou em Pronto")
			closeProfile(profileDir)
			return readClearance(ctx, bin, profileDir, host)
		case <-ctx.Done():
			closeProfile(profileDir)
			return Solved{}, ctx.Err()
		case <-deadline.C:
			closeProfile(profileDir)
			return Solved{}, ErrSolveTimeout
		case <-tick.C:
			if !profileInUse(profileDir) {
				log.Printf("verificação: janela fechada")
				return readClearance(ctx, bin, profileDir, host)
			}
		}
	}
}

// forcedCloses conta quantas vezes foi preciso matar o navegador (testes: o
// fechamento normal tem que bastar, senão o cookie pode não ir para o disco).
var forcedCloses atomic.Int32

// closeProfile pede para fechar, como o usuário fecharia (o navegador grava os
// cookies no disco ao sair), todo processo que usa o perfil; se não sair, mata.
func closeProfile(profileDir string) {
	closeProcesses(profileDir, false)
	for i := 0; i < 30; i++ {
		if !profileInUse(profileDir) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	log.Printf("verificação: o navegador não fechou, forçando")
	forcedCloses.Add(1)
	closeProcesses(profileDir, true)
	time.Sleep(2 * time.Second)
}

// readClearance lê o cookie; se o navegador escondido não subir (ex.: o
// perfil ainda estava preso a uma janela), fecha à força o que sobrou e
// tenta de novo uma vez.
func readClearance(ctx context.Context, bin, profileDir, host string) (Solved, error) {
	got, err := readClearanceOnce(ctx, bin, profileDir, host)
	if err == nil || errors.Is(err, ErrNoClearance) || ctx.Err() != nil {
		return got, err
	}
	log.Printf("verificação: leitura falhou (%v), tentando de novo", err)
	closeProcesses(profileDir, true)
	time.Sleep(3 * time.Second)
	got, err = readClearanceOnce(ctx, bin, profileDir, host)
	if err != nil && !errors.Is(err, ErrNoClearance) {
		log.Printf("verificação: leitura falhou de novo: %v", err)
		return Solved{}, errors.New("não consegui ler a verificação do navegador: feche todas as janelas dele e tente de novo")
	}
	return got, err
}

// readClearanceOnce reabre o perfil escondido e lê o cf_clearance pelo próprio
// navegador, junto com o User-Agent dele (sem o "Headless").
func readClearanceOnce(ctx context.Context, bin, profileDir, host string) (Solved, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	l := launcher.New().Context(ctx).Bin(bin).Headless(true).Leakless(false).UserDataDir(profileDir)
	for _, f := range keyFlags() {
		name, val, _ := strings.Cut(strings.TrimPrefix(f, "--"), "=")
		if val == "" {
			l = l.Set(flags.Flag(name))
		} else {
			l = l.Set(flags.Flag(name), val)
		}
	}
	u, err := l.Launch()
	if err != nil {
		return Solved{}, fmt.Errorf("ler a verificação: %w", err)
	}
	defer l.Kill()
	b := rod.New().Context(ctx).ControlURL(u)
	if err := b.Connect(); err != nil {
		return Solved{}, fmt.Errorf("ler a verificação: %w", err)
	}
	defer func() { _ = b.Close() }()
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
			log.Printf("verificação: cookie lido (%s)", ver.Product)
			ua := strings.Replace(ver.UserAgent, "HeadlessChrome", "Chrome", 1)
			return Solved{Clearance: c.Value, UserAgent: ua}, nil
		}
	}
	log.Printf("verificação: sem cf_clearance no perfil")
	return Solved{}, ErrNoClearance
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

// CloseProfile mata o navegador que estiver usando o perfil (ex.: a janela de
// verificação aberta), para a pasta poder ser apagada.
func CloseProfile(profileDir string) { closeProcesses(profileDir, true) }
