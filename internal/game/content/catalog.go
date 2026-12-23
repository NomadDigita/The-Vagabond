package content

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
)

//go:embed catalog.json
var catalogJSON []byte

type AffixDef struct {
	Key       string             `json:"key"`
	Label     string             `json:"label"`
	Rarity    string             `json:"rarity"`
	Modifiers map[string]float64 `json:"modifiers"`
}

type BaseItemDef struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Slot  string `json:"slot"`
	Icon  string `json:"icon"`
}

type AnomalyDef struct {
	Key         string             `json:"key"`
	Title       string             `json:"title"`
	Icon        string             `json:"icon"`
	Danger      int                `json:"danger"`
	Description string             `json:"description"`
	Rewards     map[string]float64 `json:"rewards"`
	Effect      string             `json:"effect"`
}

type SeasonThemeDef struct {
	Key          string             `json:"key"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Modifiers    map[string]float64 `json:"modifiers"`
	DurationDays int                `json:"duration_days"`
}

type Catalog struct {
	Version      string           `json:"version"`
	Prefixes     []AffixDef       `json:"prefixes"`
	Suffixes     []AffixDef       `json:"suffixes"`
	BaseItems    []BaseItemDef    `json:"base_items"`
	Anomalies    []AnomalyDef     `json:"anomalies"`
	SeasonThemes []SeasonThemeDef `json:"season_themes"`
}

type ProceduralItem struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Slot      string             `json:"slot"`
	Icon      string             `json:"icon"`
	Rarity    string             `json:"rarity"`
	PrefixKey string             `json:"prefix_key"`
	BaseKey   string             `json:"base_key"`
	SuffixKey string             `json:"suffix_key"`
	Modifiers map[string]float64 `json:"modifiers"`
}

var (
	catalogOnce   sync.Once
	cachedCatalog Catalog
	catalogErr    error
)

func LoadCatalog() (Catalog, error) {
	catalogOnce.Do(func() {
		catalogErr = json.Unmarshal(catalogJSON, &cachedCatalog)
	})
	return cachedCatalog, catalogErr
}

func (c Catalog) CombinationCount() int {
	return len(c.Prefixes) * len(c.BaseItems) * len(c.Suffixes)
}

func rarityRank(r string) int {
	switch r {
	case "mythic":
		return 5
	case "legendary":
		return 4
	case "epic":
		return 3
	case "rare":
		return 2
	default:
		return 1
	}
}

func RollProceduralItem(seed int64) (ProceduralItem, error) {
	cat, err := LoadCatalog()
	if err != nil {
		return ProceduralItem{}, err
	}
	if len(cat.Prefixes) == 0 || len(cat.BaseItems) == 0 || len(cat.Suffixes) == 0 {
		return ProceduralItem{}, fmt.Errorf("catalog has empty item tables")
	}
	rng := rand.New(rand.NewSource(seed))
	p := cat.Prefixes[rng.Intn(len(cat.Prefixes))]
	b := cat.BaseItems[rng.Intn(len(cat.BaseItems))]
	s := cat.Suffixes[rng.Intn(len(cat.Suffixes))]

	rarity := p.Rarity
	if rarityRank(s.Rarity) > rarityRank(rarity) {
		rarity = s.Rarity
	}

	mods := make(map[string]float64)
	for k, v := range p.Modifiers {
		mods[k] += v
	}
	for k, v := range s.Modifiers {
		mods[k] += v
	}

	return ProceduralItem{
		ID:        fmt.Sprintf("%s_%s_%s_%d", p.Key, b.Key, s.Key, seed%10000),
		Name:      fmt.Sprintf("%s %s %s", p.Label, b.Label, s.Label),
		Slot:      b.Slot,
		Icon:      b.Icon,
		Rarity:    rarity,
		PrefixKey: p.Key,
		BaseKey:   b.Key,
		SuffixKey: s.Key,
		Modifiers: mods,
	}, nil
}
