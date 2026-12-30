// Comando meumanga: o app desktop. Sobe o servidor local com a UI embutida,
// abre o navegador e fica na bandeja do sistema com "Abrir" e "Encerrar".
//
//	meumanga               app normal (bandeja + abre o navegador)
//	meumanga --no-tray     sem bandeja (terminal/servidor; Ctrl+C encerra)
//	meumanga --no-browser  não abre o navegador ao iniciar
//	meumanga --quit        encerra o Meu Mangá aberto (o instalador usa)
//
// "Desinstalar" (bandeja ou Configurações) encerra e apaga a pasta do app e o
// programa; os mangás baixados ficam.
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
	"sync"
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
	quit := flag.Bool("quit", false, "encerra o Meu Mangá aberto e sai")
	flag.Parse()
	if *showVersion {
		fmt.Println("meu-manga", version)
		return
	}

	cfg := config.Load()
	home, _ := os.UserHomeDir()
	legacy := cfg
	legacy.DataDir = config.LegacyDataDir(home)
	if *quit {
		for _, c := range []config.Config{cfg, legacy} {
			if app.StopRunning(c, 10*time.Second) {
				fmt.Println("Meu Mangá encerrado")
			}
		}
		return
	}
	// pasta do app no lugar padrão do sistema; traz os dados da antiga
	// (~/.meumanga) uma vez. Se uma versão antiga ainda está aberta usando a
	// pasta antiga, não mexe: só abre o navegador nela.
	migrated := false
	var migrateErr error
	if os.Getenv("MM_DATA_DIR") == "" {
		if url, v := app.RunningVersion(legacy); url != "" {
			if !takeOver(legacy, v) {
				_ = opener.Open(url)
				return
			}
		}
		migrated, migrateErr = config.MigrateDataDir(legacy.DataDir, cfg.DataDir)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err == nil {
		setupLog(cfg.DataDir)
	}
	if migrated {
		log.Printf("dados movidos para %s", cfg.DataDir)
	} else if migrateErr != nil {
		log.Printf("não deu para mover os dados antigos: %v", migrateErr)
	}

	// já tem um Meu Mangá rodando? só abre o navegador nele e sai
	if url, v := app.RunningVersion(cfg); url != "" {
		if !takeOver(cfg, v) {
			log.Printf("já está rodando em %s — abrindo o navegador", url)
			_ = opener.Open(url)
			return
		}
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

	// shutdown roda pelo Encerrar (UI/bandeja), pelo Ctrl+C e pela saída da
	// bandeja; pode vir mais de uma vez. Se foi pedido Desinstalar, apaga tudo
	// depois de desligar (no macOS o Quit da bandeja termina o processo, então
	// tem que ser aqui e não depois do runTray).
	var stopOnce sync.Once
	shutdown := func() {
		stopOnce.Do(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			a.Shutdown(ctx)
			if a.UninstallRequested() {
				// outra cópia aberta na pasta antiga também cai
				app.StopRunning(legacy, 5*time.Second)
				dirs := []string{cfg.DataDir}
				if os.Getenv("MM_DATA_DIR") == "" {
					dirs = append(dirs, legacy.DataDir) // pasta de dados fixa: não mexe na antiga
				}
				uninstall(newUninstallPlan(dirs...))
			}
		})
	}

	if *noTray {
		<-a.QuitRequested()
		shutdown()
		return
	}
	// app de verdade (não o build de dev): atalho da versão portátil no Windows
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

// takeOver: abriu uma versão diferente da que está rodando (atualizou por cima
// no Mac/Linux, ou trocou de AppImage)? A nova encerra a antiga e assume, em
// vez de só abrir o navegador na antiga. Devolve true se a antiga saiu.
func takeOver(c config.Config, running string) bool {
	if version == "dev" || running == "" || running == version {
		return false
	}
	log.Printf("versão %s aberta; esta é a %s — encerrando a antiga", running, version)
	return app.StopRunning(c, 10*time.Second)
}
