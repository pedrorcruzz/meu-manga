package usecase

import (
	"testing"
	"time"
)

type memKV map[string]string

func (m memKV) GetSetting(k string) (string, bool, error) { v, ok := m[k]; return v, ok, nil }
func (m memKV) SetSetting(k, v string) error              { m[k] = v; return nil }

// O ritmo escolhido na tela de Configurações sobrevive a reiniciar o app.
func TestPacingPersistsAcrossRestart(t *testing.T) {
	kv := memKV{}
	d1 := NewDownloader(fakeReg{}, nopSaver{}, NewEventBus())
	s1 := NewSettings(nil, nil, kv)
	s1.SetPacer(d1)
	if err := s1.SetPacing(12000, 3, 120000); err != nil {
		t.Fatal(err)
	}
	if got := d1.Pacing(); got.BatchSize != 3 || got.ChapterDelay != 12*time.Second {
		t.Fatalf("não aplicou na hora: %+v", got)
	}

	// "reinicia": Downloader novo começa no padrão e recebe o salvo
	d2 := NewDownloader(fakeReg{}, nopSaver{}, NewEventBus())
	NewSettings(nil, nil, kv).SetPacer(d2)
	want := Pacing{ChapterDelay: 12 * time.Second, BatchSize: 3, BatchPause: 2 * time.Minute}
	if got := d2.Pacing(); got != want {
		t.Fatalf("depois de reiniciar: %+v, esperava %+v", got, want)
	}
}

func TestPacingRejectsOutOfRange(t *testing.T) {
	s := NewSettings(nil, nil, memKV{})
	s.SetPacer(NewDownloader(fakeReg{}, nopSaver{}, NewEventBus()))
	if err := s.SetPacing(-1, 5, 1000); err == nil {
		t.Error("aceitou intervalo negativo")
	}
	if err := s.SetPacing(1000, MaxBatchSize+1, 1000); err == nil {
		t.Error("aceitou lote acima do limite")
	}
}
