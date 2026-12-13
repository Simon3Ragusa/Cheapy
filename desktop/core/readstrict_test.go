package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReviewDoesNotKeepAdjustmentWhenCheckpointWriteFails(t *testing.T) {
	s := emptyService(t)
	tmp := filepath.Join(s.Store.DataDir(), "revisioni.tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	when := dt("2026-11-10T12:00")
	before, _ := s.EstimatedBalance(when)
	_, err := s.CreateCheckpoint(when, 0, true, "", []AccountValue{{Name: "Conto", Amount: before - 10}})
	if err == nil {
		t.Fatal("review unexpectedly saved with a blocked checkpoint write")
	}
	after, _ := s.EstimatedBalance(when)
	if before != after || len(s.Settings.Accounts) != 0 || len(s.Checkpoints()) != 0 {
		t.Fatal("failed review changed the balance, accounts or checkpoints")
	}
}

func TestExportConfirmStopsIfAnotherStatementBecomesUnreadable(t *testing.T) {
	s, _ := tgService(t, -10001, RawMessage{ID: 1, Date: dt("2026-11-10T12:00"), Text: "Spesa, 10"})
	pv := prepare(t, s, false)
	if err := os.MkdirAll(s.OutputDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	other := MonthFile(s.OutputDir(), ymOf(dt("2026-10-10")))
	if err := os.WriteFile(other, []byte("not an Excel file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmExport(pv, nil, nil); err == nil {
		t.Fatal("export proceeded with an unreadable statement")
	}
	if bm, err := s.Store.Bookmark(s.Settings); err != nil || bm.MsgID != 0 {
		t.Fatalf("unexpected bookmark after failed export: %+v, %v", bm, err)
	}
}

// Rewrites never lose rows that cannot be read: they stop and leave files and configuration as they were.

// statement writes a synthetic Transactions sheet (header + rows, nil = truly empty row).
func statement(t *testing.T, path string, rows ...[]any) {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	sh := "Movimenti"
	f.SetSheetName("Sheet1", sh)
	head := []any{}
	for _, h := range TxHeaders() {
		head = append(head, h)
	}
	if err := f.SetSheetRow(sh, "A1", &head); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		if r != nil {
			if err := f.SetSheetRow(sh, fmt.Sprintf("A%d", i+2), &r); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
}

// legacy valid rows (text date, negative amount, no type) around a truly empty row
var (
	rowA = []any{1, "03/11/2026", "", "", "", "Spesa", -12.5, "pane", "", "R-1"}
	rowB = []any{2, "2026-11-04 09:30", "", "", "Guadagno", "Stipendio", 1500, "", "Manuale", "R-2"}
	rowX = []any{3, "boh", "", "", "", "Spesa", 3, "illeggibile", "", "R-3"}
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestStrictReadKeepsLegacyAndEmptyRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EstrattoConto_Novembre2026.xlsx")
	statement(t, path, rowA, nil, rowB)
	loose, err := ReadTransactions(path, testCats)
	if err != nil {
		t.Fatal(err)
	}
	strict, err := readTransactions(path, testCats, true)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "strict = tolerant", strict, loose)
	if len(strict) != 2 || strict[0].Amount != 12.5 || strict[0].Type != Expense || strict[1].Source != SourceManual {
		t.Errorf("legacy rows: %+v", strict)
	}
	if _, err := readTransactions(filepath.Join(filepath.Dir(path), "EstrattoConto_Dicembre2026.xlsx"), testCats, true); err != nil {
		t.Errorf("missing month must be empty, not an error: %v", err)
	}
}

func TestStrictReadRejectsWhatItCannotInterpret(t *testing.T) {
	dir := t.TempDir()
	for name, rows := range map[string][][]any{
		"bad date":    {rowA, rowX},
		"bad amount":  {{1, "03/11/2026", "", "", "", "Spesa", "dodici", "", "", "R-1"}},
		"no category": {{1, "03/11/2026", "", "", "", "", 4, "", "", "R-1"}},
		"nan amount":  {{1, "03/11/2026", "", "", "", "Spesa", "NaN", "", "", "R-1"}},
		"inf amount":  {{1, "03/11/2026", "", "", "", "Spesa", "-Inf", "", "", "R-1"}},
		"only a note": {{"", "", "", "", "", "", "", "qualcosa"}},
	} {
		path := filepath.Join(dir, name+".xlsx")
		statement(t, path, rows...)
		if _, err := readTransactions(path, testCats, true); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// unreadable: a service whose November has a row that cannot be read, plus a readable October.
func unreadable(t *testing.T) (*Service, string, string) {
	t.Helper()
	s := emptyService(t)
	nov := MonthFile(s.OutputDir(), YearMonth{2026, 11})
	statement(t, nov, rowA, rowX, rowB)
	oct := MonthFile(s.OutputDir(), YearMonth{2026, 10})
	statement(t, oct, []any{1, "10/10/2026", "", "", "", "Spesa", 7, "", "", "R-O"})
	if got := s.MonthTransactions(YearMonth{2026, 11}); len(got) != 2 { // tolerant view, now cached
		t.Fatalf("tolerant view: %d", len(got))
	}
	return s, nov, oct
}

func TestRewritesStopOnUnreadableRow(t *testing.T) {
	s, nov, oct := unreadable(t)
	before, beforeOct := read(t, nov), read(t, oct)
	if _, err := s.AddManual(mov("2026-11-20", "Spesa", 5)); err == nil {
		t.Error("add: no error")
	}
	if err := s.DeleteTransaction(YearMonth{2026, 11}, "R-1"); err == nil {
		t.Error("delete: no error")
	}
	moved := mov("2026-11-10", "Spesa", 7, "", "", "R-O")
	if err := s.EditTransaction(mov("2026-10-10", "Spesa", 7, "", "", "R-O"), moved); err == nil {
		t.Error("move into unreadable month: no error")
	}
	if err := s.RewriteAll(map[string]string{"Spesa": "Supermercato"}); err == nil {
		t.Error("rewrite all: no error")
	}
	cats := append([]Category{{"Supermercato", Expense, []string{}, false}}, testCats[1:]...)
	if err := s.SaveCategories(cats, map[string]string{"Spesa": "Supermercato"}); err == nil {
		t.Error("save categories: no error")
	}
	if !bytes.Equal(read(t, nov), before) || !bytes.Equal(read(t, oct), beforeOct) {
		t.Error("a statement was changed")
	}
	saved, _ := s.Store.Categories()
	equal(t, "categories on disk", saved, testCats)
	equal(t, "categories in memory", s.Categories, testCats)
}

// A legacy row without Type takes the type of its category as it is after the change, as before the preflight.
func TestSaveCategoriesTypeChangeLegacyRow(t *testing.T) {
	s := emptyService(t)
	nov := MonthFile(s.OutputDir(), YearMonth{2026, 11})
	statement(t, nov, []any{1, "03/11/2026", "", "", "", "Regali", 20, "", "", "R-1"})
	s.MonthTransactions(YearMonth{2026, 11}) // cached with the old categories
	cats := slices.Clone(testCats)
	cats[3].Type = Income // Regali: Expense -> Income, no rename
	if err := s.SaveCategories(cats, nil); err != nil {
		t.Fatal(err)
	}
	got, err := ReadTransactions(nov, testCats) // Type is now written in the file
	if err != nil || len(got) != 1 || got[0].Type != Income {
		t.Errorf("legacy row: %+v %v", got, err)
	}
}

func TestRewritesStopOnUnreadableFile(t *testing.T) {
	s := emptyService(t)
	nov := MonthFile(s.OutputDir(), YearMonth{2026, 11})
	if err := os.MkdirAll(filepath.Dir(nov), 0o755); err != nil {
		t.Fatal(err)
	}
	junk := []byte("not an xlsx")
	if err := os.WriteFile(nov, junk, 0o644); err != nil {
		t.Fatal(err)
	}
	if s.MonthTransactions(YearMonth{2026, 11}) != nil {
		t.Error("tolerant view should be empty")
	}
	if _, err := s.AddManual(mov("2026-11-20", "Spesa", 5)); err == nil {
		t.Error("add: no error")
	}
	if err := s.RewriteAll(nil); err == nil {
		t.Error("rewrite all: no error")
	}
	if !bytes.Equal(read(t, nov), junk) {
		t.Error("the file was overwritten")
	}
	// a month without a file is still simply empty
	if _, err := s.AddManual(mov("2026-12-01", "Spesa", 5)); err != nil {
		t.Errorf("new month: %v", err)
	}
}
