package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"Cheapy/i18n"
)

// HomeDir is where the user's data lives (%APPDATA%\Cheapy on Windows), and can be moved with
// CHEAPY_HOME (used by development and tests with the fake data).
func HomeDir() string {
	if h := os.Getenv("CHEAPY_HOME"); h != "" {
		return h
	}
	if h := os.Getenv("FINANCETRACKER_HOME"); h != "" {
		return h
	}
	// Windows: %APPDATA%; Mac: ~/Library/Application Support; Linux: ~/.config
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return dataHome(base)
}

func dataHome(base string) string {
	current := filepath.Join(base, "Cheapy")
	if _, err := os.Lstat(current); !os.IsNotExist(err) {
		return current
	}
	// Reuse existing data and the same process lock, including if an older app is still installed.
	legacy := filepath.Join(base, "FinanceTracker")
	if _, err := os.Lstat(legacy); !os.IsNotExist(err) {
		return legacy
	}
	return current
}

// Settings: the JSON names are those of the first (Python) version and must not change.
type Settings struct {
	ApiID                  int64   `json:"api_id"`
	ApiHash                string  `json:"api_hash"`
	Channel                int64   `json:"channel"`
	SessionName            string  `json:"session_name"`
	BookmarkFile           string  `json:"bookmark_file"`
	OutputDir              string  `json:"output_dir"`
	MarkExported           bool    `json:"segna_esportati"`
	LogInChat              bool    `json:"log_in_chat"`
	InitialBalance         float64 `json:"saldo_iniziale"`
	InitialBalanceDate     string  `json:"saldo_iniziale_data"`
	ChatCommands           bool    `json:"comandi_chat"`
	MonthlyReport          bool    `json:"report_mensile"`
	ReviewReminderDays     int     `json:"promemoria_revisione_giorni"`
	PayDay                 int     `json:"giorno_stipendio"`
	SalaryCategory         string  `json:"categoria_stipendio"`
	SavingsGoal            float64 `json:"obiettivo_risparmio"`
	ExtraordinaryThreshold float64 `json:"soglia_straordinaria"`
	BotToken               string  `json:"bot_token,omitempty"` // bot of the iPhone shortcut (BotFather)
	BotUsername            string  `json:"bot_username,omitempty"`
	Language               string  `json:"language,omitempty"`     // "it" | "en"; empty = the system's
	BetaUpdates            bool    `json:"beta_updates,omitempty"` // hidden option: updates also to the pre-releases

	Accounts        []Account      `json:"conti,omitempty"`                // empty = a single balance, as always
	InitialAccounts []AccountValue `json:"saldo_iniziale_conti,omitempty"` // their values at InitialBalanceDate
}

// DefaultSettings for a new installation in the given language.
func DefaultSettings(lang string) Settings {
	return Settings{
		SessionName: "sessione_finanze", BookmarkFile: "data/segnalibro.json", OutputDir: i18n.In(lang, "default.statements_dir"),
		MarkExported: true, LogInChat: true, InitialBalanceDate: time.Now().Format("2006-01-02T15:04"),
		ChatCommands: true, MonthlyReport: true, ReviewReminderDays: 14, SalaryCategory: i18n.In(lang, "default.salary"),
		SavingsGoal: 100, ExtraordinaryThreshold: 100,
	}
}

type Category struct {
	Name             string   `json:"nome"`
	Type             string   `json:"tipo"`
	Aliases          []string `json:"alias"`
	ExcludeFromChart bool     `json:"escludi_grafico"`
}

