package app

import (
	"testing"

	"FinanceTracker/core"
)

// The earlier creation counts only for the same account and while no chat is chosen.
func TestPendingChannel(t *testing.T) {
	cs := core.ChatState{ChannelMarker: "#ft1", ChannelAccount: 7}
	if !pendingChannel(cs, 0, 7) {
		t.Error("same account, no chat: look for the channel")
	}
	if pendingChannel(cs, -100123, 7) || pendingChannel(cs, 0, 8) || pendingChannel(cs, 0, 0) ||
		pendingChannel(core.ChatState{}, 0, 7) {
		t.Error("chat chosen, other account, signed out or no attempt: not pending")
	}
}
