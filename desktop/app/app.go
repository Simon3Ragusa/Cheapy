// Package app exposes the data and actions of core to the interface (Wails window or local web server).
package app

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"Cheapy/chat"
	"Cheapy/core"
	"Cheapy/i18n"
)

// UI: what depends on how the app is shown (native window or browser).
type UI interface {
	// ChooseFolder opens the system dialog to choose a folder ("" if cancelled).
	ChooseFolder(title, initial string) (string, error)
	// Emit sends an event to the frontend (e.g. the result of the chat automations).
	Emit(event string, data any)
	// Quit closes the program (after an update, to open the new version).
	Quit()
}

// ErrNotAvailable: an action that needs the native window (the browser does not have it).
var ErrNotAvailable = i18n.Err("app.not_available")

// App: every exported method can be called by the frontend.
// Every method that changes the files holds the lock: writes never overlap.
type App struct {
	ui   UI
	lock *os.File

	mu       sync.Mutex
	channel  sync.Mutex // one creation of the expenses channel at a time
	svc      *core.Service
	tg       *chat.Client
	err      error
	firstRun bool
	preview  *core.ExportPreview
	bank     *core.BankTable
	cmp      *core.BankComparison
	autoMu   sync.Mutex
}

func New(ui UI) *App { return &App{ui: ui} }

// Start reads the data and starts backup and automations (a function, not a method: it must not be
// exposed to the frontend).
func Start(a *App) {
	cleanOld()
	// window and browser version use the same data: only one copy open at a time
	home := core.HomeDir()
	if a.lock, a.err = lockData(home); a.err != nil {
		return
	}
	store := core.NewStore(home)
	a.firstRun = store.FirstRun()
	if s, err := store.Settings(); err == nil && s.Language != "" {
		i18n.Set(s.Language)
	}
	a.svc, a.err = core.NewService(store)
	if a.err != nil {
		return
	}
	a.tg = chat.New(store.Home, a.svc.Settings)
	if a.tg.Configured() {
		a.svc.Telegram = a.tg
	}
	if !a.firstRun {
		go func() { // local report only (errors carry paths, never file contents); retried at the next start
			if _, err := store.DailyBackup(a.svc.Settings, time.Now()); err != nil {
				fmt.Fprintln(os.Stderr, "backup:", err)
			}
		}()
	}
	go a.automationsLoop()
}

// StartError: the problem at start, if any (e.g. ErrAlreadyOpen).
func StartError(a *App) error { return a.err }

// Close closes the connection with Telegram and releases the data.
func Close(a *App) {
	if a.lock != nil {
		defer a.lock.Close()
		a.lock = nil
	}
	if a.tg != nil {
		a.tg.Close()
	}
}

// acquire: lock + check of the start error.
func (a *App) acquire() (func(), error) {
	a.mu.Lock()
	if a.err != nil {
		a.mu.Unlock()
		return func() {}, a.err
	}
	return a.mu.Unlock, nil
}

// ------------------------------------------------------------------ reading

type Info struct {
	DataDir       string `json:"data_dir"`
	StatementsDir string `json:"statements_dir"`
	FirstRun      bool   `json:"first_run"`
	Version       string `json:"version"`
	Language      string `json:"language"` // "" = not chosen yet (the interface uses the system's)
	Reports       bool   `json:"reports"`  // the problem reports can be sent
	Safety        string `json:"safety"`   // guide "Safety and good use", in the language of the app
	BetaUpdates   bool   `json:"beta_updates"`
	Bank          bool   `json:"bank"` // the bank comparison is available (see bankPaused)
}

func (a *App) Info() Info {
	i := Info{DataDir: core.HomeDir(), FirstRun: a.firstRun, Version: Version, Reports: reportsEnabled(),
		Safety: docURL("doc.safety"), Bank: !bankPaused}
	if a.svc != nil {
		i.StatementsDir = a.svc.OutputDir()
		i.Language = a.svc.Settings.Language
		i.BetaUpdates = a.svc.Settings.BetaUpdates
	}
	return i
}

// SetBetaUpdates turns the beta channel on or off: with it on, the update also offers the pre-releases
// (versions like 1.3.0-rc.1, published before the final one); off, only the final versions.
func (a *App) SetBetaUpdates(on bool) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	s.BetaUpdates = on
	return a.svc.SaveSettings(s)
}

