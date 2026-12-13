package chat

import (
	"context"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"FinanceTracker/i18n"
)

// createChannel creates a private broadcast channel owned by the account; call it inside withCtx.
func (c *Client) createChannel(ctx context.Context, title, about string) (Chat, error) {
	up, err := c.api.ChannelsCreateChannel(ctx, &tg.ChannelsCreateChannelRequest{Broadcast: true, Title: title, About: about})
	if err != nil {
		return Chat{}, i18n.Errorf("bot.create_failed", err)
	}
	var chats []tg.ChatClass
	switch u := up.(type) {
	case *tg.Updates:
		chats = u.Chats
	case *tg.UpdatesCombined:
		chats = u.Chats
	}
	for _, x := range chats {
		if k, ok := x.(*tg.Channel); ok {
			return Chat{-1000000000000 - k.ID, k.Title, "channel", &tg.InputPeerChannel{ChannelID: k.ID, AccessHash: k.AccessHash}}, nil
		}
	}
	return Chat{}, i18n.Err("bot.channel_missing")
}

// ErrChannelUncertain: an earlier attempt may have created the channel, but it cannot be found by its marker.
var ErrChannelUncertain = i18n.Err("tg.channel_uncertain")

// ExpensesChannel creates the private expenses channel, with marker in its description so that a retry can
// find it instead of creating a second one. retry: only look for the channel of the earlier attempt.
// noChannel is true when surely nothing was created (Telegram refused, or the request never left).
func (c *Client) ExpensesChannel(title, marker string, retry bool) (ch Chat, noChannel bool, err error) {
	about := i18n.T("bot.channel_about") + "\n" + marker
	noChannel = !retry // until the create request is sent, nothing can exist
	err = c.withCtx(func(ctx context.Context) error {
		if retry {
			chats, err := c.dialogs(ctx)
			if err != nil {
				return err
			}
			for _, k := range chats {
				p, ok := k.peer.(*tg.InputPeerChannel)
				if !ok || k.Type != "channel" || k.Name != title {
					continue
				}
				full, err := c.api.ChannelsGetFullChannel(ctx, &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash})
				if err != nil {
					return err
				}
				if f, ok := full.FullChat.(*tg.ChannelFull); ok && strings.Contains(f.About, marker) {
					ch = k
					return nil
				}
			}
			return ErrChannelUncertain
		}
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !s.Authorized {
			return ErrNotAuthenticated
		}
		ch, err = c.createChannel(ctx, title, about)
		noChannel = refused(err)
		return err
	})
	return ch, noChannel, err
}

// Treat only explicit validation or account restrictions as proof no channel was created.
func refused(err error) bool {
	return tgerr.Is(err, "CHANNELS_TOO_MUCH", "CHAT_ABOUT_TOO_LONG", "CHAT_TITLE_EMPTY", "USER_RESTRICTED")
}
