//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// removeApp: no Windows o programa aberto não pode apagar o próprio .exe.
// Então sobe um PowerShell escondido e solto que espera este processo sair e:
//   - instalado pelo assistente: roda o desinstalador do Inno Setup em modo
//     silencioso (tira o app de "Aplicativos instalados", o menu Iniciar e o
//     atalho);
//   - apaga a pasta do app (com novas tentativas enquanto algum arquivo
//     ainda estiver preso) e, na versão portátil, o .exe solto;
//   - apaga os atalhos "Meu Mangá" da Área de Trabalho e do menu Iniciar.
func removeApp(p uninstallPlan) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	var targets []string
	for _, d := range p.dataDirs {
		targets = append(targets, q(d))
	}
	if p.exe != "" && !insideAny(p.exe, p.dataDirs) {
		targets = append(targets, q(p.exe)) // portátil: o .exe fora da pasta do app
	}
	dirs := targets[:len(p.dataDirs)]
	script := strings.Join([]string{
		"$ErrorActionPreference='SilentlyContinue'",
		"Wait-Process -Id " + strconv.Itoa(os.Getpid()) + " -Timeout 60",
		"foreach ($d in @(" + strings.Join(dirs, ",") + ")) { " +
			"$u = Get-ChildItem -LiteralPath $d -Filter 'unins*.exe' | Select-Object -First 1; " +
			"if ($u) { Start-Process -FilePath $u.FullName -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait } }",
		"foreach ($t in @(" + strings.Join(targets, ",") + ")) { " +
			"for ($i = 0; $i -lt 30 -and (Test-Path -LiteralPath $t); $i++) { " +
			"Remove-Item -LiteralPath $t -Recurse -Force; if (Test-Path -LiteralPath $t) { Start-Sleep -Seconds 1 } } }",
		"foreach ($f in @('Desktop','Programs')) { " +
			"Remove-Item -LiteralPath (Join-Path ([Environment]::GetFolderPath($f)) 'Meu Mangá.lnk') -Force }",
	}, "; ")
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePS(script))
	cmd.Dir = os.TempDir() // nada de ficar com a pasta do app aberta
	// CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP: escondido e independente
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000 | 0x00000200}
	return cmd.Start()
}

func insideAny(path string, dirs []string) bool {
	for _, d := range dirs {
		rel, err := filepath.Rel(d, path)
		if err == nil && !strings.HasPrefix(rel, "..") {
			return true
		}
	}
	return false
}

// confirm pergunta sim/não numa caixa nativa (o padrão é "Não").
func confirm(msg, _ string) (answer, ok bool) {
	user32 := syscall.NewLazyDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	text, _ := syscall.UTF16PtrFromString(msg)
	title, _ := syscall.UTF16PtrFromString("Meu Mangá")
	const (
		mbYesNo         = 0x4
		mbIconWarning   = 0x30
		mbDefButton2    = 0x100
		mbSetForeground = 0x10000
		mbTopmost       = 0x40000
		idYes           = 6
	)
	r, _, _ := box.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)),
		mbYesNo|mbIconWarning|mbDefButton2|mbSetForeground|mbTopmost)
	return r == idYes, true
}
