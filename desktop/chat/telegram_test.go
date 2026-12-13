package chat

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/gotd/td/session"

	"FinanceTracker/core"
)

// After an explicit logout the legacy session is neither imported again nor touched; a new gotd session
// (a fresh login) is used as usual. No network: there is no gotd file, so nothing to revoke.
func TestLogOutBlocksTelethonImport(t *testing.T) {
	home := t.TempDir()
	key := fakeTelethon(t, home)
	c := New(home, core.Settings{SessionName: "sessione_finanze", ApiID: 1, ApiHash: "x"})
	if err := c.LogOut(); err != nil {
		t.Fatal(err)
	}
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
	gotd := filepath.Join(home, "sessione_finanze.gotd.json")
	if _, err := os.Stat(gotd); !os.IsNotExist(err) {
		t.Fatal("legacy session imported after logout")
	}
	if _, err := os.Stat(filepath.Join(home, "sessione_finanze.session")); err != nil {
		t.Fatal("legacy session file touched:", err)
	}
	// new login: gotd writes its own session, which stays in use
	st := &session.FileStorage{Path: gotd}
	if err := (&session.Loader{Storage: st}).Save(context.Background(), &session.Data{DC: 2, Addr: "1.2.3.4:443", AuthKey: key, AuthKeyID: make([]byte, 8)}); err != nil {
		t.Fatal(err)
	}
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
	if d, err := (&session.Loader{Storage: st}).Load(context.Background()); err != nil || d.DC != 2 {
		t.Fatalf("new session lost: %v", err)
	}
	// another session profile is not affected by the marker
	other := New(home, core.Settings{SessionName: "altro", ApiID: 1, ApiHash: "x"})
	fakeTelethonAs(t, home, "altro")
	if err := other.importTelethon(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "altro.gotd.json")); err != nil {
		t.Fatal("other profile not imported:", err)
	}
}

func fakeTelethon(t *testing.T, home string) []byte {
	return fakeTelethonAs(t, home, "sessione_finanze")
}

func fakeTelethonAs(t *testing.T, home, name string) []byte {
	key := bytes.Repeat([]byte{7, 1, 9, 3}, 64)
	db, err := sql.Open("sqlite", filepath.Join(home, name+".session"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE sessions (dc_id integer primary key, server_address text, port integer, auth_key blob, takeout_id integer)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO sessions VALUES (4, '149.154.167.92', 443, ?, NULL)", key); err != nil {
		t.Fatal(err)
	}
	return key
}

// A FAKE Telethon session (random key) created here: the conversion must keep DC, address and key.
func TestImportTelethonSession(t *testing.T) {
	home := t.TempDir()
	key := bytes.Repeat([]byte{7, 1, 9, 3}, 64)
	db, err := sql.Open("sqlite", filepath.Join(home, "sessione_finanze.session"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"CREATE TABLE sessions (dc_id integer primary key, server_address text, port integer, auth_key blob, takeout_id integer)",
		"CREATE TABLE entities (id integer primary key, hash integer not null, username text, phone integer, name text, date integer)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO sessions VALUES (4, '149.154.167.92', 443, ?, NULL)", key); err != nil {
		t.Fatal(err)
	}
	db.Close()

	c := New(home, core.Settings{SessionName: "sessione_finanze", ApiID: 1, ApiHash: "x"})
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
	d, err := (&session.Loader{Storage: &session.FileStorage{Path: filepath.Join(home, "sessione_finanze.gotd.json")}}).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.DC != 4 || d.Addr != "149.154.167.92:443" || !bytes.Equal(d.AuthKey, key) || len(d.AuthKeyID) != 8 {
		t.Fatalf("session converted wrongly: dc=%d addr=%s", d.DC, d.Addr)
	}
	// the second time it does not convert again (the new session wins)
	os.Remove(filepath.Join(home, "sessione_finanze.session"))
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
}
