//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
)

// hasShortcutMenu: atalho na Área de Trabalho só existe no Windows (no macOS o
// app fica em Aplicativos/Dock; no Linux o AppImage não cria atalhos).
const hasShortcutMenu = false

func ensureDesktopShortcut(string) {}

func createDesktopShortcut(string) error {
	return errors.New("atalho na área de trabalho só no Windows")
}

// revealApp abre a pasta do app (banco, log…) no Finder / gerenciador de arquivos.
func revealApp(dataDir string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", dataDir).Start()
	}
	return exec.Command("xdg-open", dataDir).Start()
}
