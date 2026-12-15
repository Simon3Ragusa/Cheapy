package core

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"Cheapy/i18n"
)

// Chat automations, run periodically while the app is open: commands (/balance, /budget, ...),
// monthly report, review reminder, budget alerts. The texts follow the language of the app; the
// commands are understood in every language.

// command: the canonical name (the key of its texts) and the names it answers to.
type command struct {
	key     string
	aliases []string
}

var commands = []command{
	{"balance", []string{"/saldo", "/balance"}},
	{"budget", []string{"/budget"}},
	{"forecast", []string{"/previsione", "/forecast"}},
	{"month", []string{"/mese", "/month"}},
	{"report", []string{"/report"}},
	{"help", []string{"/aiuto", "/help"}},
}

// Commands: (command, description) in the current language, for the help and the settings page.
func Commands() [][2]string {
	var out [][2]string
	for _, c := range commands {
		out = append(out, [2]string{i18n.T("cmd." + c.key), i18n.T("cmd." + c.key + ".help")})
	}
	return out
}

// euroLog: Euro with the ASCII "-" sign for negative amounts.
func euroLog(v float64) string {
	if v < 0 && Round2(v) != 0 {
		return "-" + Euro(v, false)
	}
	return Euro(v, false)
}

func percent(x float64) string { return strconv.FormatFloat(x*100, 'f', 0, 64) + "%" }

func change(now, before float64) string {
	if before == 0 {
		return ""
	}
	d := (now - before) / before
	arrow := "▲"
	if d < 0 {
		arrow = "▼"
	}
	return arrow + " " + percent(math.Abs(d))
}

// DaysLeftInMonth: days left in the month, today included.
func DaysLeftInMonth(ym YearMonth, today time.Time) int {
	current := ymOf(today)
	if ym.Before(current) {
		return 0
	}
	if current.Before(ym) {
		return ym.Days()
	}
	return ym.Days() - today.Day() + 1
}

type Automations struct{ S *Service }

func (a Automations) BalanceText(now time.Time) string {
	s := a.S
	balance, _ := s.EstimatedBalance(now)
	lines := []string{i18n.T("chat.balance", euroLog(balance))}
	if cp := s.LastCheckpoint(); cp != nil {
		d, _ := ParseISO(cp.Date)
		lines = append(lines, i18n.T("chat.last_review", d.Format("02/01/2006"),
			euroLog(cp.ActualBalance), int(now.Sub(d).Hours()/24)))
	} else {
		lines = append(lines, i18n.T("chat.no_review"))
	}
	lines = append(lines, i18n.T("chat.to_review", len(s.TransactionsBetween(s.ReviewStart(), now))))
	return strings.Join(lines, "\n")
}

func (a Automations) BudgetLines(lines []BudgetLine) []string {
	b, _ := a.S.Store.Budget()
	threshold := float64(b.AlertThreshold)
	if threshold == 0 {
		threshold = 80
	}
	var out []string
	for _, v := range lines {
		icon := "🟢"
		if v.Over() {
			icon = "🔴"
		} else if v.Ratio() >= threshold/100 {
			icon = "🟡"
		}
		rest := i18n.T("chat.left", euroLog(v.Remaining()))
		if v.Over() {
			rest = i18n.T("chat.over", euroLog(-v.Remaining()))
		}
		carry := ""
		if v.CarryIn != 0 {
			carry = i18n.T("chat.carry", euroLog(v.CarryIn))
		}
		out = append(out, fmt.Sprintf("%s %s: %s / %s%s · %s · %s", icon, LineName(v.Name), euroLog(v.Spent), euroLog(v.Budget()),
			carry, percent(v.Ratio()), rest))
	}
	return out
}

func (a Automations) BudgetText(ym YearMonth, today time.Time) string {
	b, _ := a.S.Store.Budget()
	lines := a.S.BudgetStatus(b, ym)
	if len(lines) == 0 {
		return i18n.T("chat.no_budget")
	}
	out := append([]string{i18n.T("chat.budget_title", MonthLabel(ym))}, a.BudgetLines(lines)...)
	dd := DaysLeftInMonth(ym, today)
	for _, v := range lines {
		if v.Name == TotalExpensesKey && dd > 0 && v.Remaining() > 0 {
			out = append(out, i18n.T("chat.per_day", euroLog(v.Remaining()/float64(dd)), dd))
		}
	}
	return strings.Join(out, "\n")
}

