// Comando meumanga: o app desktop. Sobe o servidor local com a UI embutida,
// abre o navegador e fica na bandeja do sistema com "Abrir" e "Sair".
//
//	meumanga               app normal (bandeja + abre o navegador)
//	meumanga --no-tray     sem bandeja (terminal/servidor; Ctrl+C encerra)
//	meumanga --no-browser  não abre o navegador ao iniciar
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"meumanga/internal/app"
	"meumanga/internal/config"
	"meumanga/internal/infra/opener"
)

// version é preenchida no build da release (-ldflags "-X main.version=…").
var version = "dev"

func main() {
	noTray := flag.Bool("no-tray", os.Getenv("MM_NO_TRAY") == "1", "não mostra o ícone na bandeja")
	noBrowser := flag.Bool("no-browser", os.Getenv("MM_NO_BROWSER") == "1", "não abre o navegador ao iniciar")
	showVersion := flag.Bool("version", false, "mostra a versão e sai")
	flag.Parse()
	if *showVersion {
		fmt.Println("meu-manga", version)
		return
	}

	cfg := config.Load()
	if err := os.MkdirAll(cfg.DataDir, 0o755); err == nil {
		setupLog(cfg.DataDir)
	}

	// já tem um Meu Mangá rodando? só abre o navegador nele e sai
	if url := app.Running(cfg); url != "" {
		log.Printf("já está rodando em %s — abrindo o navegador", url)
		_ = opener.Open(url)
		return
	}

	a, err := app.New(cfg, app.Options{Version: version})
	if err != nil {
		fatal(err)
	}
	go func() {
		if err := a.Serve(); err != nil {
			log.Printf("servidor: %v", err)
			a.RequestQuit()
		}
	}()
	if !*noBrowser {
		_ = opener.Open(a.URL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		a.RequestQuit()
	}()

	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		a.Shutdown(ctx)
	}

	if *noTray {
		<-a.QuitRequested()
		shutdown()
		return
	}
	// app de verdade (não o build de dev): atalho na Área de Trabalho (Windows)
	if version != "dev" {
		go ensureDesktopShortcut(cfg.DataDir)
	}
	// a bandeja precisa da thread principal (macOS); volta quando o usuário sai
	runTray(a, shutdown)
}

// setupLog grava o log em DataDir/meumanga.log (o app de janela no Windows e o
// .app no macOS não têm terminal) e também no stderr, quando houver.
func setupLog(dataDir string) {
	path := filepath.Join(dataDir, "meumanga.log")
	if st, err := os.Stat(path); err == nil && st.Size() > 5<<20 {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(f, stderrOrDiscard()))
}

func stderrOrDiscard() io.Writer {
	if _, err := os.Stderr.Stat(); err != nil {
		return io.Discard
	}
	return os.Stderr
}

func fatal(err error) {
	log.Printf("erro ao iniciar: %v", err)
	showError(fmt.Sprintf("Não deu pra iniciar o Meu Mangá:\n\n%v", err))
	os.Exit(1)
}
