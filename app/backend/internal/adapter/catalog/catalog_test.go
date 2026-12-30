package catalog_test

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"testing"

	"meumanga/internal/adapter/archive"
	"meumanga/internal/adapter/blackjack"
	"meumanga/internal/adapter/catalog"
	"meumanga/internal/domain"
)

type fakeFetch struct{ urls []string }

func (f *fakeFetch) Open(_ context.Context, u string) (io.ReadCloser, error) {
	f.urls = append(f.urls, u)
	return io.NopCloser(strings.NewReader("x")), nil
}

type fakeBooks struct{}

func (fakeBooks) ZippedPDF(_ context.Context, _ io.Reader, sink domain.PageSink) error {
	return sink(domain.Page{Index: 1, Total: 1})
}
func (b fakeBooks) Book(ctx context.Context, r io.Reader, sink domain.PageSink) (int, error) {
	return 0, b.ZippedPDF(ctx, r, sink)
}

// Vale para todo conector de catálogo: metadados completos (as licenças pedem
// crédito), capítulos únicos e download pela URL do próprio catálogo.
func TestCatalogs(t *testing.T) {
	ctx := context.Background()
	fetch := &fakeFetch{}
	for _, s := range []*catalog.Source{blackjack.New(fetch, fakeBooks{}), archive.New(fetch, fakeBooks{})} {
		info := s.Info()
		works, err := s.Search(ctx, "")
		if err != nil || len(works) == 0 {
			t.Fatalf("%s: catálogo vazio: %v", info.ID, err)
		}
		langs := map[string]bool{}
		for _, w := range works {
			langs[w.Language] = true
			if w.Source != info.ID || w.Author == "" || w.License == "" || w.LicenseURL == "" || w.ThumbURL == "" || w.Synopsis == "" {
				t.Errorf("%s: metadados incompletos: %+v", info.ID, w)
			}
			if s.Language(w.Slug) != w.Language {
				t.Errorf("%s: Language não bate", w.Slug)
			}
			list, err := s.Chapters(ctx, w.Slug)
			if err != nil || len(list.Chapters) == 0 {
				t.Fatalf("%s sem capítulos: %v", w.Slug, err)
			}
			seen := map[string]bool{}
			for _, ch := range list.Chapters {
				if u, err := url.Parse(ch.URL); err != nil || u.Scheme != "https" || seen[ch.ID] {
					t.Errorf("capítulo inválido ou repetido: %+v", ch)
				}
				seen[ch.ID] = true
				want := ch.URL
				ch.URL = "http://127.0.0.1/malicioso"
				n := 0
				if err := s.DownloadChapter(ctx, ch, func(domain.Page) error { n++; return nil }); err != nil || n != 1 {
					t.Errorf("%s: %d páginas, %v", ch.ID, n, err)
				}
				if got := fetch.urls[len(fetch.urls)-1]; got != want {
					t.Errorf("baixou de %s, esperava %s", got, want)
				}
			}
		}
		if len(langs) != len(info.Languages) {
			t.Errorf("%s anuncia %v, mas traz %v", info.ID, info.Languages, langs)
		}
		if _, err := s.Chapters(ctx, "nada"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("obra inexistente: %v", err)
		}
		if err := s.DownloadChapter(ctx, domain.Chapter{ID: "nada/1"}, nil); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("capítulo inexistente: %v", err)
		}
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		q    string
		want bool
	}{{"", true}, {"atura", true}, {"ATURÁ morte", true}, {"olho evaristo", true}, {"ubunchu", false}, {"atura xyz", false}} {
		if got := catalog.Matches(c.q, "Aturá Camuirá: A Olho da Morte", "Evaristo Ramos"); got != c.want {
			t.Errorf("Matches(%q) = %v", c.q, got)
		}
	}
}
