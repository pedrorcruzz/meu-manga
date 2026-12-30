package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"meumanga/internal/domain"
)

// ImportStore é o que a importação usa do disco.
type ImportStore interface {
	PageSaver
	PageCount(manga, volume, chapter string) int
	RemoveChapterDir(manga, volume, chapter string) error
}

// BookReader extrai as páginas (em JPEG, em ordem) de um CBZ, ZIP ou PDF.
// skipped conta as páginas de PDF só de texto, que ficam de fora.
type BookReader interface {
	Book(ctx context.Context, r io.Reader, sink domain.PageSink) (skipped int, err error)
}

// ImportRequest diz onde o arquivo entra na biblioteca. Volume vazio = capítulo
// solto.
type ImportRequest struct {
	Title, Volume, Chapter string
}

// ImportResult diz o que entrou.
type ImportResult struct {
	Pages   int `json:"pages"`
	Skipped int `json:"skipped"` // páginas de PDF só de texto
}

// Importer põe um arquivo do próprio usuário na biblioteca, no mesmo formato
// dos downloads.
type Importer struct {
	store ImportStore
	books BookReader
}

// NewImporter builds an Importer.
func NewImporter(store ImportStore, books BookReader) *Importer {
	return &Importer{store: store, books: books}
}

// Import grava as páginas. Nunca sobrescreve um capítulo
// que já existe; se falhar no meio, apaga só o que ele mesmo criou.
func (im *Importer) Import(ctx context.Context, req ImportRequest, r io.Reader) (ImportResult, error) {
	title, chapter := strings.TrimSpace(req.Title), strings.TrimSpace(req.Chapter)
	if strings.Trim(title, ". ") == "" || chapter == "" {
		return ImportResult{}, errors.New("informe o nome da obra e o número do capítulo")
	}
	volume, label := strings.TrimSpace(req.Volume), "Cap "+chapter
	if im.store.PageCount(title, volume, label) > 0 {
		return ImportResult{}, domain.ErrChapterExists
	}
	n := 0
	skipped, err := im.books.Book(ctx, r, func(p domain.Page) error {
		if err := im.store.SavePage(title, volume, label, fmt.Sprintf("%03d.jpg", p.Index), p.Data); err != nil {
			return err
		}
		n++
		return nil
	})
	if err == nil && n == 0 {
		err = domain.ErrNoPages
	}
	if err != nil {
		if n > 0 {
			_ = im.store.RemoveChapterDir(title, volume, label)
		}
		return ImportResult{}, err
	}
	return ImportResult{Pages: n, Skipped: skipped}, nil
}
