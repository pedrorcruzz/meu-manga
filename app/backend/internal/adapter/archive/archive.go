// Package archive é o conector do Internet Archive. NÃO é uma busca aberta: lá há
// muita obra comercial marcada como "livre" sem ser. Só entra aqui obra com a
// licença conferida, uma a uma.
package archive

import (
	"context"
	"io"
	"net/url"

	"meumanga/internal/adapter/catalog"
	"meumanga/internal/domain"
)

const site = "https://archive.org/"

// BookReader extrai as páginas de um CBZ ou PDF.
type BookReader interface {
	Book(ctx context.Context, r io.Reader, sink domain.PageSink) (skipped int, err error)
}

func file(item, name string) string { return site + "download/" + item + "/" + url.PathEscape(name) }

// New builds the connector.
func New(fetch catalog.Fetcher, books BookReader) *catalog.Source {
	return catalog.New(domain.SourceInfo{
		ID: "archive", Name: "Internet Archive (seleção)",
		Languages:   []string{domain.LangPT, domain.LangEN},
		Description: "Obras com licença Creative Commons, conferidas uma a uma.",
		Homepage:    site,
	}, []catalog.Work{ubunchu(), aturaCamuira()}, fetch, func(ctx context.Context, r io.Reader, sink domain.PageSink) error {
		_, err := books.Book(ctx, r, sink)
		return err
	})
}

func ubunchu() catalog.Work {
	const item = "manga_Ubunchu"
	w := catalog.Work{
		Manga: domain.Manga{
			Slug: "ubunchu", Title: "Ubunchu!",
			ThumbURL: site + "services/img/" + item, URL: site + "details/" + item,
			Demographic: "Comédia escolar", Year: 2008,
			Language: domain.LangEN, Author: "Hiroshi Seo",
			License: "CC BY-NC", LicenseURL: "https://seotch.wordpress.com/ubunchu/",
			Synopsis: "O clube de informática da escola descobre o Ubuntu, e a guerra dos sistemas começa.",
		},
		Aliases: []string{"うぶんちゅ", "Ubuntu", "Linux"},
	}
	for _, n := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		w.Chapters = append(w.Chapters, domain.Chapter{
			Number: n, Title: "Capítulo " + n, URL: file(item, "Ubunchu! v01 c0"+n+".cbz"),
		})
	}
	return w
}

func aturaCamuira() catalog.Work {
	const part = "atura-camuira-a-olho-da-morte-"
	return catalog.Work{
		Manga: domain.Manga{
			Slug: "atura-camuira", Title: "Aturá Camuirá: A Olho da Morte",
			ThumbURL:    site + "services/img/atura-camuira-vers2-2025-cap1-e-2",
			URL:         site + "details/atura-camuira-vers2-2025-cap1-e-2",
			Demographic: "Terror · HQ brasileira", Year: 2022,
			Language: domain.LangPT, Author: "Evaristo Ramos",
			License: "CC BY-NC-ND 4.0", LicenseURL: "https://creativecommons.org/licenses/by-nc-nd/4.0/",
			Synopsis: "Num Brasil distópico e teocrático, um jovem pajé busca algo que está com Célia. Contém violência.",
		},
		Aliases: []string{"quadrinho", "HQ"},
		Chapters: []domain.Chapter{
			{Number: "1", Title: "Partes 1 e 2 (versão 2025)", URL: file("atura-camuira-vers2-2025-cap1-e-2", "atura-camuira-vers2-2025-cap1-e-2.pdf")},
			{Number: "3", Title: "Parte 3 (sem o posfácio em texto)", URL: file(part+"parte-03", "Atura Camuira A Olho da Morte parte 03.pdf")},
			{Number: "4", Title: "Parte 4 (sem o posfácio em texto)", URL: file(part+"parte-04", "Atura Camuira A Olho da Morte parte 04.pdf")},
			{Number: "5", Title: "Parte 5", URL: file(part+"parte-05", "Atura Camuira A Olho da Morte parte 05.pdf")},
		},
	}
}
