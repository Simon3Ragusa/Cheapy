package chat

import (
	"context"
	"testing"

	"github.com/gotd/td/tgerr"

	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

// Only an explicit rejection proves the channel was not created.
func TestRefused(t *testing.T) {
	if !refused(i18n.Errorf("bot.create_failed", tgerr.New(400, "CHANNELS_TOO_MUCH"))) {
		t.Error("Telegram error: nothing created")
	}
	for _, err := range []error{nil, context.DeadlineExceeded, i18n.Errorf("bot.create_failed", context.Canceled),
		i18n.Err("bot.channel_missing"), tgerr.New(500, "CHAT_INVALID")} {
		if refused(err) {
			t.Errorf("%v: the channel may exist", err)
		}
	}
}

// Without a connection the create request never leaves (safe to retry); a search never clears the attempt.
func TestExpensesChannelOffline(t *testing.T) {
	withBuild(t, "", "")
	c := New(t.TempDir(), core.Settings{})
	if _, noChannel, err := c.ExpensesChannel("x", "#ft1", false); err == nil || !noChannel {
		t.Errorf("create: %v %v", noChannel, err)
	}
	if _, noChannel, err := c.ExpensesChannel("x", "#ft1", true); err == nil || noChannel {
		t.Errorf("retry: %v %v", noChannel, err)
	}
}
