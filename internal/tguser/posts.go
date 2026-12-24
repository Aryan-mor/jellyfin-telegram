package tguser

import (
	"context"
	"fmt"
	"time"

	"github.com/gotd/td/tg"
)

// Newest returns the newest document of a channel that a search for query finds.
func (m *Manager) Newest(ctx context.Context, ref SourceRef, query string) (Post, bool, error) {
	page, err := m.read(ctx, ref, "search", func(ctx context.Context, api *tg.Client, peer *tg.InputPeerChannel) (tg.MessagesMessagesClass, error) {
		return api.MessagesSearch(ctx, &tg.MessagesSearchRequest{Peer: peer, Q: query, Filter: &tg.InputMessagesFilterDocument{}, Limit: 1})
	})
	if err != nil || len(page.Posts) == 0 {
		return Post{}, false, err
	}
	return page.Posts[0], true, nil
}

// Posts reads these messages of a channel, at most 100. A deleted one is left out.
func (m *Manager) Posts(ctx context.Context, ref SourceRef, ids []int) (Page, error) {
	input := make([]tg.InputMessageClass, len(ids))
	for i, id := range ids {
		input[i] = &tg.InputMessageID{ID: id}
	}
	return m.read(ctx, ref, "read", func(ctx context.Context, api *tg.Client, peer *tg.InputPeerChannel) (tg.MessagesMessagesClass, error) {
		return api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
			Channel: &tg.InputChannel{ChannelID: peer.ChannelID, AccessHash: peer.AccessHash}, ID: input,
		})
	})
}

// read makes one paced call on a channel and returns the messages of the answer as a page.
func (m *Manager) read(ctx context.Context, ref SourceRef, action string, call func(context.Context, *tg.Client, *tg.InputPeerChannel) (tg.MessagesMessagesClass, error)) (Page, error) {
	lv, err := m.pick(ctx)
	if err != nil {
		return Page{}, err
	}
	val, err := m.call(ctx, lv, func(ctx context.Context, api *tg.Client) (any, error) {
		peer, err := lv.peer(ctx, api, ref)
		if err != nil {
			return nil, err
		}
		res, err := call(ctx, api, peer)
		if err != nil {
			delete(lv.hashes, ref.ChannelID)
			return nil, err
		}
		lv.clock.hold(historyGap)
		return pageOf(searchMessages(res)), nil
	})
	page, _ := val.(Page)
	m.did(lv, action, fmt.Sprintf("%d · %d", ref.ChannelID, len(page.IDs)), err)
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

// pageOf lists the messages of one answer.
func pageOf(msgs []tg.MessageClass) Page {
	var out Page
	for _, raw := range msgs {
		switch msg := raw.(type) {
		case *tg.Message:
			out.see(msg.ID, msg.Date)
			if p, ok := postFrom(msg); ok {
				out.Posts = append(out.Posts, p)
			}
		case *tg.MessageService:
			out.see(msg.ID, msg.Date)
		}
	}
	return out
}

func (p *Page) see(id, date int) {
	p.IDs = append(p.IDs, id)
	if p.Lowest == 0 || id < p.Lowest {
		p.Lowest = id
	}
	p.Highest = max(p.Highest, id)
	if date > 0 {
		if t := time.Unix(int64(date), 0).UTC(); p.Oldest.IsZero() || t.Before(p.Oldest) {
			p.Oldest = t
		}
	}
}
