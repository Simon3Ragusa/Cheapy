// Package core is the heart of Cheapy: it reads and writes the data files (monthly Excel
// statements and JSON configuration) and does every calculation (balance, budget, forecast, reviews).
// It knows nothing about the user interface.
package core

import (
	"fmt"
	"time"
)

// Values stored in the files: they never change, whatever the language of the app.
const (
	Expense = "Spesa"
	Income  = "Guadagno"

	SourceFixed      = "Costo fisso"
	SourceManual     = "Manuale"
	SourceTelegram   = "Telegram"
	SourceAdjustment = "Rettifica"
	SourceBank       = "Banca"
)

// Transaction is a row of the Transactions sheet of a monthly statement.
type Transaction struct {
	Date     time.Time
	Type     string // Expense | Income
	Category string
	Amount   float64 // always positive: the sign comes from Type
	Note     string
	Source   string // Telegram | fixed cost | manual | adjustment | bank
	Ref      string // unique key: "TG-<id>", "FIX-<id>-<YYYYMM>", "MAN-...", "ADJ-..."
}

// Signed is the amount with its sign: negative for expenses.
func (m Transaction) Signed() float64 {
	if m.Type == Expense {
		return -m.Amount
	}
	return m.Amount
}

func (m Transaction) Month() YearMonth { return YearMonth{m.Date.Year(), int(m.Date.Month())} }

// YearMonth identifies a monthly statement.
type YearMonth struct{ Year, Month int }

func (a YearMonth) Before(b YearMonth) bool {
	return a.Year < b.Year || (a.Year == b.Year && a.Month < b.Month)
}
func (a YearMonth) Next() YearMonth {
	if a.Month == 12 {
		return YearMonth{a.Year + 1, 1}
	}
	return YearMonth{a.Year, a.Month + 1}
}
func (a YearMonth) Prev() YearMonth {
	if a.Month == 1 {
		return YearMonth{a.Year - 1, 12}
	}
	return YearMonth{a.Year, a.Month - 1}
}
func (a YearMonth) Key() string { return fmt.Sprintf("%04d-%02d", a.Year, a.Month) }
func (a YearMonth) Days() int {
	return time.Date(a.Year, time.Month(a.Month)+1, 0, 0, 0, 0, 0, time.Local).Day()
}

// MonthsBetween lists the months from the one of d0 to the one of d1, both included.
func MonthsBetween(d0, d1 time.Time) []YearMonth {
	var out []YearMonth
	end := YearMonth{d1.Year(), int(d1.Month())}
	for ym := (YearMonth{d0.Year(), int(d0.Month())}); !end.Before(ym); ym = ym.Next() {
		out = append(out, ym)
	}
	return out
}

// Day returns midnight (local time) of the day of t.
func Day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// DayInMonth is day d of the month, moved to the last day if the month is shorter.
func DayInMonth(ym YearMonth, d int) time.Time {
	d = max(1, min(d, ym.Days()))
	return time.Date(ym.Year, time.Month(ym.Month), d, 0, 0, 0, 0, time.Local)
}

// EndOfDay is the last instant of the day (like datetime.max.time() in the old Python version).
func EndOfDay(t time.Time) time.Time {
	return Day(t).Add(24*time.Hour - time.Microsecond)
}
