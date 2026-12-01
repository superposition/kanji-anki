package kanji

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

//go:embed seed.json
var seedJSON []byte

// Example is a single example word for a kanji.
type Example struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

// Kanji is one seed kanji entry.
type Kanji struct {
	ID      string   `json:"id"`
	Kanji   string   `json:"kanji"`
	Kun     []string `json:"kun"`
	On      []string `json:"on"`
	Meaning string   `json:"meaning"`
	Example Example  `json:"example"`
}

// All returns the embedded seed kanji, sorted by id.
func All() ([]Kanji, error) {
	var doc struct {
		Kanji []Kanji `json:"kanji"`
	}
	if err := json.Unmarshal(seedJSON, &doc); err != nil {
		return nil, fmt.Errorf("decode seed kanji: %w", err)
	}
	out := make([]Kanji, 0, len(doc.Kanji))
	for _, k := range doc.Kanji {
		k.Kanji = strings.TrimSpace(k.Kanji)
		k.ID = strings.TrimSpace(k.ID)
		if k.Kanji == "" || k.ID == "" {
			return nil, fmt.Errorf("seed kanji entry missing id or kanji")
		}
		if len(k.Kun) == 0 && len(k.On) == 0 {
			return nil, fmt.Errorf("seed kanji %s has no readings", k.ID)
		}
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ByID returns the seed kanji with the given id, or nil.
func ByID(id string) (Kanji, bool) {
	all, err := All()
	if err != nil {
		return Kanji{}, false
	}
	for _, k := range all {
		if k.ID == id {
			return k, true
		}
	}
	return Kanji{}, false
}
