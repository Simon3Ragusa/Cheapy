package core

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"FinanceTracker/i18n"
)

// Actions that change the data.

// Telegram is the chat used as a "database" (implemented in the chat package, fake in the tests).
type Telegram interface {
	Download(minID int64) ([]RawMessage, error)
	Mark(marks map[int64][2]string) (int, error) // msg_id -> (current text, mark)
	Send(text string) error
	LastID() (int64, error)
}

func (s *Service) forget(ym YearMonth) {
	s.mu.Lock()
	delete(s.cache, MonthFile(s.OutputDir(), ym))
	s.mu.Unlock()
}

// readMonth reads the month for a rewrite: strictly and bypassing the cache. A month without a file is empty;
// a folder, file or row that cannot be read is an error, because rewriting would lose what was not read.
func (s *Service) readMonth(ym YearMonth) ([]Transaction, error) {
	dir := s.OutputDir()
	if _, err := os.ReadDir(dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return readTransactions(MonthFile(dir, ym), s.Categories, true)
}

// monthTxs: the transactions of one month, kept in the order of the months.
type monthTxs struct {
	ym  YearMonth
	txs []Transaction
}

// readAllMonths: every statement read strictly with `cats` (the types of rows without one), before anything
// is written or migrated.
func (s *Service) readAllMonths(cats []Category) ([]monthTxs, error) {
	dir := s.OutputDir()
	if _, err := os.ReadDir(dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []monthTxs
	for _, ym := range s.AvailableMonths() {
		txs, err := readTransactions(MonthFile(dir, ym), cats, true)
		if err != nil {
			return nil, err
		}
		out = append(out, monthTxs{ym, txs})
	}
	return out, nil
}

// write saves the month; a month left without transactions loses its file, so it is no longer listed.
func (s *Service) write(ym YearMonth, txs []Transaction) error {
	path := MonthFile(s.OutputDir(), ym)
	defer func() {
		s.mu.Lock()
		delete(s.cache, path)
		s.mu.Unlock()
	}()
	if len(txs) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return WriteMonth(path, ym, txs, s.Categories, time.Now())
}

// Log writes in the chat (in the background, in order) if enabled: a network error blocks nothing.
func (s *Service) Log(text string) {
	if !s.Settings.LogInChat || s.Telegram == nil {
		return
	}
	s.logOnce.Do(func() {
		s.logQ = make(chan string, 64)
		go func() {
			for t := range s.logQ {
				if tg := s.Telegram; tg != nil {
					_ = tg.Send(LogPrefix + " " + t)
				}
			}
		}()
	})
	select {
	case s.logQ <- text:
	default: // queue full: a log is lost, not the data
	}
}

func describe(m Transaction) string {
	v := m.Signed()
	sign := "+"
	if v < 0 {
		sign = "−"
	}
	out := i18n.T("log.tx", m.Category, sign+Euro(math.Abs(v), false), m.Date.Format("02/01/2006"))
	if m.Note != "" {
		out += " (" + m.Note + ")"
	}
	return out
}

// ------------------------------------------------------------------ fixed costs

// DueFixedCosts: fixed costs to record in the given months (date reached and not already there).
func DueFixedCosts(costs []FixedCost, months []YearMonth, existing map[YearMonth]map[string]bool,
	categories []Category, today time.Time) []Transaction {
	types := categoryTypes(categories)
	months = slices.Clone(months)
	sort.Slice(months, func(i, j int) bool { return months[i].Before(months[j]) })
	months = slices.Compact(months)
	var out []Transaction
	for _, ym := range months {
		for _, cf := range costs {
			if !cf.AppliesTo(ym) {
				continue
			}
			d := DayInMonth(ym, cf.Day)
			ref := fmt.Sprintf("FIX-%s-%04d%02d", cf.ID, ym.Year, ym.Month)
			if d.After(Day(today)) || existing[ym][ref] {
				continue
			}
			out = append(out, Transaction{d, typeOf(types, cf.Category), cf.Category, cf.Amount, cf.Description,
				SourceFixed, ref})
		}
	}
	return out
}

func (s *Service) existingRefs(months []YearMonth) map[YearMonth]map[string]bool {
	out := map[YearMonth]map[string]bool{}
	for _, ym := range months {
		r := map[string]bool{}
		for _, m := range s.MonthTransactions(ym) {
			r[m.Ref] = true
		}
		out[ym] = r
	}
	return out
}

// ------------------------------------------------------------------ additions

// AddTransactions adds to the statements of their months, skipping the refs already there.
func (s *Service) AddTransactions(txs []Transaction) ([]YearMonth, int, error) {
	byMonth := map[YearMonth][]Transaction{}
	var months []YearMonth
	for _, m := range txs {
		if _, ok := byMonth[m.Month()]; !ok {
			months = append(months, m.Month())
		}
		byMonth[m.Month()] = append(byMonth[m.Month()], m)
	}
	sort.Slice(months, func(i, j int) bool { return months[i].Before(months[j]) })
	added := 0
	for _, ym := range months {
		n, err := s.add(ym, byMonth[ym])
		if err != nil {
			return months, added, err
		}
		added += n
	}
	return months, added, nil
}

func (s *Service) add(ym YearMonth, txs []Transaction) (int, error) {
	existing, err := s.readMonth(ym)
	if err != nil {
		return 0, err
	}
	refs := map[string]bool{}
	for _, m := range existing {
		if m.Ref != "" {
			refs[m.Ref] = true
		}
	}
	var todo []Transaction
	for _, m := range txs {
		if m.Ref == "" || !refs[m.Ref] {
			todo = append(todo, m)
		}
	}
	return len(todo), s.write(ym, append(existing, todo...))
}

func (s *Service) AddManual(m Transaction) (Transaction, error) {
	if m.Ref == "" {
		m.Ref = "MAN-" + time.Now().Format("20060102150405.000000")
		m.Ref = strings.Replace(m.Ref, ".", "", 1)
	}
	if m.Source == "" {
		m.Source = SourceManual
	}
	if _, err := s.add(m.Month(), []Transaction{m}); err != nil {
		return m, err
	}
	s.Log(i18n.T("log.added_manual", describe(m)))
	return m, nil
}

func (s *Service) AddFromBank(txs []Transaction) ([]YearMonth, int, error) {
	months, n, err := s.AddTransactions(txs)
	if err == nil {
		lines := []string{i18n.T("log.added_bank")}
		for _, m := range txs {
			lines = append(lines, "• "+describe(m))
		}
		s.Log(strings.Join(lines, "\n"))
	}
	return months, n, err
}

// ------------------------------------------------------------------ changes

// DeleteTransaction deletes a transaction; a fixed cost is set to zero and marked "cancelled"
// (the row must stay, otherwise the next export would record it again).
func (s *Service) DeleteTransaction(ym YearMonth, ref string) error {
	txs, err := s.readMonth(ym)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(txs, func(m Transaction) bool { return m.Ref == ref })
	if i < 0 {
		return nil
	}
	log := i18n.T("log.deleted", describe(txs[i]))
	if strings.HasPrefix(ref, "FIX-") {
		txs[i].Amount = 0
		txs[i].Note = strings.TrimSpace(txs[i].Note + " " + i18n.T("note.cancelled"))
	} else {
		txs = slices.Delete(txs, i, i+1)
	}
	if err := s.write(ym, txs); err != nil {
		return err
	}
	s.Log(log)
	return nil
}

// EditTransaction replaces `old` (month + ref) with `edited`, also moving it to another month.
func (s *Service) EditTransaction(old, edited Transaction) error {
	if strings.HasPrefix(old.Ref, "FIX-") && edited.Month() != old.Month() {
		return i18n.Err("err.fixed_move")
	}
	edited.Ref = old.Ref
	if edited.Source == "" {
		edited.Source = old.Source
	}
	txs, err := s.readMonth(old.Month())
	if err != nil {
		return err
	}
	i := slices.IndexFunc(txs, func(m Transaction) bool { return m.Ref == old.Ref })
	if i < 0 {
		return i18n.Err("err.tx_not_found")
	}
	old = txs[i]
	if edited.Month() == old.Month() {
		txs[i] = edited
		if err := s.write(old.Month(), txs); err != nil {
			return err
		}
	} else {
		// both months read before writing; destination first: if it fails, the transaction stays where it was
		dest, err := s.readMonth(edited.Month())
		if err != nil {
			return err
		}
		if err := s.write(edited.Month(), append(dest, edited)); err != nil {
			return err
		}
		if err := s.write(old.Month(), slices.Delete(txs, i, i+1)); err != nil {
			return err
		}
	}
	s.Log(i18n.T("log.edited", describe(old), describe(edited)))
	return nil
}

// ApplyMonthFixedCosts records all the fixed costs of the month right away (even with a future date).
func (s *Service) ApplyMonthFixedCosts(ym YearMonth) (int, error) {
	due := DueFixedCosts(s.FixedCosts, []YearMonth{ym}, s.existingRefs([]YearMonth{ym}), s.Categories,
		time.Date(9999, 12, 31, 0, 0, 0, 0, time.Local))
	if len(due) == 0 {
		return 0, nil
	}
	return s.add(ym, due)
}

// RewriteAll rewrites every statement (after changes to the categories); `rename`: old -> new.
// Every month is read before the first write: one unreadable file stops everything.
func (s *Service) RewriteAll(rename map[string]string) error {
	all, err := s.readAllMonths(s.Categories)
	if err != nil {
		return err
	}
	return s.rewriteAll(all, rename)
}

func (s *Service) rewriteAll(all []monthTxs, rename map[string]string) error {
	types := categoryTypes(s.Categories)
	for _, m := range all {
		ym, txs := m.ym, m.txs
		for i := range txs {
			if n, ok := rename[txs[i].Category]; ok {
				txs[i].Category = n
				if t, ok := types[n]; ok {
					txs[i].Type = t
				}
			}
		}
		if err := s.write(ym, txs); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ configuration

func (s *Service) SaveSettings(n Settings) error {
	if err := s.Store.SaveSettings(n); err != nil {
		return err
	}
	s.Settings = n
	return nil
}

func (s *Service) SaveFixedCosts(c []FixedCost) error {
	for i := range c {
		if c[i].ID == "" {
			c[i].ID = NewID()
		}
	}
	if err := s.Store.SaveFixedCosts(c); err != nil {
		return err
	}
	s.FixedCosts = c
	return nil
}

// applyRenames brings the new category names into fixed costs, budget and salary category.
func (s *Service) applyRenames(rename map[string]string) error {
	if len(rename) == 0 {
		return nil
	}
	costs := slices.Clone(s.FixedCosts)
	changed := false
	for i := range costs {
		if n, ok := rename[costs[i].Category]; ok {
			costs[i].Category, changed = n, true
		}
	}
	if changed {
		if err := s.SaveFixedCosts(costs); err != nil {
			return err
		}
	}
	if b, err := s.Store.Budget(); err == nil {
		updated, changed := OrderedMap{}, false
		for _, k := range b.Categories.Keys {
			name := k
			if n, ok := rename[k]; ok {
				name, changed = n, true
			}
			updated.Set(name, b.Categories.Values[k])
		}
		if changed {
			b.Categories = updated
			if err := s.Store.SaveBudget(b); err != nil {
				return err
			}
		}
	}
	if n, ok := rename[s.Settings.SalaryCategory]; ok {
		st := s.Settings
		st.SalaryCategory = n
		return s.SaveSettings(st)
	}
	return nil
}

// SaveCategories saves and, when needed (renames or type changes), rewrites the statements.
func (s *Service) SaveCategories(c []Category, rename map[string]string) error {
	old := categoryTypes(s.Categories)
	changed := len(rename) > 0 || len(old) != len(c)
	for _, x := range c {
		if t, ok := old[x.Name]; !ok || t != x.Type {
			changed = true
		}
	}
	// statements read before saving anything (with the new categories, as the rewrite always did): an
	// unreadable one leaves configuration and files as they were
	var all []monthTxs
	if changed {
		var err error
		if all, err = s.readAllMonths(c); err != nil {
			return err
		}
	}
	if err := s.Store.SaveCategories(c); err != nil {
		return err
	}
	s.Categories = c
	if err := s.applyRenames(rename); err != nil {
		return err
	}
	if changed {
		return s.rewriteAll(all, rename)
	}
	return nil
}

// ------------------------------------------------------------------ review

func (s *Service) LastCheckpoint() *Checkpoint {
	if cps := s.Checkpoints(); len(cps) > 0 {
		return &cps[len(cps)-1]
	}
	return nil
}

// adjustmentCategory: the category for unrecorded expenses (or income), in whatever language it
// was created; created in the current language on first use.
func (s *Service) adjustmentCategory(typ string) (Category, error) {
	for _, c := range s.Categories {
		if c.Type == typ && IsAdjustmentCategory(c.Name) {
			return c, nil
		}
	}
	name := UnrecordedIncome()
	if typ == Expense {
		name = UnrecordedExpenses()
	}
	c := Category{Name: name, Type: typ, Aliases: []string{}}
	s.Categories = append(s.Categories, c)
	return c, s.Store.SaveCategories(s.Categories)
}

// CreateCheckpoint validates the situation at `when`; with `book` it records the difference between
// actual and estimated balance as an unrecorded expense (or income). With `accounts` (what each one shows
// now) the actual balance is their sum, and new or renamed accounts are saved in the settings.
func (s *Service) CreateCheckpoint(when time.Time, actual float64, book bool, note string, accounts []AccountValue) (_ Checkpoint, saveErr error) {
	when = when.Truncate(time.Minute)
	checkpoints, err := s.Store.Checkpoints()
	if err != nil {
		return Checkpoint{}, err
	}
	initialDate := s.InitialBalanceDate()
	start := initialDate
	if n := len(checkpoints); n > 0 {
		start, err = ParseISO(checkpoints[n-1].Date)
		if err != nil {
			return Checkpoint{}, err
		}
	}
	if !when.After(start) {
		return Checkpoint{}, i18n.Errorf("err.review_date", start.Format("02/01/2006 15:04"))
	}
	statements, err := s.readAllMonths(s.Categories)
	if err != nil {
		return Checkpoint{}, err
	}
	reg, accounts, sum, err := MergeAccounts(s.Settings.Accounts, accounts)
	if err != nil {
		return Checkpoint{}, err
	}
	if len(accounts) > 0 {
		actual = sum
		if !slices.Equal(reg, s.Settings.Accounts) {
			previous := s.Settings
			st := previous
			st.Accounts = reg
			if err := s.SaveSettings(st); err != nil {
				return Checkpoint{}, err
			}
			defer func() {
				if saveErr != nil {
					saveErr = errors.Join(saveErr, s.SaveSettings(previous))
				}
			}()
		}
	} else {
		accounts = nil
	}
	estimated := s.Settings.InitialBalance
	var txs, adjustmentMonth []Transaction
	for _, month := range statements {
		if month.ym == ymOf(when) {
			adjustmentMonth = month.txs
		}
		for _, tx := range month.txs {
			if tx.Date.After(initialDate) && !tx.Date.After(when) {
				estimated += tx.Signed()
			}
			if tx.Date.After(start) && !tx.Date.After(when) {
				txs = append(txs, tx)
			}
		}
	}
	exp, inc := Totals(txs)
	cp := Checkpoint{Date: ISOMinutes(when), ActualBalance: Round2(actual), EstimatedBalance: Round2(estimated),
		Expenses: Round2(exp), Income: Round2(inc), NTransactions: len(txs), Note: strings.TrimSpace(note),
		CreatedAt: ISOMinutes(time.Now()), ID: NewID(), Accounts: accounts}
	diff := Round2(cp.ActualBalance - cp.EstimatedBalance)
	var cat Category
	if book && diff != 0 {
		typ := Income
		if diff < 0 {
			typ = Expense
		}
		var err error
		if cat, err = s.adjustmentCategory(typ); err != nil {
			return cp, err
		}
		tx := Transaction{when, cat.Type, cat.Name, math.Abs(diff), i18n.T("note.adjustment", when.Format("02/01/2006")),
			SourceAdjustment, "ADJ-" + cp.ID}
		if _, err := s.add(tx.Month(), []Transaction{tx}); err != nil {
			return cp, err
		}
		cp.Adjustment, cp.AdjustmentRef = diff, tx.Ref
	}
	if err := s.Store.SaveCheckpoints(append(checkpoints, cp)); err != nil {
		if cp.AdjustmentRef != "" {
			err = errors.Join(err, s.write(ymOf(when), adjustmentMonth))
		}
		return cp, err
	}
	lines := []string{i18n.T("log.review", when.Format("02/01/2006 15:04")),
		i18n.T("log.review_balances", euroLog(cp.ActualBalance), euroLog(cp.EstimatedBalance))}
	if cp.Adjustment != 0 {
		lines = append(lines, i18n.T("log.review_adjustment", cat.Name, euroLog(math.Abs(cp.Adjustment))))
	}
	s.Log(strings.Join(lines, "\n"))
	return cp, nil
}

func (s *Service) DeleteCheckpoint(id string, deleteAdjustment bool) error {
	cps := s.Checkpoints()
	i := slices.IndexFunc(cps, func(c Checkpoint) bool { return c.ID == id })
	if i < 0 {
		return nil
	}
	if cp := cps[i]; deleteAdjustment && cp.AdjustmentRef != "" {
		if d, err := ParseISO(cp.Date); err == nil {
			if err := s.DeleteTransaction(ymOf(d), cp.AdjustmentRef); err != nil {
				return err
			}
		}
	}
	return s.Store.SaveCheckpoints(slices.Delete(cps, i, i+1))
}

// ------------------------------------------------------------------ export from Telegram

type ExportPreview struct {
	Bookmark       Bookmark
	Last           Bookmark // becomes the new bookmark
	FromStart      bool
	Valid          []ParsedMessage
	ToMap          []ParsedMessage // unknown category
	Invalid        []ParsedMessage
	Ambiguous      []ParsedMessage // a "TG-<id>" row of an older version has the same id: maybe this message, maybe another chat's
	Present        []ParsedMessage // already imported or linked (Matches[0] is the row)
	LinkedRefs     []string        // rows already linked, including from earlier exports
	AlreadyPresent int
	FixedCosts     []Transaction
	Channel        int64 // the chat it was read from: ConfirmExport refuses it for any other chat
}

// Choices for a message in ConfirmExport; "" keeps the usual one (import, or discard if it cannot be imported;
// later for the ambiguous and the deferred ones).
const (
	ChoiceImport  = "import"
	ChoiceLink    = "link" // tie it to an existing row (ExportChoice.Ref), which stays as it is
	ChoiceLater   = "later"
	ChoiceDiscard = "discard"
)

type ExportChoice struct {
	Action string
	Ref    string // ChoiceLink: the row
}

// Anomalies: the messages to look at before saving (unknown category, not a transaction, odd amount).
func (a *ExportPreview) Anomalies() int {
	n := len(a.ToMap) + len(a.Invalid)
	for _, p := range a.Valid {
		if p.Warning != "" {
			n++
		}
	}
	return n
}

// Unusual-amount check: at least UsualMinSamples past amounts of the category and the new one at least
// UnusualFactor times their median (and above UnusualMinAmount): typically a lost comma, 1250 for 12,50.
const (
	UsualMinSamples  = 5
	UnusualFactor    = 10
	UnusualMinAmount = 100
)

// usualAmounts: the amounts by category of the transactions written in the chat or by hand in the last
// `months` statements (not fixed costs nor adjustments).
func (s *Service) usualAmounts(months int) map[string][]float64 {
	out := map[string][]float64{}
	current := ymOf(s.Today())
	n := 0
	for _, ym := range s.AvailableMonths() {
		if current.Before(ym) {
			continue
		}
		if n++; n > months {
			break
		}
		for _, m := range s.MonthTransactions(ym) {
			if m.Source != SourceFixed && m.Source != SourceAdjustment && m.Amount > 0 {
				out[m.Category] = append(out[m.Category], m.Amount)
			}
		}
	}
	return out
}

// unusual: (median of the past amounts, true) if `amount` stands far above them.
func unusual(amount float64, past []float64) (float64, bool) {
	if len(past) < UsualMinSamples {
		return 0, false
	}
	v := slices.Clone(past)
	slices.Sort(v)
	med := v[len(v)/2]
	if len(v)%2 == 0 {
		med = (v[len(v)/2-1] + v[len(v)/2]) / 2
	}
	return Round2(med), amount >= UnusualMinAmount && amount >= UnusualFactor*med
}

func (a *ExportPreview) Empty() bool {
	return len(a.Valid) == 0 && len(a.ToMap) == 0 && len(a.FixedCosts) == 0 && len(a.Ambiguous) == 0
}

type ExportResult struct {
	Months  []YearMonth
	Added   int
	Marked  int
	Warning string // non-blocking problem
}

// MaxAnomalyLines: the anomalies listed in the chat after an export (the others are counted).
const MaxAnomalyLines = 8

func quoteMsg(text string) string {
	r := []rune(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), MarkExported+MarkRejected)))
	if len(r) > 50 {
		return "«" + string(r[:49]) + "…»"
	}
	return "«" + string(r) + "»"
}

// anomalyLines: what the person who writes in the chat should know about the export: messages rejected,
// categories not recognised (and where they ended up), unusual amounts saved.
// `done`: what was done with each message (left for later or linked: nothing to say).
func anomalyLines(pv *ExportPreview, mapping map[int64]string, done map[int64]string) []string {
	var out []string
	for _, p := range pv.ToMap {
		switch {
		case done[p.MsgID] != ChoiceImport && done[p.MsgID] != ChoiceDiscard:
		case done[p.MsgID] == ChoiceImport:
			out = append(out, i18n.T("log.anomaly_mapped", quoteMsg(p.Text), p.WrittenCategory, mapping[p.MsgID]))
		case p.Suggestion != "":
			out = append(out, i18n.T("log.anomaly_unknown_hint", quoteMsg(p.Text), p.WrittenCategory, p.Suggestion))
		default:
			out = append(out, i18n.T("log.anomaly_unknown", quoteMsg(p.Text), p.WrittenCategory))
		}
	}
	for _, p := range pv.Invalid {
		if done[p.MsgID] == ChoiceDiscard {
			out = append(out, i18n.T("log.anomaly_invalid", quoteMsg(p.Text), p.Error))
		}
	}
	for _, p := range pv.Valid {
		if p.Warning != "" && done[p.MsgID] == ChoiceImport {
			out = append(out, i18n.T("log.anomaly_amount", quoteMsg(p.Text), p.Warning))
		}
	}
	if len(out) > MaxAnomalyLines {
		out = append(out[:MaxAnomalyLines], i18n.T("log.anomaly_more", len(out)-MaxAnomalyLines))
	}
	return out
}

// TgRef: the ref of the row imported from message `msg` of chat `chat`, also the key of its link. Older
// versions wrote "TG-<msg>" (legacyTgRef), without the chat: still readable, but its chat is not known.
func TgRef(chat, msg int64) string { return fmt.Sprintf("TG-%d@%d", msg, chat) }
func legacyTgRef(msg int64) string { return fmt.Sprintf("TG-%d", msg) }

// parseTgRef: the message and (if written) the chat of a Telegram ref; ok false for any other ref.
func parseTgRef(ref string) (msg, chat int64, hasChat, ok bool) {
	rest, ok := strings.CutPrefix(ref, "TG-")
	if !ok {
		return 0, 0, false, false
	}
	m, c, hasChat := strings.Cut(rest, "@")
	msg, err := strconv.ParseInt(m, 10, 64)
	if err != nil {
		return 0, 0, false, false
	}
	if hasChat {
		if chat, err = strconv.ParseInt(c, 10, 64); err != nil {
			return 0, 0, false, false
		}
	}
	return msg, chat, hasChat, true
}

// rowsByRef: every row of every statement (an edit may have moved one to another month).
func (s *Service) rowsByRef() (map[string]Transaction, error) {
	months, err := s.readAllMonths(s.Categories)
	if err != nil {
		return nil, err
	}
	out := map[string]Transaction{}
	for _, month := range months {
		for _, m := range month.txs {
			if m.Ref != "" {
				out[m.Ref] = m
			}
		}
	}
	return out, nil
}

// identity: the row already standing for message `msg` of `chat` (imported or linked by hand), if any.
func identity(st TelegramState, rows map[string]Transaction, chat, msg int64) (Transaction, bool, bool) {
	ref := TgRef(chat, msg)
	if m, ok := rows[ref]; ok {
		return m, false, true
	}
	if l, ok := st.Links[ref]; ok {
		return rows[l], true, true // a linked row deleted later stays decided: the link was the choice
	}
	return Transaction{}, false, false
}

// legacyMatch: the "TG-<msg>" row of an older version, unless a link already gave it to some chat.
func legacyMatch(st TelegramState, rows map[string]Transaction, msg int64) (Transaction, bool) {
	m, ok := rows[legacyTgRef(msg)]
	if !ok {
		return m, false
	}
	for _, l := range st.Links {
		if l == m.Ref {
			return m, false
		}
	}
	return m, true
}

var (
	ErrTelegramNotConfigured = i18n.Err("err.telegram_not_configured")
	ErrExportChatChanged     = i18n.Err("err.export_chat_changed")
	ErrLinkStale             = i18n.Err("err.link_stale")
)

// SwitchTelegramChat: the flat bookmark follows the chosen chat, the one left keeps its own (also one
// written by an older version), so coming back reads from where it was.
func (s *Service) SwitchTelegramChat(old, chat int64) error {
	st, err := s.Store.TelegramState(s.Settings)
	if err != nil {
		return err
	}
	if b := st.checkpoint(old, s.Settings.Channel); old != 0 && (b.MsgID > 0 || len(b.Deferred) > 0) {
		st.setCheckpoint(old, b)
	}
	st.Bookmark = st.Chats[chat]
	st.Bookmark.Chat = chat
	return s.Store.SaveTelegramState(s.Settings, st)
}

// PrepareExport downloads the messages (new ones and those left for later, or all of them if fromStart)
// and prepares the preview, without writing anything.
func (s *Service) PrepareExport(fromStart bool) (*ExportPreview, error) {
	if s.Telegram == nil {
		return nil, ErrTelegramNotConfigured
	}
	chat := s.Settings.Channel
	st, err := s.Store.TelegramState(s.Settings)
	if err != nil { // never guess: a rewrite would lose the links and the other chats
		return nil, err
	}
	bm := st.checkpoint(chat, chat)
	from := bm.MsgID
	for _, id := range bm.Deferred {
		from = min(from, id-1)
	}
	if fromStart {
		from = 0
	}
	raw, err := s.Telegram.Download(from)
	if err != nil {
		return nil, err
	}
	pv := &ExportPreview{Bookmark: bm, Last: bm, FromStart: fromStart, Channel: chat, LinkedRefs: slices.Sorted(maps.Values(st.Links))}
	for _, m := range raw {
		if m.ID > pv.Last.MsgID {
			pv.Last = Bookmark{MsgID: m.ID, MessageDate: ISOMinutes(m.Date)}
		}
	}
	today := s.Today()
	months := []YearMonth{ymOf(today)}
	var parsed []ParsedMessage
	for _, m := range raw {
		if strings.TrimSpace(m.Text) == "" || strings.HasPrefix(m.Text, LogPrefix) || strings.HasPrefix(m.Text, CmdPrefix) {
			continue
		}
		p := ParseMessage(m.ID, m.Date, m.Text, s.Categories)
		p.Deferred = slices.Contains(bm.Deferred, p.MsgID)
		parsed = append(parsed, p)
		if !slices.Contains(months, ymOf(p.Date)) {
			months = append(months, ymOf(p.Date))
		}
	}
	existing := s.existingRefs(months)
	rows, err := s.rowsByRef()
	if err != nil {
		return nil, err
	}
	usual := s.usualAmounts(3)
	for _, p := range parsed {
		old := p.MsgID <= bm.MsgID && !p.Deferred // reviewed in an earlier export
		if old && !fromStart {
			continue // read only to reach an older message left for later
		}
		if row, linked, ok := identity(st, rows, chat, p.MsgID); ok {
			p.Matches, p.Linked = []Transaction{row}, linked
			pv.Present = append(pv.Present, p)
			pv.AlreadyPresent++
			continue
		}
		// shortcut: a discard cannot be undone from the app, only by removing it from segnalibro.json
		if slices.Contains(st.Discarded, TgRef(chat, p.MsgID)) {
			pv.AlreadyPresent++
			continue
		}
		legacy, isLegacy := legacyMatch(st, rows, p.MsgID)
		switch {
		case old && (p.Error != "" || p.Category == nil):
			pv.AlreadyPresent++ // already reviewed and rejected: not proposed again
		case p.Error != "":
			pv.Invalid = append(pv.Invalid, p)
		case isLegacy: // never decided here, nor by amount or note: the person links it, imports it or leaves it
			p.Matches = []Transaction{legacy}
			pv.Ambiguous = append(pv.Ambiguous, p)
		case p.Category == nil:
			pv.ToMap = append(pv.ToMap, p)
		default:
			if med, ok := unusual(p.Amount, usual[p.Category.Name]); ok {
				p.Warning = i18n.T("msg.unusual_amount", Euro(med, false))
			}
			pv.Valid = append(pv.Valid, p)
		}
	}
	pv.FixedCosts = DueFixedCosts(s.FixedCosts, months, existing, s.Categories, today)
	return pv, nil
}

// ConfirmExport saves the transactions and the links, then moves the chat's bookmark forward and (if enabled)
// marks the messages in the chat. `mapping`: msg_id -> category for the messages to map; `choices`: msg_id ->
// what to do, where the person changed it. Everything is checked against the files as they are now, not as
// they were when the preview was read: a retry, or a row moved meanwhile, never saves a message twice.
func (s *Service) ConfirmExport(pv *ExportPreview, mapping map[int64]string, choices map[int64]ExportChoice) (ExportResult, error) {
	// message ids and bookmark belong to the preview's chat: never apply them to another one
	chat := pv.Channel
	if chat != s.Settings.Channel {
		return ExportResult{}, ErrExportChatChanged
	}
	st, err := s.Store.TelegramState(s.Settings)
	if err != nil {
		return ExportResult{}, err
	}
	rows, err := s.rowsByRef()
	if err != nil {
		return ExportResult{}, err
	}
	byName := map[string]Category{}
	for _, c := range s.Categories {
		byName[c.Name] = c
	}
	var txs []Transaction
	marks := map[int64][2]string{}
	done := map[int64]string{}
	links := map[string]string{}
	var later []int64
	var discarded []string
	linked := map[string]bool{}
	for _, l := range st.Links {
		linked[l] = true
	}
	all := slices.Concat(pv.Valid, pv.ToMap, pv.Invalid, pv.Ambiguous)
	ambiguous := map[int64]bool{}
	for _, p := range pv.Ambiguous {
		ambiguous[p.MsgID] = true
	}
	for _, p := range all {
		if _, _, ok := identity(st, rows, chat, p.MsgID); ok || slices.Contains(st.Discarded, TgRef(chat, p.MsgID)) {
			continue // saved or discarded meanwhile (a retry): nothing left to do
		}
		var cat *Category
		if p.Error == "" && p.Category != nil {
			cat = p.Category
		} else if c, ok := byName[mapping[p.MsgID]]; ok && p.Error == "" {
			cat = &c
		}
		c := choices[p.MsgID]
		switch {
		case c.Action != "":
		case p.Deferred || ambiguous[p.MsgID]:
			c.Action = ChoiceLater
		case cat != nil:
			c.Action = ChoiceImport
		default:
			c.Action = ChoiceDiscard
		}
		switch c.Action {
		case ChoiceImport:
			if cat == nil {
				return ExportResult{}, errors.New(i18n.T("err.export_no_category", quoteMsg(p.Text)))
			}
			txs = append(txs, Transaction{p.Date, cat.Type, cat.Name, p.Amount, p.Note, SourceTelegram, TgRef(chat, p.MsgID)})
		case ChoiceLink:
			row, ok := rows[c.Ref]
			msg, rc, hasChat, isTg := parseTgRef(c.Ref)
			// the row must be there now and not stand for another message (of this chat or of another one)
			if !ok || linked[c.Ref] || (isTg && (msg != p.MsgID || hasChat && rc != chat)) {
				return ExportResult{}, ErrLinkStale
			}
			linked[row.Ref] = true
			links[TgRef(chat, p.MsgID)] = row.Ref
		case ChoiceLater:
			// an older version's message, reviewed back then, stays out of the bookmark: rereading shows it again
			if p.MsgID > pv.Bookmark.MsgID || p.Deferred {
				later = append(later, p.MsgID)
			}
			continue
		case ChoiceDiscard:
			marks[p.MsgID] = [2]string{p.Text, MarkRejected}
			done[p.MsgID] = c.Action
			discarded = append(discarded, TgRef(chat, p.MsgID))
			continue
		default:
			return ExportResult{}, errors.New(i18n.T("err.export_choice", c.Action))
		}
		marks[p.MsgID] = [2]string{p.Text, MarkExported}
		done[p.MsgID] = c.Action
	}
	// a row in another month (moved by an edit) is not looked for by AddTransactions
	txs = slices.DeleteFunc(append(txs, pv.FixedCosts...), func(m Transaction) bool { _, ok := rows[m.Ref]; return ok })

	months, added, err := s.AddTransactions(txs)
	if err != nil {
		return ExportResult{Months: months, Added: added}, err
	}
	// links and bookmark only after every file has been written, in one write of the bookmark file
	bm := st.checkpoint(chat, chat)
	if pv.Last.MsgID > bm.MsgID {
		bm.MsgID, bm.MessageDate, bm.ExportedAt = pv.Last.MsgID, pv.Last.MessageDate, ISOMinutes(time.Now())
	}
	for _, id := range bm.Deferred { // left for later and not read now (a fresh preview reads them all): kept
		if !slices.ContainsFunc(all, func(p ParsedMessage) bool { return p.MsgID == id }) &&
			!slices.ContainsFunc(pv.Present, func(p ParsedMessage) bool { return p.MsgID == id }) {
			later = append(later, id)
		}
	}
	slices.Sort(later)
	bm.Deferred = slices.Compact(later)
	st.setCheckpoint(chat, bm)
	st.Bookmark = bm
	st.Bookmark.Chat = chat
	if st.Links == nil {
		st.Links = map[string]string{}
	}
	maps.Copy(st.Links, links)
	st.Discarded = append(st.Discarded, discarded...)
	if err := s.Store.SaveTelegramState(s.Settings, st); err != nil {
		return ExportResult{Months: months, Added: added}, err
	}
	res := ExportResult{Months: months, Added: added}
	if s.Settings.MarkExported && len(marks) > 0 && s.Telegram != nil {
		n, err := s.Telegram.Mark(marks)
		res.Marked = n
		if err != nil {
			res.Warning = i18n.T("warn.mark_failed", err.Error())
		}
	}
	rejected := 0
	for _, sg := range marks {
		if sg[1] == MarkRejected {
			rejected++
		}
	}
	kind := "log.export"
	if pv.FromStart {
		kind = "log.reimport"
	}
	lines := []string{i18n.T(kind, time.Now().Format("02/01/2006 15:04")),
		i18n.T("log.read", len(marks)),
		i18n.T("log.saved", len(marks)-rejected, rejected)}
	if len(pv.FixedCosts) > 0 {
		lines = append(lines, i18n.T("log.fixed", len(pv.FixedCosts)))
	}
	if an := anomalyLines(pv, mapping, done); len(an) > 0 {
		lines = append(append(lines, "", i18n.T("log.anomalies")), an...)
	}
	s.Log(strings.Join(lines, "\n"))
	return res, nil
}