// DefaultCategories are proposed by the first-run setup (the user can remove them).
func DefaultCategories(lang string) []Category {
	if lang == i18n.English {
		return []Category{
			{"Home", Expense, []string{"rent", "mortgage"}, false},
			{"Bills", Expense, []string{"bill", "utilities"}, false},
			{"Groceries", Expense, []string{"supermarket", "grocery"}, false},
			{"Eating out", Expense, []string{"restaurant", "food"}, false},
			{"Transport/travel", Expense, []string{"transport", "travel", "trip"}, false},
			{"Going out/Leisure", Expense, []string{"going out", "leisure", "fun"}, false},
			{"Sport", Expense, []string{"gym"}, false},
			{"Subscriptions", Expense, []string{"subscription"}, false},
			{"Health", Expense, []string{"pharmacy", "doctor"}, false},
			{"Gifts", Expense, []string{"gift"}, false},
			{"Salary", Income, []string{}, false},
			{"Transfers", Income, []string{"transfer"}, false},
		}
	}
	return []Category{
		{"Casa", Expense, []string{"affitto", "mutuo"}, false},
		{"Bollette", Expense, []string{"bolletta", "utenze"}, false},
		{"Spesa", Expense, []string{"supermercato"}, false},
		{"Cibo fuori", Expense, []string{"ristorante", "cibo"}, false},
		{"Trasporti/viaggi", Expense, []string{"trasporti", "viaggi", "viaggio", "trasporto"}, false},
		{"Uscite/Svago", Expense, []string{"uscite", "svago", "uscita"}, false},
		{"Sport", Expense, []string{"palestra"}, false},
		{"Abbonamenti", Expense, []string{"abbonamento"}, false},
		{"Salute", Expense, []string{"farmacia", "medico"}, false},
		{"Regali", Expense, []string{"regalo"}, false},
		{"Stipendio", Income, []string{}, false},
		{"Bonifici", Income, []string{"bonifico"}, false},
	}
}

// Categories created by the review for adjustments (created on first use, in the current language).
func UnrecordedExpenses() string { return i18n.T("category.unrecorded_expenses") }
func UnrecordedIncome() string   { return i18n.T("category.unrecorded_income") }

// IsAdjustmentCategory: one of the two adjustment categories, in any language.
func IsAdjustmentCategory(name string) bool {
	for _, k := range []string{"category.unrecorded_expenses", "category.unrecorded_income"} {
		for _, n := range i18n.All(k) {
			if Normalize(name) == Normalize(n) {
				return true
			}
		}
	}
	return false
}

type FixedCost struct {
	Description string  `json:"descrizione"`
	Category    string  `json:"categoria"`
	Amount      float64 `json:"importo"`
	Day         int     `json:"giorno"`
	From        string  `json:"dal"` // "YYYY-MM" (empty = always)
	To          string  `json:"al"`  // "YYYY-MM" (empty = no end)
	Active      bool    `json:"attivo"`
	ID          string  `json:"id"`
}

// UnmarshalJSON applies the defaults of the first version to missing fields.
func (c *FixedCost) UnmarshalJSON(b []byte) error {
	type raw FixedCost
	g := raw{Day: 1, Active: true}
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = FixedCost(g)
	if c.ID == "" {
		c.ID = NewID()
	}
	return nil
}

func (c *Category) UnmarshalJSON(b []byte) error {
	type raw Category
	g := raw{Type: Expense}
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = Category(g)
	if c.Aliases == nil {
		c.Aliases = []string{}
	}
	return nil
}

func (c *Checkpoint) UnmarshalJSON(b []byte) error {
	type raw Checkpoint
	var g raw
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = Checkpoint(g)
	if c.ID == "" {
		c.ID = NewID()
	}
	return nil
}

func (c FixedCost) AppliesTo(ym YearMonth) bool {
	k := ym.Key()
	return c.Active && (c.From == "" || c.From <= k) && (c.To == "" || k <= c.To)
}

// Checkpoint: a validated review (on Date the actual balance was ActualBalance).
type Checkpoint struct {
	Date             string  `json:"data"` // "YYYY-MM-DDTHH:MM"
	ActualBalance    float64 `json:"saldo_reale"`
	EstimatedBalance float64 `json:"saldo_stimato"`
	Adjustment       float64 `json:"rettifica"`
	AdjustmentRef    string  `json:"rettifica_rif"`
	Expenses         float64 `json:"spese"`
	Income           float64 `json:"guadagni"`
	NTransactions    int     `json:"n_movimenti"`
	Note             string  `json:"note"`
	CreatedAt        string  `json:"creato_il"`
	ID               string  `json:"id"`

	// what each account showed (their sum is ActualBalance; the adjustment is never spread on them)
	Accounts []AccountValue `json:"conti,omitempty"`
}

