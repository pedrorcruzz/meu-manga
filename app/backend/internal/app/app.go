// Package app monta o Meu Mangá (composition root): sessão, navegador headless,
// conectores, histórico, casos de uso e o servidor HTTP com a UI embutida.
// O cmd/meumanga só cuida do ciclo de vida (bandeja, navegador, sinais).
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"meumanga/internal/adapter/registry"
	"meumanga/internal/adapter/sakura"
	"meumanga/internal/config"
	"meumanga/internal/domain"
	"meumanga/internal/infra/browser"
	"meumanga/internal/infra/cookies"
	"meumanga/internal/infra/dialog"
	"meumanga/internal/infra/httpapi"
	"meumanga/internal/infra/httpclient"
	"meumanga/internal/infra/jobstore"
	"meumanga/internal/infra/session"
	"meumanga/internal/infra/storage"
	"meumanga/internal/infra/trayicon"
	"meumanga/internal/infra/updates"
	"meumanga/internal/infra/webui"
	"meumanga/internal/usecase"
)

// App é uma instância rodando do Meu Mangá.
type App struct {
	cfg      config.Config
	srv      *http.Server
	ln       net.Listener
	engine   *browser.Engine
	history  *jobstore.Store
	quit     chan struct{}
	sess     *session.Manager
	gate     *domain.RateGate
	bus      *usecase.EventBus
	updates  *updates.Checker
	version  string
	quitOnce sync.Once
	stopOnce sync.Once
	// uninstall: o encerramento pedido é uma desinstalação (o cmd apaga tudo
	// depois do Shutdown).
	uninstall atomic.Bool
	URL       string
}

// Options ajusta a montagem (testes e dev).
type Options struct {
	Version string
	// UI sobrescreve os arquivos do frontend (nil = o build embutido).
	UI fs.FS
}

