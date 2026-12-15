package app

// iPhone shortcut: a single generic signed shortcut (the same for everybody, with no secret inside) that
// sends the expenses to the chat through the user's bot. The desktop never sees the bot's token: it adds
// the bot by its public @username and sends the setup code (chat, bot, language, categories: nothing
// secret) to the user's own Saved Messages. On the iPhone the user pastes that code and BotFather's reply
// into the shortcut's import questions.

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"FinanceTracker/chat"
	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

// docURL: a guide in docs/ on GitHub, in the language of the app (key: its file name per language).
func docURL(key string) string {
	return "https://github.com/" + Repository + "/blob/main/docs/" + i18n.T(key)
}

// ShortcutFile: the signed generic shortcut, attached to every release by release.yml.
const ShortcutFile = "FinanceTracker.shortcut"

// shortcutDownload: the shortcut of this very version (a beta is not "latest"); a dev build takes the latest.
func shortcutDownload() string {
	base := "https://github.com/" + Repository + "/releases/"
	if Version == "dev" || Version == "" {
		return base + "latest/download/" + ShortcutFile
	}
	return base + "download/v" + Version + "/" + ShortcutFile
}

type Shortcut struct {
	Configured bool   `json:"configured"` // a bot is added to the expenses chat
	Bot        string `json:"bot"`
	Sent       bool   `json:"sent"`     // a setup code was prepared
	Stale      bool   `json:"stale"`    // chat, bot, language or categories changed since that code
	Outdated   bool   `json:"outdated"` // that code is of an older profile version: the new copy refuses it
	Legacy     bool   `json:"legacy"`   // an older version kept a token here, not the bot's username (never shown)
	Guide      string `json:"guide"`
	Download   string `json:"download"`
}

// shortcutStatus: call it with the data lock held. It tells only what this computer saved: what is
// installed on the iPhone it cannot know.
func (a *App) shortcutStatus() (*Shortcut, error) {
	s := a.svc.Settings
	cr := &Shortcut{Guide: docURL("doc.shortcut"), Download: shortcutDownload(), Bot: s.BotUsername,
		Configured: s.BotUsername != "" && s.Channel != 0, Legacy: s.BotUsername == "" && s.BotToken != ""}
	if cs, err := a.svc.Store.ChatState(); err == nil && cs.ShortcutCode != "" {
		cr.Sent = true
		cr.Stale = staleCode(cs.ShortcutCode, s, a.svc.Categories)
		cr.Outdated = codeVersion(cs.ShortcutCode) != ProfileVersion
	}
	return cr, nil
}

// codeVersion: the profile version of a saved code (0 if unreadable).
func codeVersion(code string) int {
	var p profile
	json.Unmarshal([]byte(code), &p)
	return p.V
}

// staleCode: the code given to the iPhone no longer matches what the app would give now.
func staleCode(code string, s core.Settings, cats []core.Category) bool {
	var old profile
	if json.Unmarshal([]byte(code), &old) != nil || !strings.EqualFold(old.Bot, s.BotUsername) {
		return true
	}
	p, _, err := iphoneProfile(s.Channel, cats)
	if err != nil {
		return true
	}
	p.Bot, p.BotID, p.Shortcut = old.Bot, old.BotID, old.Shortcut // an app update alone changes nothing on the iPhone
	b, _ := json.Marshal(p)
	return string(b) != code
}

// Shortcut: status of the bot and of the setup code.
func (a *App) Shortcut() (*Shortcut, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	return a.shortcutStatus()
}

// ConfigureShortcut adds the bot (its public @username, never the token) to the expenses chat with the
// least rights it needs to write there, and remembers it. The same bot again is harmless.
func (a *App) ConfigureShortcut(username string) (*Shortcut, error) {
	if a.tg == nil || !a.tg.Configured() {
		return nil, i18n.Err("app.telegram_first")
	}
	name := chat.BotUsername(username)
	if name == "" {
		return nil, i18n.Err("app.bot_username")
	}
	a.channel.Lock() // one Telegram setup action at a time (a second click waits)
	defer a.channel.Unlock()
	_, bot, err := a.tg.ConnectBot(name)
	if err != nil {
		return nil, err
	}
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	s := a.svc.Settings
	s.BotUsername, s.BotToken = bot.Username, "" // a token kept by older versions is no longer used
	if err := a.svc.SaveSettings(s); err != nil {
		return nil, err
	}
	return a.shortcutStatus()
}

// iPhone profile (v2): the first import answer of the shortcut. It holds the chat, the expected bot (name
// and id: the shortcut checks the pasted token belongs to it), language and categories. Never the token.
const ProfileType = "financetracker.iphone"

// ProfileVersion: the one the signed template accepts (checked by TestShortcutTemplate).
const ProfileVersion = 2

