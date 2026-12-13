package app

import (
	"testing"

	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

// With the comparison suspended the three calls stop before touching files or data (empty App: no service).
func TestBankPaused(t *testing.T) {
	a := &App{}
	want := i18n.Err("app.bank_paused").Error()
	if _, err := a.LoadBankFile("estratto.csv", []byte("Data;Importo\n01/01/2026;-1,00\n")); err == nil || err.Error() != want {
		t.Fatalf("LoadBankFile: %v", err)
	}
	if _, err := a.CompareBank(core.MappingJSON{}); err == nil || err.Error() != want {
		t.Fatalf("CompareBank: %v", err)
	}
	if _, err := a.AddFromBank([]FromBank{{Ref: "x", Category: "Spesa"}}); err == nil || err.Error() != want {
		t.Fatalf("AddFromBank: %v", err)
	}
	if want == "app.bank_paused" {
		t.Fatal("message missing from the catalog")
	}
	if (&App{}).Info().Bank {
		t.Fatal("Info.Bank must be false while suspended")
	}
}
