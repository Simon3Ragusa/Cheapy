package core

import (
	"math"
	"slices"
	"strings"

	"FinanceTracker/i18n"
)

// Accounts: the places where money is held or owed (a bank, cash, credit usable at one shop only, money
// someone owes you; a debt is a negative amount). The app never connects to them: the person writes what
// each one showed at the initial setup and at each review, and their sum is the balance of that moment.
// Those values are snapshots with their date, never live balances: no transaction is ever given an account.
// New data, so English keys on disk too (one type for file and interface).
type Account struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"` // one of AccountKinds, "" = generic
}

// AccountValue: what an account showed at a setup or a review. Name and Kind are copied, so a later rename
// does not rewrite the history; the ID ties the history to the account.
type AccountValue struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Amount float64 `json:"amount"`
}

// AccountKinds: restricted (credit usable only somewhere) and receivable (owed to the person) are not cash
// at hand: the interface shows their subtotal apart. The others only choose the icon.
var AccountKinds = []string{"bank", "card", "cash", "wallet", "restricted", "receivable"}

// MergeAccounts checks the account list and the values written at a setup or a review, adds (or renames)
// the values' accounts in the list and returns the values' sum, added up in cents.
func MergeAccounts(reg []Account, vals []AccountValue) ([]Account, []AccountValue, float64, error) {
	reg = slices.Clone(reg)
	for i := range reg {
		reg[i].Name = strings.TrimSpace(reg[i].Name)
		if reg[i].ID == "" {
			reg[i].ID = NewID()
		}
	}
	out := make([]AccountValue, 0, len(vals))
	var cents int64
	for _, v := range vals {
		v.Name = strings.TrimSpace(v.Name)
		if v.Name == "" {
			return nil, nil, 0, i18n.Err("err.account_name")
		}
		if math.IsNaN(v.Amount) || math.IsInf(v.Amount, 0) || math.Abs(v.Amount) > 1e12 {
			return nil, nil, 0, i18n.Errorf("err.account_amount", v.Name)
		}
		if v.ID == "" {
			v.ID = NewID()
		}
		if slices.ContainsFunc(out, func(x AccountValue) bool { return x.ID == v.ID }) {
			return nil, nil, 0, i18n.Errorf("err.account_twice", v.Name)
		}
		c := int64(math.Round(v.Amount * 100))
		cents += c
		v.Amount = Round2(float64(c) / 100)
		out = append(out, v)
		a := Account{v.ID, v.Name, v.Kind}
		if i := slices.IndexFunc(reg, func(x Account) bool { return x.ID == v.ID }); i >= 0 {
			reg[i] = a
		} else {
			reg = append(reg, a)
		}
	}
	names := map[string]bool{}
	for i, a := range reg {
		if a.Name == "" {
			return nil, nil, 0, i18n.Err("err.account_name")
		}
		if !slices.Contains(AccountKinds, a.Kind) {
			reg[i].Kind = ""
		}
		if k := strings.ToLower(a.Name); names[k] {
			return nil, nil, 0, i18n.Errorf("err.account_twice", a.Name)
		} else {
			names[k] = true
		}
	}
	for i := range out {
		if !slices.Contains(AccountKinds, out[i].Kind) {
			out[i].Kind = ""
		}
	}
	return reg, out, Round2(float64(cents) / 100), nil
}