type profile struct {
	Type       string   `json:"type"`
	V          int      `json:"v"`
	Locale     string   `json:"locale"`
	Chat       string   `json:"chat"` // Keep the Telegram ID exact and independent of locale.
	Bot        string   `json:"bot"`
	BotID      string   `json:"bot_id"`
	Categories []string `json:"categories"`
	Shortcut   string   `json:"shortcut"` // download link: Telegram makes it tappable in Saved Messages
}

type IPhoneProfile struct {
	Code     string   `json:"code"`
	Warnings []string `json:"warnings"`
}

// iphoneProfile: expenses first; a category whose message the parser would not read back exactly
// (comma or semicolon in the name, name taken by another category or alias, command prefix) is left out
// and explained in the warnings. Bot and BotID are filled by the caller.
func iphoneProfile(channel int64, cats []core.Category) (profile, []string, error) {
	if channel >= 0 { // 0: no chat; > 0: a person or Saved Messages, where a bot cannot write
		return profile{}, nil, i18n.Err("app.iphone_need_channel")
	}
	p := profile{Type: ProfileType, V: ProfileVersion, Locale: i18n.Lang(), Chat: strconv.FormatInt(channel, 10), Shortcut: shortcutDownload()}
	var income, warnings []string
	for i := range cats {
		c := &cats[i]
		m := core.ParseMessage(0, time.Time{}, c.Name+", 12,50, x", cats)
		switch {
		case strings.TrimSpace(c.Name) == "":
			continue
		case strings.ContainsAny(c.Name, ",;") || strings.HasPrefix(c.Name, core.CmdPrefix) || strings.HasPrefix(c.Name, core.LogPrefix):
			warnings = append(warnings, i18n.T("app.iphone_bad_name", c.Name))
		case m.Category != c || m.Amount != 12.5 || m.Note != "x":
			other := "?"
			if m.Category != nil {
				other = m.Category.Name
			}
			warnings = append(warnings, i18n.T("app.iphone_collision", c.Name, other))
		case c.Type == core.Income:
			income = append(income, c.Name)
		default:
			p.Categories = append(p.Categories, c.Name)
		}
	}
	p.Categories = append(p.Categories, income...)
	if len(p.Categories) == 0 {
		return profile{}, warnings, i18n.Err("app.iphone_no_categories")
	}
	return p, warnings, nil
}

// setupCode builds the code and remembers it (to tell later when categories or chat change).
func (a *App) setupCode() (string, []string, error) {
	if Mode == "browser" || a.tg == nil {
		return "", nil, ErrNotAvailable
	}
	release, err := a.acquire()
	if err != nil {
		release()
		return "", nil, err
	}
	s := a.svc.Settings
	p, warnings, err := iphoneProfile(s.Channel, a.svc.Categories)
	release()
	if err != nil {
		return "", nil, err
	}
	if s.BotUsername == "" {
		return "", nil, i18n.Err("app.bot_first")
	}
	bot, err := a.tg.ResolveBot(s.BotUsername) // network: outside the data lock
	if err != nil {
		return "", nil, err
	}
	p.Bot, p.BotID = bot.Username, strconv.FormatInt(bot.ID, 10)
	b, err := json.Marshal(p)
	if err != nil {
		return "", nil, err
	}
	return string(b), warnings, nil
}

func (a *App) rememberCode(code string) error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	cs, err := a.svc.Store.ChatState()
	if err != nil {
		return err
	}
	cs.ShortcutCode = code
	return a.svc.Store.SaveChatState(cs)
}

// SendShortcutCode sends the setup code to the user's own Saved Messages (only on the user's click).
// An error may still mean it arrived: the interface says to look there first (a duplicate is harmless).
func (a *App) SendShortcutCode() (*IPhoneProfile, error) {
	a.channel.Lock()
	defer a.channel.Unlock()
	code, warnings, err := a.setupCode()
	if err != nil {
		return nil, err
	}
	if err := a.tg.SendToSaved(code, shortcutDownload()); err != nil {
		return nil, i18n.Errorf("app.saved_failed", err)
	}
	return &IPhoneProfile{Warnings: warnings}, a.rememberCode(code)
}

// IPhoneProfile: the same setup code, for the "Copy" fallback.
func (a *App) IPhoneProfile() (*IPhoneProfile, error) {
	a.channel.Lock()
	defer a.channel.Unlock()
	code, warnings, err := a.setupCode()
	if err != nil {
		return nil, err
	}
	return &IPhoneProfile{Code: code, Warnings: warnings}, a.rememberCode(code)
}

// DisconnectShortcut forgets the bot (it stays in the chat and on Telegram: remove it there, or delete it
// with BotFather).
func (a *App) DisconnectShortcut() error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	s.BotToken, s.BotUsername = "", ""
	if err := a.svc.SaveSettings(s); err != nil {
		return err
	}
	if cs, err := a.svc.Store.ChatState(); err == nil {
		cs.ShortcutCode = ""
		a.svc.Store.SaveChatState(cs)
	}
	return nil
}
