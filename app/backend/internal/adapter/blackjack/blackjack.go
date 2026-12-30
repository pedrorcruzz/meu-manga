// Package blackjack é o conector do site oficial de Shuho Sato, que libera de
// graça os 13 volumes de "Give My Regards to Black Jack" para copiar e
// redistribuir. Condição do autor: manter título e nome como estão.
package blackjack

import (
	"context"
	"fmt"
	"io"

	"meumanga/internal/adapter/catalog"
	"meumanga/internal/domain"
)

const (
	site = "https://densho810.com/free/"
	slug = "give-my-regards-to-black-jack"
)

// sizesMB são os tamanhos dos 13 volumes no site.
var sizesMB = [...]int{404, 382, 390, 452, 434, 391, 409, 454, 481, 440, 392, 404, 361}

// PDFStreamer extrai as páginas de um ZIP com PDF enquanto ele baixa.
type PDFStreamer interface {
	ZippedPDF(ctx context.Context, r io.Reader, sink domain.PageSink) error
}

// New builds the connector.
func New(fetch catalog.Fetcher, pdf PDFStreamer) *catalog.Source {
	vols := make([]domain.Chapter, len(sizesMB))
	for i, mb := range sizesMB {
		n := i + 1
		vols[i] = domain.Chapter{
			Number: fmt.Sprint(n),
			Title:  fmt.Sprintf("Volume %d completo", n),
			Volume: fmt.Sprintf("Volume %d", n),
			URL:    fmt.Sprintf("%sdl/enbj%03d.zip", site, n),
			SizeMB: mb,
		}
	}
	return catalog.New(domain.SourceInfo{
		ID: "blackjack", Name: "Shuho Sato (site oficial)",
		Languages:   []string{domain.LangEN},
		Description: "O mangá médico “Give My Regards to Black Jack”, completo em 13 volumes, liberado pelo próprio autor.",
		Homepage:    site,
	}, []catalog.Work{{
		Manga: domain.Manga{
			Slug: slug, Title: "Give My Regards to Black Jack",
			ThumbURL: site + "img/img-free-0.png", URL: site,
			Status: "Completo", Demographic: "Seinen", Year: 2002,
			Language: domain.LangEN, Author: "SHUHO SATO",
			License: "Uso livre (termos do autor)", LicenseURL: site,
			Synopsis: "Um médico recém-formado encara a realidade dura dos hospitais japoneses.",
		},
		Aliases:  []string{"Say Hello to Black Jack", "Black Jack ni Yoroshiku", "ブラックジャックによろしく", "佐藤秀峰"},
		Chapters: vols,
	}}, fetch, pdf.ZippedPDF)
}
