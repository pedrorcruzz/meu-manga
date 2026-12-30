package usecase

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"meumanga/internal/domain"
)

// PageSaver persists a single chapter page to storage.
type PageSaver interface {
	SavePage(manga, volume, chapter, name string, data []byte) error
}

// JobRepo persists jobs (the history) and the active block window so both
// survive restarting the app. All methods are optional in tests (nil repo =
// in-memory only).
type JobRepo interface {
	SaveJob(job domain.Job) error
	DeleteJob(id string) error
	LoadJobs() ([]domain.Job, error)
}

// VolumeReq is one volume of a download request (cover já convertida para JPEG).
type VolumeReq struct {
	Name     string
	Cover    []byte
	Chapters []domain.Chapter
}

// DownloadRequest describes a batch download; modo simples = 1 volume sem nome.
type DownloadRequest struct {
	Source  string
	Slug    string
	Title   string
	Order   string
	Volumes []VolumeReq
}

// Downloader runs batch chapter downloads as background jobs and emits progress.
type Downloader struct {
	reg   SourceRegistry
	store PageSaver
	bus   *EventBus

	gate      *domain.RateGate // nil = sem gate de rate-limit
	repo      JobRepo          // nil = histórico só em memória
	now       func() time.Time // injetável para testes
	retention time.Duration    // poda jobs finalizados mais velhos (0 = nunca)

	// slot serializa o download de capítulos em TODO o app: um capítulo por vez,
	// mesmo com vários jobs (baixar por volume, refazer etc.). É o que impede a
	// rajada de requests nos sites.
	slot chan struct{}

	// Ritmo GLOBAL (anti-bloqueio). Só quem segura o slot mexe nesses campos,
	// então não precisam de lock próprio. A pausa entre capítulos e entre lotes
	// vale para o app inteiro: antes ela era por job, e com vários jobs um
	// pegava a vaga enquanto o outro "pausava" — na prática, sem pausa nenhuma.
	pacingMu   sync.Mutex // protege pacing (mudável pela tela de Configurações)
	pacing     Pacing
	lastEnd    time.Time     // fim do último capítulo baixado (qualquer job)
	inBatch    int           // capítulos já baixados no lote atual
	extraDelay time.Duration // backoff adaptativo: cresce a cada bloqueio sofrido

	mu      sync.Mutex
	jobs    map[string]*domain.Job
	cancels map[string]context.CancelFunc
	seq     int
}

// Option configura um Downloader na construção.
type Option func(*Downloader)

// WithGate liga o Downloader a um RateGate: novas tentativas são barradas
// enquanto o bloqueio temporário estiver ativo, e um BlockedError vindo do
// source tripa a gate.
func WithGate(g *domain.RateGate) Option { return func(d *Downloader) { d.gate = g } }

// WithRepo liga o Downloader a um repositório persistente (histórico).
func WithRepo(r JobRepo) Option { return func(d *Downloader) { d.repo = r } }

// WithClock injeta um relógio (testes).
func WithClock(fn func() time.Time) Option { return func(d *Downloader) { d.now = fn } }

// WithRetention poda automaticamente, no boot, jobs finalizados mais velhos que
// `d`. Zero desativa a poda (mantém o histórico para sempre).
func WithRetention(d time.Duration) Option {
	return func(dl *Downloader) { dl.retention = d }
}

// Pacing é o ritmo anti-bloqueio: intervalo entre capítulos e pausa longa a
// cada lote. Ajustável na tela de Configurações; os valores recebem jitter
// (+até 50%) na hora de esperar, para não parecer robô.
type Pacing struct {
	ChapterDelay time.Duration // intervalo base entre capítulos
	BatchSize    int           // capítulos por lote (0 = sem lotes)
	BatchPause   time.Duration // pausa base entre lotes
}

// DefaultPacing é o ritmo recomendado: leve para os sites, que são de autores
// e de um arquivo público, sem travar quem baixa a obra toda.
var DefaultPacing = Pacing{ChapterDelay: 3 * time.Second, BatchSize: 10, BatchPause: 20 * time.Second}

// Limites aceitos pela tela de Configurações.
const (
	MaxChapterDelay = 5 * time.Minute
	MaxBatchSize    = 100
	MaxBatchPause   = 30 * time.Minute
)

