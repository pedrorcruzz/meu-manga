//go:build windows

package dialog

import (
	"context"
	"os/exec"
	"strings"
	"syscall"
)

// createNoWindow evita que o PowerShell abra uma janela de console (o app roda
// como programa de janela, sem console).
const createNoWindow = 0x08000000

// Pick usa o FolderBrowserDialog do Windows via PowerShell.
// Retorna "" (sem erro) se o usuário cancelar.
func (OSAPicker) Pick(ctx context.Context, startDir string) (string, error) {
	ps := `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; ` +
		`Add-Type -AssemblyName System.Windows.Forms; ` +
		`$owner = New-Object System.Windows.Forms.Form -Property @{TopMost = $true}; ` +
		`$d = New-Object System.Windows.Forms.FolderBrowserDialog; ` +
		`$d.SelectedPath = '` + strings.ReplaceAll(startDir, "'", "''") + `'; ` +
		`if ($d.ShowDialog($owner) -eq 'OK') { [Console]::Out.Write($d.SelectedPath) }`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	out, err := cmd.Output()
	if err != nil {
		return "", nil // cancelado / sem diálogo
	}
	return strings.TrimSpace(string(out)), nil
}
