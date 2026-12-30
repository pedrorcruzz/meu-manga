// Package catalog é a base dos conectores com lista de obras escolhida à mão: só
// entra obra que o autor (ou a licença) deixa baixar. Cada capítulo é um arquivo.
package catalog

import (
	"context"
	"fmt"
	"io"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"meumanga/internal/domain"
)

// Fetcher abre um arquivo do site em streaming.
type Fetcher interface {
	Open(ctx context.Context, url string) (io.ReadCloser, error)
}

// ReadFunc extrai as páginas do arquivo de um capítulo.
type ReadFunc func(ctx context.Context, r io.Reader, sink domain.PageSink) error

// Work é uma obra do catálogo com seus capítulos.
type Work struct {
	domain.Manga
	Aliases  []string // outros nomes que a busca aceita
	Chapters []domain.Chapter
}

// Source implementa domain.Source sobre uma lista fixa de obras.
type Source struct {
	info  domain.SourceInfo
	works []Work
	fetch Fetcher
	read  ReadFunc
}

// New monta a fonte. O ID de cada capítulo vira "<slug>/<número>".
func New(info domain.SourceInfo, works []Work, fetch Fetcher, read ReadFunc) *Source {
	for i := range works {
		w := &works[i]
		w.Source, w.MangaID = info.ID, w.Slug
		for j := range w.Chapters {
			w.Chapters[j].ID = w.Slug + "/" + w.Chapters[j].Number
		}
	}
	return &Source{info: info, works: works, fetch: fetch, read: read}
}

// Info implementa domain.Source.
func (s *Source) Info() domain.SourceInfo { return s.info }

// Language implementa domain.Source.
func (s *Source) Language(slug string) string {
	if w := s.find(slug); w != nil {
		return w.Language
	}
	return ""
}

// Search implementa domain.Source.
func (s *Source) Search(_ context.Context, query string) ([]domain.Manga, error) {
	var out []domain.Manga
	for _, w := range s.works {
		if Matches(query, append([]string{w.Title, w.Author}, w.Aliases...)...) {
			out = append(out, w.Manga)
		}
	}
	return out, nil
}

// Chapters implementa domain.Source.
func (s *Source) Chapters(_ context.Context, slug string) (domain.ChapterList, error) {
	w := s.find(slug)
	if w == nil {
		return domain.ChapterList{}, domain.ErrNotFound
	}
	return domain.ChapterList{Manga: w.Manga, Chapters: w.Chapters}, nil
}

// DownloadChapter implementa domain.Source. Usa a URL do catálogo, nunca a que
// veio no pedido.
func (s *Source) DownloadChapter(ctx context.Context, ch domain.Chapter, sink domain.PageSink) error {
	slug, _, _ := strings.Cut(ch.ID, "/")
	if w := s.find(slug); w != nil {
		for _, c := range w.Chapters {
			if c.ID != ch.ID {
				continue
			}
			r, err := s.fetch.Open(ctx, c.URL)
			if err != nil {
				return err
			}
			defer r.Close()
			return s.read(ctx, r, sink)
		}
	}
	return fmt.Errorf("capítulo %s: %w", ch.Number, domain.ErrNotFound)
}

func (s *Source) find(slug string) *Work {
	for i := range s.works {
		if s.works[i].Slug == slug {
			return &s.works[i]
		}
	}
	return nil
}

// Matches diz se todas as palavras da busca aparecem em algum dos textos, sem
// ligar para acento, maiúscula ou pontuação. Busca vazia casa com tudo.
func Matches(query string, texts ...string) bool {
	hay := fold(strings.Join(texts, " "))
	for _, word := range strings.Fields(fold(query)) {
		if !strings.Contains(hay, word) {
			return false
		}
	}
	return true
}

// fold deixa só letras e números minúsculos, sem acento.
func fold(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return ' '
	}, norm.NFD.String(s))
}
