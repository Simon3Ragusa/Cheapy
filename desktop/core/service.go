package core

import (
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"Cheapy/i18n"
)

// Service brings together configuration and statements and does the calculations.
type Service struct {
	Store      *Store
	Settings   Settings
	Categories []Category
	FixedCosts []FixedCost
	Today      func() time.Time // replaceable in tests
	Telegram   Telegram         // nil if not configured

	mu      sync.Mutex
	cache   map[string]cacheEntry
	logOnce sync.Once
	logQ    chan string
}

type cacheEntry struct {
	mod  time.Time
	size int64
	txs  []Transaction
}

// NewService loads the configuration from the data folder.
func NewService(a *Store) (*Service, error) {
	s := &Service{Store: a, Today: time.Now, cache: map[string]cacheEntry{}}
	return s, s.Reload()
}

// Reload reads the configuration files again (after a change made from outside).
func (s *Service) Reload() error {
	var err error
	if s.Settings, err = s.Store.Settings(); err != nil {
		return err
	}
	if s.Categories, err = s.Store.Categories(); err != nil {
		return err
	}
	if s.FixedCosts, err = s.Store.FixedCosts(); err != nil {
		return err
	}
	return nil
}

func (s *Service) OutputDir() string { return s.Store.Resolve(s.Settings.OutputDir) }

// ------------------------------------------------------------------ reading

func (s *Service) AvailableMonths() []YearMonth { return ListMonths(s.OutputDir()) }

// MonthTransactions: the transactions of the month in file order (read again only if the file changed).
func (s *Service) MonthTransactions(ym YearMonth) []Transaction {
	path := MonthFile(s.OutputDir(), ym)
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	c, ok := s.cache[path]
	s.mu.Unlock()
	if !ok || !c.mod.Equal(st.ModTime()) || c.size != st.Size() {
		txs, err := ReadTransactions(path, s.Categories)
		if err != nil {
			return nil
		}
		c = cacheEntry{st.ModTime(), st.Size(), txs}
		s.mu.Lock()
		s.cache[path] = c
		s.mu.Unlock()
	}
	return slices.Clone(c.txs)
}

func (s *Service) PeriodTransactions(d0, d1 time.Time) []Transaction {
	g0, g1 := Day(d0), Day(d1)
	var out []Transaction
	for _, ym := range MonthsBetween(d0, d1) {
		for _, m := range s.MonthTransactions(ym) {
			if g := Day(m.Date); !g.Before(g0) && !g.After(g1) {
				out = append(out, m)
			}
		}
	}
	return out
}

// ------------------------------------------------------------------ balance

var isoFormats = []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05", "2006-01-02"}

