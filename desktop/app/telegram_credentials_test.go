package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"Cheapy/chat"
	"Cheapy/core"
)

func TestTelegramSaveCredentials(t *testing.T) {
	store := core.NewStore(t.TempDir())
	old := core.Settings{Channel: -10012345, SessionName: "old-session"}
	session := filepath.Join(store.Home, "old-session.gotd.json")
	if err := os.WriteFile(session, []byte("synthetic-session"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &App{svc: &core.Service{Store: store, Settings: old}, tg: chat.New(store.Home, old)}
	hash := strings.Repeat("a", 32)
	if err := a.TelegramSaveCredentials("12", "invalid"); err == nil || a.tg.Configured() {
		t.Fatal("invalid credentials accepted")
	}
	if err := a.TelegramSaveCredentials(" 12 ", hash); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings()
	if err != nil || got.ApiID != 12 || got.ApiHash != hash || got.Channel != old.Channel || got.SessionName != old.SessionName || !a.tg.Configured() {
		t.Fatal("settings were not saved or the existing chat changed")
	}
	if contents, err := os.ReadFile(session); err != nil || string(contents) != "synthetic-session" {
		t.Fatal("existing session changed")
	}
}
