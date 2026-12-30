package main

import (
	"fmt"
	"image/color"
	"log"
	"runtime"

	"fyne.io/systray"

	"meumanga/assets"
	"meumanga/internal/infra/trayicon"
)

// Ícones dos itens do menu da bandeja. Os glifos (assets/menu) são pretos:
//   - macOS: vão como "template", e o sistema pinta de acordo com o tema;
//   - Windows: cinza escuro (o menu da bandeja é claro), num .ico de 16+32 px;
//   - Linux: cinza médio, que lê bem em tema claro e escuro.
//
// O de Desinstalar é vermelho em todos, e a bolinha do status tem a cor do
// estado.

var (
	winGlyph   = color.RGBA{0x40, 0x40, 0x40, 0xff}
	linuxGlyph = color.RGBA{0x8a, 0x8a, 0x8a, 0xff}
	dangerRed  = color.RGBA{0xdc, 0x26, 0x26, 0xff}
)

// menuIcon é um ícone pronto para o sistema atual.
type menuIcon struct {
	data     []byte
	template bool // macOS: o sistema escolhe a cor
}

func setMenuIcon(item *systray.MenuItem, ic menuIcon) {
	if len(ic.data) == 0 {
		return
	}
	if ic.template {
		item.SetTemplateIcon(ic.data, ic.data)
		return
	}
	item.SetIcon(ic.data)
}

// glyph é o ícone neutro de um item (open, shortcut, folder, quit…).
func glyph(name string) menuIcon {
	if runtime.GOOS == "darwin" {
		return menuIcon{data: menuPNG(name, 32), template: true}
	}
	c := linuxGlyph
	if runtime.GOOS == "windows" {
		c = winGlyph
	}
	return tinted(name, c)
}

// danger é o ícone vermelho (ação destrutiva).
func danger(name string) menuIcon { return tinted(name, dangerRed) }

func tinted(name string, c color.RGBA) menuIcon {
	sizes := []int{32}
	if runtime.GOOS == "windows" {
		sizes = []int{16, 32}
	}
	var pngs [][]byte
	for _, px := range sizes {
		b, err := trayicon.Recolor(menuPNG(name, px), c)
		if err != nil {
			log.Printf("ícone do menu %s: %v", name, err)
			return menuIcon{}
		}
		pngs = append(pngs, b)
	}
	return platformIcon(pngs...)
}

// appMenuIcon é o ícone do app no cabeçalho do menu (nome + versão).
func appMenuIcon() menuIcon {
	if runtime.GOOS == "windows" {
		return menuIcon{data: assets.IconICO}
	}
	return menuIcon{data: assets.TrayPNG}
}

// setStatusDot pinta a bolinha do status com a cor do estado.
func setStatusDot(item *systray.MenuItem, st trayicon.State) {
	var pngs [][]byte
	sizes := []int{32}
	if runtime.GOOS == "windows" {
		sizes = []int{16, 32}
	}
	for _, px := range sizes {
		b, err := trayicon.Dot(px, st)
		if err != nil {
			return
		}
		pngs = append(pngs, b)
	}
	setMenuIcon(item, platformIcon(pngs...))
}

// platformIcon embala os PNGs no formato do sistema (ICO no Windows).
func platformIcon(pngs ...[]byte) menuIcon {
	if runtime.GOOS != "windows" {
		return menuIcon{data: pngs[len(pngs)-1]}
	}
	ico, err := trayicon.ToICO(pngs...)
	if err != nil {
		return menuIcon{}
	}
	return menuIcon{data: ico}
}

func menuPNG(name string, px int) []byte {
	b, err := assets.Menu.ReadFile(fmt.Sprintf("menu/%s-%d.png", name, px))
	if err != nil {
		log.Printf("ícone do menu %s: %v", name, err)
	}
	return b
}