func (a Automations) ForecastText() string {
	p := a.S.Forecast()
	if !p.Ready() {
		return i18n.T("chat.fc_waiting", p.End.Format("02/01"))
	}
	icon := map[string]string{"ok": "🟢", "tight": "🟡", "red": "🔴"}[p.Outcome()]
	last := p.End.AddDate(0, 0, -1)
	lines := []string{i18n.T("chat.fc_title", p.End.Format("02/01"), p.DaysLeft())}
	switch {
	case p.PerDay() > 0:
		lines = append(lines, i18n.T("chat.fc_per_day", euroLog(p.PerDay()), last.Format("02/01"), euroLog(p.SavingsGoal)))
	case p.PerDayLimit() > 0:
		lines = append(lines, i18n.T("chat.fc_limit", euroLog(p.SavingsGoal), euroLog(p.PerDayLimit())))
	default:
		lines = append(lines, i18n.T("chat.fc_not_enough"))
	}
	lines = append(lines, i18n.T("chat.fc_pace", euroLog(p.BalanceToday), euroLog(p.DailyAverage())))
	lines = append(lines, icon+" "+p.OutcomeText())
	if p.DaysBehind() > 0 {
		lines = append(lines, i18n.T("chat.fc_behind", p.UpdatedTo.Format("02/01")))
	}
	return strings.Join(lines, "\n")
}

func (a Automations) MonthText(ym YearMonth, full bool, now time.Time) string {
	s := a.S
	txs := s.MonthTransactions(ym)
	exp, inc := Totals(txs)
	chExp, chInc := "", ""
	if c := s.PreviousComparison(ym); c != nil {
		if v := change(exp, c.Expenses); v != "" {
			chExp = fmt.Sprintf(" (%s vs %s)", v, c.Label)
		}
		if v := change(inc, c.Income); v != "" {
			chInc = fmt.Sprintf(" (%s vs %s)", v, c.Label)
		}
	}
	title := "chat.summary_title"
	if full {
		title = "chat.report_title"
	}
	lines := []string{i18n.T(title, MonthLabel(ym)), i18n.T("chat.expenses", euroLog(exp)) + chExp,
		i18n.T("chat.income", euroLog(inc)) + chInc, i18n.T("chat.month_balance", euroLog(inc-exp))}
	if full {
		perCat := map[string]float64{}
		var order []string
		for _, m := range txs {
			if m.Type == Expense {
				if _, ok := perCat[m.Category]; !ok {
					order = append(order, m.Category)
				}
				perCat[m.Category] += m.Amount
			}
		}
		sort.SliceStable(order, func(i, j int) bool { return perCat[order[i]] > perCat[order[j]] })
		if len(order) > 3 {
			order = order[:3]
		}
		if len(order) > 0 {
			lines = append(lines, "", i18n.T("chat.top_categories"))
			for i, n := range order {
				lines = append(lines, fmt.Sprintf("%d. %s: %s (%s)", i+1, n, euroLog(perCat[n]), percent(perCat[n]/exp)))
			}
		}
		b, _ := s.Store.Budget()
		if bl := s.BudgetStatus(b, ym); len(bl) > 0 {
			ok := 0
			for _, v := range bl {
				if !v.Over() {
					ok++
				}
			}
			lines = append(lines, "", i18n.T("chat.budgets_kept", ok, len(bl)))
			lines = append(lines, a.BudgetLines(bl)...)
		}
		var adj []string
		for _, m := range txs {
			if IsAdjustmentCategory(m.Category) {
				adj = append(adj, fmt.Sprintf("• %s: %s (%s)", m.Category, euroLog(m.Amount), m.Date.Format("02/01")))
			}
		}
		if len(adj) > 0 {
			lines = append(append(lines, "", i18n.T("chat.review_diffs")), adj...)
		}
		end := time.Date(ym.Year, time.Month(ym.Month), ym.Days(), 23, 59, 0, 0, time.Local)
		if now.Before(end) {
			end = now
		}
		if balance, ok := s.EstimatedBalance(end); ok {
			lines = append(lines, "", i18n.T("chat.end_balance", euroLog(balance)))
		}
	}
	return strings.Join(lines, "\n")
}

func (a Automations) HelpText() string {
	lines := []string{i18n.T("chat.help_title")}
	for _, c := range Commands() {
		lines = append(lines, c[0]+" — "+c[1])
	}
	return strings.Join(lines, "\n")
}

// commandKey: the canonical command of a message ("" if unknown).
func commandKey(text string) string {
	cmd := ""
	if f := strings.Fields(text); len(f) > 0 {
		cmd = strings.Split(strings.ToLower(f[0]), "@")[0]
	}
	for _, c := range commands {
		if slices.Contains(c.aliases, cmd) {
			return c.key
		}
	}
	return ""
}

