//go:build !windows

package main

// ensureDesktopShortcut só existe no Windows (no macOS o app fica em
// Aplicativos/Dock; no Linux o AppImage não cria atalhos sozinho).
func ensureDesktopShortcut(string) {}
