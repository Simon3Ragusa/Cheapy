package chat

import "testing"

// The desktop takes only the bot's public username, never its token.
func TestBotUsername(t *testing.T) {
	ok := map[string]string{
		"@spese_bot": "spese_bot", " spese_bot ": "spese_bot", "https://t.me/SpeseBot/": "SpeseBot",
		"t.me/spese_bot": "spese_bot", "a_bot": "a_bot",
	}
	for in, want := range ok {
		if got := BotUsername(in); got != want {
			t.Errorf("BotUsername(%q) = %q, want %q", in, got, want)
		}
	}
	for _, in := range []string{"", "@spese", "123456789:AAFintoFintoFintoFintoFintoFinto12345", "1spese_bot", "spese bot", "@@spese_bot x"} {
		if got := BotUsername(in); got != "" {
			t.Errorf("BotUsername(%q) = %q, want rejected", in, got)
		}
	}
}
