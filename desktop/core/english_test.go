package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"FinanceTracker/i18n"
)

// The app in English: texts, formats, commands and Excel files; files written in one language must
// stay readable in the other.

func english(t *testing.T) {
	t.Helper()
	i18n.Set(i18n.English)
	t.Cleanup(func() { i18n.Set(i18n.Italian) })
}

func TestEnglishFormats(t *testing.T) {
	english(t)
	for v, want := range map[float64]string{0: "€0.00", 1234.5: "€1,234.50", -12: "−€12.00"} {
		if got := Euro(v, true); got != want {
			t.Errorf("Euro(%v) = %q, want %q", v, got, want)
		}
	}
	equal(t, "month", MonthLabel(YearMonth{2026, 11}), "November 2026")
	equal(t, "weekday", WeekdayName(dt("2026-11-02")), "Monday")
}

func TestEnglishParser(t *testing.T) {
	english(t)
	cats := DefaultCategories(i18n.English)
	for text, want := range map[string]struct {
		amount float64
		note   string
	}{
		"Groceries, 12.50, bread":        {12.5, "bread"},
		"Groceries, 12,50, bread":        {12.5, "bread"}, // README: "12.50 or 12,50"
		"Groceries, 12.5, bread":         {12.5, "bread"},
		"groceries, 12, ":                {12, ""},
		"Salary, 1,500, ":                {1500, ""},
		"Salary, 1,500.75, June":         {1500.75, "June"},
		"Eating out; 1,500.75; pizza":    {1500.75, "pizza"},
		"supermarket, 3, eggs, milk":     {3, "eggs, milk"},
		"Transport/travel, 2.40, subway": {2.4, "subway"},
	} {
		p := ParseMessage(1, time.Now(), text, cats)
		if p.Error != "" || p.Category == nil || p.Amount != want.amount || p.Note != want.note {
			t.Errorf("%q: amount %v note %q error %q (want %v %q)", text, p.Amount, p.Note, p.Error, want.amount, want.note)
		}
	}
	if e := ParseMessage(1, time.Now(), "Groceries, lots", cats).Error; !strings.Contains(e, "invalid amount") {
		t.Errorf("error: %q", e)
	}
}

func TestEnglishChat(t *testing.T) {
	english(t)
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-10-10", "Spesa", 50), mov("2026-11-03", "Spesa", 20.5), mov("2026-11-13", "Stipendio", 900)})
	a := Automations{s}
	now := dt("2026-11-20T10:00")
	for _, x := range []struct{ text, want string }{
		{a.Reply("/month", now), "Summary of November 2026"},
		{a.Reply("/month", now), "Expenses: €20.50"},
		{a.Reply("/mese", now), "Summary of November 2026"}, // Italian commands still work
		{a.Reply("/report@mybot", now), "Report for October 2026"},
		{a.Reply("/forecast", now), "Forecast until payday"},
		{a.Reply("/balance", now), "Estimated balance today"},
		{a.Reply("/what", now), "/forecast — how much you can spend"},
	} {
		if !strings.Contains(x.text, x.want) {
			t.Errorf("%q missing in:\n%s", x.want, x.text)
		}
	}
}

func TestExcelBothLanguages(t *testing.T) {
	dir := t.TempDir()
	ym := YearMonth{2026, 11}
	txs := []Transaction{mov("2026-11-03T08:15", "Spesa", 12.34, "bread"),
		mov("2026-11-13", "Stipendio", 1500, "", SourceManual, "MAN-1"),
		mov("2026-11-30T23:59", "Abbonamenti", 0.99, "iCloud", SourceFixed, "FIX-a-202611")}

	// written in Italian, read in English
	it := MonthFile(dir, ym)
	if err := WriteMonth(it, ym, txs, testCats, time.Now()); err != nil {
		t.Fatal(err)
	}
	english(t)
	equal(t, "keeps its name", filepath.Base(MonthFile(dir, ym)), "EstrattoConto_Novembre2026.xlsx")
	got, err := ReadTransactions(it, testCats)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "it -> en", got, txs)

	// written in English, read in Italian
	os.Remove(it)
	en := MonthFile(dir, ym)
	equal(t, "new name", filepath.Base(en), "Statement_November2026.xlsx")
	if err := WriteMonth(en, ym, txs, testCats, time.Now()); err != nil {
		t.Fatal(err)
	}
	i18n.Set(i18n.Italian)
	got, err = ReadTransactions(en, testCats)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "en -> it", got, txs)
	equal(t, "list", ListMonths(dir), []YearMonth{ym})
}

func TestAdjustmentCategoryAnyLanguage(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-11-05", "Spesa", 100)})
	if _, err := s.CreateCheckpoint(dt("2026-11-10T12:00"), 850, true, "", nil); err != nil {
		t.Fatal(err)
	}
	english(t)
	if _, err := s.CreateCheckpoint(dt("2026-11-11T12:00"), 800, true, "", nil); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range s.Categories {
		if IsAdjustmentCategory(c.Name) && c.Type == Expense {
			n++
		}
	}
	equal(t, "one adjustment category", n, 1)
}
