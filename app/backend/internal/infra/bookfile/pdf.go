package bookfile

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"meumanga/internal/domain"
)

func init() { api.DisableConfigDir() } // sem isto o pdfcpu cria pasta na home

// errPDFText: o PDF desenha as páginas em vetor/texto; não há imagem a extrair.
var errPDFText = fmt.Errorf("as páginas deste PDF não são imagens (só dá para usar PDF escaneado): %w", domain.ErrNoPages)

// pdfPages extrai a imagem de cada página dos PDFs, na ordem. Página só de texto
// (posfácio, créditos) não tem imagem: fica de fora e entra em skipped.
func pdfPages(ctx context.Context, files []*os.File, sink domain.PageSink) (skipped int, err error) {
	docs := make([]*model.Context, len(files))
	total := 0
	for i, f := range files {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return skipped, err
		}
		conf := model.NewDefaultConfiguration()
		conf.ValidationMode = model.ValidationRelaxed
		conf.Cmd = model.EXTRACTIMAGES
		doc, err := api.ReadValidateAndOptimize(ctx, f, conf, nil)
		if err != nil {
			if ctx.Err() != nil {
				return skipped, ctx.Err()
			}
			return skipped, fmt.Errorf("não deu para abrir o PDF: %w", err)
		}
		docs[i] = doc
		total += doc.PageCount
	}
	if total > maxPages {
		return skipped, errors.New("páginas demais no arquivo")
	}
	n := 0
	for _, doc := range docs {
		for nr := 1; nr <= doc.PageCount; nr++ {
			if err := ctx.Err(); err != nil {
				return skipped, err
			}
			imgs, err := pageImages(ctx, doc, nr)
			if err != nil {
				return skipped, fmt.Errorf("página %d do PDF: %w", nr, err)
			}
			total += len(imgs) - 1
			if len(imgs) == 0 {
				skipped++
			}
			for _, data := range imgs {
				n++
				if err := sink(domain.Page{Index: n, Total: total, Data: data}); err != nil {
					return skipped, err
				}
			}
		}
	}
	if n == 0 {
		return skipped, errPDFText
	}
	return skipped, nil
}

// pageImages devolve as imagens que formam a página: normalmente uma. Máscaras
// e enfeites pequenos ficam de fora; se houver várias grandes (página fatiada),
// todas entram, para não perder conteúdo.
func pageImages(ctx context.Context, doc *model.Context, nr int) ([][]byte, error) {
	found, err := pdfcpu.ExtractPageImages(ctx, doc, nr, false)
	if err != nil {
		return nil, err
	}
	var imgs []model.Image
	largest := 0
	for _, im := range found {
		if im.IsImgMask || im.Thumb || im.Reader == nil {
			continue
		}
		imgs = append(imgs, im)
		largest = max(largest, im.Width*im.Height)
	}
	slices.SortFunc(imgs, func(a, b model.Image) int { return a.ObjNr - b.ObjNr })
	var out [][]byte
	for _, im := range imgs {
		if im.Width*im.Height*5 < largest {
			continue
		}
		data, err := io.ReadAll(im)
		if err != nil {
			return nil, err
		}
		if data, err = toJPEG(data); err != nil {
			return nil, err
		}
		out = append(out, data)
	}
	return out, nil
}
