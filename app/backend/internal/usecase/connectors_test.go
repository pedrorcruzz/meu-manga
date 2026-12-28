package usecase

import (
	"errors"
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
