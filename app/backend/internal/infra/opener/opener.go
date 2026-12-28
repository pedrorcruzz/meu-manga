// Package opener abre uma URL no navegador padrão do sistema.
package opener

import (
	"os/exec"
	"runtime"
)

// Open abre url no navegador padrão (sem esperar o navegador fechar).
func Open(url string) error {
	cmd := command(runtime.GOOS, url)
	hide(cmd)
	return cmd.Start()
}

func command(goos, url string) *exec.Cmd {
	switch goos {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		return exec.Command("open", url)
	default:
		return exec.Command("xdg-open", url)
	}
}