// Data: everything the interface shows, computed again from the files (Excel and JSON).
func (a *App) Data() (*core.Data, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	lang := a.svc.Settings.Language
	if err := a.svc.Reload(); err != nil {
		return nil, err
	}
	if a.firstRun { // chosen in the setup, saved at its end
		a.svc.Settings.Language = lang
	}
	return a.svc.Snapshot()
}

// SetLanguage changes the language of the app ("it" or "en"): texts in the chat, Excel files and
// messages from the backend. During the first setup the proposed categories follow it too.
func (a *App) SetLanguage(lang string) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	lang = i18n.Normalize(lang)
	i18n.Set(lang)
	if a.firstRun {
		// nothing is saved before the end of the setup: the defaults are simply loaded again
		if err := a.svc.Reload(); err != nil {
			return err
		}
		a.svc.Settings.Language = lang
		return nil
	}
	s := a.svc.Settings
	s.Language = lang
	return a.svc.SaveSettings(s)
}

// BalanceAt: estimated balance at an instant ("YYYY-MM-DDTHH:MM"), for the review dialog.
func (a *App) BalanceAt(when string) (*float64, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	t, err := core.ParseISO(when)
	if err != nil {
		return nil, err
	}
	v, ok := a.svc.EstimatedBalance(t)
	if !ok {
		return nil, nil
	}
	v = core.Round2(v)
	return &v, nil
}

type BudgetAverages struct {
	Averages map[string]float64 `json:"averages"`
	Months   int                `json:"months"`
}

// BudgetAverages: average spending per line in the last 3 closed months (a reference to set the budget).
func (a *App) BudgetAverages() (*BudgetAverages, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	today := time.Now()
	current := core.YearMonth{Year: today.Year(), Month: int(today.Month())}
	var closed []core.YearMonth
	for _, ym := range a.svc.AvailableMonths() {
		if ym.Before(current) && len(closed) < 3 {
			closed = append(closed, ym)
		}
	}
	avg := map[string]float64{}
	for _, ym := range closed {
		for _, m := range a.svc.MonthTransactions(ym) {
			if m.Type == core.Expense {
				avg[m.Category] += m.Amount / float64(len(closed))
				avg[core.TotalExpensesKey] += m.Amount / float64(len(closed))
			}
		}
	}
	for k, v := range avg {
		avg[k] = core.Round2(v)
	}
	return &BudgetAverages{avg, len(closed)}, nil
}

// ------------------------------------------------------------------ transactions

type TransactionIn struct {
	Date     string  `json:"date"` // "YYYY-MM-DDTHH:MM"
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Note     string  `json:"note"`
}

func (a *App) transaction(m TransactionIn) (core.Transaction, error) {
	t, err := core.ParseISO(m.Date)
	if err != nil {
		return core.Transaction{}, err
	}
	if m.Category == "" {
		return core.Transaction{}, i18n.Err("app.choose_category")
	}
	if !(m.Amount > 0) || math.IsInf(m.Amount, 0) {
		return core.Transaction{}, i18n.Err("app.amount_positive")
	}
	typ := core.Expense
	for _, c := range a.svc.Categories {
		if c.Name == m.Category {
			typ = c.Type
		}
	}
	return core.Transaction{Date: t, Type: typ, Category: m.Category, Amount: core.Round2(m.Amount),
		Note: strings.TrimSpace(m.Note), Source: core.SourceManual}, nil
}

func parseMonth(key string) (core.YearMonth, error) {
	var ym core.YearMonth
	if _, err := fmt.Sscanf(key, "%d-%d", &ym.Year, &ym.Month); err != nil || ym.Month < 1 || ym.Month > 12 {
		return ym, i18n.Errorf("app.bad_month", key)
	}
	return ym, nil
}

func (a *App) AddTransaction(in TransactionIn) (string, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return "", err
	}
	m, err := a.transaction(in)
	if err != nil {
		return "", err
	}
	if _, err := a.svc.AddManual(m); err != nil {
		return "", err
	}
	a.afterChange()
	return m.Month().Key(), nil
}

func (a *App) EditTransaction(month, ref string, in TransactionIn) (string, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return "", err
	}
	ym, err := parseMonth(month)
	if err != nil {
		return "", err
	}
	edited, err := a.transaction(in)
	if err != nil {
		return "", err
	}
	old := core.Transaction{Ref: ref, Date: core.DayInMonth(ym, 1)}
	for _, m := range a.svc.MonthTransactions(ym) {
		if m.Ref == ref {
			old = m
		}
	}
	edited.Source = old.Source
	if err := a.svc.EditTransaction(old, edited); err != nil {
		return "", err
	}
	a.afterChange()
	return edited.Month().Key(), nil
}

