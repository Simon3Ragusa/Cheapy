package app

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"FinanceTracker/core"
)

// Synthetic categories only. The profile keeps the categories the parser reads back exactly, expenses
// first, and explains the ones left out; it never carries a token.
func TestIPhoneProfile(t *testing.T) {
	cats := []core.Category{
		{Name: "Stipendio", Type: core.Income},
		{Name: "Spesa", Type: core.Expense, Aliases: []string{"super"}},
		{Name: "Casa, mutuo", Type: core.Expense},
		{Name: "Bar;Pub", Type: core.Expense},
		{Name: "/saldo", Type: core.Expense},
		{Name: "super", Type: core.Expense},  // taken by the alias of Spesa
		{Name: "SPESA ", Type: core.Expense}, // same name as Spesa
		{Name: "Cibo fuori", Type: core.Expense},
		{Name: " ", Type: core.Expense},
	}
	p, warnings, err := iphoneProfile(-1001234567890123, cats)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(p.Categories, "|"); got != "Spesa|Cibo fuori|Stipendio" {
		t.Errorf("categories: %s", got)
	}
	if len(warnings) != 5 {
		t.Errorf("warnings: %q", warnings)
	}
	b, _ := json.Marshal(p)
	var raw map[string]any
	json.Unmarshal(b, &raw)
	if raw["type"] != ProfileType || raw["v"] != 2.0 || raw["chat"] != "-1001234567890123" || raw["locale"] == "" {
		t.Errorf("profile: %s", b)
	}
	if len(raw) != 8 || !strings.HasSuffix(p.Shortcut, "/"+ShortcutFile) || strings.Contains(strings.ToLower(string(b)), "token") {
		t.Errorf("unexpected fields: %s", b)
	}

	for _, ch := range []int64{0, 42} { // no chat, or a person / Saved Messages
		if _, _, err := iphoneProfile(ch, cats); err == nil {
			t.Errorf("chat %d accepted", ch)
		}
	}
	if _, _, err := iphoneProfile(-5, cats[2:5]); err == nil {
		t.Error("no usable category accepted")
	}
}

// The code given to the iPhone goes stale when categories, chat or bot change (synthetic data only).
func TestStaleCode(t *testing.T) {
	cats := []core.Category{{Name: "Spesa", Type: core.Expense}, {Name: "Stipendio", Type: core.Income}}
	s := core.Settings{Channel: -1001234567890, BotUsername: "prova_spese_bot"}
	p, _, _ := iphoneProfile(s.Channel, cats)
	p.Bot, p.BotID = "prova_spese_bot", "4242"
	b, _ := json.Marshal(p)
	code := string(b)
	if staleCode(code, s, cats) {
		t.Error("same data: not stale")
	}
	if !staleCode(code, s, append(cats, core.Category{Name: "Bar", Type: core.Expense})) {
		t.Error("new category: stale")
	}
	otherChat, otherBot := s, s
	otherChat.Channel, otherBot.BotUsername = -1009999999999, "altro_bot"
	if !staleCode(code, otherChat, cats) || !staleCode(code, otherBot, cats) {
		t.Error("other chat or bot: stale")
	}
	if !staleCode("not json", s, cats) {
		t.Error("unreadable code: stale")
	}
}

// What the shortcut preview must flag in the note (the general parser stays as it is).
func TestNoteDelimiters(t *testing.T) {
	cats := []core.Category{{Name: "Spesa", Type: core.Expense}}
	parse := func(s string) core.ParsedMessage { return core.ParseMessage(0, time.Time{}, s, cats) }
	if m := parse("Spesa, 12, 30"); m.Amount != 12.30 || m.Note != "" { // integer amount + 1-2 digit note = cents
		t.Errorf("numeric note: %+v", m)
	}
	if m := parse("Spesa, 12,5, 30"); m.Amount != 12.5 || m.Note != "30" {
		t.Errorf("numeric note after decimals: %+v", m)
	}
	if m := parse("Spesa, 12, pane; latte"); m.Error == "" { // a semicolon switches the separator
		t.Errorf("semicolon note parsed: %+v", m)
	}
	if m := parse("Spesa, 12, pane, latte"); m.Amount != 12 || m.Note != "pane, latte" {
		t.Errorf("comma note: %+v", m)
	}
	if m := parse("Spesa, 12.00, 30"); m.Amount != 12 || m.Note != "30" { // what the shortcut writes for 12 + note 30
		t.Errorf("shortcut amount with numeric note: %+v", m)
	}
}

// The generic template agrees with the app: same profile version, test messages the import skips, no token.
func TestShortcutTemplate(t *testing.T) {
	b, err := os.ReadFile("../../ios/FinanceTracker.cherri")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	p, _, _ := iphoneProfile(-100123, []core.Category{{Name: "Spesa", Type: core.Expense}})
	if !strings.Contains(src, `version.number != `+strconv.Itoa(p.V)) || !strings.Contains(src, `"`+ProfileType+`"`) {
		t.Error("template and profile disagree on type or version")
	}
	tests := regexp.MustCompile(`@testText = "([^"]*)"`).FindAllStringSubmatch(src, -1)
	if len(tests) != 2 {
		t.Fatalf("test messages: %d", len(tests))
	}
	for _, m := range tests {
		if !strings.HasPrefix(m[1], core.LogPrefix) { // the import and the chat commands skip these
			t.Errorf("test message read by the import: %q", m[1])
		}
	}
	if regexp.MustCompile(`[0-9]{6,}:[A-Za-z0-9_-]{30,}`).MatchString(src) {
		t.Error("the template contains a token")
	}
}
