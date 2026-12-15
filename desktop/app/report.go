package app

// Problem reports: written in the app, sent from the user's Telegram account to the reports bot, turned
// into GitHub issues by .github/workflows/reports.yml. Only what the user writes and, if they want, the
// version and the system: never amounts, transactions, names or chats.

import (
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"Cheapy/i18n"
)

// ReportBot: username of the bot that receives the reports, set by the release build
// (-ldflags "-X Cheapy/app.ReportBot=name_bot", from the repository variable REPORT_BOT).
// Empty or not valid: reports are off.
var ReportBot = ""

// ReportMarker opens every report: the Action ignores the messages without it.
const ReportMarker = "#Cheapy-report"

const (
	ReportMinLen   = 10
	ReportMaxLen   = 2000
	ReportInterval = 2 * time.Minute // between two reports from the same app
)

var reBotName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{1,28}[Bb][Oo][Tt]$`)

func reportsEnabled() bool { return reBotName.MatchString(ReportBot) }

type ReportIn struct {
	Description string `json:"description"`
	Technical   bool   `json:"technical"` // add version, system and language
}

var reporting struct {
	sync.Mutex
	last time.Time
}

// reportText: exactly what is sent.
func reportText(in ReportIn, version, system, lang string) (string, error) {
	d := strings.TrimSpace(strings.ReplaceAll(in.Description, "\r\n", "\n"))
	if utf8.RuneCountInString(d) < ReportMinLen {
		return "", i18n.Err("report.too_short")
	}
	if utf8.RuneCountInString(d) > ReportMaxLen {
		return "", i18n.Errorf("report.too_long", ReportMaxLen)
	}
	out := ReportMarker + "\n" + d
	if in.Technical {
		out += "\n---\n" + i18n.T("report.technical", version, system, lang)
	}
	return out, nil
}

func (a *App) reportLanguage() string {
	if a.svc != nil && a.svc.Settings.Language != "" {
		return a.svc.Settings.Language
	}
	return i18n.Lang()
}

// ReportPreview: the text that ReportProblem would send, to show it before sending.
func (a *App) ReportPreview(in ReportIn) (string, error) {
	return reportText(in, Version, runtime.GOOS+"/"+runtime.GOARCH, a.reportLanguage())
}

// ReportProblem sends the problem report to the reports bot with the user's Telegram account.
func (a *App) ReportProblem(in ReportIn) error {
	if !reportsEnabled() {
		return i18n.Err("report.off")
	}
	text, err := a.ReportPreview(in)
	if err != nil {
		return err
	}
	if a.tg == nil || !a.tg.Configured() {
		return i18n.Err("report.telegram_first")
	}
	reporting.Lock()
	defer reporting.Unlock()
	if wait := ReportInterval - time.Since(reporting.last); wait > 0 {
		return i18n.Errorf("report.wait", int(wait.Seconds())+1)
	}
	if err := a.tg.SendToBot(ReportBot, text); err != nil {
		return err
	}
	reporting.last = time.Now()
	return nil
}