func (a *App) DeleteTransaction(month, ref string) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	ym, err := parseMonth(month)
	if err != nil {
		return err
	}
	if err := a.svc.DeleteTransaction(ym, ref); err != nil {
		return err
	}
	a.afterChange()
	return nil
}

func (a *App) ApplyFixedCosts(month string) (int, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return 0, err
	}
	ym, err := parseMonth(month)
	if err != nil {
		return 0, err
	}
	n, err := a.svc.ApplyMonthFixedCosts(ym)
	if err == nil && n > 0 {
		a.afterChange()
	}
	return n, err
}

// ------------------------------------------------------------------ review

// CreateCheckpoint: `accounts` empty = the single balance `actual`, as always.
func (a *App) CreateCheckpoint(when string, actual float64, book bool, note string, accounts []core.AccountValue) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	t, err := core.ParseISO(when)
	if err != nil {
		return err
	}
	if t.After(time.Now()) {
		return i18n.Err("app.review_future")
	}
	if _, err := a.svc.CreateCheckpoint(t, actual, book, note, accounts); err != nil {
		return err
	}
	a.afterChange()
	return nil
}

func (a *App) DeleteCheckpoint(id string, deleteAdjustment bool) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	if err := a.svc.DeleteCheckpoint(id, deleteAdjustment); err != nil {
		return err
	}
	a.afterChange()
	return nil
}

// ------------------------------------------------------------------ configuration

func (a *App) SaveBudget(b core.BudgetJSON) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	if err := a.svc.Store.SaveBudget(core.Budget(b)); err != nil {
		return err
	}
	a.afterChange()
	return nil
}

func (a *App) SaveCategories(in []core.CategoryJSON, rename map[string]string) error {
	c := core.CategoriesFromJSON(in)
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := range c {
		c[i].Name = strings.TrimSpace(c[i].Name)
		if c[i].Name == "" {
			return i18n.Err("app.category_name")
		}
		if seen[strings.ToLower(c[i].Name)] {
			return i18n.Errorf("app.category_twice", c[i].Name)
		}
		seen[strings.ToLower(c[i].Name)] = true
		if c[i].Type != core.Income {
			c[i].Type = core.Expense
		}
		if c[i].Aliases == nil {
			c[i].Aliases = []string{}
		}
	}
	for k, v := range rename {
		if k == v {
			delete(rename, k)
		}
	}
	return a.svc.SaveCategories(c, rename)
}

func (a *App) SaveFixedCosts(in []core.FixedCostJSON) error {
	c := core.FixedCostsFromJSON(in)
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	for _, x := range c {
		if strings.TrimSpace(x.Description) == "" || x.Category == "" || x.Amount <= 0 || x.Day < 1 || x.Day > 31 {
			return i18n.Errorf("app.fixed_cost_invalid", x.Description)
		}
	}
	return a.svc.SaveFixedCosts(c)
}

// SettingsIn: the settings the interface can change (Telegram credentials and language have their own
// methods). Same keys as core.SettingsJSON.
type SettingsIn struct {
	InitialBalance         float64 `json:"initial_balance"`
	InitialBalanceDate     string  `json:"initial_balance_date"`
	OutputDir              string  `json:"output_dir"`
	MarkExported           bool    `json:"mark_exported"`
	LogInChat              bool    `json:"log_in_chat"`
	ChatCommands           bool    `json:"chat_commands"`
	MonthlyReport          bool    `json:"monthly_report"`
	ReviewReminderDays     int     `json:"review_reminder_days"`
	PayDay                 int     `json:"pay_day"`
	SalaryCategory         string  `json:"salary_category"`
	SavingsGoal            float64 `json:"savings_goal"`
	ExtraordinaryThreshold float64 `json:"extraordinary_threshold"`

	// the accounts (also those removed: missing here) and their values at the initial balance; with values,
	// the initial balance is their sum
	Accounts        []core.Account      `json:"accounts"`
	InitialAccounts []core.AccountValue `json:"initial_accounts"`
}

