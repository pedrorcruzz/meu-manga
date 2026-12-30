package bookfile

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"

	"meumanga/internal/domain"
)

// pic desenha uma imagem w×10: a largura identifica a página nos testes.
func pic(t *testing.T, w int, asPNG bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, 10))
	img.Set(0, 0, color.White)
	var b bytes.Buffer
	var err error
	if asPNG {
		err = png.Encode(&b, img)
	} else {
		err = jpeg.Encode(&b, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type entry struct {
	name string
	data []byte
}

func zipOf(t *testing.T, es ...entry) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, e := range es {
		w, err := z.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(e.data)
	}
	z.Close()
	return b.Bytes()
}

func pdfOf(t *testing.T, imgs ...[]byte) []byte {
	t.Helper()
	var rs []io.Reader
	for _, i := range imgs {
		rs = append(rs, bytes.NewReader(i))
	}
	var b bytes.Buffer
	if err := api.ImportImages(context.Background(), nil, &b, rs, nil, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// widths junta a largura de cada página (todas têm que ser JPEG, numeradas).
func widths(t *testing.T, got *[]int) domain.PageSink {
	return func(p domain.Page) error {
		c, err := jpeg.DecodeConfig(bytes.NewReader(p.Data))
		if err != nil {
			t.Fatalf("página %d não é JPEG: %v", p.Index, err)
		}
		*got = append(*got, c.Width)
		if p.Index != len(*got) || p.Total < p.Index {
			t.Fatalf("numeração errada: %d/%d", p.Index, p.Total)
		}
		return nil
	}
}

func TestBook(t *testing.T) {
	p := func(w int) []byte { return pic(t, w, false) }
	cases := []struct {
		name string
		file []byte
		want []int
		err  error
	}{
		{"cbz em ordem natural, com PNG e lixo", zipOf(t,
			entry{"x/p10.jpg", p(30)}, entry{"x/p2.png", pic(t, 20, true)}, entry{"x/P1.jpg", p(10)},
			entry{"__MACOSX/x/._p1.jpg", []byte("x")}, entry{"x/info.txt", []byte("x")}), []int{10, 20, 30}, nil},
		{"pdf", pdfOf(t, p(11), p(22), p(33)), []int{11, 22, 33}, nil},
		{"zip com pdfs", zipOf(t, entry{"b2.pdf", pdfOf(t, p(40))}, entry{"b1.pdf", pdfOf(t, p(50), p(60))}), []int{50, 60, 40}, nil},
		{"zip sem páginas", zipOf(t, entry{"a.txt", nil}), nil, domain.ErrNoPages},
		{"outro formato", []byte("Rar!..."), nil, domain.ErrUnsupportedFile},
		{"vazio", nil, nil, domain.ErrUnsupportedFile},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			var got []int
			_, err := Reader{TempDir: dir}.Book(context.Background(), bytes.NewReader(c.file), widths(t, &got))
			if !errors.Is(err, c.err) || !slices.Equal(got, c.want) {
				t.Fatalf("veio %v, %v; esperava %v, %v", got, err, c.want, c.err)
			}
			if left, _ := os.ReadDir(dir); len(left) > 0 {
				t.Fatalf("sobrou temporário: %v", left)
			}
		})
	}
}

// Página sem imagem (posfácio em texto) fica de fora, contada; se nenhuma tiver, é erro.
func TestPDFTextPages(t *testing.T) {
	insertBlank := func(pdf []byte) []byte {
		var b bytes.Buffer
		if err := api.InsertPages(context.Background(), bytes.NewReader(pdf), &b, []string{"1"}, false, nil, nil); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	mixed := insertBlank(pdfOf(t, pic(t, 11, false), pic(t, 22, false)))
	var got []int
	skipped, err := Reader{TempDir: t.TempDir()}.Book(context.Background(), bytes.NewReader(mixed), widths(t, &got))
	if err != nil || skipped != 1 || !slices.Equal(got, []int{11, 22}) {
		t.Fatalf("veio %v, %d puladas, %v", got, skipped, err)
	}
	var blank bytes.Buffer
	if err := api.RemovePages(context.Background(), bytes.NewReader(insertBlank(pdfOf(t, pic(t, 11, false)))), &blank, []string{"1"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := (Reader{TempDir: t.TempDir()}).Book(context.Background(), &blank, func(domain.Page) error { return nil }); !errors.Is(err, domain.ErrNoPages) {
		t.Fatalf("PDF só de texto: %v", err)
	}
}

func TestBookCorrupted(t *testing.T) {
	good := zipOf(t, entry{"1.jpg", pic(t, 9, false)})
	for name, f := range map[string][]byte{"zip cortado": good[:len(good)/2], "pdf quebrado": []byte("%PDF-1.7\nnada")} {
		if _, err := (Reader{TempDir: t.TempDir()}).Book(context.Background(), bytes.NewReader(f), func(domain.Page) error { return nil }); err == nil {
			t.Errorf("%s: aceitou", name)
		}
	}
}

// linearized imita o arquivo do site: ZIP com um PDF cujas páginas são JPEGs.
// use diz a imagem de cada página; a usada por mais de uma vem no fim.
func linearized(t *testing.T, declared int, use []int, imgs ...[]byte) []byte {
	t.Helper()
	var pdf bytes.Buffer
	fmt.Fprintf(&pdf, "%%PDF-1.6\r9 0 obj\r<</Linearized 1/L 1/O 2/N %d/T 3>>\rendobj\r", declared)
	image := func(i int) {
		fmt.Fprintf(&pdf, "%d 0 obj\r<</Filter/DCTDecode/Length %d/Subtype/Image>>stream\r\n%s\r\nendstream\rendobj\r", i+10, len(imgs[i]), imgs[i])
	}
	uses := map[int]int{}
	for _, i := range use {
		uses[i]++
	}
	for n, i := range use {
		fmt.Fprintf(&pdf, "%d 0 obj\r<</Contents 7 0 R/Resources<</XObject<</Im0 %d 0 R>>>>/Type/Page>>\rendobj\r", 100+n, i+10)
		pdf.WriteString("7 0 obj\r<</Length 9/Subtype/XML>>stream\r\nstream\nxx\r\nendstream\rendobj\r")
		if uses[i] == 1 || n == 0 {
			image(i)
		}
	}
	for i := range imgs {
		if uses[i] > 1 && i != use[0] {
			image(i)
		}
	}
	pdf.WriteString("1 0 obj\r<</Type/Pages/Count 2>>\rendobj\rstartxref\r\n0\r\n%%EOF\r\n")
	h := make([]byte, 30)
	copy(h, "PK\x03\x04")
	binary.LittleEndian.PutUint16(h[8:], 8)
	binary.LittleEndian.PutUint16(h[26:], 5)
	out := bytes.NewBuffer(append(h, "a.pdf"...))
	w, _ := flate.NewWriter(out, -1)
	_, _ = w.Write(pdf.Bytes())
	w.Close()
	out.WriteString("diretório central do zip")
	return out.Bytes()
}

func TestZippedPDF(t *testing.T) {
	a, b, c := pic(t, 12, false), pic(t, 24, false), pic(t, 36, false)
	run := func(f []byte) (map[int]int, error) {
		got := map[int]int{} // página → largura
		err := Reader{}.ZippedPDF(context.Background(), bytes.NewReader(f), func(p domain.Page) error {
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(p.Data))
			got[p.Index] = cfg.Width
			return err
		})
		return got, err
	}
	// a imagem 1 é uma divisória repetida; a 0 (capa) volta na última página
	got, err := run(linearized(t, 5, []int{0, 1, 2, 1, 0}, a, b, c))
	if want := map[int]int{1: 12, 2: 24, 3: 36, 4: 24, 5: 12}; err != nil || !maps.Equal(got, want) {
		t.Fatalf("veio %v, %v", got, err)
	}
	if _, err := run(linearized(t, 3, []int{0, 1}, a, b)); err == nil {
		t.Error("aceitou arquivo com página faltando")
	}
	full := linearized(t, 2, []int{0, 1}, a, b)
	if _, err := run(full[:len(full)/2]); err == nil {
		t.Error("aceitou arquivo cortado")
	}
	if _, err := run([]byte("<html>manutenção do site, volte mais tarde</html>")); !errors.Is(err, domain.ErrUnsupportedFile) {
		t.Errorf("página HTML no lugar do arquivo: %v", err)
	}
}
