// Package peppercarrot é o conector da webcomic Pepper&Carrot, de David Revoy
// (CC BY 4.0), em português e inglês, pelos arquivos-fonte que o site publica.
package peppercarrot

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"meumanga/internal/adapter/catalog"
	"meumanga/internal/domain"
)

const (
	site     = "https://www.peppercarrot.com/"
	sources  = site + "0_sources/"
	id       = "peppercarrot"
	listTTL  = 6 * time.Hour
	maxPages = 200
)

// titlesJSON: títulos traduzidos até a versão atual, para não pedir um arquivo
// por episódio ao site. Episódio novo usa o nome em inglês da lista.
//
//go:embed titles.json
var titlesJSON []byte

// Fetcher baixa um recurso inteiro.
type Fetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type episode struct {
	Name  string   `json:"name"` // "ep01_Potion-of-Flight"
	Pages int      `json:"total_pages"`
	Langs []string `json:"translated_languages"`
}

// Source implementa domain.Source.
type Source struct {
	fetch  Fetcher
	toJPEG func([]byte) ([]byte, error)
	works  []domain.Manga
	titles map[string]map[string]string // código do site → episódio → título

	mu       sync.Mutex
	episodes []episode
	loaded   time.Time
}

// siteLang é o código de cada idioma no site.
var siteLang = map[string]string{domain.LangPT: "pt", domain.LangEN: "en"}

// New builds the connector. toJPEG converte as poucas páginas que são GIF.
func New(fetch Fetcher, toJPEG func([]byte) ([]byte, error)) *Source {
	s := &Source{fetch: fetch, toJPEG: toJPEG}
	_ = json.Unmarshal(titlesJSON, &s.titles)
	work := func(lang, title, synopsis string) domain.Manga {
		code := siteLang[lang]
		return domain.Manga{
			Source: id, MangaID: "pepper-carrot-" + code, Slug: "pepper-carrot-" + code,
			Title: title, Language: lang, Synopsis: synopsis,
			ThumbURL: sources + "ep01_Potion-of-Flight/low-res/Pepper-and-Carrot_by-David-Revoy_E01.jpg",
			URL:      site + code + "/", Status: "Em andamento",
			Demographic: "Fantasia · webcomic", Year: 2014, Author: "David Revoy",
			License: "CC BY 4.0", LicenseURL: "https://creativecommons.org/licenses/by/4.0/",
		}
	}
	s.works = []domain.Manga{
		work(domain.LangPT, "Pepper&Carrot", "A bruxinha Pepper e seu gato Carrot num mundo de magia, poções e confusão."),
		// o título muda para não cair na mesma pasta da edição em português
		work(domain.LangEN, "Pepper&Carrot (EN)", "A bruxinha Pepper e seu gato Carrot num mundo de magia. Edição em inglês."),
	}
	return s
}

// Info implementa domain.Source.
func (s *Source) Info() domain.SourceInfo {
	return domain.SourceInfo{
		ID: id, Name: "Pepper&Carrot",
		Languages:   []string{domain.LangPT, domain.LangEN},
		Description: "A webcomic livre de David Revoy, colorida e em alta resolução.",
		Homepage:    site,
	}
}

// Language implementa domain.Source.
func (s *Source) Language(slug string) string { return s.work(slug).Language }

func (s *Source) work(slug string) domain.Manga {
	for _, w := range s.works {
		if w.Slug == slug {
			return w
		}
	}
	return domain.Manga{}
}

// Search implementa domain.Source.
func (s *Source) Search(_ context.Context, query string) ([]domain.Manga, error) {
	var out []domain.Manga
	for _, w := range s.works {
		if catalog.Matches(query, w.Title, "pepper and carrot", w.Author) {
			out = append(out, w)
		}
	}
	return out, nil
}

