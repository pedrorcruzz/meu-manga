//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// showError mostra o erro num diálogo do sistema, se der (o .app do macOS e o
// AppImage não têm terminal); senão, só no stderr.
func showError(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	switch runtime.GOOS {
	case "darwin":
		esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(msg)
		_ = exec.Command("osascript", "-e",
			`display dialog "`+esc+`" with title "Meu Mangá" buttons {"OK"} with icon stop`).Run()
	default:
		_ = exec.Command("zenity", "--error", "--title=Meu Mangá", "--text="+msg).Run()
	}
}
