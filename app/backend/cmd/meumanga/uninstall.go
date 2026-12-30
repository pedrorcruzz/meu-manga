package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"meumanga/internal/infra/browser"
)

// uninstallPrompt é o texto da confirmação nativa (bandeja). A da interface
// (Configurações) diz o mesmo.
const uninstallPrompt = "Desinstalar o Meu Mangá?\n\n" +
	"O app é encerrado e apagado deste computador, junto com o histórico, " +
	"as configurações e a sessão salva.\n\n" +
	"Os mangás que você baixou NÃO são apagados."

// uninstallPlan diz o que a desinstalação apaga.
type uninstallPlan struct {
	dataDirs []string // pasta do app (e a antiga ~/.meumanga)
	exe      string   // o programa; vazio = não apaga (build de dev)
}

// newUninstallPlan monta o plano: as pastas de dados que existem e, fora do
// build de dev, o próprio programa.
func newUninstallPlan(dataDirs ...string) uninstallPlan {
	var p uninstallPlan
	for _, d := range dataDirs {
		if !safeToRemove(d) {
			if d != "" {
				log.Printf("desinstalar: não apago %q (não parece a pasta do Meu Mangá)", d)
			}
			continue
		}
		p.dataDirs = append(p.dataDirs, d)
	}
	if version != "dev" {
		if exe, err := runningExe(); err == nil {
			p.exe = exe
		}
	}
	return p
}

// safeToRemove: só apaga uma pasta absoluta cujo nome é o do Meu Mangá
// (MeuManga, meumanga, .meumanga). Protege de um MM_DATA_DIR apontando para
// uma pasta qualquer.
func safeToRemove(dir string) bool {
	if dir == "" || !filepath.IsAbs(dir) {
		return false
	}
	name := strings.TrimPrefix(strings.ToLower(filepath.Base(filepath.Clean(dir))), ".")
	return name == "meumanga"
}

// uninstall apaga tudo depois do Shutdown: fecha a janela de verificação, se
// estiver aberta, e chama a parte de cada sistema (removeApp).
func uninstall(p uninstallPlan) {
	for _, d := range p.dataDirs {
		browser.CloseProfile(filepath.Join(d, "verificacao"))
	}
	if err := removeApp(p); err != nil {
		log.Printf("desinstalar: %v", err)
		showError("Não deu para desinstalar tudo:\n\n" + err.Error())
	}
}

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
