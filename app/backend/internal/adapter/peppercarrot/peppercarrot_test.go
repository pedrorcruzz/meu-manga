package peppercarrot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"meumanga/internal/domain"
)

type fakeFetch struct {
	list string
	urls []string
}

func (f *fakeFetch) Get(_ context.Context, u string) ([]byte, error) {
	f.urls = append(f.urls, u)
	if strings.HasSuffix(u, "episodes.json") {
		if f.list == "" {
			return nil, errors.New("fora do ar")
		}
		return []byte(f.list), nil
	}
	if strings.HasSuffix(u, "P01.jpg") && strings.Contains(u, "ep01") {
		return nil, domain.ErrNotFound // esta página só existe em GIF
	}
	return []byte(u[len(u)-3:]), nil
}

func asJPEG(b []byte) ([]byte, error) { return append([]byte("convertido:"), b...), nil }

const episodes = `[
 {"name":"ep01_Potion-of-Flight","total_pages":2,"translated_languages":["en","pt"]},
 {"name":"ep40_New-One","total_pages":1,"translated_languages":["en"]},
 {"name":"../mal/ep02_x","total_pages":1,"translated_languages":["en","pt"]},
 {"name":"ep03_a/b","total_pages":1,"translated_languages":["en","pt"]}]`

func TestChaptersPerLanguage(t *testing.T) {
	s, ctx := New(&fakeFetch{list: episodes}, asJPEG), context.Background()
	pt, err := s.Chapters(ctx, "pepper-carrot-pt")
	if err != nil || len(pt.Chapters) != 1 || pt.Chapters[0].Title != "A Poção de Voo" {
		t.Fatalf("PT: %+v %v", pt.Chapters, err)
	}
	en, err := s.Chapters(ctx, "pepper-carrot-en")
	if err != nil || len(en.Chapters) != 2 || en.Chapters[1].Title != "New One" {
		t.Fatalf("EN: %+v %v", en.Chapters, err)
	}
	if _, err := s.Chapters(ctx, "x"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if s.works[0].Title == s.works[1].Title {
		t.Error("mesmo título: os dois idiomas cairiam na mesma pasta")
	}
	for _, w := range s.works {
		if s.Language(w.Slug) != w.Language || w.Author == "" || w.License == "" {
			t.Errorf("obra incompleta: %+v", w)
		}
	}
}

func TestDownload(t *testing.T) {
	f := &fakeFetch{list: episodes}
	s, n := New(f, asJPEG), 0
	err := s.DownloadChapter(context.Background(), domain.Chapter{ID: "pepper-carrot-pt/1"}, func(p domain.Page) error {
		n++
		if p.Index != n || p.Total != 3 {
			t.Errorf("página %d/%d", p.Index, p.Total)
		}
		if want := map[bool]string{true: "convertido:gif", false: "jpg"}[n == 2]; string(p.Data) != want {
			t.Errorf("página %d veio %q", n, p.Data)
		}
		return nil
	})
	if err != nil || n != 3 {
		t.Fatalf("%d páginas, %v", n, err)
	}
	if !strings.HasSuffix(f.urls[1], "/pt_Pepper-and-Carrot_by-David-Revoy_E01.jpg") {
		t.Errorf("a 1ª página devia ser a capa: %s", f.urls[1])
	}
	const want = "https://www.peppercarrot.com/0_sources/ep01_Potion-of-Flight/hi-res/pt_Pepper-and-Carrot_by-David-Revoy_E01P02.jpg"
	if got := f.urls[len(f.urls)-1]; got != want {
		t.Errorf("baixou %s", got)
	}
	for _, id := range []string{"pepper-carrot-pt/99", "nada/1"} {
		if err := s.DownloadChapter(context.Background(), domain.Chapter{ID: id}, nil); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s: %v", id, err)
		}
	}
}

// Site fora do ar: erro na primeira vez, última lista boa depois.
func TestListFallback(t *testing.T) {
	f := &fakeFetch{}
	s, ctx := New(f, asJPEG), context.Background()
	if _, err := s.Chapters(ctx, "pepper-carrot-pt"); err == nil {
		t.Fatal("sem lista devia falhar")
	}
	f.list = episodes
	if _, err := s.Chapters(ctx, "pepper-carrot-pt"); err != nil {
		t.Fatal(err)
	}
	f.list = ""
	s.loaded = s.loaded.Add(-2 * listTTL)
	if l, err := s.Chapters(ctx, "pepper-carrot-pt"); err != nil || len(l.Chapters) != 1 {
		t.Fatalf("não usou a última lista: %v", err)
	}
}