func (a *App) apply(in SettingsIn) error {
	s := a.svc.Settings
	if _, err := core.ParseISO(in.InitialBalanceDate); err != nil {
		return i18n.Err("app.bad_initial_date")
	}
	if in.PayDay < 0 || in.PayDay > 31 {
		return i18n.Err("app.bad_pay_day")
	}
	reg, vals, sum, err := core.MergeAccounts(in.Accounts, in.InitialAccounts)
	if err != nil {
		return err
	}
	if len(vals) > 0 {
		in.InitialBalance = sum
	} else {
		vals = nil
	}
	if len(reg) == 0 {
		reg = nil
	}
	s.Accounts, s.InitialAccounts = reg, vals
	s.InitialBalance, s.InitialBalanceDate = core.Round2(in.InitialBalance), in.InitialBalanceDate
	if strings.TrimSpace(in.OutputDir) != "" {
		s.OutputDir = strings.TrimSpace(in.OutputDir)
	}
	s.MarkExported, s.LogInChat, s.ChatCommands, s.MonthlyReport = in.MarkExported, in.LogInChat, in.ChatCommands, in.MonthlyReport
	s.ReviewReminderDays, s.PayDay = max(in.ReviewReminderDays, 0), in.PayDay
	s.SalaryCategory, s.SavingsGoal, s.ExtraordinaryThreshold = in.SalaryCategory, max(in.SavingsGoal, 0), max(in.ExtraordinaryThreshold, 0)
	if s.Language == "" {
		s.Language = i18n.Lang()
	}
	if err := a.svc.SaveSettings(s); err != nil {
		return err
	}
	a.tg.Update(s)
	return nil
}

func (a *App) SaveSettings(in SettingsIn) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	if err := a.apply(in); err != nil {
		return err
	}
	a.afterChange()
	return nil
}

// ChooseStatementsDir opens the system dialog to choose where to save the statements.
func (a *App) ChooseStatementsDir() (string, error) {
	return a.ui.ChooseFolder(i18n.T("app.statements_dir_title"), a.svc.OutputDir())
}

// InitialSetup: the choices of the first run.
type InitialSetup struct {
	Settings   SettingsIn           `json:"settings"`
	Categories []core.CategoryJSON  `json:"categories"`
	FixedCosts []core.FixedCostJSON `json:"fixed_costs"`
	Budget     core.BudgetJSON      `json:"budget"`
}

func (a *App) CompleteSetup(c InitialSetup) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	if len(c.Categories) > 0 {
		if err := a.svc.SaveCategories(core.CategoriesFromJSON(c.Categories), nil); err != nil {
			return err
		}
	} else if err := a.svc.Store.SaveCategories(a.svc.Categories); err != nil {
		return err
	}
	if err := a.svc.SaveFixedCosts(core.FixedCostsFromJSON(c.FixedCosts)); err != nil {
		return err
	}
	if err := a.svc.Store.SaveBudget(core.Budget(c.Budget)); err != nil {
		return err
	}
	if err := a.apply(c.Settings); err != nil {
		return err
	}
	a.firstRun = false
	return nil
}

// ------------------------------------------------------------------ Telegram

// TelegramSaveCredentials takes local Telegram application credentials; they are never returned to the frontend.
func (a *App) TelegramSaveCredentials(apiID, apiHash string) error {
	if Mode != "window" || a.tg == nil {
		return ErrNotAvailable
	}
	id, idErr := strconv.ParseUint(strings.TrimSpace(apiID), 10, 31)
	hash := strings.TrimSpace(apiHash)
	_, hashErr := hex.DecodeString(hash)
	if idErr != nil || id == 0 || len(hash) != 32 || hashErr != nil {
		return i18n.Err("tg.bad_credentials")
	}
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	s.ApiID, s.ApiHash = int64(id), strings.ToLower(hash)
	if err := a.svc.SaveSettings(s); err != nil {
		return err
	}
	a.tg.Update(s)
	a.svc.Telegram = a.tg
	return nil
}

func (a *App) TelegramStatus() chat.Status {
	if a.tg == nil {
		return chat.Status{}
	}
	st := a.tg.Status()
	release, err := a.acquire()
	if err == nil {
		cs, _ := a.svc.Store.ChatState()
		st.HasChat = a.svc.Settings.Channel != 0
		st.ChannelPending = pendingChannel(cs, a.svc.Settings.Channel, st.Account())
	}
	release()
	return st
}

// pendingChannel: an earlier creation of the expenses channel by this account had no sure answer.
func pendingChannel(cs core.ChatState, channel, account int64) bool {
	return channel == 0 && cs.ChannelMarker != "" && account != 0 && cs.ChannelAccount == account
}

