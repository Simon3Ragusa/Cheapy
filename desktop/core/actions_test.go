package core

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Parser, statements, balance, edits, review and export with a fake chat.

var testCats = []Category{
	{"Spesa", Expense, []string{"supermercato"}, false},
	{"Cibo fuori", Expense, []string{"ristorante", "cibo"}, false},
	{"Abbonamenti", Expense, []string{}, false},
	{"Regali", Expense, []string{}, true},
	{"Stipendio", Income, []string{}, false},
	{"Bonifici", Income, []string{"bonifico"}, false},
}

func mov(when, category string, amount float64, extra ...string) Transaction {
	typ := categoryTypes(testCats)[category]
	if !strings.Contains(when, "T") {
		when += "T12:00"
	}
	d, _ := ParseISO(when)
	m := Transaction{d, typ, category, amount, "", SourceTelegram, ""}
	if len(extra) > 0 {
		m.Note = extra[0]
	}
	if len(extra) > 1 {
		m.Source = extra[1]
	}
	if len(extra) > 2 {
		m.Ref = extra[2]
	}
	if m.Ref == "" {
		m.Ref = "T-" + when + "-" + category
	}
	return m
}

func dt(s string) time.Time { t, _ := ParseISO(s); return t }

// emptyService: empty data folder, initial balance €1000 on 1/10/2026.
func emptyService(t *testing.T) *Service {
	t.Helper()
	home := t.TempDir()
	a := NewStore(home)
	st := DefaultSettings("it")
	st.InitialBalance, st.InitialBalanceDate, st.LogInChat = 1000, "2026-10-01T00:00", false
	if err := a.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveCategories(testCats); err != nil {
		t.Fatal(err)
	}
	s, err := NewService(a)
	if err != nil {
		t.Fatal(err)
	}
	s.Today = func() time.Time { return dt("2026-11-12T10:00") }
	return s
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	a, _ := json.Marshal(got)
	b, _ := json.Marshal(want)
	if string(a) != string(b) {
		t.Errorf("%s: got %s, want %s", what, a, b)
	}
}

// ------------------------------------------------------------------ parser

func TestParser(t *testing.T) {
	p := func(text string) ParsedMessage { return ParseMessage(1, dt("2026-11-05T10:00"), text, testCats) }
	m := p("Spesa, 12.5, Esselunga")
	equal(t, "base", []any{m.Category.Name, m.Amount, m.Note, m.Error}, []any{"Spesa", 12.5, "Esselunga", ""})
	equal(t, "alias", p("SUPERMERCATO, 3").Category.Name, "Spesa")
	equal(t, "alias2", p("ristorante, 20, pizza").Category.Name, "Cibo fuori")
	equal(t, "virgola", []any{p("Spesa, 12,50, pane").Amount, p("Spesa, 12,50, pane").Note}, []any{12.5, "pane"})
	equal(t, "punto e virgola", []any{p("Spesa; 12,50; pane, latte").Amount, p("Spesa; 12,50; pane, latte").Note},
		[]any{12.5, "pane, latte"})
	equal(t, "segno", []any{p("Spesa, -7").Amount, p("Spesa, 7 €").Amount}, []any{7, 7})
	equal(t, "note", []any{p("Spesa, 4").Note, p("Spesa, 4, pane, latte").Note}, []any{"", "pane, latte"})
	equal(t, "segni app", []any{p("Spesa, 4, pane ✅").Note, p("Spesa, 4, pane ✅").Error}, []any{"pane", ""})
	if !strings.Contains(p("solo testo").Error, "formato") || !strings.Contains(p("Spesa, tanti").Error, "importo non valido") ||
		p("Spesa, 0").Error != "importo zero" {
		t.Error("errors not recognised")
	}
	g := p("Gelato, 3")
	if g.Error != "" || g.Category != nil || g.WrittenCategory != "Gelato" {
		t.Error("unknown category")
	}
}

// ------------------------------------------------------------------ excel

func TestWriteAndReadBackIdentical(t *testing.T) {
	dir := t.TempDir()
	txs := []Transaction{mov("2026-11-03T08:15", "Spesa", 12.34, "pane, latte"),
		mov("2026-11-13", "Stipendio", 1500, "", "Manuale", "MAN-1"),
		mov("2026-11-30T23:59", "Abbonamenti", 0.99, "iCloud", "Costo fisso", "FIX-a-202611")}
	path := MonthFile(dir, YearMonth{2026, 11})
	if err := WriteMonth(path, YearMonth{2026, 11}, txs, testCats, time.Now()); err != nil {
		t.Fatal(err)
	}
	read, err := ReadTransactions(path, testCats)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "rilettura", read, txs)
	equal(t, "nome", filepath.Base(path), "EstrattoConto_Novembre2026.xlsx")
	equal(t, "elenco", ListMonths(dir), []YearMonth{{2026, 11}})
}

