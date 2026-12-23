package tguser

import (
	"context"

	"github.com/gotd/td/tg"
)

const savedSearchLimit = 20

// SearchSaved finds messages in Saved Messages by their words, newest first.
func (m *Manager) SearchSaved(ctx context.Context, query string) ([]Saved, error) {
	return m.readSaved(ctx, func(ctx context.Context, api *tg.Client) (tg.MessagesMessagesClass, error) {
		return api.MessagesSearch(ctx, &tg.MessagesSearchRequest{
			Peer: &tg.InputPeerSelf{}, Q: query, Filter: &tg.InputMessagesFilterEmpty{}, Limit: savedSearchLimit,
		})
	})
}

// SavedText reads one message of Saved Messages. It is empty when the message was deleted.
func (m *Manager) SavedText(ctx context.Context, id int) (string, error) {
	found, err := m.readSaved(ctx, func(ctx context.Context, api *tg.Client) (tg.MessagesMessagesClass, error) {
		return api.MessagesGetMessages(ctx, []tg.InputMessageClass{&tg.InputMessageID{ID: id}})
	})
	if err != nil || len(found) == 0 {
		return "", err
	}
	return found[0].Text, nil
}

func (m *Manager) readSaved(ctx context.Context, read func(context.Context, *tg.Client) (tg.MessagesMessagesClass, error)) ([]Saved, error) {
	lv, err := m.pick(ctx)
	if err != nil {
		return nil, err
	}
	val, err := m.call(ctx, lv, func(ctx context.Context, api *tg.Client) (any, error) {
		return read(ctx, api)
	})
	if err != nil {
		return nil, err
	}
	res, _ := val.(tg.MessagesMessagesClass)
	return savedNotes(res), nil
}

func savedNotes(res tg.MessagesMessagesClass) []Saved {
	var out []Saved
	for _, raw := range searchMessages(res) {
		if msg, ok := raw.(*tg.Message); ok {
			out = append(out, Saved{ID: msg.ID, Text: msg.Message})
		}
	}
	return out
}
