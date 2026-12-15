package core

import (
	"bytes"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"Cheapy/i18n"
)

// Import of the bank statement (CSV/XLSX) and comparison with the recorded transactions.

const ToleranceDays = 4

// withdrawals and transfers between own accounts: not expenses to record
var reIgnored = regexp.MustCompile(`(?i)\bprelievo\b|\bprel\.|\bgiroconto\b|\bwithdrawal\b|\btransfer between\b`)

// Header names of the columns, as banks write them (Italian and English).
var (
	kDate    = []string{"data operazione", "data contabile", "data registrazione", "data", "date", "booking date", "transaction date", "data valuta", "valuta", "value date"}
	kAmount  = []string{"importo", "importo (eur)", "importo eur", "importo in euro", "amount", "ammontare"}
	kCredits = []string{"entrate", "avere", "accrediti", "accredito", "dare/avere +", "credit", "credits", "money in", "paid in"}
	kDebits  = []string{"uscite", "dare", "addebiti", "addebito", "debit", "debits", "money out", "paid out"}
	kDescr   = []string{"descrizione operazione", "descrizione", "causale", "dettagli", "operazione", "description", "details", "reference", "beneficiario", "payee", "esercente", "merchant", "concetto"}
)

// UnrecognizedFormat: the file cannot be read as a bank statement.
type UnrecognizedFormat struct{ Msg string }

func (e UnrecognizedFormat) Error() string { return e.Msg }

// BankCell is a cell of a bank statement: text, or a number if it was a number in the file (xlsx).
type BankCell struct {
	Text   string
	Number *float64
}

func (c BankCell) empty() bool { return c.Number == nil && strings.TrimSpace(c.Text) == "" }

type BankTable struct {
	Header []string     `json:"header"`
	Rows   [][]BankCell `json:"-"`
}

// Mapping: which column holds what. The JSON tags are the stored format of banca_mappature.json.
type Mapping struct {
	Date        *int  `json:"data"`
	Amount      *int  `json:"importo"` // a single signed column...
	Credits     *int  `json:"entrate"` // ...or two separate columns
	Debits      *int  `json:"uscite"`
	Description []int `json:"descrizione"`
}

func (m Mapping) Complete() bool {
	return m.Date != nil && (m.Amount != nil || (m.Credits != nil && m.Debits != nil))
}

type BankTransaction struct {
	Date        time.Time `json:"-"`
	Amount      float64   `json:"amount"` // signed: negative = money out
	Description string    `json:"description"`
}

// Ref: sha1 of "date|amount|description", stable across imports.
func (m BankTransaction) Ref() string {
	h := sha1.Sum([]byte(fmt.Sprintf("%s|%.2f|%s", m.Date.Format("2006-01-02"), m.Amount, m.Description)))
	return "BANK-" + hex.EncodeToString(h[:])[:10]
}

func findColumn(header []string, keys []string, skip map[int]bool) *int {
	h := make([]string, len(header))
	for i, x := range header {
		h[i] = Normalize(x)
	}
	for _, k := range keys {
		for i, x := range h {
			if x == k && !skip[i] {
				return &i
			}
		}
	}
	for _, k := range keys {
		for i, x := range h {
			if strings.Contains(x, k) && !skip[i] {
				return &i
			}
		}
	}
	return nil
}

func headerRow(rows [][]BankCell) int {
	amountKeys := append(append(append([]string{}, kAmount...), kCredits...), kDebits...)
	for i, r := range rows {
		if i >= 40 {
			break
		}
		hasDate, hasAmount := false, false
		for _, c := range r {
			x := Normalize(c.Text)
			if strings.HasPrefix(x, "data") || strings.Contains(x, "date") || x == "valuta" {
				hasDate = true
			}
			for _, k := range amountKeys {
				if strings.Contains(x, k) {
					hasAmount = true
				}
			}
		}
		if hasDate && hasAmount {
			return i
		}
	}
	return 0
}