func TestWeeksMondayToSunday(t *testing.T) {
	s := MonthWeeks(YearMonth{2026, 11}) // 1/11/2026 is a Sunday
	equal(t, "prima", []string{isoDate(s[0].Start), isoDate(s[0].End)}, []string{"2026-11-01", "2026-11-01"})
	equal(t, "seconda", []string{isoDate(s[1].Start), isoDate(s[1].End)}, []string{"2026-11-02", "2026-11-08"})
	equal(t, "ultima", isoDate(s[len(s)-1].End), "2026-11-30")
}

// The fake data rewritten by Go must give exactly the same snapshot as the golden file.
func TestRewriteFakeData(t *testing.T) {
	src, _ := filepath.Abs("../../devdata")
	if _, err := os.Stat(filepath.Join(src, "data", "settings.json")); err != nil {
		t.Skip("devdata missing")
	}
	home := t.TempDir()
	filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(home, rel), 0o755)
		}
		b, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(home, rel), b, 0o644)
	})
	s, err := NewService(NewStore(home))
	if err != nil {
		t.Fatal(err)
	}
	s.Today = func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.Local) }
	if err := s.RewriteAll(nil); err != nil {
		t.Fatal(err)
	}
	d, _ := s.Snapshot()
	gotRaw, _ := json.Marshal(d)
	wantRaw, _ := os.ReadFile("../frontend/src/lib/mock/snapshot.json")
	var want, got any
	json.Unmarshal(wantRaw, &want)
	json.Unmarshal(gotRaw, &got)
	var diff []string
	compare("", want, got, &diff)
	for i, x := range diff {
		if i == 20 {
			break
		}
		t.Error(x)
	}
	if v := os.Getenv("FT_CONSERVA"); v != "" { // to cross-check with another implementation
		os.CopyFS(v, os.DirFS(home))
	}
}

// ------------------------------------------------------------------ saldo e modifiche

func TestEstimatedBalance(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-10-05", "Spesa", 100), mov("2026-11-13", "Stipendio", 500),
		mov("2026-11-20", "Cibo fuori", 30)})
	a, _ := s.EstimatedBalance(dt("2026-10-31"))
	b, _ := s.EstimatedBalance(dt("2026-11-30"))
	_, ok := s.EstimatedBalance(dt("2026-09-30"))
	equal(t, "saldi", []any{a, b, ok}, []any{900, 1370, false})
}

func TestDuplicateRefsNotReimported(t *testing.T) {
	s := emptyService(t)
	m := mov("2026-11-05", "Spesa", 10, "", SourceTelegram, "TG-1")
	_, n1, _ := s.AddTransactions([]Transaction{m})
	_, n2, _ := s.AddTransactions([]Transaction{m})
	equal(t, "aggiunti", []int{n1, n2}, []int{1, 0})
}

func TestEditMovesMonth(t *testing.T) {
	s := emptyService(t)
	m := mov("2026-11-05", "Spesa", 10, "", SourceTelegram, "TG-1")
	s.AddTransactions([]Transaction{m})
	if err := s.EditTransaction(m, mov("2026-10-28", "Cibo fuori", 15, "", SourceTelegram, "ignorato")); err != nil {
		t.Fatal(err)
	}
	equal(t, "novembre", len(s.MonthTransactions(YearMonth{2026, 11})), 0)
	oct := s.MonthTransactions(YearMonth{2026, 10})
	equal(t, "ottobre", []any{oct[0].Ref, oct[0].Category, oct[0].Amount}, []any{"TG-1", "Cibo fuori", 15})
}

// A month left without transactions (wrong date, then deleted or moved) disappears from the list.
func TestEmptiedMonthDisappears(t *testing.T) {
	s := emptyService(t)
	wrong := mov("2029-11-05", "Spesa", 10, "", SourceTelegram, "TG-1")
	other := mov("2026-11-06", "Spesa", 5, "", SourceTelegram, "TG-2")
	s.AddTransactions([]Transaction{wrong, other})
	equal(t, "months before", s.AvailableMonths(), []YearMonth{{2029, 11}, {2026, 11}})
	if err := s.DeleteTransaction(YearMonth{2029, 11}, "TG-1"); err != nil {
		t.Fatal(err)
	}
	equal(t, "months after delete", s.AvailableMonths(), []YearMonth{{2026, 11}})
	if _, err := os.Stat(MonthFile(s.OutputDir(), YearMonth{2029, 11})); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file of the empty month is still there: %v", err)
	}

	s.AddTransactions([]Transaction{wrong})
	if err := s.EditTransaction(wrong, mov("2026-11-05", "Spesa", 10)); err != nil {
		t.Fatal(err)
	}
	equal(t, "months after move", s.AvailableMonths(), []YearMonth{{2026, 11}})
	equal(t, "november", len(s.MonthTransactions(YearMonth{2026, 11})), 2)
}

