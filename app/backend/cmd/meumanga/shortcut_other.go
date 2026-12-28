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

// hasShortcutMenu: atalho na Área de Trabalho só existe no Windows (no macOS o
// app fica em Aplicativos/Dock; no Linux o AppImage não cria atalhos).
const hasShortcutMenu = false

func ensureDesktopShortcut(string) {}

func createDesktopShortcut(string) error {
	return errors.New("atalho na área de trabalho só no Windows")
}

// revealApp mostra onde o app está: no macOS o .app no Finder; no Linux a
// pasta do AppImage (ou do binário).
func revealApp() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if runtime.GOOS == "darwin" {
		// .../Meu Mangá.app/Contents/MacOS/meumanga → o .app
		if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
			return exec.Command("open", "-R", exe[:i+4]).Start()
		}
		return exec.Command("open", "-R", exe).Start()
	}
	if ai := os.Getenv("APPIMAGE"); ai != "" {
		exe = ai
	}
	return exec.Command("xdg-open", filepath.Dir(exe)).Start()
}
