// Package bookfile extrai as páginas de CBZ, ZIP e PDF, em ordem e em JPEG.
package bookfile

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"meumanga/internal/domain"
	"meumanga/internal/infra/imageconv"

	_ "golang.org/x/image/webp" // CBZ costuma trazer WebP
)

const (
	maxPages = 5000
	maxImage = 128 << 20 // por imagem descompactada (protege de zip-bomba)
	maxPDF   = 4 << 30
)

// Reader lê livros. TempDir guarda o arquivo enquanto ele é aberto.
type Reader struct{ TempDir string }

// Book copia r para um arquivo temporário e entrega as páginas a sink. skipped
// conta as páginas de PDF que são só texto e ficaram de fora.
func (b Reader) Book(ctx context.Context, r io.Reader, sink domain.PageSink) (skipped int, err error) {
	f, err := b.spool(ctx, r, 0)
	if err != nil {
		return 0, err
	}
	defer discard(f)
	head := make([]byte, 1024)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	switch {
	case bytes.HasPrefix(head, []byte("PK")):
		return b.zip(ctx, f, sink)
	case bytes.Contains(head, []byte("%PDF-")):
		return pdfPages(ctx, []*os.File{f}, sink)
	}
	return 0, domain.ErrUnsupportedFile
}

func discard(f *os.File) {
	f.Close()
	os.Remove(f.Name())
}

// spool grava r num temporário. limit 0 = sem limite.
func (b Reader) spool(ctx context.Context, r io.Reader, limit int64) (*os.File, error) {
	f, err := os.CreateTemp(b.TempDir, "manga-*.tmp")
	if err != nil {
		return nil, err
	}
	src := io.Reader(ctxReader{ctx, r})
	if limit > 0 {
		src = io.LimitReader(src, limit+1)
	}
	n, err := io.Copy(f, src)
	if err == nil && limit > 0 && n > limit {
		err = errors.New("arquivo grande demais")
	}
	if err != nil {
		discard(f)
		return nil, err
	}
	return f, nil
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// zip entrega as imagens do ZIP/CBZ em ordem natural; se não houver nenhuma,
// abre os PDFs que estiverem dentro.
func (b Reader) zip(ctx context.Context, f *os.File, sink domain.PageSink) (skipped int, err error) {
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	z, err := zip.NewReader(f, st.Size())
	if err != nil {
		return 0, fmt.Errorf("arquivo ZIP/CBZ corrompido: %w", err)
	}
	var images, pdfs []*zip.File
	for _, e := range z.File {
		base := path.Base(e.Name)
		if e.FileInfo().IsDir() || strings.HasPrefix(base, ".") || strings.HasPrefix(e.Name, "__MACOSX/") {
			continue
		}
		switch strings.ToLower(path.Ext(base)) {
		case ".jpg", ".jpeg", ".png", ".webp", ".gif":
			images = append(images, e)
		case ".pdf":
			pdfs = append(pdfs, e)
		}
	}
	byName := func(a, b *zip.File) int { return naturalCompare(a.Name, b.Name) }
	slices.SortFunc(images, byName)
	slices.SortFunc(pdfs, byName)
	if len(images) > maxPages {
		return 0, errors.New("páginas demais no arquivo")
	}
	for i, e := range images {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		data, err := readEntry(e)
		if err == nil {
			data, err = toJPEG(data)
		}
		if err != nil {
			return 0, fmt.Errorf("página %s: %w", path.Base(e.Name), err)
		}
		if err := sink(domain.Page{Index: i + 1, Total: len(images), Data: data}); err != nil {
			return 0, err
		}
	}
	if len(images) > 0 {
		return 0, nil
	}
	if len(pdfs) == 0 {
		return 0, domain.ErrNoPages
	}
	var files []*os.File
	defer func() {
		for _, f := range files {
			discard(f)
		}
	}()
	for _, e := range pdfs {
		r, err := e.Open()
		if err != nil {
			return 0, err
		}
		t, err := b.spool(ctx, r, maxPDF)
		r.Close()
		if err != nil {
			return 0, err
		}
		files = append(files, t)
	}
	return pdfPages(ctx, files, sink)
}

func readEntry(e *zip.File) ([]byte, error) {
	r, err := e.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxImage+1))
	if err == nil && len(data) > maxImage {
		err = errors.New("imagem grande demais")
	}
	return data, err
}

// toJPEG mantém o JPEG original (sem perder qualidade) e converte o resto.
func toJPEG(data []byte) ([]byte, error) {
	if bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}) {
		return data, nil
	}
	return imageconv.ToJPEG(data)
}

// naturalCompare ordena "p2" antes de "p10", sem diferenciar maiúsculas.
func naturalCompare(a, b string) int {
	x, y := strings.ToLower(a), strings.ToLower(b)
	for x != "" && y != "" {
		if isDigit(x[0]) && isDigit(y[0]) {
			nx, rx := cutNumber(x)
			ny, ry := cutNumber(y)
			if c := cmp.Or(cmp.Compare(len(nx), len(ny)), strings.Compare(nx, ny)); c != 0 {
				return c
			}
			x, y = rx, ry
			continue
		}
		if x[0] != y[0] {
			return cmp.Compare(x[0], y[0])
		}
		x, y = x[1:], y[1:]
	}
	return cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(a, b))
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// cutNumber separa o número do começo (sem zeros à esquerda) do resto.
func cutNumber(s string) (num, rest string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return strings.TrimLeft(s[:i], "0"), s[i:]
}