func TestDeletedFixedCostStaysCancelled(t *testing.T) {
	s := emptyService(t)
	f := mov("2026-11-25", "Abbonamenti", 13.97, "Internet", SourceFixed, "FIX-x-202611")
	s.AddTransactions([]Transaction{f})
	s.DeleteTransaction(YearMonth{2026, 11}, f.Ref)
	l := s.MonthTransactions(YearMonth{2026, 11})
	if len(l) != 1 || l[0].Amount != 0 || !strings.Contains(l[0].Note, "annullato") {
		t.Fatalf("fixed cost: %+v", l)
	}
	if s.EditTransaction(l[0], mov("2026-12-25", "Abbonamenti", 1)) == nil {
		t.Error("a fixed cost must not change month")
	}
	m := mov("2026-11-05", "Spesa", 10, "", SourceTelegram, "TG-9")
	s.AddTransactions([]Transaction{m})
	s.DeleteTransaction(YearMonth{2026, 11}, "TG-9")
	equal(t, "eliminato", len(s.MonthTransactions(YearMonth{2026, 11})), 1)
}

func TestComparisonSamePeriod(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-10-05", "Spesa", 40), mov("2026-10-20", "Spesa", 60),
		mov("2026-11-03", "Spesa", 10)})
	equal(t, "stesso periodo", s.PreviousComparison(YearMonth{2026, 11}), Comparison{40, 0, "stesso periodo di ottobre"})
	s.Today = func() time.Time { return dt("2026-12-02") }
	equal(t, "mese intero", s.PreviousComparison(YearMonth{2026, 11}).Expenses, 100)
	if s.PreviousComparison(YearMonth{2026, 10}) != nil {
		t.Error("without a previous month it must be nil")
	}
}

func TestDueFixedCosts(t *testing.T) {
	fc := []FixedCost{{Description: "Internet", Category: "Abbonamenti", Amount: 13.97, Day: 25, Active: true, ID: "net"},
		{Description: "Paga", Category: "Stipendio", Amount: 1500, Day: 31, Active: true, ID: "paga"},
		{Description: "Vecchio", Category: "Abbonamenti", Amount: 5, Day: 1, To: "2026-10", Active: true, ID: "old"}}
	d := DueFixedCosts(fc, []YearMonth{{2026, 11}}, nil, testCats, dt("2026-11-30"))
	var got [][3]any
	for _, m := range d {
		got = append(got, [3]any{m.Ref, m.Date.Day(), m.Type})
	}
	equal(t, "dovuti", got, [][3]any{{"FIX-net-202611", 25, "Spesa"}, {"FIX-paga-202611", 30, "Guadagno"}})
	res := map[YearMonth]map[string]bool{{2026, 11}: {"FIX-net-202611": true}}
	equal(t, "già registrati", len(DueFixedCosts(fc, []YearMonth{{2026, 11}}, res, testCats, dt("2026-11-26"))), 0)
}

func TestCheckpointWithAdjustment(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-11-05", "Spesa", 100)})
	cp, err := s.CreateCheckpoint(dt("2026-11-10T12:00"), 850, true, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "cp", []any{cp.EstimatedBalance, cp.Adjustment, cp.Expenses, cp.NTransactions}, []any{900, -50, 100, 1})
	hasAdjustment := func() bool {
		for _, m := range s.MonthTransactions(YearMonth{2026, 11}) {
			if m.Category == UnrecordedExpenses() {
				return true
			}
		}
		return false
	}
	if !hasAdjustment() {
		t.Error("adjustment missing")
	}
	balance, _ := s.EstimatedBalance(dt("2026-11-30"))
	equal(t, "saldo", balance, 850)
	equal(t, "scostamento", *s.Drift(cp), 0)
	s.AddTransactions([]Transaction{mov("2026-11-06", "Spesa", 7)})
	equal(t, "scostamento dopo", *s.Drift(cp), -7)
	if _, err := s.CreateCheckpoint(dt("2026-11-09T00:00"), 800, false, "", nil); err == nil {
		t.Error("reviews must move forward in time")
	}
	s.DeleteCheckpoint(cp.ID, true)
	equal(t, "checkpoint", len(s.Checkpoints()), 0)
	if hasAdjustment() {
		t.Error("the adjustment should be gone")
	}
}

// ------------------------------------------------------------------ export

type fakeChat struct {
	msgs   []RawMessage
	marked map[int64][2]string
	sent   []string
}

