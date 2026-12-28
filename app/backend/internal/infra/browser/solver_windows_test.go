//go:build windows

package browser

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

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
