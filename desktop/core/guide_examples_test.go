package core

import (
	"testing"
	"time"
)

// The examples of the user guide must be read as written there.
func TestGuideExamples(t *testing.T) {
	cats := append([]Category(nil), DefaultCategories("it")...)
	for text, want := range map[string]float64{
		"Cibo fuori, 12,50, pizza":   12.5,
		"spesa, 23.40, supermercato": 23.4,
		"Stipendio, 1500":            1500,
		"Spesa, 12,50, pane":         12.5, // README and shortcut guide: commas, decimal comma
		"spesa, 12,50, Esselunga":    12.5,
		"Spesa, 12,5, pane":          12.5,
	} {
		p := ParseMessage(1, time.Now(), text, cats)
		if p.Error != "" || p.Category == nil || p.Amount != want {
			t.Errorf("%q: %+v", text, p)
		}
	}
}

// The iPhone shortcut writes "category, amount, note" with the amount in Italian format
// (comma for decimals, sometimes a dot for thousands) and possibly an empty note.
func TestIPhoneShortcut(t *testing.T) {
	cats := append([]Category(nil), DefaultCategories("it")...)
	for text, want := range map[string]struct {
		amount float64
		note   string
	}{
		"Spesa, 12,5, pane":           {12.5, "pane"},
		"Spesa, 12,50, ":              {12.5, ""},
		"Spesa, 12, ":                 {12, ""},
		"Trasporti/Viaggi, 3, metro":  {3, "metro"},
		"Stipendio, 1.500, ":          {1500, ""},
		"Stipendio, 1.500,75, giugno": {1500.75, "giugno"},
		"Stipendio, 1500,75, ":        {1500.75, ""},
		"Spesa, 2.345.678, ":          {2345678, ""},
		"Spesa, 23.40, supermercato":  {23.4, "supermercato"},
		"Spesa, 12, 10 uova e latte":  {12, "10 uova e latte"},
	} {
		p := ParseMessage(1, time.Now(), text, cats)
		if p.Error != "" || p.Category == nil || p.Amount != want.amount || p.Note != want.note {
			t.Errorf("%q: amount %v note %q error %q (want %v %q)", text, p.Amount, p.Note, p.Error, want.amount, want.note)
		}
	}
}
