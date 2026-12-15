package chat

// Problem reports: the app sends them from the user's own Telegram account to a public bot of the
// developer; a GitHub Action reads the bot and opens the issues. The app holds no secret: only the
// bot's public username.

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"strings"

	"github.com/gotd/td/tg"

	"Cheapy/i18n"
)

// SendToBot writes `text` to the bot `username`, which must really be a bot (not a person).
func (c *Client) SendToBot(username, text string) error {
	return c.withCtx(func(ctx context.Context) error {
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !s.Authorized {
			return ErrNotAuthenticated
		}
		r, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
		if err != nil {
			return i18n.Errorf("report.bot_missing", username)
		}
		var peer *tg.InputPeerUser
		for _, u := range r.Users {
			if u, ok := u.(*tg.User); ok && u.Bot && strings.EqualFold(u.Username, username) {
				peer = &tg.InputPeerUser{UserID: u.ID, AccessHash: u.AccessHash}
			}
		}
		if peer == nil {
			return i18n.Errorf("report.bot_missing", username)
		}
		var b [8]byte
		rand.Read(b[:])
		_, err = c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{Peer: peer, Message: text,
			RandomID: int64(binary.LittleEndian.Uint64(b[:]))})
		return err
	})
}
