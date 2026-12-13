package core

import (
	"strings"
	"testing"
	"time"
)

// PerDay and PerDayLimit are spendable amounts (never below 0); Available, balance, outcome and average keep their sign.
func TestForecastPerDayNeverNegative(t *testing.T) {
	fixed := []Transaction{mov("2026-12-01", "Spesa", 300)}
	cases := []struct {
		name, today       string
		balance           float64
		fixed             []Transaction
		available, perDay float64
		limit, expected   float64
		outcome           string
	}{
		{"positive budget", "2026-11-20", 1500, nil, 230, 10, 65.22, 1500, "ok"},
		{"zero budget", "2026-11-20", 1270, nil, 0, 0, 55.22, 1270, "ok"},
		{"goal missed, solvent", "2026-11-20", 1200, nil, -70, 0, 52.17, 1200, "tight"},
		{"red", "2026-11-20", 100, fixed, -1470, 0, 0, -200, "red"},
		{"last day, goal missed", "2026-12-12", 1200, nil, -70, 0, 1200, 1200, "tight"},
		{"last day, budget left", "2026-12-12", 1300, nil, 30, 30, 1300, 1300, "ok"},
	}
	for _, c := range cases {
		before := 1000.0
		p := &Forecast{Today: dt(c.today), Start: dt("2026-11-13"), End: dt("2026-12-13"), UpdatedTo: dt(c.today),
			BalanceToday: c.balance, BalanceBeforeSalary: &before, SavingsGoal: 270, UpcomingFixed: c.fixed}
		got := []float64{p.Available(), p.PerDay(), p.PerDayLimit(), p.ExpectedBalance(), p.DailyAverage()}
		want := []float64{c.available, c.perDay, c.limit, c.expected, 0}
		equal(t, c.name, got, want)
		if p.Outcome() != c.outcome {
			t.Errorf("%s: outcome %s, want %s", c.name, p.Outcome(), c.outcome)
		}
	}
}

// The chat report and the snapshot agree with the clamped values: no negative "per day" anywhere.
func TestForecastReportCoherent(t *testing.T) {
	cases := []struct {
		name  string
		goal  float64
		extra []Transaction
		want  string
	}{
		{"positive", 270, nil, "Puoi spendere 27,39 € al giorno"},
		{"goal missed, solvent", 1000, nil, "al massimo 82,61 € al giorno"},
		{"red", 0, []Transaction{mov("2026-12-01", "Spesa", 2500)}, "Il saldo non basta"},
	}
	for _, c := range cases {
		s := emptyService(t)
		st := s.Settings
		st.SalaryCategory, st.SavingsGoal = "Stipendio", c.goal
		if err := s.SaveSettings(st); err != nil {
			t.Fatal(err)
		}
		s.AddTransactions(append([]Transaction{mov("2026-11-13", "Stipendio", 900)}, c.extra...))
		now := dt("2026-11-20T10:00")
		s.Today = func() time.Time { return now }
		text := Automations{s}.ForecastText()
		if !strings.Contains(text, c.want) {
			t.Errorf("%s: %q missing in:\n%s", c.name, c.want, text)
		}
		d, err := s.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		fc := d.Forecast
		p := s.Forecast()
		if fc.PerDay != p.PerDay() || fc.PerDayLimit != p.PerDayLimit() || fc.Available != p.Available() || fc.PerDay < 0 || fc.PerDayLimit < 0 {
			t.Errorf("%s: snapshot %v/%v/%v vs forecast %v/%v/%v", c.name, fc.PerDay, fc.PerDayLimit, fc.Available,
				p.PerDay(), p.PerDayLimit(), p.Available())
		}
	}
}
