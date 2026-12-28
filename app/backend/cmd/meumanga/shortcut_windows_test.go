//go:build windows

package main

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestEncodePSRoundTrip(t *testing.T) {
	in := "Write-Output 'Meu Mangá'"
	raw, err := base64.StdEncoding.DecodeString(encodePS(in))
	if err != nil {
		t.Fatal(err)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	if got := string(utf16.Decode(u)); got != in {
		t.Fatalf("got %q", got)
	}
}

func desktopDir(t *testing.T) string {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"[Environment]::GetFolderPath('Desktop')").Output()
	if err != nil {
		t.Skip("sem PowerShell:", err)
	}
	return strings.TrimSpace(string(out))
}

// Cria o atalho de verdade (roda no runner Windows do CI) e confere que
// "só atualizar" não recria um atalho apagado pelo usuário.
func TestWriteShortcut(t *testing.T) {
	desk := desktopDir(t)
	if err := os.MkdirAll(desk, 0o755); err != nil {
		t.Skip(err)
	}
	lnk := filepath.Join(desk, "Meu Mangá.lnk")
	if _, err := os.Stat(lnk); err == nil {
		t.Skip("já existe um atalho real do usuário; não mexo nele")
	}
	exe, _ := os.Executable()
	if err := writeShortcut(exe, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lnk); err != nil {
		t.Fatalf("atalho não criado: %v", err)
	}
	_ = os.Remove(lnk)
	if err := writeShortcut(exe, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lnk); err == nil {
		_ = os.Remove(lnk)
		t.Fatal("recriou um atalho que o usuário apagou")
	}
}

func TestInstalled(t *testing.T) {
	dir := `C:\Users\a\AppData\Local\MeuManga`
	if !installed(`c:\users\a\appdata\local\meumanga\MeuManga.exe`, dir) {
		t.Fatal("instalado não reconhecido")
	}
	if installed(`C:\Users\a\Downloads\MeuManga-0.2.7-windows-x64.exe`, dir) {
		t.Fatal("portátil tomado como instalado")
	}
}
