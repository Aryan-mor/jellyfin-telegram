package mirror

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/mirrorindex"
	"github.com/Aryan-mor/kino/internal/sign"
)

type fakeChannels struct {
	messages map[int]media.Message
	sent     map[int]mirrorindex.Index
	next     int
	deleted  []int
	t        *testing.T
}

func (f *fakeChannels) video(id int) {
	// No Document: a video posted without a file name has none.
	f.messages[id] = media.Message{ID: id, Exists: true, File: &media.File{DocID: int64(id), Size: 10}}
	f.next = max(f.next, id)
}

func (f *fakeChannels) MirrorMessages(_ context.Context, _ int64, ids []int) ([]media.Message, error) {
	var out []media.Message
	for _, id := range ids {
		if m, ok := f.messages[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeChannels) SendDocumentIn(_ context.Context, channel int64, name, caption string, data []byte) (int, error) {
	f.next++
	index, err := mirrorindex.Open(data, caption, channel, f.next)
	if err != nil {
		f.t.Fatal(err)
	}
	f.sent[f.next] = index
	f.messages[f.next] = media.Message{ID: f.next, Exists: true, Document: &media.Document{Name: name}}
	return f.next, nil
}

func (f *fakeChannels) DeleteIn(_ context.Context, _ int64, ids []int) error {
	f.deleted = append(f.deleted, ids...)
	for _, id := range ids {
		delete(f.messages, id)
	}
	return nil
}

func TestAMirrorIsListedOnceADayWhenItChanged(t *testing.T) {
	ctx := context.Background()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cat.Close()
	key, err := sign.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	channel := &fakeChannels{messages: map[int]media.Message{}, sent: map[int]mirrorindex.Index{}, t: t}
	channel.video(2)
	channel.video(150)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	indexes := &Indexes{Channels: channel, Key: key, Now: func() time.Time { return now }}
	m := catalog.Mirror{ID: 1, ChannelID: 77}
	publish := func() {
		t.Helper()
		if err := indexes.publish(ctx, cat, m); err != nil {
			t.Fatal(err)
		}
	}

	publish()
	if got := channel.sent[151]; got.Top != 150 || len(got.Entries) != 2 {
		t.Fatalf("listed %+v", got)
	}

	now = now.Add(indexEvery)
	publish()
	if len(channel.sent) != 1 {
		t.Fatal("an unchanged mirror was listed again")
	}

	channel.video(152)
	publish()
	now = now.Add(indexEvery)
	publish()
	if len(channel.sent) != 2 || !slices.Equal(channel.deleted, []int{151}) {
		t.Errorf("%d indexes, deleted %v", len(channel.sent), channel.deleted)
	}
}
