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

// ToICO embala um PNG num .ico de uma imagem (o Windows aceita PNG dentro do
// ICO desde o Vista).
func ToICO(pngData []byte) ([]byte, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return nil, err
	}
	dim := func(n int) byte {
		if n >= 256 {
			return 0 // 0 = 256 no formato ICO
		}
		return byte(n)
	}
	var out bytes.Buffer
	// ICONDIR: reservado, tipo 1 (ícone), 1 imagem
	_ = binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, 1})
	// ICONDIRENTRY
	out.Write([]byte{dim(cfg.Width), dim(cfg.Height), 0, 0})
	_ = binary.Write(&out, binary.LittleEndian, uint16(1))  // planos
	_ = binary.Write(&out, binary.LittleEndian, uint16(32)) // bits por pixel
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(pngData)))
	_ = binary.Write(&out, binary.LittleEndian, uint32(6+16)) // offset dos dados
	out.Write(pngData)
	return out.Bytes(), nil
}
