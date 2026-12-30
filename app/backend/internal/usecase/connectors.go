package usecase

import (
	"encoding/json"
	"slices"
	"sort"
	"sync"

	"meumanga/internal/domain"
)

// disabledSourcesKey guarda (no SQLite) os ids dos conectores DESATIVADOS.
// Guardamos os desativados, e não os ativos, para que um conector novo que
// chegue numa versão futura já venha ligado.
const disabledSourcesKey = "disabled_sources"

// disabledLanguagesKey guarda, por conector, os idiomas DESLIGADOS (mesmo
// motivo: idioma novo já vem ligado).
const disabledLanguagesKey = "disabled_languages"

// ConnectorInfo é um conector (fonte/site) com seu estado na tela de
// Configurações.
type ConnectorInfo struct {
	domain.SourceInfo
	Enabled bool `json:"enabled"`
	// EnabledLanguages são os idiomas ligados, entre os que o conector traz.
	EnabledLanguages []string `json:"enabledLanguages"`
}

// Connectors embrulha o registry e filtra os conectores desativados pelo
// usuário: eles somem da lista de fontes e recusam busca, capítulos e
// downloads novos (domain.ErrSourceDisabled). Satisfaz SourceRegistry, então
// Library e Downloader usam ele no lugar do registry cru.
type Connectors struct {
	reg Sources
	kv  SettingsKV // nil = não persiste

	mu       sync.RWMutex
	disabled map[string]bool
	langsOff map[string]map[string]bool // conector → idiomas desligados
}

// NewConnectors cria o filtro e restaura do kv os conectores desativados.
func NewConnectors(reg Sources, kv SettingsKV) *Connectors {
	c := &Connectors{reg: reg, kv: kv, disabled: map[string]bool{}, langsOff: map[string]map[string]bool{}}
	if kv != nil {
		if raw, ok, err := kv.GetSetting(disabledSourcesKey); err == nil && ok {
			var ids []string
			if json.Unmarshal([]byte(raw), &ids) == nil {
				for _, id := range ids {
					c.disabled[id] = true
				}
			}
		}
		if raw, ok, err := kv.GetSetting(disabledLanguagesKey); err == nil && ok {
			var saved map[string][]string
			if json.Unmarshal([]byte(raw), &saved) == nil {
				for id, langs := range saved {
					c.langsOff[id] = map[string]bool{}
					for _, l := range langs {
						c.langsOff[id][l] = true
					}
				}
			}
		}
	}
	return c
}

// enabledLangs filtra os idiomas ligados (com o mu na mão).
func (c *Connectors) enabledLangs(s domain.SourceInfo) []string {
	out := make([]string, 0, len(s.Languages))
	for _, l := range s.Languages {
		if !c.langsOff[s.ID][l] {
			out = append(out, l)
		}
	}
	return out
}

// LanguageEnabled diz se o idioma está ligado neste conector.
func (c *Connectors) LanguageEnabled(id, lang string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return !c.langsOff[id][lang]
}

// SetLanguage liga/desliga um idioma de um conector e persiste. O último
// idioma ligado não pode ser desligado (para isso existe SetEnabled).
func (c *Connectors) SetLanguage(id, lang string, on bool) error {
	src, err := c.reg.Get(id)
	if err != nil {
		return err
	}
	info := src.Info()
	if !slices.Contains(info.Languages, lang) {
		return domain.ErrNotFound
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if on {
		delete(c.langsOff[id], lang)
	} else {
		if left := c.enabledLangs(info); len(left) == 1 && left[0] == lang {
			return domain.ErrLastLanguage
		}
		if c.langsOff[id] == nil {
			c.langsOff[id] = map[string]bool{}
		}
		c.langsOff[id][lang] = true
	}
	return c.persistLangs()
}

// persistLangs grava os idiomas desligados (com o mu na mão).
func (c *Connectors) persistLangs() error {
	if c.kv == nil {
		return nil
	}
	saved := map[string][]string{}
	for id, langs := range c.langsOff {
		for l := range langs {
			saved[id] = append(saved[id], l)
		}
		sort.Strings(saved[id])
	}
	b, _ := json.Marshal(saved)
	return c.kv.SetSetting(disabledLanguagesKey, string(b))
}

// Get devolve o source se existir e estiver ativo.
func (c *Connectors) Get(id string) (domain.Source, error) {
	s, err := c.reg.Get(id)
	if err != nil {
		return nil, err
	}
	c.mu.RLock()
	off := c.disabled[id]
	c.mu.RUnlock()
	if off {
		return nil, domain.ErrSourceDisabled
	}
	return s, nil
}

// List devolve só os conectores ativos, cada um com os idiomas ligados (o que
// a busca usa).
func (c *Connectors) List() []domain.SourceInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	all := c.reg.List()
	out := make([]domain.SourceInfo, 0, len(all))
	for _, s := range all {
		if !c.disabled[s.ID] {
			s.Languages = c.enabledLangs(s)
			out = append(out, s)
		}
	}
	return out
}

// All devolve todos os conectores com o estado (ativo/desativado).
func (c *Connectors) All() []ConnectorInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	all := c.reg.List()
	out := make([]ConnectorInfo, 0, len(all))
	for _, s := range all {
		out = append(out, ConnectorInfo{SourceInfo: s, Enabled: !c.disabled[s.ID], EnabledLanguages: c.enabledLangs(s)})
	}
	return out
}

// SetEnabled liga/desliga um conector e persiste.
func (c *Connectors) SetEnabled(id string, on bool) error {
	if _, err := c.reg.Get(id); err != nil {
		return err
	}
	c.mu.Lock()
	if on {
		delete(c.disabled, id)
	} else {
		c.disabled[id] = true
	}
	c.mu.Unlock()
	return c.persist()
}

// SetAll liga/desliga todos os conectores de uma vez e persiste.
func (c *Connectors) SetAll(on bool) error {
	c.mu.Lock()
	c.disabled = map[string]bool{}
	if !on {
		for _, s := range c.reg.List() {
			c.disabled[s.ID] = true
		}
	}
	c.mu.Unlock()
	return c.persist()
}

func (c *Connectors) persist() error {
	if c.kv == nil {
		return nil
	}
	c.mu.RLock()
	ids := make([]string, 0, len(c.disabled))
	for id := range c.disabled {
		ids = append(ids, id)
	}
	c.mu.RUnlock()
	sort.Strings(ids)
	b, _ := json.Marshal(ids)
	return c.kv.SetSetting(disabledSourcesKey, string(b))
}
