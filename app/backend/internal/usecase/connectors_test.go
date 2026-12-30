package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"meumanga/internal/domain"
)

type twoReg struct{}

func (twoReg) Get(id string) (domain.Source, error) {
	if id == "a" || id == "b" {
		return &fakeSource{}, nil
	}
	return nil, domain.ErrSourceNotFound
}
func (twoReg) List() []domain.SourceInfo {
	return []domain.SourceInfo{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}
}

func TestConnectorsToggleAndPersist(t *testing.T) {
	kv := memKV{}
	c := NewConnectors(twoReg{}, kv)
	if err := c.SetEnabled("a", false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get("a"); !errors.Is(err, domain.ErrSourceDisabled) {
		t.Fatalf("conector desativado respondeu: %v", err)
	}
	if l := c.List(); len(l) != 1 || l[0].ID != "b" {
		t.Fatalf("List devia ter só b: %+v", l)
	}

	// reinicia: continua desativado
	c2 := NewConnectors(twoReg{}, kv)
	if all := c2.All(); all[0].Enabled || !all[1].Enabled {
		t.Fatalf("estado não persistiu: %+v", all)
	}

	if err := c2.SetAll(false); err != nil {
		t.Fatal(err)
	}
	if len(c2.List()) != 0 {
		t.Fatal("desativar todos deixou algum ativo")
	}
	if err := c2.SetAll(true); err != nil {
		t.Fatal(err)
	}
	if len(NewConnectors(twoReg{}, kv).List()) != 2 {
		t.Fatal("ativar todos não persistiu")
	}
	if err := c2.SetEnabled("x", true); !errors.Is(err, domain.ErrSourceNotFound) {
		t.Fatalf("aceitou conector inexistente: %v", err)
	}
}

// langSource é um conector com obras em PT-BR e em inglês.
type langSource struct{ fakeSource }

func (*langSource) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: "x", Languages: []string{domain.LangPT, domain.LangEN}}
}
func (*langSource) Language(slug string) string {
	return map[string]string{"pt": domain.LangPT, "en": domain.LangEN}[slug]
}
func (*langSource) Search(context.Context, string) ([]domain.Manga, error) {
	return []domain.Manga{{Slug: "pt", Language: domain.LangPT}, {Slug: "en", Language: domain.LangEN}}, nil
}

type langReg struct{ src *langSource }

func (r langReg) List() []domain.SourceInfo { return []domain.SourceInfo{r.src.Info()} }
func (r langReg) Get(id string) (domain.Source, error) {
	if id != "x" {
		return nil, domain.ErrSourceNotFound
	}
	return r.src, nil
}

func TestConnectorLanguages(t *testing.T) {
	ctx, kv := context.Background(), memKV{}
	reg := langReg{&langSource{}}
	if err := NewConnectors(reg, kv).SetLanguage("x", domain.LangEN, false); err != nil {
		t.Fatal(err)
	}
	c := NewConnectors(reg, kv) // reinicia: a escolha persiste
	if l := c.List()[0].Languages; !slices.Equal(l, []string{domain.LangPT}) {
		t.Fatalf("List devia trazer só PT-BR: %v", l)
	}
	if a := c.All()[0]; len(a.Languages) != 2 || len(a.EnabledLanguages) != 1 {
		t.Fatalf("All devia mostrar os dois idiomas e um ligado: %+v", a)
	}

	lib := NewLibrary(c)
	if got, err := lib.Search(ctx, "x", ""); err != nil || len(got) != 1 || got[0].Slug != "pt" {
		t.Fatalf("busca trouxe idioma desligado: %+v %v", got, err)
	}
	if _, err := lib.Chapters(ctx, "x", "en"); !errors.Is(err, domain.ErrLanguageDisabled) {
		t.Fatalf("capítulos de idioma desligado: %v", err)
	}
	if _, err := lib.Chapters(ctx, "x", "pt"); err != nil {
		t.Fatal(err)
	}
	d := NewDownloader(c, nopSaver{}, NewEventBus())
	if _, err := d.Enqueue(DownloadRequest{Source: "x", Slug: "en", Volumes: []VolumeReq{{Chapters: chapters(1)}}}); !errors.Is(err, domain.ErrLanguageDisabled) {
		t.Fatalf("baixou idioma desligado: %v", err)
	}

	if err := c.SetLanguage("x", domain.LangPT, false); !errors.Is(err, domain.ErrLastLanguage) {
		t.Fatalf("desligou o último idioma: %v", err)
	}
	if err := c.SetLanguage("x", "fr", false); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("aceitou idioma que o conector não tem: %v", err)
	}
	if err := c.SetLanguage("x", domain.LangEN, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := NewLibrary(NewConnectors(reg, kv)).Search(ctx, "x", ""); len(got) != 2 {
		t.Fatalf("religar não voltou os dois: %+v", got)
	}
}
