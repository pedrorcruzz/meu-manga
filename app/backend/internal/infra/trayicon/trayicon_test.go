package trayicon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func basePNG(t *testing.T) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestWithDotPaintsStateColor(t *testing.T) {
	for _, s := range []State{OK, Pending, Error} {
		out, err := WithDot(basePNG(t), s)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		// centro da bolinha (canto inferior direito)
		r := 64 * 0.22
		c := int(64 - r - 64*0.06)
		got := color.RGBAModel.Convert(img.At(c, c)).(color.RGBA)
		if got != s.Color() {
			t.Errorf("estado %d: cor %v, esperava %v", s, got, s.Color())
		}
		// canto superior esquerdo intacto (transparente)
		if _, _, _, a := img.At(2, 2).RGBA(); a != 0 {
			t.Errorf("estado %d: pintou fora da bolinha", s)
		}
	}
}

func TestToICO(t *testing.T) {
	p := basePNG(t)
	ico, err := ToICO(p)
	if err != nil {
		t.Fatal(err)
	}
	var hdr [3]uint16
	_ = binary.Read(bytes.NewReader(ico[:6]), binary.LittleEndian, &hdr)
	if hdr != [3]uint16{0, 1, 1} || ico[6] != 64 || ico[7] != 64 {
		t.Fatalf("cabeçalho ICO inválido: %v %d %d", hdr, ico[6], ico[7])
	}
	if !bytes.Equal(ico[22:], p) {
		t.Fatal("PNG não embutido no ICO")
	}
	if _, err := ToICO([]byte("lixo")); err == nil {
		t.Fatal("aceitou PNG inválido")
	}
	if _, err := WithDot([]byte("lixo"), OK); err == nil {
		t.Fatal("aceitou PNG inválido")
	}
}