// New monta tudo e já reserva a porta (mas ainda não atende: chame Serve).
func New(cfg config.Config, opts Options) (*App, error) {
	home, _ := os.UserHomeDir()

	history, err := jobstore.Open(filepath.Join(cfg.DataDir, "meumanga.db"))
	if err != nil {
		return nil, fmt.Errorf("job store: %w", err)
	}

	// cliente HTTP com fingerprint de Chrome (busca + probe da sessão)
	client, err := httpclient.New(sakura.Host, nil)
	if err != nil {
		history.Close()
		return nil, fmt.Errorf("http client: %w", err)
	}

	// sessão Cloudflare reaproveitada do navegador real do usuário (acha o
	// cf_clearance mais recente entre os Chromium instalados) ou colada à mão
	sess := session.New(session.Options{
		Host:     sakura.Host,
		Finder:   cookies.New(cookies.DefaultBrowsers(home)),
		KV:       history,
		Override: cfg.UserAgent,
		GOOS:     runtime.GOOS,
		Probe: func(ctx context.Context, s domain.Session) (int, error) {
			_, status, err := client.Do(ctx, s, sakura.ProbeURL)
			return status, err
		},
	})
	client.SetSession(sess)

	// motor de browser headless (capítulos + download)
	engine := browser.NewEngine(cfg.BrowserBin, cfg.Headless, sess)
	openPage := func(ctx context.Context, host string) (sakura.Page, error) {
		p, err := engine.Open(ctx, host)
		if err != nil {
			return nil, err
		}
		return p, nil
	}

	reg := registry.New()
	reg.Register(sakura.New(client, openPage))

	store := storage.New(cfg.DownloadDir)
	if err := store.SetRoot(cfg.DownloadDir); err != nil {
		history.Close()
		return nil, fmt.Errorf("download dir: %w", err)
	}

	// gate do bloqueio temporário (rate-limit do site), persistida no histórico
	gate := &domain.RateGate{}
	gate.SetPersist(func(until time.Time, raw string) { _ = history.SaveBlock(until, raw) })
	if until, raw, err := history.LoadBlock(); err == nil && !until.IsZero() {
		gate.Trip(until, raw)
	}

	bus := usecase.NewEventBus()
	// conectores desativados nas Configurações somem da busca e recusam downloads
	connectors := usecase.NewConnectors(reg, history)
	library := usecase.NewLibrary(connectors)
	library.SetGate(gate)
	downloader := usecase.NewDownloader(connectors, store, bus,
		usecase.WithRepo(history),
		usecase.WithGate(gate),
		usecase.WithPacing(usecase.Pacing{
			ChapterDelay: cfg.ChapterDelay,
			BatchSize:    cfg.BatchSize,
			BatchPause:   cfg.BatchPause,
		}),
		usecase.WithRetention(cfg.HistoryRetention))
	settings := usecase.NewSettings(store, dialog.New(), history)
	// reaplica a pasta de download escolhida pelo usuário e persistida no SQLite
	settings.RestoreDownloadDir()
	// ritmo anti-bloqueio: o salvo na tela de Configurações vence o padrão/env
	settings.SetPacer(downloader)
	// editor "Consertar volumes": lê/edita a pasta em disco (mesmo store), com
	// guard contra corrida com downloads em andamento.
	editor := usecase.NewMangaEditor(store, downloader, history)
	// editor "Consertar da pasta": mesma lógica sobre uma pasta escolhida em
	// qualquer lugar do disco (ex.: obra já movida para um SSD externo).
	folderEditor := usecase.NewFolderEditor(func(root string) usecase.EditStore {
		return storage.New(root)
	}, downloader, history)

	ui := opts.UI
	if ui == nil {
		ui = webui.FS()
	}

	a := &App{cfg: cfg, engine: engine, history: history, sess: sess, gate: gate, bus: bus, version: opts.Version, updates: updates.New(opts.Version), quit: make(chan struct{})}

	// "Resolver numa janela do app": abre o navegador instalado numa janela
	// normal, o usuário passa o desafio e o cookie é lido do próprio navegador
	// (não depende do arquivo de cookies, que o Chrome/Edge no Windows não
	// deixam ler). solveDone é o botão "Pronto" da UI.
	var (
		solving   sync.Mutex
		solveMu   sync.Mutex
		solveDone chan struct{}
	)
	solve := func(ctx context.Context) error {
		if !solving.TryLock() {
			return errors.New("a janela de verificação já está aberta")
		}
		defer solving.Unlock()
		done := make(chan struct{})
		solveMu.Lock()
		solveDone = done
		solveMu.Unlock()
		defer func() {
			solveMu.Lock()
			solveDone = nil
			solveMu.Unlock()
		}()
		got, err := browser.SolveChallenge(ctx, cfg.BrowserBin,
			filepath.Join(cfg.DataDir, "verificacao"),
			"https://"+sakura.Host+"/", sakura.Host, done, 10*time.Minute)
		if err != nil {
			log.Printf("verificação: %v", err)
			return err
		}
		if err := sess.SetManual(ctx, got.Clearance, got.UserAgent); err != nil {
			log.Printf("verificação: o site recusou o cookie (%s): %v", got.UserAgent, err)
			return err
		}
		log.Printf("verificação: sessão ok")
		return nil
	}
	solveFinish := func() {
		solveMu.Lock()
		defer solveMu.Unlock()
		if solveDone != nil {
			close(solveDone)
			solveDone = nil
		}
	}

	server := httpapi.New(httpapi.Deps{
		Solve:        solve,
		SolveFinish:  solveFinish,
		Connectors:   connectors,
		Library:      library,
		Downloads:    downloader,
		Settings:     settings,
		Events:       bus,
		Session:      sess,
		Host:         sakura.Host,
		Gate:         gate,
		Quit:         a.RequestQuit,
		Uninstall:    a.RequestUninstall,
		Updates:      a.Updates,
		Files:        store,
		Editor:       editor,
		FolderEditor: folderEditor,
		Mounts:       history,
		UI:           webui.Handler(ui),
		Version:      opts.Version,
	})

	ln, err := listen(cfg.Addr)
	if err != nil {
		engine.Close()
		history.Close()
		return nil, err
	}
	a.ln = ln
	a.URL = "http://" + browserHost(ln.Addr().String())
	a.srv = &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second}
	writeInstance(cfg.DataDir, a.URL)
	return a, nil
}

