package mirror

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/mirrorindex"
	"github.com/Aryan-mor/kino/internal/sign"
)

const (
	indexEvery = 24 * time.Hour
	indexRetry = time.Hour
	indexBatch = 100
	// indexWindow is how many empty ids in a row end a channel, as for the library scan.
	indexWindow = 2000
)

// Channels reads and writes a mirror channel. *tgpool.Pool is one.
type Channels interface {
	MirrorMessages(ctx context.Context, channelID int64, ids []int) ([]media.Message, error)
	SendDocumentIn(ctx context.Context, channelID int64, name, caption string, data []byte) (int, error)
	DeleteIn(ctx context.Context, channelID int64, ids []int) error
}

// Indexes posts in every mirror a signed list of its files, at most once a day.
type Indexes struct {
	Channels Channels
	Key      *sign.Key
	// Now is for tests.
	Now func() time.Time

	retry map[int64]time.Time
}

// posted is what is kept about the index of a mirror.
type posted struct {
	Channel int64     `json:"channel"`
	Message int       `json:"message"`
	Hash    string    `json:"hash"`
	At      time.Time `json:"at"`
}

func (x *Indexes) now() time.Time {
	if x.Now != nil {
		return x.Now()
	}
	return time.Now()
}

// publish posts a new index of m when one is due and the channel changed.
func (x *Indexes) publish(ctx context.Context, cat *catalog.Catalog, m catalog.Mirror) (err error) {
	key := fmt.Sprintf("mirrorindex.%d", m.ID)
	last, err := lastPosted(ctx, cat, key, m.ChannelID)
	if err != nil {
		return err
	}
	now := x.now()
	if now.Sub(last.At) < indexEvery || now.Before(x.retry[m.ID]) {
		return nil
	}
	defer func() {
		if err != nil {
			if x.retry == nil {
				x.retry = map[int64]time.Time{}
			}
			x.retry[m.ID] = now.Add(indexRetry)
		}
	}()
	index, err := x.read(ctx, m.ChannelID, 1)
	if err != nil || len(index.Entries) == 0 {
		return err
	}
	// The top moves when the index itself is posted, so only the files say whether it changed.
	hash, err := mirrorindex.New(0, index.Entries).Hash()
	if err != nil {
		return err
	}
	next := posted{Channel: m.ChannelID, Message: last.Message, Hash: hash, At: now}
	if hash != last.Hash {
		if next.Message, err = x.send(ctx, m.ChannelID, index); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err := cat.SetStateValue(ctx, key, string(raw)); err != nil {
		return err
	}
	if last.Message != 0 && last.Message != next.Message {
		return x.Channels.DeleteIn(ctx, m.ChannelID, []int{last.Message})
	}
	return nil
}

func lastPosted(ctx context.Context, cat *catalog.Catalog, key string, channelID int64) (posted, error) {
	raw, err := cat.StateValue(ctx, key)
	if err != nil || raw == "" {
		return posted{}, err
	}
	var last posted
	// A replaced mirror has a new channel, where the old message number means something else.
	if json.Unmarshal([]byte(raw), &last) != nil || last.Channel != channelID {
		return posted{}, nil
	}
	return last, nil
}

// read lists the files of a channel from message first on, from the channel itself, so that nothing
// in it is left out and nothing from this computer gets in.
func (x *Indexes) read(ctx context.Context, channelID int64, first int) (mirrorindex.Index, error) {
	var entries []mirrorindex.Entry
	top := 0
	for start, empty := first, 0; empty < indexWindow; start += indexBatch {
		ids := make([]int, indexBatch)
		for i := range ids {
			ids[i] = start + i
		}
		messages, err := x.Channels.MirrorMessages(ctx, channelID, ids)
		if err != nil {
			return mirrorindex.Index{}, fmt.Errorf("read the mirror: %w", err)
		}
		empty += indexBatch
		for _, msg := range messages {
			if !msg.Exists {
				continue
			}
			empty, top = 0, max(top, msg.ID)
			if entry, ok := entryOf(msg); ok {
				entries = append(entries, entry)
			}
		}
	}
	return mirrorindex.New(top, entries), nil
}

// entryOf lists a video, with or without a file name, or a subtitle file.
func entryOf(msg media.Message) (mirrorindex.Entry, bool) {
	switch {
	case msg.File != nil:
		return mirrorindex.Entry{Message: msg.ID, Doc: msg.File.DocID, Size: msg.File.Size}, true
	case msg.Attachment != nil:
		a := msg.Attachment
		return mirrorindex.Entry{Message: msg.ID, Doc: a.DocID, Size: a.Size, Video: a.ReplyTo}, true
	}
	return mirrorindex.Entry{}, false
}

func (x *Indexes) send(ctx context.Context, channelID int64, index mirrorindex.Index) (int, error) {
	data, caption, err := mirrorindex.Seal(x.Key, channelID, index)
	if err != nil {
		return 0, err
	}
	id, err := x.Channels.SendDocumentIn(ctx, channelID, mirrorindex.Name, caption, data)
	if err != nil {
		return 0, fmt.Errorf("post the index: %w", err)
	}
	return id, nil
}
