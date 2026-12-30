package usecase

import (
	"context"
	"sync"
	"testing"
	"time"

	"meumanga/internal/domain"
)

// fakeSource registra o instante de início de cada capítulo.
type fakeSource struct {
	mu     sync.Mutex
	starts []time.Time
}

func (f *fakeSource) Info() domain.SourceInfo { return domain.SourceInfo{ID: "fake"} }
func (f *fakeSource) Language(string) string  { return "" }
func (f *fakeSource) Search(context.Context, string) ([]domain.Manga, error) {
	return nil, nil
}
func (f *fakeSource) Chapters(context.Context, string) (domain.ChapterList, error) {
	return domain.ChapterList{}, nil
}
func (f *fakeSource) DownloadChapter(_ context.Context, _ domain.Chapter, sink domain.PageSink) error {
	f.mu.Lock()
	f.starts = append(f.starts, time.Now())
	f.mu.Unlock()
	return sink(domain.Page{Index: 1, Total: 1, Data: []byte{1}})
}

type fakeReg struct{ src domain.Source }

func (r fakeReg) Get(string) (domain.Source, error) { return r.src, nil }
func (r fakeReg) LanguageEnabled(_, _ string) bool  { return true }
func (r fakeReg) List() []domain.SourceInfo         { return nil }

type nopSaver struct{}

func (nopSaver) SavePage(string, string, string, string, []byte) error { return nil }

func chapters(n int) []domain.Chapter {
	out := make([]domain.Chapter, n)
	for i := range out {
		out[i] = domain.Chapter{ID: string(rune('a' + i)), Number: string(rune('1' + i))}
	}
	return out
}

func waitDone(t *testing.T, d *Downloader, ids ...string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		done := true
		for _, id := range ids {
			j, _ := d.Get(id)
			if j.Status != domain.StatusCompleted {
				done = false
			}
		}
		if done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("jobs não terminaram a tempo")
}

// O intervalo entre capítulos e a pausa entre lotes valem para o app inteiro,
// mesmo com vários jobs disputando a fila (ex.: vários volumes clicados à mão).
func TestPacingIsGlobalAcrossJobs(t *testing.T) {
	src := &fakeSource{}
	const gap, batchPause = 40 * time.Millisecond, 200 * time.Millisecond
	d := NewDownloader(fakeReg{src}, nopSaver{}, NewEventBus(),
		WithPacing(Pacing{ChapterDelay: gap, BatchSize: 2, BatchPause: batchPause}))

	var ids []string
	for k := 0; k < 3; k++ { // 3 jobs de 2 capítulos, enfileirados juntos
		id, err := d.Enqueue(DownloadRequest{Source: "fake", Title: "T",
			Volumes: []VolumeReq{{Chapters: chapters(2)}}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	waitDone(t, d, ids...)

	if len(src.starts) != 6 {
		t.Fatalf("esperava 6 capítulos, veio %d", len(src.starts))
	}
	for i := 1; i < len(src.starts); i++ {
		diff := src.starts[i].Sub(src.starts[i-1])
		min := gap
		if i%2 == 0 { // começo de um lote novo
			min = batchPause
		}
		if diff < min {
			t.Errorf("capítulo %d começou %v depois do anterior, mínimo %v", i, diff, min)
		}
	}
	for _, id := range ids {
		if j, _ := d.Get(id); j.PausedUntil != nil {
			t.Errorf("job %s terminou ainda marcado como pausado", id)
		}
	}
}
