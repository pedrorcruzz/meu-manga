package main

import (
	"context"
	"log"
	"runtime"
	"time"

	"fyne.io/systray"

	"meumanga/assets"
	"meumanga/internal/app"
	"meumanga/internal/infra/opener"
	"meumanga/internal/infra/trayicon"
)

// runTray mostra o ícone na bandeja (Windows), barra de menu (macOS) ou área de
// notificação (Linux) e bloqueia até o usuário sair. "Sair" e o botão Encerrar
// da UI encerram do mesmo jeito.
func runTray(a *app.App, shutdown func()) {
	icons := statusIcons()
	onReady := func() {
		setIcon(icons, trayicon.Pending) // até a 1ª checagem
		systray.SetTooltip("Meu Mangá — " + a.URL)

		// linha de status (só leitura) no topo do menu, junto com a bolinha
		status := systray.AddMenuItem("Verificando…", "Estado do Meu Mangá")
		status.Disable()
		systray.AddSeparator()
		open := systray.AddMenuItem("Abrir Meu Mangá", "Abre o app no navegador")
		systray.AddSeparator()
		// atalho (Windows): recria se o usuário apagou; se já existe, sobrescreve
		shortcut := &systray.MenuItem{ClickedCh: make(chan struct{})}
		if hasShortcutMenu {
			shortcut = systray.AddMenuItem(shortcutTitle, "Cria (ou refaz) o atalho do Meu Mangá na Área de Trabalho")
		}
		folder := systray.AddMenuItem("Abrir pasta do app", "Abre a pasta do Meu Mangá (programa, banco e log)")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Sair", "Encerra o Meu Mangá")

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
					last = st
				}
				status.SetTitle(text)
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
