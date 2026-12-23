package fileresolver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// callback is one inline button that can be pressed.
type callback struct {
	msgID int
	data  []byte
	text  string
}

var confirmWords = []string{
	"عضو", "تایید", "تأیید", "joined", "confirm", "check", "دریافت",
	"ادامه", "continue", "✅", "✔", "انجام", "بررسی", "عضو شدم", "i joined",
}

var reactEmojis = []string{"👍", "❤️", "🔥"}

// passGate opens recent posts of the channels this bot named, reacts when Telegram allows it,
// and presses the confirm button. It returns true when a button was pressed, so the caller
// should wait for the bot's next answer.
func (e *Engine) passGate(ctx context.Context, api API, peer tg.InputPeerClass, msgs []*tg.Message, channels []string, pressed map[string]bool, say func(string)) (bool, error) {
	btn, ok := pickConfirm(msgs)
	if !ok {
		return false, nil
	}
	key := fmt.Sprintf("%d:%x", btn.msgID, btn.data)
	if pressed[key] {
		return false, nil
	}
	if len(channels) > 0 {
		say("Opening recent posts of the required channels")
		e.visitChannels(ctx, api, channels, say)
	}
	say("Pressing " + btn.text)
	if err := e.press(ctx, api, peer, btn); err != nil {
		e.cfg.Log.Warn("fileresolver could not press a confirm button", "text", btn.text, "err", describe(err))
		say("Could not press " + btn.text + ": " + describe(err))
		return false, nil
	}
	pressed[key] = true
	return true, nil
}

func (e *Engine) press(ctx context.Context, api API, peer tg.InputPeerClass, btn callback) error {
	req := &tg.MessagesGetBotCallbackAnswerRequest{Peer: peer, MsgID: btn.msgID}
	req.SetData(btn.data)
	err := e.retry(ctx, func() error {
		_, err := api.MessagesGetBotCallbackAnswer(ctx, req)
		return err
	})
	if err != nil && tgerr.Is(err, "BOT_RESPONSE_TIMEOUT") {
		return nil
	}
	return err
}

// pickConfirm chooses the callback button that continues the flow. URL buttons are left alone.
func pickConfirm(msgs []*tg.Message) (callback, bool) {
	var all []callback
	for _, m := range msgs {
		mk, ok := m.ReplyMarkup.(*tg.ReplyInlineMarkup)
		if !ok {
			continue
		}
		for _, row := range mk.Rows {
			for _, b := range row.Buttons {
				cb, ok := b.Type.(*tg.InlineButtonTypeCallback)
				if !ok || cb.RequiresPassword || len(cb.Data) == 0 {
					continue
				}
				all = append(all, callback{msgID: m.ID, data: append([]byte(nil), cb.Data...), text: b.Text})
			}
		}
	}
	if len(all) == 0 {
		return callback{}, false
	}
	for i := len(all) - 1; i >= 0; i-- {
		if isConfirm(all[i].text) {
			return all[i], true
		}
	}
	if len(all) == 1 {
		return all[0], true
	}
	return all[len(all)-1], true
}

func isConfirm(text string) bool {
	t := strings.ToLower(strings.TrimSpace(text))
	for _, w := range confirmWords {
		if strings.Contains(t, strings.ToLower(w)) {
			return true
		}
	}
	return false
}

func answerFloor(msgs []*tg.Message) int {
	floor := 0
	for _, m := range msgs {
		if floor == 0 || m.ID < floor {
			floor = m.ID
		}
	}
	if floor > 0 {
		return floor - 1
	}
	return 0
}

func (e *Engine) visitChannels(ctx context.Context, api API, links []string, say func(string)) {
	for _, link := range links {
		peer, ch, err := e.channelOf(ctx, api, link)
		if err != nil {
			e.cfg.Log.Debug("fileresolver could not open a channel to view", "link", link, "err", err)
			continue
		}
		if err := e.visitChannel(ctx, api, peer, ch); err != nil {
			e.cfg.Log.Debug("fileresolver could not view a channel", "link", link, "err", err)
			say("Could not view " + link)
		}
	}
}

func (e *Engine) channelOf(ctx context.Context, api API, link string) (tg.InputPeerClass, *tg.InputChannel, error) {
	kind, value := joinTarget(link)
	switch kind {
	case joinPublic:
		var res *tg.ContactsResolvedPeer
		err := e.retry(ctx, func() (err error) {
			res, err = api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: value})
			return err
		})
		if err != nil {
			return nil, nil, err
		}
		pc, ok := res.Peer.(*tg.PeerChannel)
		if !ok {
			return nil, nil, errNotChannel
		}
		for _, c := range res.Chats {
			ch, ok := c.(*tg.Channel)
			if !ok || ch.ID != pc.ChannelID {
				continue
			}
			return &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash}, &tg.InputChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash}, nil
		}
		return nil, nil, errNotChannel
	case joinInvite:
		var info tg.ChatInviteClass
		err := e.retry(ctx, func() (err error) {
			info, err = api.MessagesCheckChatInvite(ctx, value)
			return err
		})
		if err != nil {
			return nil, nil, err
		}
		ch, ok := memberChat(info).(*tg.Channel)
		if !ok {
			return nil, nil, errNotChannel
		}
		return &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash}, &tg.InputChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash}, nil
	}
	return nil, nil, errNotChannel
}

func (e *Engine) visitChannel(ctx context.Context, api API, peer tg.InputPeerClass, ch *tg.InputChannel) error {
	var res tg.MessagesMessagesClass
	err := e.retry(ctx, func() (err error) {
		res, err = api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, Limit: e.cfg.VisitPosts})
		return err
	})
	if err != nil {
		return err
	}
	mod, ok := res.AsModified()
	if !ok {
		return nil
	}
	var ids []int
	newest := 0
	for _, raw := range mod.GetMessages() {
		m, ok := raw.(*tg.Message)
		if !ok {
			continue
		}
		ids = append(ids, m.ID)
		if m.ID > newest {
			newest = m.ID
		}
	}
	if len(ids) == 0 {
		return nil
	}
	_ = e.retry(ctx, func() error {
		_, err := api.ChannelsReadHistory(ctx, &tg.ChannelsReadHistoryRequest{Channel: ch, MaxID: newest})
		return err
	})
	_ = e.retry(ctx, func() error {
		_, err := api.MessagesGetMessagesViews(ctx, &tg.MessagesGetMessagesViewsRequest{Peer: peer, ID: ids, Increment: true})
		return err
	})
	for _, id := range ids {
		e.react(ctx, api, peer, id)
	}
	return nil
}

func (e *Engine) react(ctx context.Context, api API, peer tg.InputPeerClass, msgID int) {
	for _, emoji := range reactEmojis {
		req := &tg.MessagesSendReactionRequest{Peer: peer, MsgID: msgID}
		req.SetReaction([]tg.ReactionClass{&tg.ReactionEmoji{Emoticon: emoji}})
		err := e.retry(ctx, func() error {
			_, err := api.MessagesSendReaction(ctx, req)
			return err
		})
		if err == nil {
			return
		}
		if wait, limited := tgerr.AsFloodWait(err); limited && wait > 180*time.Second {
			return
		}
	}
}
