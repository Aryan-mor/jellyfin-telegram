package mirror

import (
	"context"
	"fmt"
	"log/slog"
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

func TestAFileTheMirrorHasIsNotCopiedAgain(t *testing.T) {
	ctx := context.Background()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cat.Close()
	// Messages 1 and 3 are the same file, 2 is in the mirror without a record, as after a restore.
	for message, doc := range map[int]int64{1: 10, 2: 20, 3: 10} {
		f := media.File{MessageID: message, ChannelID: 9, DocID: doc, Size: 1, MIME: "video/mp4",
			FileName: "Heat.1995.mkv", RelPath: fmt.Sprintf("Movies/%d.strm", message), Date: time.Unix(1, 0)}
		if err := cat.Put(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := cat.AddMirror(ctx, 50, 7, "Films", []string{"movie"}); err != nil {
		t.Fatal(err)
	}
	channel := &fakeChannels{messages: map[int]media.Message{}, sent: map[int]mirrorindex.Index{}, t: t}
	channel.video(20)
	channel.video(30)
	channel.messages[21] = media.Message{ID: 21, Exists: true, Attachment: &media.Attachment{MessageID: 21, DocID: 31, Size: 10, ReplyTo: 20}}
	// Message 4 has its subtitle archive 5, and both are in the mirror without records.
	if err := cat.Put(ctx, media.File{MessageID: 4, ChannelID: 9, DocID: 30, Size: 1, MIME: "video/mp4",
		FileName: "Ran.1985.mkv", RelPath: "Movies/4.strm", Date: time.Unix(1, 0)}); err != nil {
		t.Fatal(err)
	}
	if err := cat.PutAttachment(ctx, media.Attachment{MessageID: 5, DocID: 31, Size: 10, FileName: "jftg-subs-fa-30.zip", ReplyTo: 4}); err != nil {
		t.Fatal(err)
	}
	key, err := sign.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var copied []int
	s := &Service{Cat: cat, Log: slog.New(slog.DiscardHandler), Indexes: &Indexes{Channels: channel, Key: key},
		Copy: func(_ context.Context, message int, _ int64, _ int) (int, error) {
			copied = append(copied, message)
			return 100 + message, nil
		}}

	for range 3 {
		if err := s.Pass(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if !slices.Equal(copied, []int{1}) {
		t.Errorf("copied %v", copied)
	}
	if left, err := cat.Unmirrored(ctx, 1); err != nil || len(left) != 0 {
		t.Errorf("left %v, %v", left, err)
	}
}
