package bookfile

import (
	"bufio"
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"

	"meumanga/internal/domain"
)

var (
	reLength = regexp.MustCompile(`/Length (\d+)(\s+\d+\s+R)?`)
	rePages  = regexp.MustCompile(`/Linearized 1/.*?/N (\d+)`)
	reObj    = regexp.MustCompile(`(\d+) 0 obj`)
	rePage   = regexp.MustCompile(`/Type\s*/Page[^s\w]`)
	// a imagem da página: /XObject<</Im0 12 0 R>>
	rePageImage = regexp.MustCompile(`/XObject\s*<<\s*/\w+\s+(\d+)\s+0\s+R\s*>>`)
)

// errPDFChanged: o arquivo do site não tem mais a estrutura esperada.
var errPDFChanged = errors.New("o PDF do site mudou de formato")

// maxDict é o quanto de texto pode haver entre dois streams do PDF.
const maxDict = 16 << 20

// ZippedPDF entrega as páginas ENQUANTO o arquivo baixa: serve para um ZIP com um
// PDF linearizado dentro ("fast web view"), em que cada página é um JPEG. Evita
// guardar centenas de MB antes da 1ª página.
//
// Num PDF assim cada página declara a imagem antes de ela aparecer. Uma imagem
// usada por várias páginas (uma divisória, por exemplo) só vem no fim do arquivo,
// então essas páginas chegam depois das outras: vale o Page.Index.
func (Reader) ZippedPDF(ctx context.Context, r io.Reader, sink domain.PageSink) error {
	in, err := openFirstEntry(bufio.NewReaderSize(ctxReader{ctx, r}, 1<<16))
	if err != nil {
		return err
	}
	pdf := bufio.NewReaderSize(in, 1<<16)
	total, pages, sent := 0, 0, 0
	waiting := map[string][]int{} // objeto da imagem → páginas que a usam
	var cover string              // imagem da 1ª página: a única que pode se repetir depois
	var coverData []byte
	send := func(obj string, data []byte) error {
		for _, nr := range waiting[obj] {
			sent++
			if err := sink(domain.Page{Index: nr, Total: total, Data: data}); err != nil {
				return err
			}
		}
		delete(waiting, obj)
		return nil
	}
	for {
		text, err := nextStream(pdf)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if total == 0 {
			m := rePages.FindSubmatch(text)
			if m == nil {
				return errPDFChanged
			}
			total, _ = strconv.Atoi(string(m[1]))
		}
		objs := bytes.Split(text, []byte("endobj"))
		for _, o := range objs {
			if !rePage.Match(o) {
				continue
			}
			m := rePageImage.FindSubmatch(o)
			if m == nil {
				return errPDFChanged
			}
			pages++
			img := string(m[1])
			waiting[img] = append(waiting[img], pages)
			if cover == "" {
				cover = img
			} else if img == cover {
				if err := send(img, coverData); err != nil {
					return err
				}
			}
		}
		dict := objs[len(objs)-1]
		m := reLength.FindSubmatch(dict)
		if m == nil || len(m[2]) > 0 {
			return errPDFChanged
		}
		size, _ := strconv.ParseInt(string(m[1]), 10, 64)
		id := reObj.FindSubmatch(dict)
		if id == nil || !bytes.Contains(dict, []byte("/Subtype/Image")) || len(waiting[string(id[1])]) == 0 {
			if _, err := io.CopyN(io.Discard, pdf, size); err != nil {
				return truncated(err)
			}
			continue
		}
		if !bytes.Contains(dict, []byte("/Filter/DCTDecode")) || size > maxImage {
			return errPDFChanged
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(pdf, data); err != nil {
			return truncated(err)
		}
		if data, err = toJPEG(data); err != nil {
			return err
		}
		if string(id[1]) == cover {
			coverData = data
		}
		if err := send(string(id[1]), data); err != nil {
			return err
		}
	}
	if sent == 0 {
		return domain.ErrNoPages
	}
	if sent != total {
		return fmt.Errorf("o arquivo veio com %d de %d páginas", sent, total)
	}
	return nil
}

func truncated(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}

// openFirstEntry lê o cabeçalho local do ZIP e devolve o conteúdo do 1º arquivo.
func openFirstEntry(r *bufio.Reader) (io.Reader, error) {
	var h [30]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, truncated(err)
	}
	if !bytes.HasPrefix(h[:], []byte("PK\x03\x04")) {
		return nil, domain.ErrUnsupportedFile
	}
	skip := int(binary.LittleEndian.Uint16(h[26:])) + int(binary.LittleEndian.Uint16(h[28:]))
	if _, err := r.Discard(skip); err != nil {
		return nil, truncated(err)
	}
	if m := binary.LittleEndian.Uint16(h[8:]); m != 8 {
		return nil, fmt.Errorf("compressão %d do ZIP não suportada", m)
	}
	return flate.NewReader(r), nil
}

// nextStream lê até o próximo "stream" do PDF e devolve o texto antes dele (os
// dicionários). io.EOF = o PDF acabou.
func nextStream(r *bufio.Reader) ([]byte, error) {
	var buf []byte
	for {
		c, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		buf = append(buf, c)
		if c != '\n' || len(buf) > maxDict {
			if len(buf) > maxDict {
				return nil, errPDFChanged
			}
			continue
		}
		line := bytes.TrimRight(buf, "\r\n")
		if bytes.HasSuffix(line, []byte("stream")) && !bytes.HasSuffix(line, []byte("endstream")) {
			return buf, nil
		}
	}
}