// TelegramCreateChannel creates the private channel "Cheapy expenses" and chooses it, only while
// no chat is chosen. If an earlier attempt had no sure answer it only looks for that channel (by the marker
// in its description) and, if it is not found, asks to choose it by hand: never a second blind creation.
func (a *App) TelegramCreateChannel() (string, error) {
	if Mode == "browser" || a.tg == nil {
		return "", ErrNotAvailable
	}
	a.channel.Lock() // a second click waits, then finds the chat already chosen
	defer a.channel.Unlock()
	st := a.tg.Status()
	if !st.Connected {
		return "", chat.ErrNotAuthenticated
	}
	release, err := a.acquire()
	if err != nil {
		release()
		return "", err
	}
	cs, err := a.svc.Store.ChatState()             // unreadable: stop, do not overwrite it
	if err == nil && a.svc.Settings.Channel != 0 { // e.g. a second click: never replace the chosen chat
		err = i18n.Err("tg.channel_has_chat")
	}
	retry := pendingChannel(cs, 0, st.Account())
	if err == nil && !retry {
		b := make([]byte, 6)
		rand.Read(b)
		cs.ChannelMarker, cs.ChannelAccount = "#ft"+hex.EncodeToString(b), st.Account()
		err = a.svc.Store.SaveChatState(cs) // saved before asking: a lost answer leaves the marker to look for
	}
	release()
	if err != nil {
		return "", err
	}
	ch, noChannel, err := a.tg.ExpensesChannel(i18n.T("bot.channel_title"), cs.ChannelMarker, retry)
	if err != nil {
		if noChannel { // surely not created: the button may try again
			if release, e := a.acquire(); e == nil {
				if cs, e := a.svc.Store.ChatState(); e == nil {
					cs.ChannelMarker, cs.ChannelAccount = "", 0
					a.svc.Store.SaveChatState(cs)
				}
				release()
			}
		}
		return "", err
	}
	return ch.Name, a.chooseTelegramChat(ch.ID)
}

// TelegramQR signs in with a QR code scanned from the phone: each code (PNG data URL, drawn here) reaches
// the window with the event "telegram-qr". True if the account then needs its password (TelegramPassword).
// Not in the browser version: the login token must not travel over its local server.
func (a *App) TelegramQR() (bool, error) {
	if Mode == "browser" || a.tg == nil {
		return false, ErrNotAvailable
	}
	return a.tg.QRLogin(func(png string) { a.ui.Emit("telegram-qr", png) })
}

// TelegramQRCancel stops waiting for the QR code (e.g. switching to the phone number).
func (a *App) TelegramQRCancel() {
	if a.tg != nil {
		a.tg.QRCancel()
	}
}

func (a *App) TelegramSendCode(phone string) error {
	return a.tg.SendCode(strings.ReplaceAll(phone, " ", ""))
}
func (a *App) TelegramSignIn(code string) (bool, error) { return a.tg.SignIn(code) }
func (a *App) TelegramPassword(pw string) error         { return a.tg.Password(pw) }
func (a *App) TelegramChats() ([]chat.Chat, error)      { return a.tg.ListChats() }

func (a *App) TelegramChooseChat(id int64) error {
	a.channel.Lock()
	defer a.channel.Unlock()
	return a.chooseTelegramChat(id)
}

func (a *App) chooseTelegramChat(id int64) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	changed := s.Channel != id
	if changed {
		// new chat: its own bookmark (zero the first time), the old one's is kept; commands start from zero
		if err := a.svc.SwitchTelegramChat(s.Channel, id); err != nil {
			return err
		}
		s.Channel = id
	}
	if err := a.svc.SaveSettings(s); err != nil {
		return err
	}
	if changed {
		if st, err := a.svc.Store.ChatState(); err == nil {
			st.LastCommandID = 0
			st.ChannelMarker, st.ChannelAccount = "", 0
			a.svc.Store.SaveChatState(st)
		}
		a.preview = nil
	}
	a.tg.Update(s)
	return nil
}

func (a *App) TelegramLogOut() error {
	a.channel.Lock()
	defer a.channel.Unlock()
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	a.preview = nil
	return a.tg.LogOut()
}

// ------------------------------------------------------------------ export

type MessageJSON struct {
	ID              int64   `json:"id"`
	Date            string  `json:"date"`
	Text            string  `json:"text"`
	WrittenCategory string  `json:"written_category"`
	Amount          float64 `json:"amount"`
	Note            string  `json:"note"`
	Category        string  `json:"category"`
	Error           string  `json:"error"`
	Suggestion      string  `json:"suggestion"`
	Warning         string  `json:"warning"`

	Deferred bool                   `json:"deferred"`
	Linked   bool                   `json:"linked"`
	Matches  []core.TransactionJSON `json:"matches"`
}

