package core

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"

	"FinanceTracker/i18n"
)

// Monthly statements: one file per month, EstrattoConto_<Mese><Anno>.xlsx (Italian) or
// Statement_<Month><Year>.xlsx (English). The Transactions sheet is the source of truth the app reads back.
// Files written in either language are always readable, whatever the language of the app.

// Columns of the Transactions sheet: the position is fixed, the header follows the language.
const (
	colN = iota
	colDate
	colWeek
	colWeekday
	colType
	colCategory
	colAmount
	colNote
	colSource
	colRef
	nCols
)

func colKey(c int) string { return fmt.Sprintf("col.%d", c) }

// TxHeaders: the headers of the Transactions sheet in the current language.
func TxHeaders() []string {
	out := make([]string, nCols)
	for c := range out {
		out[c] = i18n.T(colKey(c))
	}
	return out
}

var reFile = regexp.MustCompile(`^(EstrattoConto|Statement)_([A-Za-z]+)(\d{4})\.xlsx$`)

// fileName: the name of a new statement file in the current language.
func fileName(ym YearMonth) string {
	return fmt.Sprintf("%s_%s%d.xlsx", i18n.T("file.statement"), MonthName(ym.Month), ym.Year)
}

// monthOf: the month of a statement file name, written in any language.
func monthOf(name string) (YearMonth, bool) {
	m := reFile.FindStringSubmatch(name)
	if m == nil {
		return YearMonth{}, false
	}
	for i := 1; i <= 12; i++ {
		if slices.Contains(i18n.All(fmt.Sprintf("month.%d", i)), m[2]) {
			y, _ := strconv.Atoi(m[3])
			return YearMonth{y, i}, true
		}
	}
	return YearMonth{}, false
}

// MonthFile: the statement of the month; an existing file keeps its name (in whatever language it was
// created), a new one is named in the current language.
func MonthFile(dir string, ym YearMonth) string {
	entries, _ := os.ReadDir(dir)
	for _, v := range entries {
		if got, ok := monthOf(v.Name()); ok && got == ym {
			return filepath.Join(dir, v.Name())
		}
	}
	return filepath.Join(dir, fileName(ym))
}

// ListMonths: the months with a statement, from the most recent.
func ListMonths(dir string) []YearMonth {
	var out []YearMonth
	entries, _ := os.ReadDir(dir)
	for _, v := range entries {
		if ym, ok := monthOf(v.Name()); ok && !slices.Contains(out, ym) {
			out = append(out, ym)
		}
	}
	slices.SortFunc(out, func(a, b YearMonth) int {
		if a == b {
			return 0
		}
		if b.Before(a) {
			return -1
		}
		return 1
	})
	return out
}

// Week of the month (Monday-Sunday, cut at the edges of the month).
type Week struct {
	N          int
	Start, End time.Time
}

func MonthWeeks(ym YearMonth) []Week {
	var out []Week
	last := DayInMonth(ym, 31)
	d, n := DayInMonth(ym, 1), 1
	for int(d.Month()) == ym.Month && d.Year() == ym.Year {
		wd := (int(d.Weekday()) + 6) % 7 // Monday = 0
		end := d.AddDate(0, 0, 6-wd)
		if end.After(last) {
			end = last
		}
		out = append(out, Week{n, d, end})
		d, n = end.AddDate(0, 0, 1), n+1
	}
	return out
}

func WeekOf(d time.Time) int {
	g := Day(d)
	for _, s := range MonthWeeks(YearMonth{d.Year(), int(d.Month())}) {
		if !g.Before(s.Start) && !g.After(s.End) {
			return s.N
		}
	}
	return 0
}

// WeekdayName: the name of the day (Monday...) in the current language.
func WeekdayName(d time.Time) string {
	return i18n.T(fmt.Sprintf("weekday.%d", (int(d.Weekday())+6)%7+1))
}

// TypeLabel / SourceLabel: how a stored value is written in the Excel file in the current language.
func TypeLabel(v string) string   { return label("type", v) }
func SourceLabel(v string) string { return label("source", v) }

func label(kind, v string) string {
	if k := kind + "." + v; i18n.Has(k) {
		return i18n.T(k)
	}
	return v
}

