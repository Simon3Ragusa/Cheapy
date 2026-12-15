package chat

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image/png"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram/auth/qrlogin"

	"Cheapy/core"
	"Cheapy/i18n"
)

func TestLocalCredentials(t *testing.T) {
	c := New(t.TempDir(), core.Settings{})
	if c.Configured() {
		t.Fatal("fresh installation configured without local credentials")
	}
	if err := c.withCtx(func(context.Context) error { return nil }); err == nil || err.Error() != i18n.T("tg.no_credentials") {
		t.Errorf("connect without credentials: %v", err)
	}
	if st := c.Status(); st.Configured || st.Error != i18n.T("tg.no_credentials") {
		t.Errorf("status without credentials: %+v", st)
	}
	if _, err := c.QRLogin(func(string) { t.Error("QR shown without credentials") }); err == nil {
		t.Error("QR login without credentials")
	}
	c.Update(core.Settings{ApiID: 7, ApiHash: "legacy"})
	if id, hash := c.creds(); id != 7 || hash != "legacy" || !c.Configured() {
		t.Fatal("legacy credentials no longer work")
	}
}

// The session file does not depend on the credentials: a session saved before (also with legacy
// credentials) is found again by a new client after a restart.
func TestSessionReopened(t *testing.T) {
	home := t.TempDir()
	c := New(home, core.Settings{SessionName: "sessione_finanze"})
	st := &session.FileStorage{Path: c.path(".gotd.json")}
	if err := (&session.Loader{Storage: st}).Save(context.Background(), &session.Data{DC: 4, Addr: "1.2.3.4:443", AuthKey: make([]byte, 256), AuthKeyID: make([]byte, 8)}); err != nil {
		t.Fatal(err)
	}
	if err := New(home, core.Settings{SessionName: "sessione_finanze"}).importTelethon(); err != nil {
		t.Fatal(err)
	}
	again := &session.FileStorage{Path: filepath.Join(home, "sessione_finanze.gotd.json")}
	if d, err := (&session.Loader{Storage: again}).Load(context.Background()); err != nil || d.DC != 4 {
		t.Fatalf("session lost: %v", err)
	}
}

// The QR code is a PNG drawn locally.
func TestQRPNG(t *testing.T) {
	s, err := qrPNG(qrlogin.NewToken([]byte("token-finto"), int(time.Now().Add(time.Minute).Unix())))
	if err != nil {
		t.Fatal(err)
	}
	b64, ok := strings.CutPrefix(s, "data:image/png;base64,")
	if !ok {
		t.Fatal("not a PNG data URL")
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() < 21 {
		t.Fatalf("bad image: %v", err)
	}
}

// Cancelling with nothing waiting is harmless; stopQR only stops the waiting it owns.
func TestQRCancel(t *testing.T) {
	c := New(t.TempDir(), core.Settings{})
	c.QRCancel()
	ctx, stop := context.WithCancel(context.Background())
	c.qrStop = stop
	c.QRCancel()
	if !errors.Is(ctx.Err(), context.Canceled) || c.qrStop != nil {
		t.Fatal("QR waiting not stopped")
	}
	c.Close() // nothing to close, no deadlock
}
