// Package trayicon desenha a bolinha de status sobre o ícone da bandeja
// (verde = tudo ok, amarelo = Cloudflare pendente, vermelho = erro) e embala o
// resultado em PNG (macOS/Linux) ou ICO (Windows).
package trayicon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

// State é o estado mostrado pela bolinha.
type State int

const (
	OK      State = iota // rodando e Cloudflare ok
	Pending              // verificação do Cloudflare pendente
	Error                // erro (ex.: site bloqueou o acesso)
)

// Color devolve a cor da bolinha de cada estado.
func (s State) Color() color.RGBA {
	switch s {
	case Pending:
		return color.RGBA{0xf5, 0x9e, 0x0b, 0xff} // amber-500
	case Error:
		return color.RGBA{0xef, 0x44, 0x44, 0xff} // red-500
	}
	return color.RGBA{0x22, 0xc5, 0x5e, 0xff} // green-500
}

// WithDot desenha a bolinha no canto inferior direito do PNG base, com um aro
// escuro para destacar em barras claras e escuras. Devolve PNG.
func WithDot(base []byte, s State) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(base))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	img := image.NewRGBA(b)
	draw.Draw(img, b, src, b.Min, draw.Src)

	w := b.Dx()
	r := float64(w) * 0.22    // raio da bolinha
	ring := float64(w) * 0.06 // aro escuro
	cx := float64(b.Max.X) - r - ring
	cy := float64(b.Max.Y) - r - ring
	fill := s.Color()
	edge := color.RGBA{0x0a, 0x0a, 0x0a, 0xff}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d2 := dx*dx + dy*dy
			switch {
			case d2 <= r*r:
				img.SetRGBA(x, y, fill)
			case d2 <= (r+ring)*(r+ring):
				img.SetRGBA(x, y, edge)
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// ToICO embala um ou mais PNGs (tamanhos diferentes do mesmo ícone) num .ico
// (o Windows aceita PNG dentro do ICO desde o Vista e escolhe o tamanho certo).
func ToICO(pngs ...[]byte) ([]byte, error) {
	dim := func(n int) byte {
		if n >= 256 {
			return 0 // 0 = 256 no formato ICO
		}
		return byte(n)
	}
	var out bytes.Buffer
	// ICONDIR: reservado, tipo 1 (ícone), quantidade de imagens
	_ = binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, uint16(len(pngs))})
	offset := 6 + 16*len(pngs)
	for _, p := range pngs {
		cfg, err := png.DecodeConfig(bytes.NewReader(p))
		if err != nil {
			return nil, err
		}
		// ICONDIRENTRY
		out.Write([]byte{dim(cfg.Width), dim(cfg.Height), 0, 0})
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))  // planos
		_ = binary.Write(&out, binary.LittleEndian, uint16(32)) // bits por pixel
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(p)))
		_ = binary.Write(&out, binary.LittleEndian, uint32(offset)) // onde ficam os dados
		offset += len(p)
	}
	for _, p := range pngs {
		out.Write(p)
	}
	return out.Bytes(), nil
}

// Recolor pinta o glifo (ícone preto com transparência) de c, mantendo o alfa.
func Recolor(glyph []byte, c color.RGBA) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(glyph))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	img := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, uint8(a >> 8)})
		}
	}
	return encode(img)
}

// Dot desenha uma bolinha de size px na cor do estado (o status no menu).
func Dot(size int, s State) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	fill := s.Color()
	c := float64(size) / 2
	r := float64(size) * 0.3
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := float64(x)+0.5-c, float64(y)+0.5-c
			// borda suavizada: 1 px de transição
			a := r + 0.5 - math.Sqrt(dx*dx+dy*dy)
			if a <= 0 {
				continue
			}
			if a > 1 {
				a = 1
			}
			img.SetNRGBA(x, y, color.NRGBA{fill.R, fill.G, fill.B, uint8(a * 255)})
		}
	}
	return encode(img)
}

func encode(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