type PreviewJSON struct {
	FromStart      bool                   `json:"from_start"`
	Valid          []MessageJSON          `json:"valid"`
	ToMap          []MessageJSON          `json:"to_map"`
	Invalid        []MessageJSON          `json:"invalid"`
	Ambiguous      []MessageJSON          `json:"ambiguous"`
	Present        []MessageJSON          `json:"present"`
	AlreadyPresent int                    `json:"already_present"`
	FixedCosts     []core.TransactionJSON `json:"fixed_costs"`
	Anomalies      int                    `json:"anomalies"`
	LinkedRefs     []string               `json:"linked_refs"`
}

func messagesJSON(ps []core.ParsedMessage) []MessageJSON {
	out := []MessageJSON{}
	for _, p := range ps {
		m := MessageJSON{p.MsgID, core.ISOMinutes(p.Date), p.Text, p.WrittenCategory, p.Amount, p.Note, "", p.Error,
			p.Suggestion, p.Warning, p.Deferred, p.Linked, []core.TransactionJSON{}}
		if p.Category != nil {
			m.Category = p.Category.Name
		}
		for _, r := range p.Matches {
			m.Matches = append(m.Matches, txJSON(r))
		}
		out = append(out, m)
	}
	return out
}

func txJSON(m core.Transaction) core.TransactionJSON {
	return core.TransactionJSON{Ref: m.Ref, Date: core.ISOMinutes(m.Date), Type: m.Type, Category: m.Category,
		Amount: m.Amount, Note: m.Note, Source: m.Source}
}

// PrepareExport reads the new messages (or the whole chat if fromStart) without saving anything.
func (a *App) PrepareExport(fromStart bool) (*PreviewJSON, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	pv, err := a.svc.PrepareExport(fromStart)
	if err != nil {
		return nil, err
	}
	a.preview = pv
	fixed := []core.TransactionJSON{}
	for _, m := range pv.FixedCosts {
		fixed = append(fixed, txJSON(m))
	}
	return &PreviewJSON{pv.FromStart, messagesJSON(pv.Valid), messagesJSON(pv.ToMap), messagesJSON(pv.Invalid),
		messagesJSON(pv.Ambiguous), messagesJSON(pv.Present), pv.AlreadyPresent, fixed, pv.Anomalies(), pv.LinkedRefs}, nil
}

type ExportResultJSON struct {
	Months  []string `json:"months"`
	Added   int      `json:"added"`
	Marked  int      `json:"marked"`
	Warning string   `json:"warning"`
}

type ExportChoiceJSON struct {
	Action string `json:"action"` // import | link | later | discard ("" = the usual one)
	Ref    string `json:"ref"`    // link: the row
}

// ConfirmExport saves the preview; `mapping`: message id (as text) -> category; `choices`: message id -> what
// to do, only where the person changed it.
func (a *App) ConfirmExport(mapping map[string]string, choices map[string]ExportChoiceJSON) (*ExportResultJSON, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	if a.preview == nil {
		return nil, i18n.Err("app.no_export")
	}
	m := map[int64]string{}
	for k, v := range mapping {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil && v != "" {
			m[id] = v
		}
	}
	c := map[int64]core.ExportChoice{}
	for k, v := range choices {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil {
			c[id] = core.ExportChoice{Action: v.Action, Ref: v.Ref}
		}
	}
	res, err := a.svc.ConfirmExport(a.preview, m, c)
	a.preview = nil
	out := &ExportResultJSON{Added: res.Added, Marked: res.Marked, Warning: res.Warning, Months: []string{}}
	for _, ym := range res.Months {
		out.Months = append(out.Months, ym.Key())
	}
	if err == nil {
		a.afterChange()
	}
	return out, err
}

// ------------------------------------------------------------------ bank

// bankPaused suspends the bank comparison (sidebar entry and the three calls below); false brings it back.
const bankPaused = true

type BankFile struct {
	Name    string           `json:"name"`
	Header  []string         `json:"header"`
	Preview [][]string       `json:"preview"`
	Rows    int              `json:"rows"`
	Mapping core.MappingJSON `json:"mapping"`
}

