package domain

import "context"

// SourceInfo identifies a site adapter.
type SourceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Languages são os idiomas que o conector traz (LangPT, LangEN).
	Languages   []string `json:"languages"`
	Description string   `json:"description"`
	Homepage    string   `json:"homepage"`
}

// Idiomas das obras (BCP 47).
const (
	LangPT = "pt-BR"
	LangEN = "en"
)

// PageSink receives each downloaded page as its bytes arrive. Page.Index é a
// posição: uma página pode chegar depois das seguintes.
// Retorna erro para abortar o download do capítulo.
type PageSink func(page Page) error

// Source is the contract every site adapter implements. The registry holds
// many sources and normalizes their output to these domain types.
type Source interface {
	Info() SourceInfo

	// Language devolve o idioma da obra ("" = obra desconhecida).
	Language(slug string) string

	// Search finds works by free-text query. Busca vazia devolve o catálogo.
	Search(ctx context.Context, query string) ([]Manga, error)

	// Chapters lists all chapters of a work identified by its slug.
	Chapters(ctx context.Context, slug string) (ChapterList, error)

	// DownloadChapter streams every page of a chapter to sink.
	DownloadChapter(ctx context.Context, ch Chapter, sink PageSink) error
}
