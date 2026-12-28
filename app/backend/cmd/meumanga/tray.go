package main

import (
	"runtime"

	"fyne.io/systray"

	"meumanga/assets"
	"meumanga/internal/app"
	"meumanga/internal/infra/opener"
)

// runTray mostra o ícone na bandeja (Windows), barra de menu (macOS) ou área de
// notificação (Linux) e bloqueia até o usuário sair. "Sair" e o botão Encerrar
// da UI encerram do mesmo jeito.
func runTray(a *app.App, shutdown func()) {
	onReady := func() {
		if runtime.GOOS == "windows" {
			systray.SetIcon(assets.IconICO)
		} else {
			systray.SetIcon(assets.TrayPNG)
		}
		systray.SetTooltip("Meu Mangá — " + a.URL)

		open := systray.AddMenuItem("Abrir Meu Mangá", "Abre o app no navegador")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Sair", "Encerra o Meu Mangá")

		// Clique esquerdo segue o padrão de cada sistema:
		//   - Windows/Linux: abre o app direto (o menu fica no botão direito);
		//   - macOS: abre o menu, como todo ícone da barra de menu (HIG da
		//     Apple). Registrar o tapped no Mac jogaria o menu para o direito.
		if runtime.GOOS != "darwin" {
			systray.SetOnTapped(func() { _ = opener.Open(a.URL) })
		}

		go func() {
			for {
				select {
				case <-open.ClickedCh:
					_ = opener.Open(a.URL)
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