// decode: UTF-8 (with or without BOM), otherwise Windows-1252.
func decode(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(b) {
		return string(b)
	}
	cp := []rune{'€', '�', '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', '�', 'Ž', '�',
		'�', '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', '�', 'ž', 'Ÿ'}
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x80 && c < 0xA0 {
			sb.WriteRune(cp[c-0x80])
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

// separator: the one that appears the same number of times (>0) in most of the first lines.
func separator(text string) rune {
	lines := strings.Split(text, "\n")
	if len(lines) > 30 {
		lines = lines[:30]
	}
	best, score := ';', -1
	for _, d := range []string{";", ",", "\t", "|"} {
		counts := map[int]int{}
		for _, r := range lines {
			if strings.TrimSpace(r) != "" {
				counts[strings.Count(r, d)]++
			}
		}
		top, n := 0, 0
		for k, v := range counts {
			if k > 0 && v > n {
				top, n = k, v
			}
		}
		if top > 0 && n > score {
			best, score = []rune(d)[0], n
		}
	}
	return best
}

func ReadBankTable(path string) (*BankTable, error) {
	var rows [][]BankCell
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".xlsx":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sh := f.GetSheetList()[0]
		raw, err := f.GetRows(sh, excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, err
		}
		for i, r := range raw {
			var row []BankCell
			for j, v := range r {
				c := BankCell{Text: v}
				if typ, _ := f.GetCellType(sh, cell(j+1, i+1)); typ == excelize.CellTypeNumber ||
					typ == excelize.CellTypeUnset || typ == excelize.CellTypeDate {
					if n, err := strconv.ParseFloat(v, 64); err == nil {
						c.Number = &n
					}
				}
				row = append(row, c)
			}
			rows = append(rows, row)
		}
	case ".csv", ".txt":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		text := decode(b)
		r := csv.NewReader(strings.NewReader(text))
		r.Comma, r.FieldsPerRecord, r.LazyQuotes = separator(text), -1, true
		all, err := r.ReadAll()
		if err != nil {
			return nil, UnrecognizedFormat{i18n.T("bank.csv_unreadable", err.Error())}
		}
		for _, rr := range all {
			row := make([]BankCell, len(rr))
			for j, v := range rr {
				row[j] = BankCell{Text: v}
			}
			rows = append(rows, row)
		}
	case ".xls":
		return nil, UnrecognizedFormat{i18n.T("bank.xls")}
	default:
		return nil, UnrecognizedFormat{i18n.T("bank.unsupported", ext)}
	}
	var full [][]BankCell
	for _, r := range rows {
		for _, c := range r {
			if !c.empty() {
				full = append(full, r)
				break
			}
		}
	}
	if len(full) == 0 {
		return nil, UnrecognizedFormat{i18n.T("bank.empty")}
	}
	i := headerRow(full)
	t := &BankTable{}
	for j, c := range full[i] {
		h := strings.TrimSpace(c.Text)
		if c.empty() {
			h = i18n.T("bank.column", j+1)
		}
		t.Header = append(t.Header, h)
	}
	for _, r := range full[i+1:] {
		for len(r) < len(t.Header) {
			r = append(r, BankCell{})
		}
		t.Rows = append(t.Rows, r)
	}
	return t, nil
}

// ------------------------------------------------------------------ mappings

func signature(header []string) string {
	var p []string
	for _, h := range header {
		p = append(p, Normalize(h))
	}
	return strings.Join(p, "|")
}

func (a *Store) mappings() map[string]Mapping {
	m := map[string]Mapping{}
	readJSON(a.file("banca_mappature.json"), &m)
	return m
}

func (a *Store) RememberMapping(header []string, m Mapping) error {
	all := a.mappings()
	all[signature(header)] = m
	return writeJSON(a.file("banca_mappature.json"), all)
}

func (a *Store) GuessMapping(header []string) Mapping {
	if m, ok := a.mappings()[signature(header)]; ok {
		return m
	}
	var m Mapping
	used := map[int]bool{}
	mark := func(p *int) {
		if p != nil {
			used[*p] = true
		}
	}
	m.Date = findColumn(header, kDate, used)
	mark(m.Date)
	m.Amount = findColumn(header, kAmount, used)
	if m.Amount == nil {
		m.Credits = findColumn(header, kCredits, used)
		mark(m.Credits)
		m.Debits = findColumn(header, kDebits, used)
	}
	mark(m.Amount)
	mark(m.Debits)
	m.Description = []int{}
	if d := findColumn(header, kDescr, used); d != nil {
		m.Description = []int{*d}
	}
	return m
}

// ------------------------------------------------------------------ conversion

func ParseNumber(c BankCell) (float64, bool) {
	if c.Number != nil {
		return *c.Number, true
	}
	s := c.Text
	for _, x := range []string{"€", "EUR", " ", " "} {
		s = strings.ReplaceAll(s, x, "")
	}
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "+" {
		return 0, false
	}
	neg := strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")
	s = strings.Trim(s, "()")
	switch {
	case strings.Contains(s, ",") && strings.Contains(s, "."):
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case strings.Contains(s, ","):
		s = strings.ReplaceAll(s, ",", ".")
	case reThousands.MatchString(s):
		s = strings.ReplaceAll(s, ".", "")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

var bankDateFormats = []string{"02/01/2006", "02/01/06", "02-01-2006", "02.01.2006", "2006-01-02", "2006/01/02", "02-01-06"}

func ParseBankDate(c BankCell) (time.Time, bool) {
	if c.Number != nil && *c.Number > 1 && *c.Number < 2958466 {
		if t, err := excelize.ExcelDateToTime(*c.Number, false); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), true
		}
	}
	s := strings.TrimSpace(c.Text)
	if i := strings.Index(s, " "); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "T"); i >= 0 {
		s = s[:i]
	}
	for _, f := range bankDateFormats {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// Convert: (transactions, rows skipped because they have no valid date/amount).
func Convert(t *BankTable, m Mapping) ([]BankTransaction, int) {
	var out []BankTransaction
	skipped := 0
	col := func(r []BankCell, i *int) BankCell {
		if i == nil || *i >= len(r) {
			return BankCell{}
		}
		return r[*i]
	}
	for _, r := range t.Rows {
		d, okD := ParseBankDate(col(r, m.Date))
		var amt float64
		okA := false
		if m.Amount != nil {
			amt, okA = ParseNumber(col(r, m.Amount))
		} else {
			cr, okC := ParseNumber(col(r, m.Credits))
			db, okB := ParseNumber(col(r, m.Debits))
			if (okC && cr != 0) || (okB && db != 0) {
				amt, okA = math.Abs(cr)-math.Abs(db), true
			}
		}
		if !okD || !okA || amt == 0 {
			skipped++
			continue
		}
		var parts []string
		for _, i := range m.Description {
			if c := col(r, &i); !c.empty() {
				parts = append(parts, strings.TrimSpace(c.Text))
			}
		}
		out = append(out, BankTransaction{d, Round2(amt), reSpaces.ReplaceAllString(strings.Join(parts, " · "), " ")})
	}
	return out, skipped
}

// ------------------------------------------------------------------ comparison

type Match struct {
	Bank     BankTransaction
	Recorded Transaction
}

type BankComparison struct {
	Start, End   time.Time
	Matched      []Match
	OnlyBank     []BankTransaction // to record?
	OnlyRecorded []Transaction     // cash or mistakes
	Ignored      []BankTransaction // withdrawals, transfers
}

// CompareBank matches every bank transaction with a recorded one with the same amount and a close date.
func CompareBank(bank []BankTransaction, recorded []Transaction, tolerance int) (*BankComparison, error) {
	if len(bank) == 0 {
		return nil, i18n.Err("bank.no_transactions")
	}
	p0, p1 := bank[0].Date, bank[0].Date
	for _, m := range bank {
		if m.Date.Before(p0) {
			p0 = m.Date
		}
		if m.Date.After(p1) {
			p1 = m.Date
		}
	}
	res := &BankComparison{Start: p0, End: p1}
	var cand []Transaction
	for _, m := range recorded {
		g := Day(m.Date)
		if m.Amount != 0 && !g.Before(p0.AddDate(0, 0, -tolerance)) && !g.After(p1) {
			cand = append(cand, m)
		}
	}
	free := map[int]bool{}
	byRef := map[string]int{}
	for i, m := range cand {
		free[i] = true
		if strings.HasPrefix(m.Ref, "BANK-") {
			byRef[m.Ref] = i
		}
	}
	sorted := append([]BankTransaction(nil), bank...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date.Before(sorted[j].Date) })
	for _, mb := range sorted {
		if mb.Amount < 0 && reIgnored.MatchString(mb.Description) {
			res.Ignored = append(res.Ignored, mb)
			continue
		}
		i, ok := byRef[mb.Ref()]
		if !ok || !free[i] {
			typ := Income
			if mb.Amount < 0 {
				typ = Expense
			}
			i, ok = -1, false
			best := 0
			for j := range cand { // at equal distance the first one wins
				if !free[j] || cand[j].Type != typ || math.Abs(cand[j].Amount-math.Abs(mb.Amount)) >= 0.005 {
					continue
				}
				dist := days(Day(cand[j].Date), mb.Date)
				if dist < 0 {
					dist = -dist
				}
				if dist <= tolerance && (!ok || dist < best) {
					i, ok, best = j, true, dist
				}
			}
		}
		if !ok {
			res.OnlyBank = append(res.OnlyBank, mb)
		} else {
			delete(free, i)
			res.Matched = append(res.Matched, Match{mb, cand[i]})
		}
	}
	for j, m := range cand {
		if free[j] && !Day(m.Date).Before(p0) {
			res.OnlyRecorded = append(res.OnlyRecorded, m)
		}
	}
	sort.SliceStable(res.OnlyRecorded, func(i, j int) bool { return res.OnlyRecorded[i].Date.Before(res.OnlyRecorded[j].Date) })
	return res, nil
}

// GuessCategory: a category of the right type whose name or alias appears in the description.
func GuessCategory(mb BankTransaction, categories []Category) string {
	descr := Normalize(mb.Description)
	for _, c := range categories {
		if (c.Type == Income) != (mb.Amount > 0) {
			continue
		}
		for _, k := range append([]string{c.Name}, c.Aliases...) {
			if k != "" && strings.Contains(descr, Normalize(k)) {
				return c.Name
			}
		}
	}
	return ""
}