func (a Automations) Reply(text string, now time.Time) string {
	switch commandKey(text) {
	case "balance":
		return a.BalanceText(now)
	case "budget":
		return a.BudgetText(ymOf(now), now)
	case "forecast":
		return a.ForecastText()
	case "month":
		return a.MonthText(ymOf(now), false, now)
	case "report":
		return a.MonthText(ymOf(now).Prev(), true, now)
	}
	return a.HelpText()
}

// BudgetAlerts: the text of the alerts to send (empty if none); updates `state`.
func (a Automations) BudgetAlerts(state *ChatState, today time.Time) string {
	b, _ := a.S.Store.Budget()
	empty := b.Total == 0
	for _, v := range b.Categories.Values {
		if v != 0 {
			empty = false
		}
	}
	if b.AlertThreshold == 0 || empty {
		return ""
	}
	ym := today.Format("2006-01")
	if state.BudgetAlerts == nil {
		state.BudgetAlerts = map[string]map[string]int{}
	}
	sent := state.BudgetAlerts[ym]
	if sent == nil {
		sent = map[string]int{}
		state.BudgetAlerts[ym] = sent
	}
	var fresh []BudgetLine
	for _, v := range a.S.BudgetStatus(b, ymOf(today)) {
		level := 0
		if v.Ratio() >= 1 {
			level = 100
		} else if v.Ratio()*100 >= float64(b.AlertThreshold) {
			level = b.AlertThreshold
		}
		if level > sent[v.Name] {
			sent[v.Name] = level
			fresh = append(fresh, v)
		}
	}
	if len(fresh) == 0 {
		return ""
	}
	return strings.Join(append([]string{i18n.T("chat.budget_alert")}, a.BudgetLines(fresh)...), "\n")
}

// DaysSinceReview: (days passed, start, true if there is already a review).
func (s *Service) DaysSinceReview(now time.Time) (int, time.Time, bool) {
	start := s.ReviewStart()
	return int(now.Sub(start).Hours() / 24), start, s.LastCheckpoint() != nil
}

func (a Automations) Reminder(state *ChatState, now time.Time) string {
	days := a.S.Settings.ReviewReminderDays
	if days <= 0 || state.ReminderSent == now.Format("2006-01-02") {
		return ""
	}
	passed, start, cp := a.S.DaysSinceReview(now)
	if passed < days {
		return ""
	}
	state.ReminderSent = now.Format("2006-01-02")
	since := "chat.since_initial"
	if cp {
		since = "chat.since_review"
	}
	return i18n.T("chat.reminder", passed, i18n.T(since), start.Format("02/01/2006"))
}

// Run does every check and sends the messages; returns the texts sent. Blocking (network).
func (a Automations) Run(now time.Time) ([]string, error) {
	s := a.S
	if s.Telegram == nil {
		return nil, nil
	}
	state, _ := s.Store.ChatState()
	var sent []string
	send := func(text string) error {
		if err := s.Telegram.Send(LogPrefix + " " + text); err != nil {
			return err
		}
		sent = append(sent, text)
		return s.Store.SaveChatState(state) // after each message: an error does not repeat the previous ones
	}
	if s.Settings.ChatCommands {
		if state.LastCommandID == 0 { // first time: start from now, not from the old messages
			id, err := s.Telegram.LastID()
			if err != nil {
				return sent, err
			}
			state.LastCommandID = id
			s.Store.SaveChatState(state)
		} else {
			msgs, err := s.Telegram.Download(state.LastCommandID)
			if err != nil {
				return sent, err
			}
			for _, m := range msgs {
				state.LastCommandID = max(state.LastCommandID, m.ID)
				if strings.HasPrefix(strings.TrimSpace(m.Text), CmdPrefix) {
					if err := send(a.Reply(m.Text, now)); err != nil {
						return sent, err
					}
				}
			}
			s.Store.SaveChatState(state)
		}
	}
	if s.Settings.MonthlyReport {
		prev := ymOf(now).Prev()
		if !slices.Contains(state.ReportsSent, prev.Key()) && slices.Contains(s.AvailableMonths(), prev) {
			state.ReportsSent = append(state.ReportsSent, prev.Key())
			if err := send(a.MonthText(prev, true, now)); err != nil {
				return sent, err
			}
		}
	}
	if t := a.Reminder(&state, now); t != "" {
		if err := send(t); err != nil {
			return sent, err
		}
	}
	if t := a.BudgetAlerts(&state, now); t != "" {
		if err := send(t); err != nil {
			return sent, err
		}
	}
	return sent, s.Store.SaveChatState(state)
}
