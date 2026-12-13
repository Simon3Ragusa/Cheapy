package core

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Chat automations, bank comparison and CSV, daily backup.

func TestChatCommands(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-10-10", "Spesa", 50), mov("2026-11-03", "Spesa", 20.5), mov("2026-11-13", "Stipendio", 900)})
	a := Automations{s}
	now := dt("2026-11-20T10:00")
	tm := a.MonthText(YearMonth{2026, 11}, false, now)
	rep := a.MonthText(YearMonth{2026, 11}, true, now)
	for _, x := range []struct{ text, want string }{
		{tm, "Spese: 20,50 €"}, {tm, "Guadagni: 900,00 €"}, {rep, "Categorie principali:"}, {rep, "1. Spesa: 20,50 € (100%)"},
		{a.Reply("/mese", now), "Riepilogo di Novembre 2026"},
		{a.Reply("/report@miobot", now), "Report di Ottobre 2026"},
		{a.Reply("/budget", now), "Nessun budget"},
		{a.Reply("/previsione", now), "Previsione fino allo stipendio"},
		{a.Reply("/saldo", now), "Saldo stimato"},
		{a.Reply("/boh", now), "/previsione"},
	} {
		if !strings.Contains(x.text, x.want) {
			t.Errorf("%q missing in:\n%s", x.want, x.text)
		}
	}
}

func TestAutomationsRun(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-10-10", "Spesa", 50), mov("2026-11-03", "Spesa", 300)})
	b := Budget{Total: 320, AlertThreshold: 80}
	b.Categories.Set("Spesa", 0)
	s.Store.SaveBudget(b)
	chat := &fakeChat{msgs: []RawMessage{{1, dt("2026-11-01"), "Spesa, 1"}}}
	s.Telegram = chat
	a := Automations{s}
	sent, err := a.Run(dt("2026-11-20T10:00"))
	if err != nil {
		t.Fatal(err)
	}
	// October report, reminder (50 days since the initial balance), budget alert (93%)
	if len(sent) != 3 || !strings.Contains(sent[0], "Report di Ottobre") || !strings.Contains(sent[2], "Avviso budget") {
		t.Fatalf("sent: %q", sent)
	}
	chat.msgs = append(chat.msgs, RawMessage{2, dt("2026-11-20T11:00"), "/saldo"})
	sent, _ = a.Run(dt("2026-11-20T12:00"))
	if len(sent) != 1 || !strings.Contains(sent[0], "Saldo stimato") {
		t.Fatalf("second run: %q", sent)
	}
}

func TestBankMatching(t *testing.T) {
	recorded := []Transaction{mov("2026-11-03", "Spesa", 12.5), mov("2026-11-07", "Cibo fuori", 8, "contanti")}
	bank := []BankTransaction{{dt("2026-11-06"), -12.5, "POS ESSELUNGA"}, {dt("2026-11-07"), -30, "POS AMAZON"},
		{dt("2026-11-07"), -50, "PRELIEVO BANCOMAT"}}
	e, err := CompareBank(bank, recorded, ToleranceDays)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "abbinati", [][2]float64{{e.Matched[0].Bank.Amount, e.Matched[0].Recorded.Amount}}, [][2]float64{{-12.5, 12.5}})
	equal(t, "solo banca", len(e.OnlyBank) == 1 && e.OnlyBank[0].Description == "POS AMAZON", true)
	equal(t, "ignorati", len(e.Ignored) == 1 && e.Ignored[0].Description == "PRELIEVO BANCOMAT", true)
	equal(t, "solo registrati", len(e.OnlyRecorded) == 1 && e.OnlyRecorded[0].Note == "contanti", true)
}

func TestBankCSV(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "movimenti.csv")
	csv := "Banca Finta S.p.A.\nEstratto conto\n\nData operazione;Data valuta;Descrizione;Importo\n" +
		"05/11/2026;06/11/2026;POS ESSELUNGA MILANO;-12,50\n07/11/2026;07/11/2026;\"STIPENDIO; NOVEMBRE\";1.650,00\n" +
		"08/11/2026;08/11/2026;riga senza importo;\n"
	os.WriteFile(p, []byte(csv), 0o644)
	tab, err := ReadBankTable(p)
	if err != nil {
		t.Fatal(err)
	}
	a := NewStore(dir)
	m := a.GuessMapping(tab.Header)
	if !m.Complete() || *m.Date != 0 || *m.Amount != 3 || m.Description[0] != 2 {
		t.Fatalf("mapping: %+v header %q", m, tab.Header)
	}
	txs, skipped := Convert(tab, m)
	equal(t, "scartate", skipped, 1)
	equal(t, "movimenti", []any{txs[0].Amount, txs[1].Amount, txs[1].Description}, []any{-12.5, 1650, "STIPENDIO; NOVEMBRE"})
	equal(t, "categoria", GuessCategory(BankTransaction{Amount: 1650, Description: "STIPENDIO NOV"}, testCats), "Stipendio")
}

