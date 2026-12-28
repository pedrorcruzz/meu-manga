// Package assets guarda os ícones do app (gerados a partir do favicon.svg do
// frontend): bandeja do sistema, executável do Windows e bundle do macOS.
package assets

import _ "embed"

// TrayPNG é o ícone da bandeja/barra de menu (macOS e Linux).
//
//go:embed tray.png
var TrayPNG []byte

// IconICO é o ícone no formato .ico (bandeja do Windows).
//
//go:embed icon.ico
var IconICO []byte

// IconPNG é o ícone em alta resolução (512 px): base das imagens do instalador.
//
//go:embed icon.png
var IconPNG []byte