// Chapters implementa domain.Source.
func (s *Source) Chapters(ctx context.Context, slug string) (domain.ChapterList, error) {
	w := s.work(slug)
	if w.Slug == "" {
		return domain.ChapterList{}, domain.ErrNotFound
	}
	eps, err := s.list(ctx)
	if err != nil {
		return domain.ChapterList{}, err
	}
	code := siteLang[w.Language]
	out := domain.ChapterList{Manga: w}
	for _, ep := range eps {
		n, name, ok := ep.split()
		if !ok || !slices.Contains(ep.Langs, code) {
			continue
		}
		title := s.titles[code][strconv.Itoa(n)]
		if title == "" {
			title = name
		}
		out.Chapters = append(out.Chapters, domain.Chapter{
			ID: slug + "/" + strconv.Itoa(n), Number: strconv.Itoa(n), Title: title,
			URL: site + code + "/webcomic/" + ep.Name + ".html",
		})
	}
	return out, nil
}

// DownloadChapter implementa domain.Source.
func (s *Source) DownloadChapter(ctx context.Context, ch domain.Chapter, sink domain.PageSink) error {
	slug, num, _ := strings.Cut(ch.ID, "/")
	w := s.work(slug)
	eps, err := s.list(ctx)
	if err != nil {
		return err
	}
	for _, ep := range eps {
		n, _, ok := ep.split()
		if !ok || strconv.Itoa(n) != num || w.Slug == "" {
			continue
		}
		code := siteLang[w.Language]
		for p := 0; p <= ep.Pages; p++ {
			data, err := s.page(ctx, sources+ep.Name+"/hi-res/"+pageFile(code, n, p))
			if err != nil {
				return err
			}
			if err := sink(domain.Page{Index: p + 1, Total: ep.Pages + 1, Data: data}); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("episódio %s: %w", ch.Number, domain.ErrNotFound)
}

// page baixa uma página. Quase todas são JPG; as animadas só existem em GIF (vale
// o primeiro quadro).
func (s *Source) page(ctx context.Context, base string) ([]byte, error) {
	data, err := s.fetch.Get(ctx, base+".jpg")
	if !errors.Is(err, domain.ErrNotFound) {
		return data, err
	}
	if data, err = s.fetch.Get(ctx, base+".gif"); err != nil {
		return nil, err
	}
	return s.toJPEG(data)
}

// pageFile é o nome do arquivo de uma página, sem extensão. A 0 é a capa do
// episódio.
func pageFile(code string, ep, page int) string {
	if page == 0 {
		return fmt.Sprintf("%s_Pepper-and-Carrot_by-David-Revoy_E%02d", code, ep)
	}
	return fmt.Sprintf("%s_Pepper-and-Carrot_by-David-Revoy_E%02dP%02d", code, ep, page)
}

// split separa "ep01_Potion-of-Flight" em número e nome.
func (e episode) split() (n int, name string, ok bool) {
	num, rest, found := strings.Cut(e.Name, "_")
	n, err := strconv.Atoi(strings.TrimPrefix(num, "ep"))
	if !found || err != nil || n < 1 || e.Pages < 1 || e.Pages > maxPages || strings.ContainsAny(rest, "/?#") {
		return 0, "", false
	}
	return n, strings.ReplaceAll(rest, "-", " "), true
}

// list devolve os episódios, com cache. Se o site falhar, usa a última lista.
func (s *Source) list(ctx context.Context) ([]episode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.episodes != nil && time.Since(s.loaded) < listTTL {
		return s.episodes, nil
	}
	raw, err := s.fetch.Get(ctx, sources+"episodes.json")
	var eps []episode
	if err == nil {
		if err = json.Unmarshal(raw, &eps); err == nil && len(eps) == 0 {
			err = errors.New("lista vazia")
		}
	}
	if err != nil {
		if s.episodes != nil {
			return s.episodes, nil
		}
		return nil, fmt.Errorf("lista de episódios do Pepper&Carrot: %w", err)
	}
	s.episodes, s.loaded = eps, time.Now()
	return eps, nil
}
