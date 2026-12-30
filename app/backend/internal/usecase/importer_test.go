package usecase

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"meumanga/internal/domain"
)

type memStore map[string]int

func (m memStore) SavePage(manga, vol, chap, _ string, _ []byte) error {
	m[manga+"|"+vol+"|"+chap]++
	return nil
}
func (m memStore) PageCount(manga, vol, chap string) int { return m[manga+"|"+vol+"|"+chap] }
func (m memStore) RemoveChapterDir(manga, vol, chap string) error {
	delete(m, manga+"|"+vol+"|"+chap)
	return nil
}

type fakeBook struct {
	pages int
	err   error
}

func (b fakeBook) Book(_ context.Context, _ io.Reader, sink domain.PageSink) (int, error) {
	for i := range b.pages {
		if err := sink(domain.Page{Index: i + 1, Total: b.pages}); err != nil {
			return 0, err
		}
	}
	return 0, b.err
}

func TestImport(t *testing.T) {
	boom := errors.New("boom")
	req := ImportRequest{Title: "Obra", Volume: "001", Chapter: "2"}
	cases := []struct {
		name  string
		req   ImportRequest
		book  fakeBook
		start memStore
		want  int // páginas no capítulo depois
		err   error
	}{
		{"importa", req, fakeBook{3, nil}, memStore{}, 3, nil},
		{"não sobrescreve", req, fakeBook{3, nil}, memStore{"Obra|001|Cap 2": 9}, 9, domain.ErrChapterExists},
		{"falha no meio desfaz", req, fakeBook{2, boom}, memStore{}, 0, boom},
		{"vazio", req, fakeBook{}, memStore{}, 0, domain.ErrNoPages},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewImporter(c.start, c.book).Import(context.Background(), c.req, strings.NewReader(""))
			if !errors.Is(err, c.err) {
				t.Fatalf("erro %v, esperava %v", err, c.err)
			}
			if got := c.start["Obra|001|Cap 2"]; got != c.want {
				t.Fatalf("%d páginas, esperava %d", got, c.want)
			}
		})
	}
	for _, r := range []ImportRequest{{Chapter: "1"}, {Title: "..", Chapter: "1"}, {Title: "Obra"}} {
		if _, err := NewImporter(memStore{}, fakeBook{1, nil}).Import(context.Background(), r, strings.NewReader("")); err == nil {
			t.Errorf("aceitou %+v", r)
		}
	}
}
