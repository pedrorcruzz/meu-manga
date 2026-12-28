//go:build windows

package browser

import (
	"log"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// profileProcs roda um script PowerShell sobre os processos cuja linha de
// comando usa o perfil. No Windows olhamos os processos, e não o arquivo de
// trava: o Edge repassa a janela para outro processo e a trava não é confiável
// para saber se ele ainda está aberto.
func profileProcs(profileDir, action string) string {
	dir := strings.ReplaceAll(profileDir, "'", "''")
	script := "$d='" + dir + "'; $p=@(Get-CimInstance Win32_Process | Where-Object { " +
		"$_.CommandLine -and $_.CommandLine.Contains($d) -and -not $_.CommandLine.Contains('--type=') }); " + action
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil {
		log.Printf("verificação: powershell: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// profileInUse: há algum processo principal do navegador usando o perfil.
func profileInUse(profileDir string) bool {
	n, err := strconv.Atoi(profileProcs(profileDir, "$p.Count"))
	return err == nil && n > 0
}

// closeProcesses fecha (CloseMainWindow = como clicar no X; o navegador grava
// os cookies) ou mata cada processo principal que usa o perfil, achado pela
// linha de comando.
func closeProcesses(profileDir string, force bool) {
	action := "$p | ForEach-Object { try { (Get-Process -Id $_.ProcessId -ErrorAction Stop).CloseMainWindow() | Out-Null } catch {} }"
	if force {
		// ao forçar, mata a árvore toda (auxiliares inclusos)
		action = "$p | ForEach-Object { taskkill /PID $_.ProcessId /T /F | Out-Null }"
	}
	profileProcs(profileDir, action)
}
