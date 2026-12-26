package subarchive

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/jellyfin"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/subtitles"
)

// keptChannel returns the documents that were sent to it.
type keptChannel struct{ docs map[int][]byte }

func (c *keptChannel) SendDocument(_ context.Context, _, _ string, data []byte, _ int) (int, error) {
	id := 1000 + len(c.docs)
	c.docs[id] = data
	return id, nil
}

func (c *keptChannel) Download(_ context.Context, id int, _, _ int64) ([]byte, error) {
	data, ok := c.docs[id]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

type fakeProbes map[int]subtitles.Inspection

func (p fakeProbes) Probe(f media.File) (subtitles.Inspection, bool) {
	info, ok := p[f.MessageID]
	return info, ok
}

func TestWithoutJellyfinTheTextTracksAreArchivedOnce(t *testing.T) {
	ctx := context.Background()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cat.Close()
	const film, silent, unmeasured = 1, 2, 3
	for _, id := range []int{film, silent, unmeasured} {
		f := media.File{MessageID: id, DocID: int64(100 + id), Size: 1 << 20, RelPath: "Movies/" + strconv.Itoa(id) + ".strm", Date: time.Unix(1, 0)}
		if err := cat.Put(ctx, f); err != nil {
			t.Fatal(err)
		}
		if err := cat.MarkProbed(ctx, id, time.Unix(2, 0)); err != nil {
			t.Fatal(err)
		}
	}
	probes := fakeProbes{
		film: {Tracks: []subtitles.Track{
			{Kind: "audio", Index: 1, Codec: "aac"},
			{Kind: "subtitle", Index: 2, Codec: "subrip", Language: "en"},
			{Kind: "subtitle", Index: 3, Codec: "hdmv_pgs_subtitle", Language: "en"},
			{Kind: "subtitle", Index: 4, Codec: "ass", Language: "fa"},
		}},
		silent: {Tracks: []subtitles.Track{{Kind: "audio", Index: 1, Codec: "aac"}}},
	}
	channel, extractor := &keptChannel{docs: map[int][]byte{}}, &fakeExtractor{}
	start := func() *Worker {
		return &Worker{
			Catalog: cat, Probes: probes, Channel: channel, Extractor: extractor, StreamURL: strconv.Itoa,
			Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		}
	}
	drain := func(w *Worker) {
		t.Helper()
		for _, run := range []func(context.Context) (bool, error){w.RunOnce, w.RunWhole} {
			for {
				did, err := run(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if !did {
					break
				}
			}
		}
		if err := w.Verify(ctx); err != nil {
			t.Fatal(err)
		}
	}
	drain(start())
	drain(start()) // the program starts again

	if len(channel.docs) != 1 || len(extractor.urls) != 1 {
		t.Fatalf("%d archives after %d reads", len(channel.docs), len(extractor.urls))
	}
	entries, err := Read(channel.docs[1000])
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Position != 2 || entries[0].Ext != "srt" || entries[1].Position != 4 || entries[1].Ext != "ass" {
		t.Fatalf("archive holds %+v", entries)
	}
	for id, want := range map[int]string{film: media.ExtractDone, silent: media.ExtractNone, unmeasured: ""} {
		f, err := cat.Get(ctx, id)
		if err != nil || f.ExtractState != want {
			t.Errorf("file %d is %q, %v", id, f.ExtractState, err)
		}
	}
	// A catalog from a backup says the file was measured, but its tracks are not there.
	if left, err := cat.Unprobed(ctx); err != nil || len(left) != 1 || left[0].MessageID != unmeasured {
		t.Errorf("to be measured again: %+v, %v", left, err)
	}

	// A lost catalog entry is filled from the archive, not from the video.
	if err := cat.PutAttachment(ctx, media.Attachment{MessageID: 1000, DocID: 9, FileName: Name(film, 101), ReplyTo: film}); err != nil {
		t.Fatal(err)
	}
	if err := cat.SetExtractState(ctx, film, ""); err != nil {
		t.Fatal(err)
	}
	drain(start())
	if len(channel.docs) != 1 || len(extractor.urls) != 1 {
		t.Errorf("%d archives after %d reads", len(channel.docs), len(extractor.urls))
	}

	// An archive without a track that is wanted here is replaced.
	info := probes[film]
	info.Tracks = append(info.Tracks, subtitles.Track{Kind: "subtitle", Index: 5, Codec: "subrip"})
	probes[film] = info
	if err := cat.SetExtractState(ctx, film, ""); err != nil {
		t.Fatal(err)
	}
	drain(start())
	if len(channel.docs) != 2 || len(extractor.urls) != 2 {
		t.Errorf("%d archives after %d reads", len(channel.docs), len(extractor.urls))
	}

	// The next time the new one is found, not the one it replaced.
	if err := cat.PutAttachment(ctx, media.Attachment{MessageID: 1001, DocID: 10, FileName: Name(film, 101), ReplyTo: film}); err != nil {
		t.Fatal(err)
	}
	if err := cat.SetExtractState(ctx, film, ""); err != nil {
		t.Fatal(err)
	}
	drain(start())
	if len(channel.docs) != 2 || len(extractor.urls) != 2 {
		t.Errorf("%d archives after %d reads", len(channel.docs), len(extractor.urls))
	}
}

func TestAnArchiveWithUntimedStyledTracksIsMadeAgain(t *testing.T) {
	info := jellyfin.SubtitleInfo{Extractable: []jellyfin.SubtitleStream{{Position: 2, Codec: "ass"}}}
	for text, want := range map[string]bool{
		"[Events]\n0,0,Default,,0,0,0,,Hi\n":                                  false,
		"[Events]\nDialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,Hi\n":    true,
		"[Script Info]\n\n[Events]\nFormat: Layer, Start, End, Style, Text\n": true,
		string(placeholder("ass")):                                            true,
	} {
		if got := covers([]Entry{{Position: 2, Ext: "ass", Data: []byte(text)}}, info); got != want {
			t.Errorf("covers(%q) = %v", text, got)
		}
	}
}