// LoadBankFile reads the bank statement file (content sent by the interface) and proposes how to
// read its columns.
func (a *App) LoadBankFile(name string, content []byte) (*BankFile, error) {
	if bankPaused {
		return nil, i18n.Err("app.bank_paused")
	}
	if len(content) == 0 {
		return nil, i18n.Err("bank.empty")
	}
	if len(content) > 20<<20 {
		return nil, i18n.Err("app.file_too_big")
	}
	// ReadBankTable recognises the format from the extension: a temporary copy with the same extension
	dir, err := os.MkdirTemp("", "cheapy-bank")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	// of the name only the extension (the format) matters: the rest comes from the interface and is not used
	ext := strings.ToLower(filepath.Ext(name))
	if len(ext) < 2 || len(ext) > 6 || strings.ContainsAny(ext, `/\:`) {
		ext = ".csv"
	}
	path := filepath.Join(dir, "statement"+ext)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return nil, err
	}
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	t, err := core.ReadBankTable(path)
	if err != nil {
		return nil, err
	}
	a.bank = t
	bf := &BankFile{Name: filepath.Base(name), Header: t.Header, Rows: len(t.Rows), Mapping: core.MappingJSON(a.svc.Store.GuessMapping(t.Header))}
	for i, r := range t.Rows {
		if i == 8 {
			break
		}
		var row []string
		for _, c := range r {
			if c.Number != nil && c.Text == "" {
				row = append(row, strconv.FormatFloat(*c.Number, 'f', -1, 64))
			} else {
				row = append(row, c.Text)
			}
		}
		bf.Preview = append(bf.Preview, row)
	}
	return bf, nil
}

