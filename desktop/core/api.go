package core

import "encoding/json"

// The stored files (settings.json, categorie.json, costi_fissi.json, budget.json, banca_mappature.json)
// keep the keys they have always had, so that the data of every version stays readable. The interface
// sees the same values with English keys: these types have exactly the fields of the stored ones (so
// one converts into the other) and differ only in the JSON tags.

type CategoryJSON struct {
	Name             string   `json:"name"`
	Type             string   `json:"type"`
	Aliases          []string `json:"aliases"`
	ExcludeFromChart bool     `json:"exclude_from_chart"`
}

type FixedCostJSON struct {
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Amount      float64 `json:"amount"`
	Day         int     `json:"day"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	Active      bool    `json:"active"`
	ID          string  `json:"id"`
}

type BudgetJSON struct {
	Total          float64    `json:"total"`
	Categories     OrderedMap `json:"categories"`
	CarryOver      bool       `json:"carry_over"`
	AlertThreshold int        `json:"alert_threshold"`
}

type MappingJSON struct {
	Date        *int  `json:"date"`
	Amount      *int  `json:"amount"`
	Credits     *int  `json:"credits"`
	Debits      *int  `json:"debits"`
	Description []int `json:"description"`
}

// SettingsJSON: the settings as the interface sees them (without Telegram credentials and bot token).
type SettingsJSON struct {
	ApiID                  int64   `json:"-"`
	ApiHash                string  `json:"-"`
	Channel                int64   `json:"-"`
	SessionName            string  `json:"session_name"`
	BookmarkFile           string  `json:"bookmark_file"`
	OutputDir              string  `json:"output_dir"`
	MarkExported           bool    `json:"mark_exported"`
	LogInChat              bool    `json:"log_in_chat"`
	InitialBalance         float64 `json:"initial_balance"`
	InitialBalanceDate     string  `json:"initial_balance_date"`
	ChatCommands           bool    `json:"chat_commands"`
	MonthlyReport          bool    `json:"monthly_report"`
	ReviewReminderDays     int     `json:"review_reminder_days"`
	PayDay                 int     `json:"pay_day"`
	SalaryCategory         string  `json:"salary_category"`
	SavingsGoal            float64 `json:"savings_goal"`
	ExtraordinaryThreshold float64 `json:"extraordinary_threshold"`
	BotToken               string  `json:"-"`
	BotUsername            string  `json:"bot_username"`
	Language               string  `json:"language"`
	BetaUpdates            bool    `json:"beta_updates,omitempty"` // the interface reads it from Info

	Accounts        []Account      `json:"accounts"`
	InitialAccounts []AccountValue `json:"initial_accounts"`
}

func CategoriesJSON(c []Category) []CategoryJSON {
	out := make([]CategoryJSON, 0, len(c))
	for _, x := range c {
		out = append(out, CategoryJSON(x))
	}
	return out
}

func CategoriesFromJSON(c []CategoryJSON) []Category {
	out := make([]Category, 0, len(c))
	for _, x := range c {
		out = append(out, Category(x))
	}
	return out
}

func FixedCostsJSON(c []FixedCost) []FixedCostJSON {
	out := make([]FixedCostJSON, 0, len(c))
	for _, x := range c {
		out = append(out, FixedCostJSON(x))
	}
	return out
}

func FixedCostsFromJSON(c []FixedCostJSON) []FixedCost {
	out := make([]FixedCost, 0, len(c))
	for _, x := range c {
		out = append(out, FixedCost(x))
	}
	return out
}

// settingsMap: SettingsJSON as a generic object (what the snapshot sends).
func settingsMap(s Settings) map[string]any {
	var m map[string]any
	b, _ := json.Marshal(SettingsJSON(s))
	_ = json.Unmarshal(b, &m)
	return m
}
