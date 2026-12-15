package app

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"Cheapy/core"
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
	if raw["type"] != ProfileType || raw["v"] != float64(ProfileVersion) || raw["chat"] != "-1001234567890123" || raw["locale"] == "" {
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

// Updating the shortcut of an existing user (synthetic data only): the status tells an older saved setup
// from a current one and a token-only legacy setup, never shows the token, and a failed or cancelled
// update leaves chat, bot, saved code, bookmark and discards as they were.
func TestShortcutUpgrade(t *testing.T) {
	cats := []core.Category{{Name: "Spesa", Type: core.Expense}}
	s := core.Settings{Channel: -1001234567890, BotUsername: "prova_spese_bot", BookmarkFile: "data/segnalibro.json"}
	store := core.NewStore(t.TempDir())
	a := &App{svc: &core.Service{Store: store, Settings: s, Categories: cats}}
	status := func() Shortcut {
		sc, err := a.shortcutStatus()
		if err != nil {
			t.Fatal(err)
		}
		return *sc
	}

	if sc := status(); !sc.Configured || sc.Sent || sc.Outdated || sc.Legacy {
		t.Errorf("bot without a saved code: %+v", sc)
	}

	p, _, _ := iphoneProfile(s.Channel, cats)
	p.Bot, p.BotID = s.BotUsername, "4242"
	p.V = 2 // saved by the last prerelease
	old, _ := json.Marshal(p)
	bm := core.TelegramState{Bookmark: core.Bookmark{MsgID: 77, Chat: s.Channel}, Discarded: []string{core.TgRef(s.Channel, 5)}}
	if err := store.SaveTelegramState(s, bm); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveChatState(core.ChatState{LastCommandID: 9, ShortcutCode: string(old)}); err != nil {
		t.Fatal(err)
	}
	bmBefore, _ := os.ReadFile(store.Resolve(s.BookmarkFile))
	if sc := status(); !sc.Configured || !sc.Sent || !sc.Outdated || !sc.Stale || sc.Bot != s.BotUsername {
		t.Errorf("older saved setup: %+v", sc)
	}

	// the update fails before anything is sent (here: no Telegram): the old code and the rest stay
	if _, err := a.SendShortcutCode(); err == nil {
		t.Fatal("sent without Telegram")
	}
	if cs, _ := store.ChatState(); cs.ShortcutCode != string(old) || cs.LastCommandID != 9 {
		t.Errorf("chat state changed: %+v", cs)
	}
	if b, _ := os.ReadFile(store.Resolve(s.BookmarkFile)); string(b) != string(bmBefore) {
		t.Errorf("bookmark changed: %s", b)
	}
	if !reflect.DeepEqual(a.svc.Settings, s) {
		t.Errorf("settings changed: %+v", a.svc.Settings)
	}

	// the update done: the current code is remembered, nothing else is touched
	p.V = ProfileVersion
	cur, _ := json.Marshal(p)
	if err := a.rememberCode(string(cur)); err != nil {
		t.Fatal(err)
	}
	if sc := status(); !sc.Sent || sc.Outdated || sc.Stale {
		t.Errorf("updated setup: %+v", sc)
	}
	if cs, _ := store.ChatState(); cs.LastCommandID != 9 {
		t.Errorf("chat state lost: %+v", cs)
	}
	if b, _ := os.ReadFile(store.Resolve(s.BookmarkFile)); string(b) != string(bmBefore) {
		t.Errorf("bookmark changed: %s", b)
	}

	// an older version kept only the token: the username is asked for, the token never leaves
	a.svc.Settings.BotUsername, a.svc.Settings.BotToken = "", "123456:TOKENFINTOTOKENFINTOTOKENFINTO00"
	sc := status()
	if !sc.Legacy || sc.Configured {
		t.Errorf("legacy setup: %+v", sc)
	}
	if b, _ := json.Marshal(sc); strings.Contains(string(b), "TOKENFINTO") {
		t.Errorf("token exposed: %s", b)
	}
	if codeVersion("not json") != 0 {
		t.Error("unreadable code has a version")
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
	b, err := os.ReadFile("../../ios/Cheapy.cherri")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	if strings.Count(src, "showNotification(") != 1 ||
		!strings.HasSuffix(strings.TrimSpace(src), "if isTest {\n    showNotification(@testSent, \"Cheapy\", false)\n}") {
		t.Error("only the explicit test should confirm a successful send")
	}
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
