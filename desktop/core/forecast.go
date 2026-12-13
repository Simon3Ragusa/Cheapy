package core

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"FinanceTracker/i18n"
)

// Spending forecast from payday to payday: how much can I spend per day until the next salary,
// and with how much will I get there at the current pace.

const (
	EarlySalaryDays = 7 // a salary up to 7 days before the expected day opens the new period
	FewDays         = 5 // below this the daily average is not reliable
)

// days: calendar days from d0 to d1 (in UTC, so daylight saving time does not matter).
func days(d0, d1 time.Time) int {
	a := time.Date(d0.Year(), d0.Month(), d0.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(d1.Year(), d1.Month(), d1.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

func ymOf(t time.Time) YearMonth { return YearMonth{t.Year(), int(t.Month())} }

// NominalPayDays: (last payday ≤ today, next one > today).
func NominalPayDays(today time.Time, day int) (time.Time, time.Time) {
	this := DayInMonth(ymOf(today), day)
	if !this.After(today) {
		return this, DayInMonth(ymOf(today).Next(), day)
	}
	return DayInMonth(ymOf(today).Prev(), day), this
}

// PayPeriod: the period [start, end) from payday to payday that contains today.
func PayPeriod(today time.Time, day int, salaryDates []time.Time) (time.Time, time.Time) {
	start, end := NominalPayDays(today, day)
	var early, arrived []time.Time
	for _, d := range salaryDates {
		if !d.Before(end.AddDate(0, 0, -EarlySalaryDays)) && !d.After(today) {
			early = append(early, d)
		}
	}
	if len(early) > 0 {
		return slices.MinFunc(early, time.Time.Compare), DayInMonth(ymOf(end).Next(), day)
	}
	for _, d := range salaryDates {
		if !d.Before(start.AddDate(0, 0, -EarlySalaryDays)) && !d.After(start) {
			arrived = append(arrived, d)
		}
	}
	if len(arrived) > 0 {
		start = slices.MinFunc(arrived, time.Time.Compare)
	}
	return start, end
}

func categoryTypes(categories []Category) map[string]string {
	t := map[string]string{}
	for _, c := range categories {
		t[c.Name] = c.Type
	}
	return t
}

func typeOf(types map[string]string, cat string) string {
	if t, ok := types[cat]; ok {
		return t
	}
	return Expense
}

// FixedToRecord: fixed costs (and fixed income) dated in [start, end) and not recorded yet.
func FixedToRecord(costs []FixedCost, start, end time.Time, existingRefs map[string]bool,
	categories []Category) []Transaction {
	types := categoryTypes(categories)
	var out []Transaction
	for _, ym := range MonthsBetween(start, end) {
		for _, cf := range costs {
			if !cf.AppliesTo(ym) {
				continue
			}
			d := DayInMonth(ym, cf.Day)
			ref := fmt.Sprintf("FIX-%s-%04d%02d", cf.ID, ym.Year, ym.Month)
			if !d.Before(start) && d.Before(end) && !existingRefs[ref] {
				out = append(out, Transaction{d, typeOf(types, cf.Category), cf.Category, cf.Amount,
					cf.Description, SourceFixed, ref})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

type Point struct {
	Day   time.Time
	Value float64
}

type Forecast struct {
	Today, Start, End   time.Time
	UpdatedTo           time.Time
	BalanceToday        float64
	BalanceBeforeSalary *float64
	SavingsGoal         float64
	UpcomingFixed       []Transaction
	VariableExpenses    float64
	Extraordinary       []Transaction
	TotalExpenses       float64
	Income              float64
	Series              []Point
}

// Ready: the balance before the salary that opened the period is known. Until then (the app was set up
// in the middle of a period) the target and the pace would be wrong: the forecast waits for the next salary.
func (p *Forecast) Ready() bool { return p.BalanceBeforeSalary != nil }

func (p *Forecast) PeriodDays() int   { return days(p.Start, p.End) }
func (p *Forecast) DaysLeft() int     { return max(days(p.Today, p.End), 1) }
func (p *Forecast) DaysWithData() int { return max(days(p.Start, p.UpdatedTo)+1, 1) }
func (p *Forecast) DaysBehind() int   { return max(days(p.UpdatedTo, p.Today), 0) }

func (p *Forecast) Target() float64 {
	base := 0.0
	if p.BalanceBeforeSalary != nil {
		base = *p.BalanceBeforeSalary
	}
	return Round2(base + p.SavingsGoal)
}

func (p *Forecast) FixedNet() float64 {
	t := 0.0
	for _, m := range p.UpcomingFixed {
		t += -m.Signed()
	}
	return Round2(t)
}

func (p *Forecast) Available() float64 {
	return Round2(p.BalanceToday - p.FixedNet() - p.Target())
}

// PerDay, PerDayLimit: amounts that can be spent, so never below 0 (Available keeps its sign).
func (p *Forecast) PerDay() float64 {
	return max(Round2(p.Available()/float64(p.DaysLeft())), 0)
}
func (p *Forecast) PerDayLimit() float64 {
	return max(Round2((p.BalanceToday-p.FixedNet())/float64(p.DaysLeft())), 0)
}
func (p *Forecast) DailyAverage() float64 {
	return Round2(p.VariableExpenses / float64(p.DaysWithData()))
}
func (p *Forecast) DaysToProject() int { return max(days(p.UpdatedTo, p.End)-1, 0) }
func (p *Forecast) ExpectedBalance() float64 {
	return Round2(p.BalanceToday - p.FixedNet() - p.DailyAverage()*float64(p.DaysToProject()))
}
func (p *Forecast) ExpectedSavings() *float64 {
	if p.BalanceBeforeSalary == nil {
		return nil
	}
	v := Round2(p.ExpectedBalance() - *p.BalanceBeforeSalary)
	return &v
}
func (p *Forecast) Margin() float64 { return Round2(p.ExpectedBalance() - p.Target()) }
func (p *Forecast) FewData() bool   { return p.DaysWithData() < FewDays }

// Projection: expected end-of-day balance from UpdatedTo to the day before payday.
func (p *Forecast) Projection() []Point {
	balance := p.BalanceToday
	upd := Day(p.UpdatedTo)
	sum := 0.0
	for _, m := range p.UpcomingFixed {
		if !Day(m.Date).After(upd) {
			sum += m.Signed()
		}
	}
	balance += sum
	out := []Point{{upd, Round2(balance)}}
	avg := p.DailyAverage()
	for d := upd.AddDate(0, 0, 1); d.Before(p.End); d = d.AddDate(0, 0, 1) {
		balance -= avg
		sum := 0.0
		for _, m := range p.UpcomingFixed {
			if Day(m.Date).Equal(d) {
				sum += m.Signed()
			}
		}
		balance += sum
		out = append(out, Point{d, Round2(balance)})
	}
	return out
}

func (p *Forecast) RedDay() *time.Time {
	for _, pt := range p.Projection() {
		if pt.Value < 0 {
			g := pt.Day
			return &g
		}
	}
	return nil
}

// Outcome: "ok" (goal reached), "tight" (not in the red, savings below the goal), "red".
func (p *Forecast) Outcome() string {
	if p.Margin() >= 0 {
		return "ok"
	}
	if p.ExpectedBalance() < 0 {
		return "red"
	}
	return "tight"
}

func (p *Forecast) OutcomeText() string {
	switch p.Outcome() {
	case "ok":
		return i18n.T("fc.ok", Euro(p.ExpectedBalance(), true), Euro(p.Margin(), true))
	case "tight":
		extra := ""
		if rp := p.ExpectedSavings(); rp != nil && *rp > 0 {
			extra = i18n.T("fc.tight_saving", Euro(*rp, true))
		} else if rp != nil {
			extra = i18n.T("fc.tight_nothing")
		}
		return i18n.T("fc.tight", Euro(p.ExpectedBalance(), true), extra, Euro(-p.Margin(), true))
	}
	when := ""
	if gr := p.RedDay(); gr != nil {
		when = i18n.T("fc.red_when", gr.Format("02/01"))
	}
	return i18n.T("fc.red", when, Euro(p.ExpectedBalance(), true))
}

// ComputeForecast computes the forecast for [start, end). `txs`: all the transactions of the months from start to end.
func ComputeForecast(today, start, end time.Time, txs []Transaction, balanceAt func(time.Time) (float64, bool),
	balanceSince time.Time, costs []FixedCost, categories []Category, salaryCategory string, updatedTo time.Time,
	goal, threshold float64) *Forecast {
	if updatedTo.Before(start) {
		updatedTo = start
	}
	if updatedTo.After(today) {
		updatedTo = today
	}
	balanceToday, okToday := balanceAt(EndOfDay(today))
	before, okBefore := balanceAt(Day(start).Add(-time.Second))
	if !okBefore && Day(start).Equal(Day(balanceSince)) {
		// set up on payday: if the salary was recorded after the initial balance, the balance just
		// before it is known (only the salary: a refund must not stand in for it)
		var first *time.Time
		for _, m := range txs {
			if m.Type == Income && m.Category == salaryCategory && Day(m.Date).Equal(Day(start)) && m.Date.After(balanceSince) &&
				(first == nil || m.Date.Before(*first)) {
				first = &m.Date
			}
		}
		if first != nil {
			before, okBefore = balanceAt(first.Add(-time.Second))
		}
	}
	excluded := map[string]bool{}
	for _, c := range categories {
		if c.ExcludeFromChart {
			excluded[c.Name] = true
		}
	}

	var inPeriod, expenses, variable, extraordinary []Transaction
	for _, m := range txs {
		if g := Day(m.Date); !g.Before(start) && !g.After(today) {
			inPeriod = append(inPeriod, m)
		}
	}
	for _, m := range inPeriod {
		if m.Type == Expense {
			expenses = append(expenses, m)
		}
	}
	for _, m := range expenses {
		if m.Source != SourceFixed && !excluded[m.Category] {
			variable = append(variable, m)
		}
	}
	isExtra := func(m Transaction) bool { return threshold != 0 && m.Amount >= threshold }
	for _, m := range variable {
		if isExtra(m) {
			extraordinary = append(extraordinary, m)
		}
	}

	// end-of-day balance, backwards from today's balance
	var series []Point
	if okToday {
		s, d := balanceToday, today
		for !d.Before(start) && !d.Before(Day(balanceSince)) {
			if !d.After(updatedTo) {
				series = append(series, Point{d, Round2(s)})
			}
			sum := 0.0
			for _, m := range txs {
				if Day(m.Date).Equal(d) && m.Date.After(balanceSince) {
					sum += m.Signed()
				}
			}
			s -= sum
			d = d.AddDate(0, 0, -1)
		}
		slices.Reverse(series)
	}

	refs := map[string]bool{}
	for _, m := range txs {
		refs[m.Ref] = true
	}
	fixed := FixedToRecord(costs, start, end, refs, categories)
	for _, m := range txs {
		if g := Day(m.Date); g.After(today) && g.Before(end) {
			fixed = append(fixed, m)
		}
	}
	sort.SliceStable(fixed, func(i, j int) bool { return fixed[i].Date.Before(fixed[j].Date) })

	var sv, st, inc float64
	for _, m := range variable {
		if !isExtra(m) {
			sv += m.Amount
		}
	}
	for _, m := range expenses {
		st += m.Amount
	}
	for _, m := range inPeriod {
		if m.Type == Income {
			inc += m.Amount
		}
	}
	sort.SliceStable(extraordinary, func(i, j int) bool { return extraordinary[i].Amount > extraordinary[j].Amount })

	p := &Forecast{Today: today, Start: start, End: end, UpdatedTo: updatedTo,
		SavingsGoal: goal, UpcomingFixed: fixed, VariableExpenses: Round2(sv),
		Extraordinary: extraordinary, TotalExpenses: Round2(st), Income: Round2(inc), Series: series}
	if okToday {
		p.BalanceToday = Round2(balanceToday)
	}
	if okBefore {
		v := Round2(before)
		p.BalanceBeforeSalary = &v
	}
	return p
}

// AutoPayDay: the day of the month of the last recorded salary (1 if there are none).
func AutoPayDay(dates []time.Time) int {
	if len(dates) == 0 {
		return 1
	}
	return slices.MaxFunc(dates, time.Time.Compare).Day()
}