// Validate confere os limites do ritmo.
func (p Pacing) Validate() error {
	if p.ChapterDelay < 0 || p.ChapterDelay > MaxChapterDelay {
		return fmt.Errorf("intervalo entre capítulos fora do limite (0 a %v)", MaxChapterDelay)
	}
	if p.BatchSize < 0 || p.BatchSize > MaxBatchSize {
		return fmt.Errorf("tamanho do lote fora do limite (0 a %d)", MaxBatchSize)
	}
	if p.BatchPause < 0 || p.BatchPause > MaxBatchPause {
		return fmt.Errorf("pausa entre lotes fora do limite (0 a %v)", MaxBatchPause)
	}
	return nil
}

// jitter soma até 50% aleatórios a d.
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	return d + time.Duration(rand.Int63n(int64(d/2)+1))
}

// WithPacing define o ritmo inicial (padrão: DefaultPacing).
func WithPacing(p Pacing) Option { return func(d *Downloader) { d.pacing = p } }

// Pacing devolve o ritmo atual.
func (d *Downloader) Pacing() Pacing {
	d.pacingMu.Lock()
	defer d.pacingMu.Unlock()
	return d.pacing
}

// SetPacing troca o ritmo em tempo real: vale a partir do próximo capítulo.
func (d *Downloader) SetPacing(p Pacing) error {
	if err := p.Validate(); err != nil {
		return err
	}
	d.pacingMu.Lock()
	d.pacing = p
	d.pacingMu.Unlock()
	return nil
}

// maxExtraDelay limita o backoff adaptativo entre capítulos.
const maxExtraDelay = 2 * time.Minute

// NewDownloader builds a Downloader. Extra behaviour (gate, persistence,
// throttle) é ligada via Option.
func NewDownloader(reg SourceRegistry, store PageSaver, bus *EventBus, opts ...Option) *Downloader {
	d := &Downloader{
		reg:     reg,
		store:   store,
		bus:     bus,
		now:     time.Now,
		pacing:  DefaultPacing,
		slot:    make(chan struct{}, 1), // 1 = um capítulo por vez em todo o app
		jobs:    map[string]*domain.Job{},
		cancels: map[string]context.CancelFunc{},
	}
	for _, o := range opts {
		o(d)
	}
	d.loadHistory()
	return d
}