// labels: "kind|label in any language, lower case" -> stored value.
var labels = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for _, k := range i18n.Keys() {
		if kind, v, ok := strings.Cut(k, "."); ok && (kind == "type" || kind == "source") {
			for _, t := range i18n.All(k) {
				out[kind+"|"+strings.ToLower(t)] = v
			}
		}
	}
	return out
})

// parseLabel: the stored value of a label written in any language (unknown labels stay as they are).
func parseLabel(kind, v string) string {
	v = strings.TrimSpace(v)
	if stored, ok := labels()[kind+"|"+strings.ToLower(v)]; ok {
		return stored
	}
	return v
}

// ------------------------------------------------------------------ reading

var dateFormats = []string{"02/01/2006 15:04", "02/01/2006", "2006-01-02 15:04", "2006-01-02"}

// cellDate reads the raw value of the Date column: an Excel serial number or text.
func cellDate(v string) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, false
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		t, err := excelize.ExcelDateToTime(f, false)
		if err != nil {
			return time.Time{}, false
		}
		t = t.Round(time.Second)
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local), true
	}
	for _, f := range dateFormats {
		if t, err := time.ParseInLocation(f, v, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ReadTransactions reads the Transactions sheet of a statement (no error if the file does not exist);
// rows it cannot interpret are skipped, so it is only for showing data, never for rewriting it.
func ReadTransactions(path string, categories []Category) ([]Transaction, error) {
	return readTransactions(path, categories, false)
}

// readTransactions with `strict`: a row with data that cannot be interpreted is an error instead of being
// skipped (only truly empty rows are), as are missing Date/Category/Amount columns.
func readTransactions(path string, categories []Category, strict bool) ([]Transaction, error) {
	f, err := excelize.OpenFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	defer f.Close()
	sheet := ""
	for _, n := range i18n.All("sheet.transactions") {
		if idx, _ := f.GetSheetIndex(n); idx >= 0 {
			sheet = n
			break
		}
	}
	if sheet == "" {
		return nil, fmt.Errorf("%s: %s", filepath.Base(path), i18n.T("err.no_tx_sheet"))
	}
	rows, err := f.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	types := map[string]string{}
	for _, c := range categories {
		types[c.Name] = c.Type
	}
	// header -> column, whatever the language it was written in
	idx := map[int]int{}
	for i, h := range rows[0] {
		for c := 0; c < nCols; c++ {
			if _, seen := idx[c]; !seen && slices.Contains(i18n.All(colKey(c)), strings.TrimSpace(h)) {
				idx[c] = i
			}
		}
	}
	if strict {
		for _, c := range []int{colDate, colCategory, colAmount} {
			if _, ok := idx[c]; !ok {
				return nil, fmt.Errorf("%s: %s", filepath.Base(path), i18n.T("err.no_tx_column", i18n.T(colKey(c))))
			}
		}
	}
	get := func(r []string, col int, def string) string {
		if i, ok := idx[col]; ok && i < len(r) && r[i] != "" {
			return r[i]
		}
		return def
	}
	var out []Transaction
	for n, r := range rows[1:] {
		date, ok := cellDate(get(r, colDate, ""))
		amt, cat := strings.TrimSpace(get(r, colAmount, "")), strings.TrimSpace(get(r, colCategory, ""))
		amount, err := strconv.ParseFloat(amt, 64)
		if !ok || cat == "" || err != nil || strict && (math.IsNaN(amount) || math.IsInf(amount, 0)) {
			if strict && strings.TrimSpace(strings.Join(r, "")) != "" {
				return nil, fmt.Errorf("%s: %s", filepath.Base(path), i18n.T("err.bad_tx_row", n+2))
			}
			continue
		}
		typ := parseLabel("type", get(r, colType, ""))
		if typ == "" {
			if typ = types[cat]; typ == "" {
				typ = Expense
			}
		}
		out = append(out, Transaction{Date: date, Type: typ, Category: cat,
			Amount: math.Abs(amount), Note: get(r, colNote, ""), Source: parseLabel("source", get(r, colSource, SourceManual)),
			Ref: get(r, colRef, "")})
	}
	return out, nil
}
