package core

import (
	"encoding/json"
	"testing"
)

// The review's balance is the sum of the accounts written now, in cents, debts included; the adjustment
// is only on the total, and a later rename does not rewrite the review.
func TestCheckpointWithAccounts(t *testing.T) {
	s := emptyService(t)
	s.AddTransactions([]Transaction{mov("2026-11-05", "Spesa", 100)})
	vals := []AccountValue{
		{Name: " Conto ", Kind: "bank", Amount: 900.1},
		{Name: "Contanti", Kind: "cash", Amount: 0.2},
		{Name: "Prestito", Kind: "nonsense", Amount: -50.3},
		{Name: "Buono", Kind: "restricted", Amount: 0}, // zero is a value, not a blank
	}
	cp, err := s.CreateCheckpoint(dt("2026-11-10T12:00"), 12345, true, "", vals)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "sum, not the single balance", cp.ActualBalance, 850)
	equal(t, "adjustment on the total", cp.Adjustment, -50)
	equal(t, "values", []any{cp.Accounts[0].Name, cp.Accounts[2].Kind, len(cp.Accounts)}, []any{"Conto", "", 4})
	reg := s.Settings.Accounts
	equal(t, "registry", len(reg), 4)

	// rename in a later review: the earlier one keeps its label, the ID ties them
	renamed := []AccountValue{{ID: reg[0].ID, Name: "Banca", Kind: "bank", Amount: 800}}
	if _, err := s.CreateCheckpoint(dt("2026-11-11T12:00"), 0, false, "", renamed); err != nil {
		t.Fatal(err)
	}
	cps := s.Checkpoints()
	equal(t, "old label", cps[0].Accounts[0].Name, "Conto")
	equal(t, "same id", cps[1].Accounts[0].ID, cps[0].Accounts[0].ID)
	equal(t, "only what was written now", cps[1].ActualBalance, 800)
	equal(t, "renamed, others kept", []any{s.Settings.Accounts[0].Name, len(s.Settings.Accounts)}, []any{"Banca", 4})

	// no accounts: the single balance, as always
	cp3, err := s.CreateCheckpoint(dt("2026-11-12T08:00"), 700, false, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "single", []any{cp3.ActualBalance, len(cp3.Accounts)}, []any{700, 0})
}

func TestMergeAccountsRejects(t *testing.T) {
	for name, vals := range map[string][]AccountValue{
		"blank name": {{Name: " ", Amount: 1}},
		"same name":  {{Name: "A", Amount: 1}, {Name: "a", Amount: 2}},
		"same id":    {{ID: "x", Name: "A", Amount: 1}, {ID: "x", Name: "B", Amount: 2}},
	} {
		if _, _, _, err := MergeAccounts(nil, vals); err == nil {
			t.Error(name)
		}
	}
	_, _, sum, _ := MergeAccounts(nil, []AccountValue{{Name: "A", Amount: 0.1}, {Name: "B", Amount: 0.2}, {Name: "C", Amount: -0.3}})
	equal(t, "cents", sum, 0)
}

// Files of older versions (no accounts) read as before, and write nothing new.
func TestAccountsOldFiles(t *testing.T) {
	var cp Checkpoint
	if err := json.Unmarshal([]byte(`{"data":"2026-11-10T12:00","saldo_reale":850,"id":"a1"}`), &cp); err != nil {
		t.Fatal(err)
	}
	equal(t, "old checkpoint", []any{cp.ActualBalance, len(cp.Accounts)}, []any{850, 0})
	b, _ := json.Marshal(DefaultSettings("it"))
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if _, ok := m["conti"]; ok {
		t.Error("no accounts key for a single balance")
	}
}
