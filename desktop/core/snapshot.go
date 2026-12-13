package core

import (
	"slices"
	"sort"
	"time"
)

// Data is everything the user interface shows (same shape as frontend/src/lib/types.ts).
type Data struct {
	Today                 string               `json:"today"`
	EstimatedBalanceToday float64              `json:"estimated_balance_today"`
	Settings              map[string]any       `json:"settings"`
	Categories            []CategoryJSON       `json:"categories"`
	FixedCosts            []FixedCostJSON      `json:"fixed_costs"`
	Budget                BudgetJSON           `json:"budget"`
	Months                map[string]MonthData `json:"months"`
	Forecast              ForecastData         `json:"forecast"`
	Review                ReviewData           `json:"review"`
}

type TransactionJSON struct {
	Ref      string  `json:"ref"`
	Date     string  `json:"date"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Note     string  `json:"note"`
	Source   string  `json:"source"`
}

type BudgetLineJSON struct {
	Name      string  `json:"name"` // stored key: TotalExpensesKey is the total (the interface translates it)
	Base      float64 `json:"base"`
	CarryIn   float64 `json:"carry_in"`
	Spent     float64 `json:"spent"`
	Budget    float64 `json:"budget"`
	Remaining float64 `json:"remaining"`
	Ratio     float64 `json:"ratio"`
	Over      bool    `json:"over"`
}

type MonthData struct {
	Year         int               `json:"year"`
	Month        int               `json:"month"`
	Name         string            `json:"name"`
	Expenses     float64           `json:"expenses"`
	Income       float64           `json:"income"`
	Comparison   *Comparison       `json:"comparison"`
	Budget       []BudgetLineJSON  `json:"budget"`
	Transactions []TransactionJSON `json:"transactions"`
}

type ForecastData struct {
	Today               string            `json:"today"`
	Ready               bool              `json:"ready"`
	Start               string            `json:"start"`
	End                 string            `json:"end"`
	UpdatedTo           string            `json:"updated_to"`
	PayDay              int               `json:"pay_day"`
	PayDayAuto          bool              `json:"pay_day_auto"`
	BalanceToday        float64           `json:"balance_today"`
	BalanceBeforeSalary *float64          `json:"balance_before_salary"`
	SavingsGoal         float64           `json:"savings_goal"`
	Target              float64           `json:"target"`
	FixedNet            float64           `json:"fixed_net"`
	Available           float64           `json:"available"`
	PerDay              float64           `json:"per_day"`
	PerDayLimit         float64           `json:"per_day_limit"`
	VariableExpenses    float64           `json:"variable_expenses"`
	TotalExpenses       float64           `json:"total_expenses"`
	Income              float64           `json:"income"`
	DailyAverage        float64           `json:"daily_average"`
	PeriodDays          int               `json:"period_days"`
	DaysLeft            int               `json:"days_left"`
	DaysWithData        int               `json:"days_with_data"`
	DaysBehind          int               `json:"days_behind"`
	DaysToProject       int               `json:"days_to_project"`
	ExpectedBalance     float64           `json:"expected_balance"`
	ExpectedSavings     *float64          `json:"expected_savings"`
	Margin              float64           `json:"margin"`
	RedDay              *string           `json:"red_day"`
	Outcome             string            `json:"outcome"`
	FewData             bool              `json:"few_data"`
	OutcomeText         string            `json:"outcome_text"`
	UpcomingFixed       []TransactionJSON `json:"upcoming_fixed"`
	Extraordinary       []TransactionJSON `json:"extraordinary"`
	Series              [][2]any          `json:"series"`
	Projection          [][2]any          `json:"projection"`
}

type CheckpointJSON struct {
	Date             string   `json:"date"`
	ActualBalance    float64  `json:"actual_balance"`
	EstimatedBalance float64  `json:"estimated_balance"`
	Adjustment       float64  `json:"adjustment"`
	AdjustmentRef    string   `json:"adjustment_ref"`
	Expenses         float64  `json:"expenses"`
	Income           float64  `json:"income"`
	NTransactions    int      `json:"n_transactions"`
	Note             string   `json:"note"`
	CreatedAt        string   `json:"created_at"`
	ID               string   `json:"id"`
	ValidatedBalance float64  `json:"validated_balance"`
	Drift            *float64 `json:"drift"`

	Accounts []AccountValue `json:"accounts"`
}

type ReviewData struct {
	Start       string            `json:"start"`
	Checkpoints []CheckpointJSON  `json:"checkpoints"`
	Pending     []TransactionJSON `json:"pending"`
}

func txJSON(m Transaction) TransactionJSON {
	return TransactionJSON{m.Ref, ISOMinutes(m.Date), m.Type, m.Category, Round2(m.Amount), m.Note, m.Source}
}

func txsJSON(txs []Transaction) []TransactionJSON {
	out := make([]TransactionJSON, 0, len(txs))
	for _, m := range txs {
		out = append(out, txJSON(m))
	}
	return out
}

func byDate(txs []Transaction) []Transaction {
	sort.SliceStable(txs, func(i, j int) bool { return txs[i].Date.Before(txs[j].Date) })
	return txs
}

func isoDate(t time.Time) string { return t.Format("2006-01-02") }

func seriesJSON(points []Point) [][2]any {
	out := make([][2]any, 0, len(points))
	for _, p := range points {
		out = append(out, [2]any{isoDate(p.Day), p.Value})
	}
	return out
}

// Snapshot computes all the data for the interface.
func (s *Service) Snapshot() (*Data, error) {
	today := Day(s.Today())
	now := EndOfDay(today)
	budget, err := s.Store.Budget()
	if err != nil {
		return nil, err
	}

	months := map[string]MonthData{}
	list := s.AvailableMonths()
	if current := ymOf(today); !slices.Contains(list, current) {
		list = append(list, current) // the current month is always there, even without a statement
	}
	for _, ym := range list {
		txs := byDate(s.MonthTransactions(ym))
		exp, inc := Totals(txs)
		var cmp *Comparison
		if c := s.PreviousComparison(ym); c != nil {
			cmp = &Comparison{Round2(c.Expenses), Round2(c.Income), c.Label}
		}
		lines := []BudgetLineJSON{}
		for _, v := range s.BudgetStatus(budget, ym) {
			lines = append(lines, BudgetLineJSON{v.Name, v.Base, v.CarryIn, Round2(v.Spent), v.Budget(),
				v.Remaining(), RoundN(v.Ratio(), 4), v.Over()})
		}
		months[ym.Key()] = MonthData{ym.Year, ym.Month, MonthLabel(ym), Round2(exp), Round2(inc), cmp, lines,
			txsJSON(txs)}
	}

	p := s.Forecast()
	day, auto := s.PayDay(nil)
	var rd *string
	if g := p.RedDay(); g != nil {
		v := isoDate(*g)
		rd = &v
	}
	fc := ForecastData{
		Today: isoDate(p.Today), Ready: p.Ready(), Start: isoDate(p.Start), End: isoDate(p.End), UpdatedTo: isoDate(p.UpdatedTo),
		PayDay: day, PayDayAuto: auto, BalanceToday: p.BalanceToday, BalanceBeforeSalary: p.BalanceBeforeSalary,
		SavingsGoal: p.SavingsGoal, Target: p.Target(), FixedNet: p.FixedNet(),
		Available: p.Available(), PerDay: p.PerDay(), PerDayLimit: p.PerDayLimit(),
		VariableExpenses: p.VariableExpenses, TotalExpenses: p.TotalExpenses, Income: p.Income,
		DailyAverage: p.DailyAverage(), PeriodDays: p.PeriodDays(),
		DaysLeft: p.DaysLeft(), DaysWithData: p.DaysWithData(), DaysBehind: p.DaysBehind(),
		DaysToProject: p.DaysToProject(), ExpectedBalance: p.ExpectedBalance(),
		ExpectedSavings: p.ExpectedSavings(), Margin: p.Margin(), RedDay: rd, Outcome: p.Outcome(),
		FewData: p.FewData(), OutcomeText: p.OutcomeText(),
		UpcomingFixed: txsJSON(p.UpcomingFixed), Extraordinary: txsJSON(p.Extraordinary),
		Series: seriesJSON(p.Series), Projection: seriesJSON(p.Projection()),
	}

	reviewStart := s.ReviewStart()
	cps := []CheckpointJSON{}
	for _, c := range s.Checkpoints() {
		cps = append(cps, CheckpointJSON{c.Date, c.ActualBalance, c.EstimatedBalance, c.Adjustment, c.AdjustmentRef,
			c.Expenses, c.Income, c.NTransactions, c.Note, c.CreatedAt, c.ID, c.ValidatedBalance(), s.Drift(c), c.Accounts})
	}

	balance, _ := s.EstimatedBalance(now)
	return &Data{
		Today: isoDate(today), EstimatedBalanceToday: Round2(balance), Settings: settingsMap(s.Settings), Categories: CategoriesJSON(s.Categories),
		FixedCosts: FixedCostsJSON(s.FixedCosts), Budget: BudgetJSON(budget), Months: months, Forecast: fc,
		Review: ReviewData{ISOMinutes(reviewStart), cps, txsJSON(byDate(s.TransactionsBetween(reviewStart, now)))},
	}, nil
}