// ParseISO reads the ISO dates saved in the JSON files (like Python's datetime.fromisoformat).
func ParseISO(v string) (time.Time, error) {
	for _, f := range isoFormats {
		if t, err := time.ParseInLocation(f, strings.TrimSpace(v), time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, i18n.Errorf("err.invalid_date", v)
}

func ISOMinutes(t time.Time) string { return t.Format("2006-01-02T15:04") }

func (s *Service) InitialBalanceDate() time.Time {
	t, err := ParseISO(s.Settings.InitialBalanceDate)
	if err != nil {
		return time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local)
	}
	return t
}

// EstimatedBalance: initial balance + transactions after its date up to `until`; ok=false if until precedes it.
func (s *Service) EstimatedBalance(until time.Time) (float64, bool) {
	d0 := s.InitialBalanceDate()
	if until.Before(d0) {
		return 0, false
	}
	balance := s.Settings.InitialBalance
	for _, ym := range MonthsBetween(d0, until) {
		for _, m := range s.MonthTransactions(ym) {
			if m.Date.After(d0) && !m.Date.After(until) {
				balance += m.Signed()
			}
		}
	}
	return balance, true
}

// ------------------------------------------------------------------ comparisons

func Totals(txs []Transaction) (expenses, income float64) {
	for _, m := range txs {
		if m.Type == Expense {
			expenses += m.Amount
		}
	}
	for _, m := range txs {
		if m.Type == Income {
			income += m.Amount
		}
	}
	return
}

type Comparison struct {
	Expenses float64 `json:"expenses"`
	Income   float64 `json:"income"`
	Label    string  `json:"label"`
}

// PreviousComparison: totals of the month before (for the current month, only up to the same day).
func (s *Service) PreviousComparison(ym YearMonth) *Comparison {
	today := s.Today()
	prev := ym.Prev()
	if !slices.Contains(s.AvailableMonths(), prev) {
		return nil
	}
	txs := s.MonthTransactions(prev)
	name := MonthName(prev.Month)
	if i18n.Lang() == i18n.Italian { // inside a sentence Italian months are lowercase, English ones never
		name = strings.ToLower(name)
	}
	label := name
	if ym == (YearMonth{today.Year(), int(today.Month())}) {
		txs = slices.DeleteFunc(txs, func(m Transaction) bool { return m.Date.Day() > today.Day() })
		label = i18n.T("compare.same_period", name)
	}
	sp, gu := Totals(txs)
	return &Comparison{sp, gu, label}
}

// ------------------------------------------------------------------ budget

// TotalExpensesKey is the budget line of the total (a key saved in stato.json: it never changes).
const TotalExpensesKey = "Totale spese"

type BudgetLine struct {
	Name    string
	Base    float64
	CarryIn float64
	Spent   float64
}

func (v BudgetLine) Budget() float64    { return Round2(v.Base + v.CarryIn) }
func (v BudgetLine) Remaining() float64 { return Round2(v.Budget() - v.Spent) }
func (v BudgetLine) Over() bool         { return v.Spent > v.Budget()+0.005 }
func (v BudgetLine) Ratio() float64 {
	if b := v.Budget(); b > 0 {
		return v.Spent / b
	}
	if v.Spent > 0 {
		return 1
	}
	return 0
}

// LineName is the name shown for a budget line (the total is translated).
func LineName(key string) string {
	if key == TotalExpensesKey {
		return i18n.T("budget.total")
	}
	return key
}

func spentPerLine(txs []Transaction) map[string]float64 {
	out := map[string]float64{TotalExpensesKey: 0}
	for _, m := range txs {
		if m.Type == Expense {
			out[m.Category] += m.Amount
			out[TotalExpensesKey] += m.Amount
		}
	}
	return out
}

func budgetLines(b Budget) OrderedMap {
	var out OrderedMap
	if b.Total != 0 {
		out.Set(TotalExpensesKey, b.Total)
	}
	for _, k := range b.Categories.Keys {
		if v := b.Categories.Values[k]; v != 0 {
			out.Set(k, v)
		}
	}
	return out
}

func (s *Service) BudgetStatus(b Budget, ym YearMonth) []BudgetLine {
	lines := budgetLines(b)
	spent := spentPerLine(s.MonthTransactions(ym))
	carry := map[string]float64{}
	if b.CarryOver {
		months := slices.DeleteFunc(s.AvailableMonths(), func(m YearMonth) bool { return !m.Before(ym) })
		slices.Reverse(months) // from the oldest
		for _, m := range months {
			sp := spentPerLine(s.MonthTransactions(m))
			for _, k := range lines.Keys {
				carry[k] += lines.Values[k] - sp[k]
			}
		}
	}
	var out []BudgetLine
	for _, k := range lines.Keys {
		out = append(out, BudgetLine{k, lines.Values[k], Round2(carry[k]), Round2(spent[k])})
	}
	return out
}

// ------------------------------------------------------------------ forecast

// SalaryDates: dates of the salaries in the last `months` statements up to today, in order.
func (s *Service) SalaryDates(months int) []time.Time {
	today := Day(s.Today())
	current := YearMonth{today.Year(), int(today.Month())}
	var out []time.Time
	n := 0
	for _, ym := range s.AvailableMonths() {
		if current.Before(ym) {
			continue
		}
		if n++; n > months {
			break
		}
		for _, m := range s.MonthTransactions(ym) {
			if m.Type == Income && m.Category == s.Settings.SalaryCategory && !Day(m.Date).After(today) {
				out = append(out, Day(m.Date))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// PayDay: (day, true if derived from the last recorded salary).
func (s *Service) PayDay(dates []time.Time) (int, bool) {
	if s.Settings.PayDay != 0 {
		return s.Settings.PayDay, false
	}
	if dates == nil {
		dates = s.SalaryDates(3)
	}
	return AutoPayDay(dates), true
}

// UpdatedTo: the day of the last export from Telegram (today if unknown).
func (s *Service) UpdatedTo() time.Time {
	if sb, err := s.Store.Bookmark(s.Settings); err == nil && sb.ExportedAt != "" {
		if t, err := ParseISO(sb.ExportedAt); err == nil {
			return Day(t)
		}
	}
	return Day(s.Today())
}

func (s *Service) Forecast() *Forecast {
	today := Day(s.Today())
	ds := s.SalaryDates(3)
	day, _ := s.PayDay(ds)
	start, end := PayPeriod(today, day, ds)
	var txs []Transaction
	for _, ym := range MonthsBetween(start, end) {
		txs = append(txs, s.MonthTransactions(ym)...)
	}
	return ComputeForecast(today, start, end, txs, s.EstimatedBalance, s.InitialBalanceDate(), s.FixedCosts, s.Categories,
		s.Settings.SalaryCategory, s.UpdatedTo(), s.Settings.SavingsGoal, s.Settings.ExtraordinaryThreshold)
}

// ------------------------------------------------------------------ review

func (s *Service) Checkpoints() []Checkpoint {
	c, _ := s.Store.Checkpoints()
	return c
}

// ReviewStart: the last checkpoint, or the date of the initial balance.
func (s *Service) ReviewStart() time.Time {
	if cps := s.Checkpoints(); len(cps) > 0 {
		if t, err := ParseISO(cps[len(cps)-1].Date); err == nil {
			return t
		}
	}
	return s.InitialBalanceDate()
}

// TransactionsBetween: transactions dated in (after, until].
func (s *Service) TransactionsBetween(after, until time.Time) []Transaction {
	return slices.DeleteFunc(s.PeriodTransactions(after, until), func(m Transaction) bool {
		return !m.Date.After(after) || m.Date.After(until)
	})
}

// Drift: how much the balance at the checkpoint has changed since it was validated.
func (s *Service) Drift(cp Checkpoint) *float64 {
	t, err := ParseISO(cp.Date)
	if err != nil {
		return nil
	}
	now, ok := s.EstimatedBalance(t)
	if !ok {
		return nil
	}
	v := Round2(now - cp.ValidatedBalance())
	return &v
}

// ------------------------------------------------------------------ numbers

// Round2 rounds to 2 decimals like Python's round(x, 2) (on the exact binary value, half to even).
func Round2(x float64) float64 { return RoundN(x, 2) }

func RoundN(x float64, n int) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64)
	if v == 0 {
		return 0 // no -0
	}
	return v
}

// Euro formats an amount in the current language: 1.234,56 € (Italian) or €1,234.56 (English);
// with − for negatives if `sign`.
func Euro(v float64, sign bool) string {
	s := strconv.FormatFloat(math.Abs(v), 'f', 2, 64)
	whole, dec := s[:len(s)-3], s[len(s)-2:]
	thousands, decimal := ".", ","
	if i18n.Lang() == i18n.English {
		thousands, decimal = ",", "."
	}
	var b strings.Builder
	for i, c := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(thousands)
		}
		b.WriteRune(c)
	}
	out := b.String() + decimal + dec + " €"
	if i18n.Lang() == i18n.English {
		out = "€" + b.String() + decimal + dec
	}
	if sign && v < 0 {
		return "−" + out
	}
	return out
}

// MonthName: the name of month m (1-12) in the current language.
func MonthName(m int) string { return i18n.T(fmt.Sprintf("month.%d", m)) }

// MonthLabel: "October 2026".
func MonthLabel(ym YearMonth) string { return fmt.Sprintf("%s %d", MonthName(ym.Month), ym.Year) }
