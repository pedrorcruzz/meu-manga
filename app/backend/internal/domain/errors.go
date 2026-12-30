package domain

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrSourceNotFound is returned when a source id is unknown to the registry.
	ErrSourceNotFound = errors.New("este conector não existe mais nesta versão")
	// ErrSourceDisabled: o usuário desativou este conector nas Configurações.
	ErrSourceDisabled = errors.New("conector desativado nas Configurações")
	// ErrJobNotFound is returned when a job id is unknown.
	ErrJobNotFound = errors.New("job not found")
	// ErrLanguageDisabled: o idioma da obra está desligado neste conector.
	ErrLanguageDisabled = errors.New("idioma desativado para este conector nas Configurações")
	// ErrLastLanguage: um conector ligado precisa de pelo menos um idioma.
	ErrLastLanguage = errors.New("deixe pelo menos um idioma ligado, ou desative o conector")
	// ErrUnsupportedFile: arquivo importado que não é CBZ, ZIP ou PDF.
	ErrUnsupportedFile = errors.New("arquivo não suportado: use CBZ, ZIP ou PDF")
	// ErrNotFound is a generic not-found from a source (unknown manga/chapter).
	ErrNotFound = errors.New("not found")
	// ErrNoPages means a chapter or file yielded zero pages.
	ErrNoPages = errors.New("nenhuma página encontrada no arquivo")
	// ErrNothingToRetry means a job has no pending chapters left to redo.
	ErrNothingToRetry = errors.New("nada para refazer — todos os capítulos já foram baixados")
	// ErrChapterExists means a move/rename target folder already holds that chapter.
	ErrChapterExists = errors.New("já existe um capítulo com esse número no destino")
	// ErrEditBusy means the manga has a download running/queued, so editing its
	// folder on disk would race with the writer. The user should wait it out.
	ErrEditBusy = errors.New("há um download em andamento para esta obra — aguarde terminar para consertar os volumes")
	// ErrNoCover means a cover removal was requested but the chapter has no pages.
	ErrNoCover = errors.New("este volume não tem capa para remover")
	// ErrBadOrder means a page reorder request didn't match the chapter's pages
	// on disk (wrong count, unknown/duplicate filename).
	ErrBadOrder = errors.New("ordem de páginas inválida")
)

// blockPrefix é o prefixo estável da mensagem de bloqueio temporário (o
// frontend casa por ele).
const blockPrefix = "bloqueio temporário do site"

// BlockedError sinaliza que o site pediu para esperar (HTTP 429). O acesso só
// volta no horário Until.
type BlockedError struct {
	Until   time.Time
	RawTime string // horário legível, ex.: "22:14"
}

func (e *BlockedError) Error() string {
	when := "mais tarde"
	if e.RawTime != "" {
		when = "após " + e.RawTime
	}
	return fmt.Sprintf("%s — recebeu muitos acessos seguidos; tente novamente %s", blockPrefix, when)
}

// AsBlocked reporta se err (ou algum erro encapsulado) é um BlockedError.
func AsBlocked(err error) (*BlockedError, bool) {
	var be *BlockedError
	if errors.As(err, &be) {
		return be, true
	}
	return nil, false
}
