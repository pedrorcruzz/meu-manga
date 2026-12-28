// Comando wizardart gera as imagens do instalador do Windows (Inno Setup) a
// partir do ícone do app: a lateral do assistente (boas-vindas/conclusão) e o
// selo do topo das outras páginas, em 100%, 150% e 200% para telas HiDPI.
//
//	go run ./cmd/wizardart <pasta-de-saída>
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"meumanga/assets"
)

// cores do site (neutral-950 + violeta dos destaques)
var (
	bgTop    = color.RGBA{0x1b, 0x12, 0x36, 0xff}
	bgBottom = color.RGBA{0x0a, 0x0a, 0x0a, 0xff}
	glow     = color.RGBA{0x8b, 0x5c, 0xf6, 0xff} // violet-500
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: wizardart <pasta-de-saída>")
		os.Exit(2)
	}
	out := os.Args[1]
	if err := os.MkdirAll(out, 0o755); err != nil {
		fail(err)
	}
	icon, err := png.Decode(bytes.NewReader(assets.IconPNG))
	if err != nil {
		fail(err)
	}
	for _, s := range []struct {
		pct int
		f   float64
	}{{100, 1}, {150, 1.5}, {200, 2}} {
		w, h := int(164*s.f), int(314*s.f)
		save(filepath.Join(out, fmt.Sprintf("wizard-large-%d.bmp", s.pct)), large(icon, w, h))
		n := int(math.Round(55 * s.f))
		save(filepath.Join(out, fmt.Sprintf("wizard-small-%d.bmp", s.pct)), small(icon, n))
	}
}

// large: gradiente escuro → violeta, grade sutil (como a home do site), brilho
// violeta e o ícone no terço de cima.
func large(icon image.Image, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)*0.36
	grid := float64(w) / 10
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			c := mix(bgTop, bgBottom, t)
			// grade
			if math.Mod(float64(x), grid) < 1 || math.Mod(float64(y), grid) < 1 {
				c = mix(c, color.RGBA{0xff, 0xff, 0xff, 0xff}, 0.035)
			}
			// brilho radial atrás do ícone
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / (float64(w) * 0.75)
			if d < 1 {
				c = mix(c, glow, 0.38*(1-d)*(1-d))
			}
			img.SetRGBA(x, y, c)
		}
	}
	size := int(float64(w) * 0.56)
	r := image.Rect(int(cx)-size/2, int(cy)-size/2, int(cx)+size/2, int(cy)+size/2)
	draw.CatmullRom.Scale(img, r, icon, icon.Bounds(), draw.Over, nil)

	// nome em mono bold espaçado (como o título da home) + subtítulo
	k := float64(w) / 164
	text(img, gomonobold.TTF, "MEU MANGÁ", 15*k, 2.2*k, int(float64(h)*0.62), color.RGBA{0xf4, 0xf4, 0xf5, 0xff})
	text(img, gomono.TTF, "busque · baixe · monte", 7.2*k, 0.4*k, int(float64(h)*0.62+18*k), color.RGBA{0xa1, 0xa1, 0xaa, 0xff})
	text(img, gomono.TTF, "volumes", 7.2*k, 0.4*k, int(float64(h)*0.62+29*k), color.RGBA{0xa1, 0xa1, 0xaa, 0xff})
	return img
}

// text escreve s centralizado na linha de base y, com espaçamento extra entre
// as letras (tracking).
func text(img *image.RGBA, ttf []byte, s string, size, tracking float64, y int, c color.RGBA) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		fail(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		fail(err)
	}
	defer face.Close()
	runes := []rune(s)
	tr := fixed.Int26_6(tracking * 64)
	width := fixed.Int26_6(0)
	for i, r := range runes {
		a, _ := face.GlyphAdvance(r)
		width += a
		if i < len(runes)-1 {
			width += tr
		}
	}
	d := &font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face}
	d.Dot = fixed.Point26_6{X: (fixed.I(img.Bounds().Dx()) - width) / 2, Y: fixed.I(y)}
	for _, r := range runes {
		d.DrawString(string(r))
		d.Dot.X += tr
	}
}

// small: o ícone ocupando o quadrado, sobre o fundo branco do cabeçalho.
func small(icon image.Image, n int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	pad := n / 12
	draw.CatmullRom.Scale(img, image.Rect(pad, pad, n-pad, n-pad), icon, icon.Bounds(), draw.Over, nil)
	return img
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 0xff}
}

func save(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := bmp.Encode(f, img); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "wizardart:", err)
	os.Exit(1)
}