type BankJSON struct {
	Ref         string  `json:"ref"`
	Date        string  `json:"date"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	Category    string  `json:"category"` // proposed
}

type MatchJSON struct {
	Bank     BankJSON             `json:"bank"`
	Recorded core.TransactionJSON `json:"recorded"`
}

type BankComparisonJSON struct {
	Start        string                 `json:"start"`
	End          string                 `json:"end"`
	Skipped      int                    `json:"skipped"`
	Tolerance    int                    `json:"tolerance"`
	Matched      []MatchJSON            `json:"matched"`
	OnlyBank     []BankJSON             `json:"only_bank"`
	OnlyRecorded []core.TransactionJSON `json:"only_recorded"`
	Ignored      []BankJSON             `json:"ignored"`
}

func (a *App) bankJSON(m core.BankTransaction) BankJSON {
	return BankJSON{m.Ref(), m.Date.Format("2006-01-02"), m.Amount, m.Description, core.GuessCategory(m, a.svc.Categories)}
}

// CompareBank converts the file with the chosen mapping (and remembers it) and compares it with the
// recorded transactions.
func (a *App) CompareBank(in core.MappingJSON) (*BankComparisonJSON, error) {
	if bankPaused {
		return nil, i18n.Err("app.bank_paused")
	}
	m := core.Mapping(in)
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	if a.bank == nil {
		return nil, i18n.Err("app.open_bank_first")
	}
	if !m.Complete() {
		return nil, i18n.Err("app.mapping_incomplete")
	}
	txs, skipped := core.Convert(a.bank, m)
	if len(txs) == 0 {
		return nil, i18n.Err("app.no_valid_rows")
	}
	a.svc.Store.RememberMapping(a.bank.Header, m)
	d0, d1 := txs[0].Date, txs[0].Date
	for _, x := range txs {
		if x.Date.Before(d0) {
			d0 = x.Date
		}
		if x.Date.After(d1) {
			d1 = x.Date
		}
	}
	recorded := a.svc.PeriodTransactions(d0.AddDate(0, 0, -core.ToleranceDays), d1)
	res, err := core.CompareBank(txs, recorded, core.ToleranceDays)
	if err != nil {
		return nil, err
	}
	a.cmp = res
	out := &BankComparisonJSON{Start: res.Start.Format("2006-01-02"), End: res.End.Format("2006-01-02"), Skipped: skipped,
		Tolerance: core.ToleranceDays, Matched: []MatchJSON{}, OnlyBank: []BankJSON{},
		OnlyRecorded: []core.TransactionJSON{}, Ignored: []BankJSON{}}
	for _, x := range res.Matched {
		out.Matched = append(out.Matched, MatchJSON{a.bankJSON(x.Bank), txJSON(x.Recorded)})
	}
	for _, x := range res.OnlyBank {
		out.OnlyBank = append(out.OnlyBank, a.bankJSON(x))
	}
	for _, x := range res.OnlyRecorded {
		out.OnlyRecorded = append(out.OnlyRecorded, txJSON(x))
	}
	for _, x := range res.Ignored {
		out.Ignored = append(out.Ignored, a.bankJSON(x))
	}
	return out, nil
}

type FromBank struct {
	Ref      string `json:"ref"`
	Category string `json:"category"`
	Note     string `json:"note"`
}

// AddFromBank records the chosen bank transactions (at 12:00 of their day, source "bank").
func (a *App) AddFromBank(chosen []FromBank) (int, error) {
	if bankPaused {
		return 0, i18n.Err("app.bank_paused")
	}
	release, err := a.acquire()
	defer release()
	if err != nil {
		return 0, err
	}
	if a.cmp == nil {
		return 0, i18n.Err("app.no_comparison")
	}
	cats := map[string]core.Category{}
	for _, c := range a.svc.Categories {
		cats[c.Name] = c
	}
	byRef := map[string]core.BankTransaction{}
	for _, m := range a.cmp.OnlyBank {
		byRef[m.Ref()] = m
	}
	var txs []core.Transaction
	for _, s := range chosen {
		mb, ok := byRef[s.Ref]
		c, okC := cats[s.Category]
		if !ok || !okC {
			return 0, i18n.Err("app.bank_category")
		}
		d := mb.Date
		txs = append(txs, core.Transaction{Date: time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.Local),
			Type: c.Type, Category: c.Name, Amount: math.Abs(mb.Amount), Note: strings.TrimSpace(s.Note),
			Source: core.SourceBank, Ref: mb.Ref()})
	}
	if len(txs) == 0 {
		return 0, nil
	}
	_, n, err := a.svc.AddFromBank(txs)
	if err == nil {
		a.cmp = nil
		a.afterChange()
	}
	return n, err
}

// ------------------------------------------------------------------ chat automations

type AutomationsResult struct {
	When  string   `json:"when"`
	Sent  []string `json:"sent"`
	Error string   `json:"error"`
}

// afterChange: the automations (e.g. budget alerts) run shortly after every change.
func (a *App) afterChange() {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.RunAutomations()
	}()
}

func (a *App) automationsLoop() {
	time.Sleep(5 * time.Second)
	for {
		a.RunAutomations()
		time.Sleep(5 * time.Minute)
	}
}

// RunAutomations: chat commands, report, reminder, alerts (in the background: skipped if already running).
func (a *App) RunAutomations() *AutomationsResult {
	if a.svc == nil || a.firstRun || !a.autoMu.TryLock() {
		return nil
	}
	defer a.autoMu.Unlock()
	a.mu.Lock()
	tg := a.svc.Telegram
	a.mu.Unlock()
	if tg == nil || a.svc.Settings.Channel == 0 {
		return nil
	}
	// without the main lock: the network can be slow and the interface must not wait
	// (the automations read the data and only write stato.json)
	sent, err := core.Automations{S: a.svc}.Run(time.Now())
	res := &AutomationsResult{When: core.ISOMinutes(time.Now()), Sent: sent}
	if res.Sent == nil {
		res.Sent = []string{}
	}
	if err != nil {
		res.Error = err.Error()
	}
	if a.ui != nil {
		a.ui.Emit("automations", res)
	}
	return res
}

// SendReport sends the full report of the month to the chat right away.
func (a *App) SendReport(month string) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	ym, err := parseMonth(month)
	if err != nil {
		return err
	}
	if a.svc.Telegram == nil {
		return core.ErrTelegramNotConfigured
	}
	return a.svc.Telegram.Send(core.LogPrefix + " " + core.Automations{S: a.svc}.MonthText(ym, true, time.Now()))
}

// ------------------------------------------------------------------ files

// open shows a file or a folder with the default program of the system.
func open(path string) error {
	switch goruntime.GOOS {
	case "windows":
		return exec.Command("explorer", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

func (a *App) OpenExcel(month string) error {
	ym, err := parseMonth(month)
	if err != nil {
		return err
	}
	p := core.MonthFile(a.svc.OutputDir(), ym)
	if _, err := os.Stat(p); err != nil {
		return i18n.Err("app.no_statement")
	}
	return open(p)
}

func (a *App) OpenStatementsDir() error {
	os.MkdirAll(a.svc.OutputDir(), 0o700)
	return open(a.svc.OutputDir())
}

func (a *App) OpenDataDir() error { return open(core.HomeDir()) }
