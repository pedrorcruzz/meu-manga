//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// removeApp apaga a pasta do app e o programa. No macOS e no Linux um
// programa aberto pode apagar o próprio arquivo, então é feito aqui mesmo.
func removeApp(p uninstallPlan) error {
	var errs []error
	for _, d := range p.dataDirs {
		if err := os.RemoveAll(d); err != nil {
			errs = append(errs, err)
		}
	}
	if target := programPath(p.exe); target != "" {
		if err := os.RemoveAll(target); err != nil {
			errs = append(errs, err)
		}
	}
	// atalho do menu de aplicativos, se o usuário instalou o .desktop
	if runtime.GOOS == "linux" {
		if home, err := os.UserHomeDir(); err == nil {
			_ = os.Remove(filepath.Join(home, ".local", "share", "applications", "meumanga.desktop"))
		}
	}
	return errors.Join(errs...)
}

// programPath é o que apagar do programa: o "Meu Mangá.app" inteiro no macOS,
// o AppImage no Linux (o exe aponta para a montagem temporária dele) ou o
// binário solto.
func programPath(exe string) string {
	if exe == "" {
		return ""
	}
	if runtime.GOOS == "darwin" {
		if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
			return exe[:i+len(".app")]
		}
	}
	if img := os.Getenv("APPIMAGE"); img != "" {
		return img
	}
	return exe
}

// confirm pergunta sim/não num diálogo do sistema (o padrão é não). Sem
// diálogo disponível (Linux sem zenity/kdialog), devolve ok=false.
func confirm(msg, yes string) (answer, ok bool) {
	switch runtime.GOOS {
	case "darwin":
		esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(msg)
		out, err := exec.Command("osascript", "-e",
			`display dialog "`+esc+`" with title "Meu Mangá" buttons {"Cancelar", "`+yes+
				`"} default button "Cancelar" cancel button "Cancelar" with icon caution`).Output()
		return err == nil && strings.Contains(string(out), yes), true
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		err := exec.Command("zenity", "--question", "--title=Meu Mangá", "--icon-name=dialog-warning",
			"--ok-label="+yes, "--cancel-label=Cancelar", "--default-cancel", "--text="+msg).Run()
		return err == nil, true
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		err := exec.Command("kdialog", "--title", "Meu Mangá", "--warningcontinuecancel", msg,
			"--continue-label", yes).Run()
		return err == nil, true
	}
	return false, false
}
