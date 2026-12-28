//go:build windows

package browser

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// profileInUse: no Windows o Chromium segura o arquivo "lockfile" do perfil
// aberto em modo exclusivo enquanto roda; abrir dá violação de compartilhamento.
func profileInUse(profileDir string) bool {
	f, err := os.OpenFile(filepath.Join(profileDir, "lockfile"), os.O_RDWR, 0)
	if err == nil {
		f.Close()
		return false
	}
	return !errors.Is(err, os.ErrNotExist)
}

// closeProcesses fecha (CloseMainWindow = como clicar no X; o navegador grava
// os cookies) ou mata cada processo cuja linha de comando usa o perfil. Acha
// pela linha de comando porque o Edge repassa a janela para outro processo.
func closeProcesses(profileDir string, force bool) {
	dir := strings.ReplaceAll(profileDir, "'", "''")
	action := "try { (Get-Process -Id $_.ProcessId -ErrorAction Stop).CloseMainWindow() | Out-Null } catch {}"
	if force {
		action = "Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue"
	}
	script := "Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -and $_.CommandLine.Contains('" +
		dir + "') } | ForEach-Object { " + action + " }"
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = cmd.Run()
}
