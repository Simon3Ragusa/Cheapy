package core

import (
	"strings"
	"testing"
)

// Anomalies of the export: categories written almost right, unusual amounts, the list in the chat.

func TestSuggestCategory(t *testing.T) {
	for written, want := range map[string]string{
		"Speas":       "Spesa",       // swapped letters
		"spesa ":      "Spesa",       // (found anyway by FindCategory)
		"Cibo-fuori":  "Cibo fuori",  // punctuation
		"cibo fuor":   "Cibo fuori",  // missing letter
		"Abbonamneti": "Abbonamenti", // two typos on a long word
		"ristorant":   "Cibo fuori",  // alias
		"Gelato":      "",            // nothing close
		"Spa":         "",            // too short to guess
		"":            "",
	} {
		if got := SuggestCategory(written, testCats); got != want {
			t.Errorf("%q: %q, want %q", written, got, want)
		}
	}
}

func TestUnusual(t *testing.T) {
	past := []float64{10, 12, 15, 9, 14}
	if med, ok := unusual(1250, past); !ok || med != 12 {
		t.Errorf("1250 vs ~12: %v %v", med, ok)
	}
	if _, ok := unusual(60, past); ok {
		t.Error("60 is below the minimum amount")
	}
	if _, ok := unusual(1250, past[:4]); ok {
		t.Error("too few samples")
	}
}

func TestExportAnomalies(t *testing.T) {
	s := emptyService(t)
	var past []Transaction
	for _, d := range []string{"2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05", "2026-11-06"} {
		past = append(past, mov(d, "Spesa", 12))
	}
	s.AddTransactions(past)
	chat := &fakeChat{msgs: []RawMessage{
		{1, dt("2026-11-10T09:00"), "Spesa, 1250, pane"}, // lost comma
		{2, dt("2026-11-10T10:00"), "Speas, 8"},          // typo: suggested
		{3, dt("2026-11-10T11:00"), "Gelato, 3"},         // unknown, nothing close
		{4, dt("2026-11-10T12:00"), "boh"},               // not a transaction
		{5, dt("2026-11-10T13:00"), "Spesa, 11"},         // fine
	}}
	s.Telegram = chat
	s.Settings.LogInChat = true
	pv, err := s.PrepareExport(false)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "anomalies", pv.Anomalies(), 4)
	if pv.Valid[0].Warning == "" || pv.Valid[1].Warning != "" {
		t.Errorf("warnings: %q %q", pv.Valid[0].Warning, pv.Valid[1].Warning)
	}
	equal(t, "suggestions", []string{pv.ToMap[0].Suggestion, pv.ToMap[1].Suggestion}, []string{"Spesa", ""})

	done := map[int64]string{1: ChoiceImport, 2: ChoiceImport, 3: ChoiceDiscard, 4: ChoiceDiscard, 5: ChoiceImport}
	lines := anomalyLines(pv, map[int64]string{2: "Spesa"}, done)
	want := []string{"«Speas, 8»: categoria «Speas» sconosciuta, salvato in «Spesa»",
		"«Gelato, 3»: categoria «Gelato» sconosciuta, scartato", "«boh»: scartato", "«Spesa, 1250, pane»: salvato, ma importo insolito"}
	if len(lines) != len(want) {
		t.Fatalf("lines: %q", lines)
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("line %d: %q, want prefix %q", i, lines[i], w)
		}
	}
	// a long list is cut
	pv.Invalid = append(pv.Invalid, make([]ParsedMessage, 10)...)
	done[0] = ChoiceDiscard
	// left for later or linked: nothing to say in the chat
	if l := anomalyLines(pv, nil, map[int64]string{1: ChoiceLater, 2: ChoiceLink}); len(l) != 0 {
		t.Errorf("later/linked lines: %q", l)
	}
	if l := anomalyLines(pv, nil, done); len(l) != MaxAnomalyLines+1 || !strings.Contains(l[len(l)-1], "altri") {
		t.Errorf("cut list: %d lines, last %q", len(l), l[len(l)-1])
	}
}
