//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
)

// shortcutMarker guarda (na pasta do app) o caminho do .exe para o qual o
// atalho da Área de Trabalho aponta. Existe = o atalho já foi criado uma vez.
const shortcutMarker = "atalho-area-de-trabalho.txt"

// installedName é o programa que o instalador põe na pasta do app
// (%LOCALAPPDATA%\MeuManga), junto com o banco e o log.
const installedName = "MeuManga.exe"

// hasShortcutMenu: no Windows a bandeja oferece "Criar atalho na Área de Trabalho".
const hasShortcutMenu = true

func runningExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return exe, nil
}

// installed diz se o app rodando é o do instalador (na pasta do app).
func installed(exe, dataDir string) bool {
	return strings.EqualFold(filepath.Clean(exe), filepath.Clean(filepath.Join(dataDir, installedName)))
}

// ensureDesktopShortcut cuida do atalho da versão portátil (o .exe solto):
// cria "Meu Mangá" na Área de Trabalho na primeira vez que abre; se o usuário
// apagou, NÃO recria sozinho (a bandeja tem "Criar atalho na Área de
// Trabalho"); se o .exe mudou de lugar/versão, atualiza o atalho existente.
// Instalado pelo assistente, quem decide o atalho é o instalador.
func ensureDesktopShortcut(dataDir string) {
	exe, err := runningExe()
	if err != nil || installed(exe, dataDir) {
		return
	}
	marker := filepath.Join(dataDir, shortcutMarker)
	prev, err := os.ReadFile(marker)
	first := errors.Is(err, os.ErrNotExist)
	if !first && strings.EqualFold(strings.TrimSpace(string(prev)), exe) {
		return // já aponta para este .exe
	}
	if err := writeShortcut(exe, !first); err != nil {
		log.Printf("atalho na área de trabalho: %v", err)
		return
	}
	_ = os.WriteFile(marker, []byte(exe), 0o644)
}

// createDesktopShortcut é o item da bandeja: cria (ou sobrescreve, nunca
// duplica, o mesmo nome que o instalador usa) o atalho na Área de Trabalho
// apontando para o programa aberto.
func createDesktopShortcut(dataDir string) error {
	exe, err := runningExe()
	if err != nil {
		return err
	}
	if err := writeShortcut(exe, false); err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(dataDir, shortcutMarker), []byte(exe), 0o644)
	return nil
}

// revealApp abre a pasta do app no Explorer (programa, banco e log), com o
// programa selecionado quando instalado.
func revealApp(dataDir string) error {
	target := filepath.Join(dataDir, installedName)
	if _, err := os.Stat(target); err != nil {
		return exec.Command("explorer", dataDir).Start()
	}
	// linha de comando crua: o Explorer exige /select,"caminho" grudado
	cmd := exec.Command("explorer")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer /select,"` + target + `"`}
	return cmd.Start()
}

// writeShortcut grava "Meu Mangá.lnk" na Área de Trabalho do usuário (pasta
// real, inclusive quando redirecionada pelo OneDrive) via WScript.Shell. Se já
// existir, sobrescreve (nunca cria um segundo). Com onlyIfExists, só atualiza
// um atalho que ainda exista.
func writeShortcut(exe string, onlyIfExists bool) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	only := "$false"
	if onlyIfExists {
		only = "$true"
	}
	script := strings.Join([]string{
		"$ErrorActionPreference='Stop'",
		"$exe=" + q(exe),
		"$p=Join-Path ([Environment]::GetFolderPath('Desktop')) 'Meu Mangá.lnk'",
		"if (" + only + " -and -not (Test-Path -LiteralPath $p)) { exit 0 }",
		"$s=(New-Object -ComObject WScript.Shell).CreateShortcut($p)",
		"$s.TargetPath=$exe",
		"$s.WorkingDirectory=(Split-Path -Parent $exe)",
		"$s.IconLocation=$exe+',0'",
		"$s.Description='Meu Mangá'",
		"$s.Save()",
	}, "; ")
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePS(script))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(string(out)) + " " + err.Error())
	}
	return nil
}

// encodePS codifica o script em UTF-16LE base64 (-EncodedCommand): evita
// problema de aspas e de acentos ("Mangá") na linha de comando.
func encodePS(s string) string {
	u := utf16.Encode([]rune(s))
	b := make([]byte, len(u)*2)
	for i, r := range u {
		b[2*i] = byte(r)
		b[2*i+1] = byte(r >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