func (c *fakeChat) Download(min int64) ([]RawMessage, error) {
	var out []RawMessage
	for _, m := range c.msgs {
		if m.ID > min {
			out = append(out, m)
		}
	}
	return out, nil
}
func (c *fakeChat) Mark(s map[int64][2]string) (int, error) { c.marked = s; return len(s), nil }
func (c *fakeChat) Send(t string) error                     { c.sent = append(c.sent, t); return nil }
func (c *fakeChat) LastID() (int64, error)                  { return int64(len(c.msgs)), nil }

func TestExport(t *testing.T) {
	s := emptyService(t)
	chat := &fakeChat{msgs: []RawMessage{
		{1, dt("2026-11-10T09:00"), "Spesa, 12,50, pane"},
		{2, dt("2026-11-10T13:00"), "Gelato, 3"},
		{3, dt("2026-11-11T08:00"), "boh"},
		{4, dt("2026-11-11T09:00"), "📒 log dell'app"},
		{5, dt("2026-11-11T20:00"), "ristorante, 30"},
	}}
	s.Telegram = chat
	s.FixedCosts = []FixedCost{{Description: "Affitto", Category: "Abbonamenti", Amount: 500, Day: 3, Active: true, ID: "aff"}}
	pv, err := s.PrepareExport(false)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "anteprima", []int{len(pv.Valid), len(pv.ToMap), len(pv.Invalid), len(pv.FixedCosts)}, []int{2, 1, 1, 1})
	res, err := s.ConfirmExport(pv, map[int64]string{2: "Cibo fuori"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "aggiunti", res.Added, 4)
	equal(t, "segni", []string{chat.marked[1][1], chat.marked[2][1], chat.marked[3][1]},
		[]string{MarkExported, MarkExported, MarkRejected})
	bm, _ := s.Store.Bookmark(s.Settings)
	equal(t, "segnalibro", bm.MsgID, 5)
	// a second export finds nothing new
	pv2, _ := s.PrepareExport(false)
	if !pv2.Empty() || len(pv2.Invalid) > 0 {
		t.Error("the second export should be empty")
	}
	// the reimport from the start skips what is already there or was rejected
	pv3, _ := s.PrepareExport(true)
	equal(t, "reimport", []int{len(pv3.Valid), len(pv3.ToMap), len(pv3.Invalid), pv3.AlreadyPresent}, []int{0, 0, 0, 4})
}

// A preview read from one chat must not be saved after switching to another one.
func TestExportChatChanged(t *testing.T) {
	s := emptyService(t)
	chat := &fakeChat{msgs: []RawMessage{{7, dt("2026-11-10T09:00"), "Spesa, 12,50, pane"}}}
	s.Telegram = chat
	s.Settings.Channel = 100
	pv, err := s.PrepareExport(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SwitchTelegramChat(100, 200); err != nil {
		t.Fatal(err)
	}
	s.Settings.Channel = 200
	res, err := s.ConfirmExport(pv, nil, nil)
	if err != ErrExportChatChanged {
		t.Fatalf("expected ErrExportChatChanged, got %v", err)
	}
	equal(t, "aggiunti", res.Added, 0)
	equal(t, "movimenti", len(s.MonthTransactions(ymOf(dt("2026-11-10T09:00")))), 0)
	bm, _ := s.Store.Bookmark(s.Settings)
	equal(t, "segnalibro", bm.MsgID, int64(0))
	if chat.marked != nil || len(chat.sent) > 0 {
		t.Error("Telegram must not be touched")
	}
}

func TestRenameCategory(t *testing.T) {
	s := emptyService(t)
	s.SaveFixedCosts([]FixedCost{{Description: "Netflix", Category: "Abbonamenti", Amount: 13.99, Day: 5, Active: true}})
	b := Budget{Total: 1000, AlertThreshold: 80}
	b.Categories.Set("Spesa", 300)
	b.Categories.Set("Abbonamenti", 20)
	s.Store.SaveBudget(b)
	s.AddTransactions([]Transaction{mov("2026-11-05", "Abbonamenti", 9.99, "x", SourceTelegram, "TG-1")})

	cats := slices.Clone(s.Categories)
	for i := range cats {
		if cats[i].Name == "Abbonamenti" {
			cats[i].Name = "Servizi"
		}
	}
	if err := s.SaveCategories(cats, map[string]string{"Abbonamenti": "Servizi"}); err != nil {
		t.Fatal(err)
	}
	equal(t, "costo fisso", s.FixedCosts[0].Category, "Servizi")
	b2, _ := s.Store.Budget()
	equal(t, "budget", b2.Categories.Keys, []string{"Spesa", "Servizi"})
	equal(t, "movimento", s.MonthTransactions(YearMonth{2026, 11})[0].Category, "Servizi")
}