func TestDailyBackup(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-11-03", "Spesa", 1)})
	os.WriteFile(filepath.Join(s.Store.Home, "sessione_finanze.session"), []byte("segreto"), 0o600)
	for g := 1; g <= 16; g++ {
		if _, err := s.Store.DailyBackup(s.Settings, time.Date(2026, 11, g, 9, 0, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := s.Store.DailyBackup(s.Settings, time.Date(2026, 11, 16, 20, 0, 0, 0, time.Local)); p != "" {
		t.Error("two backups on the same day")
	}
	zips, _ := filepath.Glob(filepath.Join(s.Store.BackupDir(), "*.zip"))
	equal(t, "tenuti", len(zips), BackupsToKeep)
	equal(t, "primo", filepath.Base(zips[0]), "backup_2026-11-03.zip")
	z, err := zip.OpenReader(zips[len(zips)-1])
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var names []string
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	all := strings.Join(names, ",")
	if !strings.Contains(all, "Estratti/EstrattoConto_Novembre2026.xlsx") || !strings.Contains(all, "data/categorie.json") ||
		strings.Contains(all, "session") {
		t.Errorf("content: %v", names)
	}
}

func TestListDir(t *testing.T) {
	d := filepath.Join(t.TempDir(), "a[1]")
	os.Mkdir(d, 0o700)
	for _, n := range []string{"b.json", "a.json", "c.xlsx"} {
		os.WriteFile(filepath.Join(d, n), nil, 0o600)
	}
	got, err := listDir(d, ".json")
	equal(t, "brackets", []any{err, got}, []any{nil, []string{filepath.Join(d, "a.json"), filepath.Join(d, "b.json")}})
	got, err = listDir(filepath.Join(d, "manca"), ".json")
	if got != nil || err != nil {
		t.Errorf("missing dir: %v %v", got, err)
	}
	if _, err = listDir(filepath.Join(d, "a.json"), ".json"); err == nil {
		t.Error("unreadable dir: want error")
	}
}

func TestDailyBackupSecretsAndRetry(t *testing.T) {
	s := emptyService(t)
	data := s.Store.DataDir()
	orig := `{"api_hash":"HASHFINTO","bot_token":"123:TOKENFINTO","chiave_futura":{"x":1},"api_id":42}`
	settings := filepath.Join(data, "settings.json")
	os.WriteFile(settings, []byte(orig), 0o600)
	os.WriteFile(filepath.Join(data, "finta.gotd.json"), []byte(`{"auth":"SESSIONEFINTA"}`), 0o600)
	broken := filepath.Join(data, "zz_rotto.json")
	os.Mkdir(broken, 0o700) // matches *.json but cannot be read as a file
	day := time.Date(2026, 11, 20, 9, 0, 0, 0, time.Local)

	if p, err := s.Store.DailyBackup(s.Settings, day); err == nil || p != "" {
		t.Fatalf("unreadable file: want error, got %q %v", p, err)
	}
	if left, _ := filepath.Glob(filepath.Join(s.Store.BackupDir(), "*")); len(left) != 0 {
		t.Fatalf("leftovers after failure: %v", left)
	}

	os.Remove(broken)
	p, err := s.Store.DailyBackup(s.Settings, day)
	if err != nil || p == "" {
		t.Fatalf("retry: %q %v", p, err)
	}
	z, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var got string
	for _, f := range z.File {
		if strings.Contains(f.Name, "gotd") {
			t.Errorf("session in backup: %s", f.Name)
		}
		if f.Name == "data/settings.json" {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			r.Close()
			got = string(b)
		}
	}
	if strings.Contains(got, "FINTO") || !strings.Contains(got, `"chiave_futura"`) || !strings.Contains(got, `"api_id": 42`) {
		t.Errorf("settings in backup: %s", got)
	}
	if b, _ := os.ReadFile(settings); string(b) != orig {
		t.Errorf("original changed: %s", b)
	}
}
