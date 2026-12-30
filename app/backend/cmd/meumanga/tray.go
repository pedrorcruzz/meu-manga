package main

import (
	"context"
	"log"
	"runtime"
	"strings"
	"time"

	"fyne.io/systray"

	"meumanga/assets"
	"meumanga/internal/app"
	"meumanga/internal/infra/opener"
	"meumanga/internal/infra/trayicon"
	"meumanga/internal/infra/updates"
)

// runTray mostra o ícone na bandeja (Windows), barra de menu (macOS) ou área de
// notificação (Linux) e bloqueia até o usuário sair. "Encerrar" da bandeja e da
// UI encerram do mesmo jeito; "Desinstalar" da bandeja e das Configurações
// também.
func runTray(a *app.App, shutdown func()) {
	icons := statusIcons()
	onReady := func() {
		setIcon(icons, trayicon.Pending) // até a 1ª checagem
		systray.SetTooltip("Meu Mangá — " + a.URL)

		// cabeçalho (só leitura): nome + versão e a linha de status com a bolinha
		// cabeçalho clicável: abre a página de versões (Releases); quando sai
		// uma nova, o título avisa
		title := systray.AddMenuItem(versionTitle(a.Version()), "Ver as versões do Meu Mangá")
		setMenuIcon(title, appMenuIcon())
		releaseURL := updates.ReleasesURL
		status := systray.AddMenuItem("Verificando…", "Estado do Meu Mangá")
		status.Disable()
		setStatusDot(status, trayicon.Pending)
		systray.AddSeparator()
		open := systray.AddMenuItem("Abrir Meu Mangá", "Abre o app no navegador")
		setMenuIcon(open, glyph("open"))
		systray.AddSeparator()
		// atalho (Windows): recria se o usuário apagou; se já existe, sobrescreve
		shortcut := &systray.MenuItem{ClickedCh: make(chan struct{})}
		if hasShortcutMenu {
			shortcut = systray.AddMenuItem(shortcutTitle, "Cria (ou refaz) o atalho do Meu Mangá na Área de Trabalho")
			setMenuIcon(shortcut, glyph("shortcut"))
		}
		folder := systray.AddMenuItem("Abrir pasta do app", "Abre a pasta do Meu Mangá (programa, banco e log)")
		setMenuIcon(folder, glyph("folder"))
		systray.AddSeparator()
		remove := systray.AddMenuItem("Desinstalar Meu Mangá…", "Encerra e apaga o Meu Mangá deste computador (os mangás baixados ficam)")
		setMenuIcon(remove, danger("uninstall"))
		quit := systray.AddMenuItem("Encerrar", "Encerra o Meu Mangá")
		setMenuIcon(quit, glyph("quit"))

		// Clique esquerdo segue o padrão de cada sistema:
		//   - Windows/Linux: abre o app direto (o menu fica no botão direito);
		//   - macOS: abre o menu, como todo ícone da barra de menu (HIG da
		//     Apple). Registrar o tapped no Mac jogaria o menu para o direito.
		if runtime.GOOS != "darwin" {
			systray.SetOnTapped(func() { _ = opener.Open(a.URL) })
		}

		// bolinha: verde = ok, amarelo = Cloudflare pendente, vermelho = erro
		go func() {
			last := trayicon.State(-1)
			tick := time.NewTicker(10 * time.Second)
			defer tick.Stop()
			for {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				st, text := a.Health(ctx)
				cancel()
				if st != last {
					setIcon(icons, st)
					setStatusDot(status, st)
					last = st
				}
				status.SetTitle(text)
				if up := checkUpdate(a); up.Available {
					title.SetTitle(versionTitle(a.Version()) + " · nova v" + up.Latest + " disponível")
					title.SetTooltip("Baixar a versão " + up.Latest)
				}
				systray.SetTooltip("Meu Mangá — " + text)
				select {
				case <-tick.C:
				case <-a.QuitRequested():
					return
				}
			}
		}()

		go func() {
			for {
				select {
				case <-title.ClickedCh:
					url := releaseURL
					if up := checkUpdate(a); up.URL != "" {
						url = up.URL
					}
					_ = opener.Open(url)
				case <-open.ClickedCh:
					_ = opener.Open(a.URL)
				case <-shortcut.ClickedCh:
					go func() {
						if err := createDesktopShortcut(a.DataDir()); err != nil {
							log.Printf("atalho: %v", err)
							flash(shortcut, "Não deu para criar o atalho")
							return
						}
						flash(shortcut, "Atalho criado ✓")
					}()
				case <-folder.ClickedCh:
					if err := revealApp(a.DataDir()); err != nil {
						log.Printf("pasta do app: %v", err)
					}
				case <-remove.ClickedCh:
					go confirmUninstall(a)
				case <-quit.ClickedCh:
					a.RequestQuit()
				case <-a.QuitRequested():
					// encerra antes: no macOS o Quit da bandeja termina o processo
					shutdown()
					systray.Quit()
					return
				}
			}
		}()
	}
	systray.Run(onReady, shutdown)
}

const shortcutTitle = "Criar atalho na Área de Trabalho"

// versionTitle é o cabeçalho do menu: "Meu Mangá v0.2.8" (ou "(dev)").
func versionTitle(v string) string {
	if v == "" || v == "dev" {
		return "Meu Mangá (dev)"
	}
	return "Meu Mangá v" + strings.TrimPrefix(v, "v")
}

// confirmUninstall pergunta (diálogo do sistema) e desinstala. Sem diálogo
// disponível, abre as Configurações, que têm o mesmo botão com confirmação.
func confirmUninstall(a *app.App) {
	yes, ok := confirm(uninstallPrompt, "Desinstalar")
	if !ok {
		_ = opener.Open(a.URL + "/configuracoes")
		return
	}
	if yes {
		log.Println("desinstalar: pedido pela bandeja")
		a.RequestUninstall()
	}
}

// flash mostra um retorno rápido no próprio item do menu e volta ao título.
func flash(item *systray.MenuItem, text string) {
	item.SetTitle(text)
	time.Sleep(3 * time.Second)
	item.SetTitle(shortcutTitle)
}

// statusIcons pré-desenha o ícone com a bolinha de cada estado (PNG no
// macOS/Linux, ICO no Windows). Se falhar, cai no ícone sem bolinha.
func statusIcons() map[trayicon.State][]byte {
	out := map[trayicon.State][]byte{}
	for _, st := range []trayicon.State{trayicon.OK, trayicon.Pending, trayicon.Error} {
		b, err := trayicon.WithDot(assets.TrayPNG, st)
		if err == nil && runtime.GOOS == "windows" {
			b, err = trayicon.ToICO(b)
		}
		if err != nil {
			continue
		}
		out[st] = b
	}
	return out
}

func setIcon(icons map[trayicon.State][]byte, st trayicon.State) {
	if b, ok := icons[st]; ok {
		systray.SetIcon(b)
		return
	}
	if runtime.GOOS == "windows" {
		systray.SetIcon(assets.IconICO)
	} else {
		systray.SetIcon(assets.TrayPNG)
	}
}

// checkUpdate consulta a versão nova (quase sempre vem do cache de 6 h).
func checkUpdate(a *app.App) updates.Info {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.Updates(ctx)
}