// loadHistory restaura os jobs persistidos. Jobs que estavam "rodando" quando o
// app fechou são rebaixados para failed (não há goroutine viva), deixando claro
// no histórico o que ficou pela metade para o usuário refazer.
func (d *Downloader) loadHistory() {
	if d.repo == nil {
		return
	}
	jobs, err := d.repo.LoadJobs()
	if err != nil {
		return
	}
	var cutoff time.Time
	if d.retention > 0 {
		cutoff = d.now().Add(-d.retention)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range jobs {
		j := jobs[i]
		normalizeInterrupted(&j)
		// poda jobs antigos: some do histórico (os arquivos no disco ficam)
		if !cutoff.IsZero() && !j.CreatedAt.IsZero() && j.CreatedAt.Before(cutoff) {
			if d.repo != nil {
				_ = d.repo.DeleteJob(j.ID)
			}
			if n := seqOf(j.ID); n > d.seq {
				d.seq = n // ainda avança o seq para não reusar ids
			}
			continue
		}
		d.jobs[j.ID] = &j
		if n := seqOf(j.ID); n > d.seq {
			d.seq = n
		}
	}
}

// ClearHistory remove do histórico todos os jobs já finalizados
// (concluídos/falhos/cancelados), preservando os que estão rodando ou na fila.
// Os arquivos já baixados no disco não são tocados. Devolve quantos removeu.
func (d *Downloader) ClearHistory() int {
	d.mu.Lock()
	var ids []string
	for id, j := range d.jobs {
		if j.Status == domain.StatusRunning || j.Status == domain.StatusQueued {
			continue
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		delete(d.jobs, id)
		delete(d.cancels, id)
	}
	d.mu.Unlock()
	if d.repo != nil {
		for _, id := range ids {
			_ = d.repo.DeleteJob(id)
		}
	}
	return len(ids)
}

// normalizeInterrupted rebaixa estados "vivos" que não sobrevivem ao restart.
func normalizeInterrupted(j *domain.Job) {
	j.PausedUntil, j.PauseReason = nil, ""
	for i := range j.Tasks {
		if j.Tasks[i].Status == domain.StatusRunning || j.Tasks[i].Status == domain.StatusQueued {
			j.Tasks[i].Status = domain.StatusFailed
			if j.Tasks[i].Error == "" {
				j.Tasks[i].Error = "interrompido ao fechar o app — refaça este capítulo"
			}
		}
	}
	if j.Status == domain.StatusRunning || j.Status == domain.StatusQueued {
		j.Status = domain.StatusFailed
	}
}

// seqOf extrai N de um id "job-N" (0 se não casar).
func seqOf(id string) int {
	if n, err := strconv.Atoi(strings.TrimPrefix(id, "job-")); err == nil {
		return n
	}
	return 0
}

// Enqueue registers a job and starts running it in the background.
func (d *Downloader) Enqueue(req DownloadRequest) (string, error) {
	src, err := d.reg.Get(req.Source)
	if err != nil {
		return "", err
	}
	if !d.reg.LanguageEnabled(req.Source, src.Language(req.Slug)) {
		return "", domain.ErrLanguageDisabled
	}
	// barra a fila se o site nos bloqueou temporariamente
	if d.gate != nil {
		if be := d.gate.Blocked(d.now()); be != nil {
			return "", be
		}
	}
	d.mu.Lock()
	d.seq++
	id := "job-" + strconv.Itoa(d.seq)
	var tasks []domain.ChapterTask
	for _, v := range req.Volumes {
		for j, ch := range v.Chapters {
			t := domain.ChapterTask{Chapter: ch, Volume: v.Name, Status: domain.StatusQueued}
			if j == 0 {
				t.Cover = v.Cover // capa só no 1º capítulo do volume
			}
			tasks = append(tasks, t)
		}
	}
	job := &domain.Job{
		ID: id, Source: req.Source, Slug: req.Slug, Title: req.Title,
		Status: domain.StatusQueued, Tasks: tasks, TotalChapters: len(tasks),
		CreatedAt: d.now(),
	}
	d.jobs[id] = job
	ctx, cancel := context.WithCancel(context.Background())
	d.cancels[id] = cancel
	d.mu.Unlock()

	d.persist(id)
	go d.run(ctx, src, job)
	return id, nil
}

// RetryFilter restringe quais capítulos não-concluídos de um job serão
// refeitos. Campos zerados = sem filtro (refaz tudo que falta).
type RetryFilter struct {
	// ByVolume liga o filtro por volume; Volume é o nome exato (pode ser "" no
	// modo simples, por isso o bool separado para distinguir "sem filtro").
	ByVolume bool
	Volume   string
	// ChapterID, quando não vazio, restringe a um único capítulo.
	ChapterID string
	// IncludeCompleted também refaz capítulos já concluídos (para re-baixar
	// arquivos que sumiram da pasta). Sem ele, capítulos concluídos são pulados.
	IncludeCompleted bool
}

// Retry refaz os capítulos ainda não concluídos de um job (fila, falhos,
// cancelados) NO PRÓPRIO JOB — reseta os capítulos-alvo para a fila e religa o
// worker do mesmo container, em vez de criar um job novo. O filtro permite
// refazer só um volume ou só um capítulo. Só é chamado com o job já parado (a UI
// esconde "Refazer" enquanto ele roda), então o run() anterior já encerrou.
// Devolve o próprio id do job.
func (d *Downloader) Retry(id string, f RetryFilter) (string, error) {
	j, err := d.Get(id)
	if err != nil {
		return "", err
	}
	src, err := d.reg.Get(j.Source)
	if err != nil {
		return "", err
	}
	// barra o retry se o site nos bloqueou temporariamente
	if d.gate != nil {
		if be := d.gate.Blocked(d.now()); be != nil {
			return "", be
		}
	}
	d.mu.Lock()
	job, ok := d.jobs[id]
	if !ok {
		d.mu.Unlock()
		return "", domain.ErrJobNotFound
	}
	matched := 0
	for i := range job.Tasks {
		t := &job.Tasks[i]
		if t.Status == domain.StatusCompleted && !f.IncludeCompleted {
			continue
		}
		if f.ByVolume && t.Volume != f.Volume {
			continue
		}
		if f.ChapterID != "" && t.Chapter.ID != f.ChapterID {
			continue
		}
		t.Status = domain.StatusQueued
		t.Error = ""
		t.Page = 0
		t.TotalPages = 0
		matched++
	}
	if matched == 0 {
		d.mu.Unlock()
		return "", domain.ErrNothingToRetry
	}
	// recomputa o contador de concluídos (os resetados deixaram de contar)
	completed := 0
	for i := range job.Tasks {
		if job.Tasks[i].Status == domain.StatusCompleted {
			completed++
		}
	}
	job.CompletedChapters = completed
	job.Status = domain.StatusQueued
	// encerra um ctx anterior (no-op se o run() já terminou) e liga um novo run
	if cancel := d.cancels[id]; cancel != nil {
		cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.cancels[id] = cancel
	d.mu.Unlock()

	d.persist(id)
	go d.run(ctx, src, job)
	return id, nil
}

// Remove tira um job do histórico (cancelando-o antes, se estiver rodando).
func (d *Downloader) Remove(id string) error {
	d.mu.Lock()
	if _, ok := d.jobs[id]; !ok {
		d.mu.Unlock()
		return domain.ErrJobNotFound
	}
	if cancel := d.cancels[id]; cancel != nil {
		cancel()
	}
	delete(d.jobs, id)
	delete(d.cancels, id)
	d.mu.Unlock()
	if d.repo != nil {
		_ = d.repo.DeleteJob(id)
	}
	return nil
}

// maxBlockWaits limita quantas vezes um job espera a liberação do site antes de
// desistir e marcar falha. Evita um job eternamente preso se o bloqueio nunca sai.
const maxBlockWaits = 12

func (d *Downloader) run(ctx context.Context, src domain.Source, job *domain.Job) {
	d.setJobStatus(job.ID, domain.StatusRunning)
	failed := false
	blockWaits := 0
	for i := 0; i < len(job.Tasks); i++ {
		// Já concluído (ex.: retry no mesmo job só resetou parte dos capítulos):
		// não re-baixa. Numa fila nova todos estão "queued", então nada é pulado.
		if job.Tasks[i].Status == domain.StatusCompleted {
			continue
		}
		if ctx.Err() != nil {
			d.setTaskStatus(job.ID, i, domain.StatusCanceled, "")
			d.persist(job.ID)
			continue
		}
		// Site nos bloqueou? Em vez de falhar tudo, espera até a liberação que o
		// próprio site anunciou e refaz ESTE capítulo. Assim "baixar todos" segue
		// sozinho depois do bloqueio, sem perder o lote nem martelar o site.
		if d.gate != nil {
			if be := d.gate.Blocked(d.now()); be != nil {
				if blockWaits >= maxBlockWaits {
					failed = true
					d.setTaskStatus(job.ID, i, domain.StatusFailed, be.Error())
					d.persist(job.ID)
					d.bus.Publish(domain.Event{Type: domain.EventError, JobID: job.ID,
						ChapterNumber: job.Tasks[i].Chapter.Number, Message: be.Error()})
					continue
				}
				blockWaits++
				d.setTaskStatus(job.ID, i, domain.StatusQueued,
					"bloqueio do site — aguardando liberação "+be.RawTime)
				d.persist(job.ID)
				d.bus.Publish(domain.Event{Type: domain.EventError, JobID: job.ID,
					ChapterNumber: job.Tasks[i].Chapter.Number, Message: be.Error()})
				if !d.sleepUntil(ctx, be.Until) {
					d.setTaskStatus(job.ID, i, domain.StatusCanceled, "")
					d.persist(job.ID)
					continue
				}
				i-- // liberou: refaz a checagem/baixa deste mesmo capítulo
				continue
			}
		}
		// Um capítulo por vez em todo o app: mesmo com vários jobs (por volume,
		// refazer etc.), nunca baixamos dois capítulos ao mesmo tempo.
		if !d.acquire(ctx) {
			d.setTaskStatus(job.ID, i, domain.StatusCanceled, "")
			d.persist(job.ID)
			continue
		}
		// Com o slot na mão, respeita o ritmo global: pausa desde o fim do
		// último capítulo (de qualquer job) e a pausa longa entre lotes.
		if !d.waitTurn(ctx, job.ID) {
			d.release()
			d.setTaskStatus(job.ID, i, domain.StatusCanceled, "")
			d.persist(job.ID)
			continue
		}
		// o bloqueio pode ter começado enquanto esperávamos a vez
		if d.gate != nil && d.gate.Blocked(d.now()) != nil {
			d.release()
			i--
			continue
		}
		err := d.runChapter(ctx, src, job, i)
		_, blocked := domain.AsBlocked(err)
		d.chapterEnded(blocked)
		d.release()
		if err != nil {
			if d.gate != nil {
				d.gate.Record(err) // tripa a gate se for BlockedError
			}
			// Bloqueio no meio do capítulo: não é falha definitiva. Volta uma
			// posição para a checagem da gate, que vai esperar a liberação e refazer.
			if blocked {
				i--
				continue
			}
			failed = true
			d.setTaskStatus(job.ID, i, domain.StatusFailed, err.Error())
			d.persist(job.ID)
			d.bus.Publish(domain.Event{Type: domain.EventError, JobID: job.ID,
				ChapterNumber: job.Tasks[i].Chapter.Number, Message: err.Error()})
			continue
		}
		d.markChapterDone(job.ID, i)
		d.persist(job.ID)
		d.bus.Publish(domain.Event{Type: domain.EventChapterDone, JobID: job.ID,
			ChapterNumber: job.Tasks[i].Chapter.Number})
	}
	final := domain.StatusCompleted
	if ctx.Err() != nil {
		final = domain.StatusCanceled
	} else if failed {
		final = domain.StatusFailed
	}
	d.setJobStatus(job.ID, final)
	d.persist(job.ID)
	d.bus.Publish(domain.Event{Type: domain.EventJobDone, JobID: job.ID, Status: final})
}

// acquire pega o slot global (um capítulo por vez). Devolve false se o contexto
// for cancelado antes de conseguir - nesse caso NÃO se deve chamar release.
func (d *Downloader) acquire(ctx context.Context) bool {
	select {
	case d.slot <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

// release devolve o slot global para o próximo capítulo (de qualquer job).
func (d *Downloader) release() { <-d.slot }

// waitTurn aplica o ritmo global antes de um capítulo. Só deve ser chamada com
// o slot na mão. Espera:
//   - a pausa longa entre lotes, se o lote atual já encheu; ou
//   - a pausa curta entre capítulos (+ backoff), contada do fim do anterior.
//
// Se o app ficou parado mais que uma pausa de lote, o lote recomeça do zero
// (o site já "esfriou"). Enquanto espera, o job expõe pausedUntil/pauseReason
// para a UI mostrar a contagem. Devolve false se o contexto for cancelado.
func (d *Downloader) waitTurn(ctx context.Context, jobID string) bool {
	if d.lastEnd.IsZero() {
		return true // primeiro capítulo desde que o app abriu
	}
	p := d.Pacing()
	idle := d.now().Sub(d.lastEnd)
	var wait time.Duration
	reason := ""
	if p.BatchSize > 0 && d.inBatch >= p.BatchSize {
		if bp := jitter(p.BatchPause); idle < bp {
			wait = bp - idle
			reason = fmt.Sprintf("pausa entre lotes de %d capítulos (para não sobrecarregar o site)", p.BatchSize)
		}
		d.inBatch = 0
	} else {
		if p.BatchSize > 0 && idle >= p.BatchPause {
			d.inBatch = 0 // ficou ocioso: o site já esfriou, lote novo
		}
		if gap := jitter(p.ChapterDelay) + d.extraDelay; idle < gap {
			wait = gap - idle
			reason = "intervalo entre capítulos (para não sobrecarregar o site)"
		}
	}
	if wait <= 0 {
		return true
	}
	d.setPause(jobID, d.now().Add(wait), reason)
	ok := d.sleepUntil(ctx, d.now().Add(wait))
	d.setPause(jobID, time.Time{}, "")
	return ok
}

// chapterEnded registra o fim de um capítulo no ritmo global (com o slot na
// mão). Um bloqueio zera o lote e deixa os próximos capítulos mais lentos.
func (d *Downloader) chapterEnded(blocked bool) {
	d.lastEnd = d.now()
	if blocked {
		d.inBatch = 0
		if d.extraDelay < maxExtraDelay {
			d.extraDelay += 15 * time.Second
		}
		return
	}
	d.inBatch++
}

// setPause expõe (ou limpa, com until zero) a pausa anti-bloqueio do job e
// avisa a UI para re-buscar o status.
func (d *Downloader) setPause(id string, until time.Time, reason string) {
	d.mu.Lock()
	if j := d.jobs[id]; j != nil {
		if until.IsZero() {
			j.PausedUntil = nil
		} else {
			u := until
			j.PausedUntil = &u
		}
		j.PauseReason = reason
	}
	d.mu.Unlock()
	d.bus.Publish(domain.Event{Type: domain.EventPause, JobID: id, Message: reason})
}

// sleepUntil dorme até `until` respeitando o cancelamento do contexto. Devolve
// true se chegou ao horário, ou false se o contexto foi cancelado antes.
func (d *Downloader) sleepUntil(ctx context.Context, until time.Time) bool {
	dur := until.Sub(d.now())
	if dur <= 0 {
		return true
	}
	t := time.NewTimer(dur)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (d *Downloader) runChapter(ctx context.Context, src domain.Source, job *domain.Job, i int) error {
	task := job.Tasks[i]
	ch := task.Chapter
	d.setTaskStatus(job.ID, i, domain.StatusRunning, "")
	d.persist(job.ID)
	// Avisa a UI que ESTE capítulo começou. Sem isso, o frontend só re-busca o
	// status nos eventos de conclusão/erro, então os capítulos seguintes ficavam
	// travados no ícone "na fila" e nunca mostravam o spinner de "baixando".
	d.bus.Publish(domain.Event{Type: domain.EventChapterStart, JobID: job.ID,
		ChapterNumber: ch.Number})
	chapterLabel := fmt.Sprintf("Cap %s", ch.Number)

	// capa do volume: entra como 001.jpg e empurra as páginas em +1
	shift := 0
	if len(task.Cover) > 0 {
		if err := d.store.SavePage(job.Title, task.Volume, chapterLabel, "001.jpg", task.Cover); err != nil {
			return err
		}
		shift = 1
	}

	done := 0 // conta as páginas: elas podem chegar fora de ordem
	return src.DownloadChapter(ctx, ch, func(p domain.Page) error {
		name := fmt.Sprintf("%03d.jpg", p.Index+shift)
		if err := d.store.SavePage(job.Title, task.Volume, chapterLabel, name, p.Data); err != nil {
			return err
		}
		done++
		d.updateProgress(job.ID, i, done, p.Total)
		d.bus.Publish(domain.Event{
			Type: domain.EventProgress, JobID: job.ID, ChapterNumber: ch.Number,
			Page: done, TotalPages: p.Total,
		})
		return nil
	})
}

// persist grava o snapshot atual do job no repositório (no-op sem repo).
func (d *Downloader) persist(id string) {
	if d.repo == nil {
		return
	}
	if j, err := d.Get(id); err == nil {
		_ = d.repo.SaveJob(j)
	}
}

// List returns a snapshot copy of every job.
func (d *Downloader) List() []domain.Job {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]domain.Job, 0, len(d.jobs))
	for _, j := range d.jobs {
		out = append(out, copyJob(j))
	}
	return out
}

// Get returns a snapshot copy of one job.
func (d *Downloader) Get(id string) (domain.Job, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	j, ok := d.jobs[id]
	if !ok {
		return domain.Job{}, domain.ErrJobNotFound
	}
	return copyJob(j), nil
}

// Cancel stops a running job if present.
func (d *Downloader) Cancel(id string) error {
	d.mu.Lock()
	cancel, ok := d.cancels[id]
	d.mu.Unlock()
	if !ok {
		return domain.ErrJobNotFound
	}
	cancel()
	return nil
}

func (d *Downloader) setJobStatus(id string, s domain.JobStatus) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil {
		j.Status = s
	}
}

func (d *Downloader) setTaskStatus(id string, i int, s domain.JobStatus, errMsg string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil && i < len(j.Tasks) {
		j.Tasks[i].Status = s
		j.Tasks[i].Error = errMsg
	}
}

func (d *Downloader) updateProgress(id string, i, page, total int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil && i < len(j.Tasks) {
		j.Tasks[i].Page = page
		j.Tasks[i].TotalPages = total
	}
}

func (d *Downloader) markChapterDone(id string, i int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil && i < len(j.Tasks) {
		j.Tasks[i].Status = domain.StatusCompleted
		j.CompletedChapters++
	}
}

func copyJob(j *domain.Job) domain.Job {
	c := *j
	c.Tasks = make([]domain.ChapterTask, len(j.Tasks))
	copy(c.Tasks, j.Tasks)
	return c
}
