package usecase

import (
	"context"

	"meumanga/internal/domain"
)

// Sources is the raw registry of site adapters.
type Sources interface {
	Get(id string) (domain.Source, error)
	List() []domain.SourceInfo
}

// SourceRegistry is the registry as the user configured it (*Connectors).
type SourceRegistry interface {
	Sources
	// LanguageEnabled diz se o idioma está ligado no conector.
	LanguageEnabled(source, lang string) bool
}

// Library exposes search and chapter listing across all sources.
type Library struct {
	reg SourceRegistry
}

// NewLibrary builds a Library over the given registry.
func NewLibrary(reg SourceRegistry) *Library {
	return &Library{reg: reg}
}

// Sources lists the available site adapters.
func (l *Library) Sources() []domain.SourceInfo {
	return l.reg.List()
}

// Search runs a query against one source, só com os idiomas ligados. Busca
// vazia devolve o catálogo da fonte.
func (l *Library) Search(ctx context.Context, source, query string) ([]domain.Manga, error) {
	s, err := l.reg.Get(source)
	if err != nil {
		return nil, err
	}
	found, err := s.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Manga, 0, len(found))
	for _, m := range found {
		if l.reg.LanguageEnabled(source, m.Language) {
			out = append(out, m)
		}
	}
	return out, nil
}

// Chapters lists the chapters of a work in one source.
func (l *Library) Chapters(ctx context.Context, source, slug string) (domain.ChapterList, error) {
	s, err := l.reg.Get(source)
	if err != nil {
		return domain.ChapterList{}, err
	}
	if !l.reg.LanguageEnabled(source, s.Language(slug)) {
		return domain.ChapterList{}, domain.ErrLanguageDisabled
	}
	return s.Chapters(ctx, slug)
}