// Serve atende até Shutdown. Devolve nil no encerramento normal.
func (a *App) Serve() error {
	log.Printf("meu-manga em %s (downloads -> %s)", a.URL, a.cfg.DownloadDir)
	if err := a.srv.Serve(a.ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Health resume o estado do app para a bolinha da bandeja: OK (Cloudflare
// ok), Pending (verificação do Cloudflare pendente) ou Error (o site bloqueou
// o acesso). text é a frase mostrada no menu e na dica do ícone.
func (a *App) Health(ctx context.Context) (state trayicon.State, text string) {
	if be := a.gate.Blocked(time.Now()); be != nil {
		return trayicon.Error, "Site bloqueou o acesso — aguardando até " + be.RawTime
	}
	if !a.sess.Status(ctx).Valid {
		return trayicon.Pending, "Cloudflare pendente — abra o app para resolver"
	}
	return trayicon.OK, "Rodando — Cloudflare ok"
}

// DataDir é a pasta de dados do app (banco, log, marcador do atalho).
func (a *App) DataDir() string { return a.cfg.DataDir }

// RequestQuit pede o encerramento (botão Encerrar da UI ou da bandeja).
func (a *App) RequestQuit() { a.quitOnce.Do(func() { close(a.quit) }) }

// RequestUninstall pede o encerramento para desinstalar (Configurações ou
// bandeja, depois da confirmação). Quem apaga os arquivos é o cmd, depois do
// Shutdown.
func (a *App) RequestUninstall() {
	a.uninstall.Store(true)
	a.RequestQuit()
}

// UninstallRequested diz se o encerramento pedido é uma desinstalação.
func (a *App) UninstallRequested() bool { return a.uninstall.Load() }

// Version é a versão do app ("dev" fora da release).
func (a *App) Version() string { return a.version }

// Updates diz se saiu versão nova (última release do GitHub, com cache).
func (a *App) Updates(ctx context.Context) updates.Info { return a.updates.Check(ctx) }

// QuitRequested fecha quando alguém pede para encerrar.
func (a *App) QuitRequested() <-chan struct{} { return a.quit }

// Shutdown fecha o servidor, o Chromium headless e o banco. Idempotente.
func (a *App) Shutdown(ctx context.Context) {
	a.stopOnce.Do(func() {
		// avisa as abas abertas (elas se fecham) e encerra os streams SSE,
		// senão o srv.Shutdown espera por eles até o timeout
		ev := domain.EventAppQuit
		if a.UninstallRequested() {
			ev = domain.EventAppUninstall
		}
		a.bus.Publish(domain.Event{Type: ev})
		time.Sleep(300 * time.Millisecond)
		a.bus.Close()
		_ = a.srv.Shutdown(ctx)
		a.engine.Close()
		_ = a.history.Close()
		removeInstance(a.cfg.DataDir, a.URL)
		log.Println("tchau")
	})
}

// listen tenta o endereço configurado; se a porta estiver ocupada por outro
// programa, cai numa porta livre do 127.0.0.1.
func listen(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, nil
	}
	host, _, splitErr := net.SplitHostPort(addr)
	if splitErr != nil || host == "" {
		host = "127.0.0.1"
	}
	log.Printf("porta de %s ocupada (%v) — usando uma porta livre", addr, err)
	return net.Listen("tcp", net.JoinHostPort(host, "0"))
}

// browserHost troca 0.0.0.0/:: por localhost, para abrir no navegador.
func browserHost(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "127.0.0.1" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

// ---- instância única ----

const instanceFile = "instance.json"

type instance struct {
	URL string `json:"url"`
	PID int    `json:"pid"`
}

func writeInstance(dataDir, url string) {
	raw, _ := json.Marshal(instance{URL: url, PID: os.Getpid()})
	_ = os.WriteFile(filepath.Join(dataDir, instanceFile), raw, 0o644)
}

func removeInstance(dataDir, url string) {
	path := filepath.Join(dataDir, instanceFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var in instance
	if json.Unmarshal(raw, &in) == nil && in.URL == url && in.PID == os.Getpid() {
		_ = os.Remove(path)
	}
}

// Running devolve a URL de um Meu Mangá que já está rodando nesta máquina (pela
// porta padrão ou pela última instância registrada), ou "".
func Running(cfg config.Config) string {
	url, _ := RunningVersion(cfg)
	return url
}

// RunningVersion é o Running com a versão da instância aberta (para a versão
// nova assumir o lugar de uma antiga ainda aberta).
func RunningVersion(cfg config.Config) (url, version string) {
	candidates := []string{"http://" + browserHost(cfg.Addr)}
	if raw, err := os.ReadFile(filepath.Join(cfg.DataDir, instanceFile)); err == nil {
		var in instance
		if json.Unmarshal(raw, &in) == nil && in.URL != "" {
			candidates = append(candidates, in.URL)
		}
	}
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	for _, u := range candidates {
		if ok, v := pingMeuManga(client, u); ok {
			return u, v
		}
	}
	return "", ""
}

// StopRunning encerra o Meu Mangá aberto (com esta config), pelo mesmo
// "Encerrar" da interface, e espera ele sair (até wait). Devolve true se havia
// um rodando e ele saiu.
func StopRunning(cfg config.Config, wait time.Duration) bool {
	url := Running(cfg)
	if url == "" {
		return false
	}
	client := &http.Client{Timeout: 3 * time.Second}
	if resp, err := client.Post(url+"/api/quit", "application/json", nil); err == nil {
		resp.Body.Close()
	}
	for deadline := time.Now().Add(wait); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if !isMeuManga(client, url) {
			return true
		}
	}
	return false
}

func isMeuManga(client *http.Client, base string) bool {
	ok, _ := pingMeuManga(client, base)
	return ok
}

func pingMeuManga(client *http.Client, base string) (bool, string) {
	resp, err := client.Get(base + "/api/ping")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	var h struct {
		App     string `json:"app"`
		Version string `json:"version"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&h) != nil {
		return false, ""
	}
	return h.App == "meu-manga", h.Version
}
