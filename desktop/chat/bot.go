package chat

// Bot of the iPhone shortcut: the phone sends the expenses with the Bot API, the app reads them from the
// same chat with the user's account. The desktop never sees the bot's token: it adds the bot by its public
// @username, and the token goes only into the user's copy of the shortcut on the iPhone.

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/gotd/td/tg"

	"FinanceTracker/i18n"
)

type Bot struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

var reBotName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{1,28}[Bb][Oo][Tt]$`)

// BotUsername cleans what the user pasted (@name, t.me/name, https://t.me/name) and checks it looks like a
// bot's username (BotFather requires the final "bot"). "" if it does not.
func BotUsername(s string) string {
	s = strings.TrimSpace(s)
	for _, p := range []string{"https://", "http://", "t.me/", "telegram.me/", "@"} {
		if len(s) >= len(p) && strings.EqualFold(s[:len(p)], p) {
			s = s[len(p):]
		}
	}
	s = strings.TrimRight(s, "/")
	if !reBotName.MatchString(s) {
		return ""
	}
	return s
}

// alreadyDone: Telegram errors that mean "it is already so".
func alreadyDone(err error) bool {
	if err == nil {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "USER_ALREADY_PARTICIPANT") || strings.Contains(s, "RIGHTS_NOT_MODIFIED") ||
		strings.Contains(s, "BOT_ALREADY")
}

// resolveBot finds the bot by its public username (only a real bot); call it inside withCtx.
func (c *Client) resolveBot(ctx context.Context, username string) (Bot, *tg.InputUser, error) {
	r, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return Bot{}, nil, i18n.Errorf("bot.not_found", username)
	}
	for _, u := range r.Users {
		if u, ok := u.(*tg.User); ok && strings.EqualFold(u.Username, username) {
			if !u.Bot {
				return Bot{}, nil, i18n.Errorf("bot.not_a_bot", username)
			}
			return Bot{u.ID, u.Username}, &tg.InputUser{UserID: u.ID, AccessHash: u.AccessHash}, nil
		}
	}
	return Bot{}, nil, i18n.Errorf("bot.not_found", username)
}

// ResolveBot: the bot with this public username (its id goes into the iPhone setup code).
func (c *Client) ResolveBot(username string) (Bot, error) {
	var b Bot
	err := c.withCtx(func(ctx context.Context) (err error) {
		if err = c.authorized(ctx); err == nil {
			b, _, err = c.resolveBot(ctx, username)
		}
		return
	})
	return b, err
}

func (c *Client) authorized(ctx context.Context) error {
	s, err := c.cl.Auth().Status(ctx)
	if err != nil {
		return err
	}
	if !s.Authorized {
		return ErrNotAuthenticated
	}
	return nil
}

// ConnectBot adds the bot (by its public username) to the expenses chat with the least rights it needs to
// write there: in a channel an admin that can only post; in a group a plain member. Returns chat and bot.
func (c *Client) ConnectBot(username string) (Chat, Bot, error) {
	var ch Chat
	var bot Bot
	err := c.withCtx(func(ctx context.Context) error {
		if err := c.authorized(ctx); err != nil {
			return err
		}
		if c.set.Channel == 0 {
			return i18n.Err("bot.no_chat")
		}
		var err error
		if ch, err = c.findChat(ctx, c.set.Channel); err != nil {
			return err
		}
		b, user, err := c.resolveBot(ctx, username)
		if err != nil {
			return err
		}
		bot = b
		switch p := ch.peer.(type) {
		case *tg.InputPeerChannel:
			channel := &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash}
			if ch.Type == "channel" { // in a channel only admins can write
				_, err = c.api.ChannelsEditAdmin(ctx, &tg.ChannelsEditAdminRequest{Channel: channel, UserID: user,
					AdminRights: tg.ChatAdminRights{PostMessages: true}, Rank: "FinanceTracker"})
			} else {
				_, err = c.api.ChannelsInviteToChannel(ctx, &tg.ChannelsInviteToChannelRequest{Channel: channel,
					Users: []tg.InputUserClass{user}})
			}
		case *tg.InputPeerChat:
			_, err = c.api.MessagesAddChatUser(ctx, &tg.MessagesAddChatUserRequest{ChatID: p.ChatID, UserID: user})
		default:
			return i18n.Err("bot.private_chat")
		}
		if !alreadyDone(err) {
			return i18n.Errorf("bot.add_failed", ch.Name, err)
		}
		return nil
	})
	return ch, bot, err
}

// SendToSaved writes text in the account's own Saved Messages (InputPeerSelf): nobody else can read it.
func (c *Client) SendToSaved(text, download string) error {
	return c.withCtx(func(ctx context.Context) error {
		if err := c.authorized(ctx); err != nil {
			return err
		}
		var b [8]byte
		rand.Read(b[:])
		req := &tg.MessagesSendMessageRequest{Peer: &tg.InputPeerSelf{}, Message: text,
			RandomID: int64(binary.LittleEndian.Uint64(b[:]))}
		if offset := strings.Index(text, `"shortcut":"`+download+`"`); download != "" && offset >= 0 {
			offset += len(`"shortcut":"`)
			req.SetEntities([]tg.MessageEntityClass{&tg.MessageEntityURL{
				Offset: len(utf16.Encode([]rune(text[:offset]))), Length: len(utf16.Encode([]rune(download))),
			}})
		}
		_, err := c.api.MessagesSendMessage(ctx, req)
		return err
	})
}