func (c Checkpoint) ValidatedBalance() float64 { return Round2(c.EstimatedBalance + c.Adjustment) }

// Budget: the categories keep the order of the file (it is the order of the budget lines).
type Budget struct {
	Total          float64    `json:"totale"`
	Categories     OrderedMap `json:"categorie"`
	CarryOver      bool       `json:"riporta_avanzo"`
	AlertThreshold int        `json:"soglia_avviso"`
}

// OrderedMap is a name -> amount map that remembers the insertion order (like Python dicts).
type OrderedMap struct {
	Keys   []string
	Values map[string]float64
}

func (m *OrderedMap) Set(k string, v float64) {
	if m.Values == nil {
		m.Values = map[string]float64{}
	}
	if _, ok := m.Values[k]; !ok {
		m.Keys = append(m.Keys, k)
	}
	m.Values[k] = v
}

func (m OrderedMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range m.Keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kj, _ := json.Marshal(k)
		vj, _ := json.Marshal(m.Values[k])
		b.Write(kj)
		b.WriteByte(':')
		b.Write(vj)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (m *OrderedMap) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("budget: expected an object")
	}
	*m = OrderedMap{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var v float64
		if err := dec.Decode(&v); err != nil {
			return err
		}
		m.Set(t.(string), v)
	}
	return nil
}

// ChatState: state of the chat automations (updated by the app).
type ChatState struct {
	LastCommandID int64                     `json:"comandi_ultimo_id"`
	ReportsSent   []string                  `json:"report_inviati"`
	ReminderSent  string                    `json:"promemoria_inviato"`
	BudgetAlerts  map[string]map[string]int `json:"avvisi_budget"`

	// expenses channel being created: its marker and account, until a chat is chosen (no blind retry)
	ChannelMarker  string `json:"canale_marker,omitempty"`
	ChannelAccount int64  `json:"canale_account,omitempty"`

	ShortcutCode string `json:"comando_codice,omitempty"` // last iPhone setup code given (no secret inside)
}

// Bookmark: the last Telegram message already exported. It only saves reading: what is already saved is
// recognised by the ref of its row, never by the bookmark.
type Bookmark struct {
	MsgID       int64   `json:"msg_id"`
	MessageDate string  `json:"data_messaggio"`
	ExportedAt  string  `json:"esportato_il"`
	Chat        int64   `json:"chat,omitempty"`      // the flat one: its chat (0 = written by an older version)
	Deferred    []int64 `json:"rimandati,omitempty"` // messages left for later: read again until decided
}

// TelegramState is the bookmark file. The flat fields are the chosen chat's bookmark, as older versions
// read and wrote it; Chats keeps one per chat, Links the messages tied by hand to an existing row.
type TelegramState struct {
	Bookmark
	Chats map[int64]Bookmark `json:"segnalibri_chat,omitempty"`
	Links map[string]string  `json:"collegati,omitempty"` // TgRef(chat, msg) -> ref of the row
	// TgRef(chat, msg) of the messages discarded by hand or by default: never proposed again, not even rereading
	Discarded []string `json:"scartati,omitempty"`
}

// checkpoint: the chat's own bookmark. A flat one from an older version belongs to the chat chosen when it
// was written, which is the one in the settings: choosing another chat always reset it.
func (st *TelegramState) checkpoint(chat, chosen int64) Bookmark {
	if b, ok := st.Chats[chat]; ok {
		return b
	}
	if st.Chat == 0 && chat == chosen && chat != 0 {
		return Bookmark{MsgID: st.MsgID, MessageDate: st.MessageDate, ExportedAt: st.ExportedAt}
	}
	return Bookmark{}
}

func (st *TelegramState) setCheckpoint(chat int64, b Bookmark) {
	if st.Chats == nil {
		st.Chats = map[int64]Bookmark{}
	}
	b.Chat = 0
	st.Chats[chat] = b
}

// ------------------------------------------------------------------ reading/writing the JSON files

// Store gives access to the files of a data folder (HomeDir or the one of the tests).
type Store struct {
	Home string
}

func NewStore(home string) *Store { return &Store{Home: home} }

