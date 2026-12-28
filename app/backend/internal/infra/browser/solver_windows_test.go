//go:build windows

package browser

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-rod/rod/lib/launcher"
)

// Roda a mecânica inteira da janela de verificação no Edge/Chrome de verdade
// (o runner Windows do CI tem o Edge): abre a janela, "Pronto", fecha todos os
// processos do perfil e reabre escondido para ler. Sem desafio para passar, o
// resultado certo é ErrNoClearance — qualquer outro erro (launcher, travou,
// prazo) é o bug que o usuário viu.
func TestSolveMechanicsRealBrowser(t *testing.T) {
	bin, ok := launcher.LookPath()
	if !ok {
		t.Skip("sem Edge/Chrome instalado")
	}
	t.Logf("navegador: %s", bin)
	profile := filepath.Join(t.TempDir(), "verificacao")
	done := make(chan struct{})
	go func() {
		// espera a janela abrir e "clica" em Pronto
		for i := 0; i < 60; i++ {
			if profileInUse(profile) {
				time.Sleep(5 * time.Second)
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		close(done)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	for round := 1; round <= 2; round++ { // 2ª rodada: perfil já usado antes
		if round == 2 {
			done = make(chan struct{})
			go func() {
				for i := 0; i < 60 && !profileInUse(profile); i++ {
					time.Sleep(500 * time.Millisecond)
				}
				time.Sleep(5 * time.Second)
				close(done)
			}()
		}
		start := time.Now()
		_, err := SolveChallenge(ctx, bin, profile, "about:blank", "example.invalid", done, 2*time.Minute)
		if !errors.Is(err, ErrNoClearance) {
			t.Fatalf("rodada %d: esperava ErrNoClearance, veio: %v", round, err)
		}
		if profileInUse(profile) {
			t.Fatalf("rodada %d: navegador continuou aberto", round)
		}
		t.Logf("rodada %d ok em %v", round, time.Since(start))
	}
}

// A lista de processos acha e fecha um processo pelo perfil na linha de comando.
func TestProfileProcsFindAndKill(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "perfil fake")
	cmd := exec.Command("cmd", "/c", "ping -n 60 127.0.0.1 >nul & rem --user-data-dir="+profile)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	time.Sleep(2 * time.Second)
	if !profileInUse(profile) {
		t.Fatal("não achou o processo pelo perfil")
	}
	closeProcesses(profile, true)
	time.Sleep(2 * time.Second)
	if profileInUse(profile) {
		t.Fatal("processo continuou depois de forçar")
	}
}
