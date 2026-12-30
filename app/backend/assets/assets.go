// Package assets guarda os ícones do app (gerados a partir do favicon.svg do
// frontend): bandeja do sistema, executável do Windows e bundle do macOS.
package assets

import "embed"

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

// Menu guarda os ícones dos itens do menu da bandeja (menu/<nome>-16.png e
// -32.png): glifos Lucide pretos com transparência, gerados por
// scripts/tray-icons.mjs. A bandeja recolore por sistema.
//
//go:embed menu/*.png
var Menu embed.FS