func (a *Store) DataDir() string         { return filepath.Join(a.Home, "data") }
func (a *Store) file(name string) string { return filepath.Join(a.DataDir(), name) }
func (a *Store) Resolve(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(a.Home, filepath.FromSlash(p))
}

func readJSON(path string, v any) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return false, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return true, nil
}

// writeJSON writes atomically (temporary file + rename), indented like the first version.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	tmp := strings.TrimSuffix(path, filepath.Ext(path)) + ".tmp"
	if err := os.WriteFile(tmp, bytes.TrimRight(buf.Bytes(), "\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (a *Store) Settings() (Settings, error) {
	s := DefaultSettings(i18n.Lang())
	// if missing it is not created here: it is the first run and the setup saves it
	_, err := readJSON(a.file("settings.json"), &s)
	if s.BookmarkFile == "segnalibro.txt" {
		s.BookmarkFile = "data/segnalibro.json"
	}
	return s, err
}
func (a *Store) SaveSettings(s Settings) error { return writeJSON(a.file("settings.json"), s) }

// FirstRun: there is no configuration yet.
func (a *Store) FirstRun() bool {
	_, err := os.Stat(a.file("settings.json"))
	return errors.Is(err, os.ErrNotExist)
}

func (a *Store) Categories() ([]Category, error) {
	var c []Category
	ok, err := readJSON(a.file("categorie.json"), &c)
	if err == nil && !ok {
		c = DefaultCategories(i18n.Lang())
	}
	for i := range c {
		if c[i].Aliases == nil {
			c[i].Aliases = []string{}
		}
		if c[i].Type == "" {
			c[i].Type = Expense
		}
	}
	return c, err
}
func (a *Store) SaveCategories(c []Category) error {
	return writeJSON(a.file("categorie.json"), c)
}

func (a *Store) FixedCosts() ([]FixedCost, error) {
	var c []FixedCost
	ok, err := readJSON(a.file("costi_fissi.json"), &c)
	if err == nil && !ok {
		c = []FixedCost{}
	}
	return c, err
}
func (a *Store) SaveFixedCosts(c []FixedCost) error {
	return writeJSON(a.file("costi_fissi.json"), c)
}

func (a *Store) Budget() (Budget, error) {
	b := Budget{AlertThreshold: 80}
	_, err := readJSON(a.file("budget.json"), &b)
	return b, err
}
func (a *Store) SaveBudget(b Budget) error { return writeJSON(a.file("budget.json"), b) }

func (a *Store) ChatState() (ChatState, error) {
	s := ChatState{ReportsSent: []string{}, BudgetAlerts: map[string]map[string]int{}}
	_, err := readJSON(a.file("stato.json"), &s)
	return s, err
}
func (a *Store) SaveChatState(s ChatState) error { return writeJSON(a.file("stato.json"), s) }

// Checkpoints returns the reviews from the oldest.
func (a *Store) Checkpoints() ([]Checkpoint, error) {
	var c []Checkpoint
	_, err := readJSON(a.file("revisioni.json"), &c)
	sort.SliceStable(c, func(i, j int) bool { return c[i].Date < c[j].Date })
	return c, err
}
func (a *Store) SaveCheckpoints(c []Checkpoint) error {
	c = append([]Checkpoint{}, c...)
	sort.SliceStable(c, func(i, j int) bool { return c[i].Date < c[j].Date })
	return writeJSON(a.file("revisioni.json"), c)
}

func (a *Store) Bookmark(s Settings) (Bookmark, error) {
	st, err := a.TelegramState(s)
	return st.Bookmark, err
}
func (a *Store) TelegramState(s Settings) (TelegramState, error) {
	var st TelegramState
	_, err := readJSON(a.Resolve(s.BookmarkFile), &st)
	return st, err
}
func (a *Store) SaveTelegramState(s Settings, st TelegramState) error {
	return writeJSON(a.Resolve(s.BookmarkFile), st)
}

// NewID: 8 hex characters, like uuid4().hex[:8] in the first version.
func NewID() string {
	const hex = "0123456789abcdef"
	b := make([]byte, 8)
	for i := range b {
		b[i] = hex[rand.Intn(16)]
	}
	return string(b)
}
