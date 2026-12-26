package subarchive

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/jellyfin"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/sign"
	"github.com/Aryan-mor/kino/internal/subtitles"
)

type fakeForum struct {
	mu        sync.Mutex
	elsewhere map[int]bool
	claims    []int
}

func (f *fakeForum) Claim(_ context.Context, file media.File) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims = append(f.claims, file.MessageID)
	return !f.elsewhere[file.MessageID], nil
}
func (f *fakeForum) Resign(context.Context, media.File, string) error   { return nil }
func (f *fakeForum) FillIMDb(context.Context, media.File, string) error { return nil }
func (f *fakeForum) ArchiveCaption(context.Context, media.File, string, []sign.Track) string {
	return ""
}

type fakeChannel struct {
	mu   sync.Mutex
	sent []int
}

func (c *fakeChannel) SendDocument(_ context.Context, _, _ string, _ []byte, replyTo int) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent = append(c.sent, replyTo)
	return 1000 + replyTo, nil
}
func (c *fakeChannel) Download(context.Context, int, int64, int64) ([]byte, error) {
	return nil, os.ErrNotExist
}

type fakeExtractor struct {
	mu   sync.Mutex
	urls []string
}

func (e *fakeExtractor) ExtractTracks(_ context.Context, url string, tracks []subtitles.ExtractTrack, dir string) error {
	e.mu.Lock()
	e.urls = append(e.urls, url)
	e.mu.Unlock()
	for _, tr := range tracks {
		data := cueText(3)
		if tr.Ext == "ass" {
			data = []byte("[Events]\nDialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,Hi\n")
		}
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(tr.Position)+"."+tr.Ext), data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

type noWindow struct{}

func (noWindow) BeginProbe(int) func() int { return func() int { return 1 } }

func sourceID(message int) string {
	id := "00000000000000000000000000000000" + strconv.Itoa(message)
	return id[len(id)-32:]
}

// laneRig is a library of probed films, each with one text track.
func laneRig(t *testing.T, films ...int) (*Worker, *fakeForum, *fakeChannel, *fakeExtractor) {
	t.Helper()
	ctx := context.Background()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cat.Close() })
	var items []map[string]any
	for _, id := range films {
		rel := "Movies/" + strconv.Itoa(id) + ".strm"
		if err := cat.Put(ctx, media.File{MessageID: id, DocID: int64(id), Size: 1 << 20, RelPath: rel, Date: time.Unix(1, 0)}); err != nil {
			t.Fatal(err)
		}
		if err := cat.MarkProbed(ctx, id, time.Unix(2, 0)); err != nil {
			t.Fatal(err)
		}
		items = append(items, map[string]any{"Id": sourceID(id), "Path": "/lib/" + rel, "Type": "Movie"})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"Id":"admin","Policy":{"IsAdministrator":true}}]`))
	})
	mux.HandleFunc("GET /Items", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"Items": items})
	})
	mux.HandleFunc("GET /Items/{id}/PlaybackInfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"MediaSources": []map[string]any{{
			"Id": r.PathValue("id"),
			"MediaStreams": []map[string]any{{
				"Type": "Subtitle", "Index": 2, "Codec": "subrip", "IsTextSubtitleStream": true, "SupportsExternalStream": true,
			}},
		}}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := jellyfin.New(srv.URL, "key")
	forum, channel, extractor := &fakeForum{elsewhere: map[int]bool{}}, &fakeChannel{}, &fakeExtractor{}
	return &Worker{
		Catalog: cat, Client: client, Prober: jellyfin.NewProber(client, cat, noWindow{}, log),
		Channel: channel, Extractor: extractor, SubtitlesRoot: t.TempDir(), Log: log, Forum: forum,
		// These bytes are no container, so nothing can be picked out of them.
		Open:      func(context.Context, media.File) io.ReaderAt { return bytes.NewReader(make([]byte, 1<<20)) },
		StreamURL: strconv.Itoa,
	}, forum, channel, extractor
}

// cached puts the track of a film in Jellyfin's cache, so it is done without any read.
func cached(t *testing.T, w *Worker, id int) {
	t.Helper()
	dir, err := w.folder(sourceID(id))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "2.srt"), cueText(3), 0o600); err != nil {
		t.Fatal(err)
	}
}

func step(t *testing.T, run func(context.Context) (bool, error), want bool) {
	t.Helper()
	did, err := run(context.Background())
	if err != nil || did != want {
		t.Fatalf("did = %v, err = %v, want did = %v", did, err, want)
	}
}

func TestAFilmThatNeedsAWholeReadDoesNotHoldUpTheOthers(t *testing.T) {
	w, _, channel, extractor := laneRig(t, 1, 2)
	cached(t, w, 1)
	step(t, w.RunWhole, false) // nothing is known to need a whole read yet

	step(t, w.RunOnce, true) // the newest film turns out to need one
	step(t, w.RunOnce, true) // the next film goes ahead
	if !slices.Equal(channel.sent, []int{1}) || len(extractor.urls) != 0 {
		t.Fatalf("archived %v, whole reads %v", channel.sent, extractor.urls)
	}
	step(t, w.RunOnce, false)

	step(t, w.RunWhole, true)
	if !slices.Equal(channel.sent, []int{1, 2}) || !slices.Equal(extractor.urls, []string{"2"}) {
		t.Fatalf("archived %v, whole reads %v", channel.sent, extractor.urls)
	}
	step(t, w.RunWhole, false)
	if left, err := w.Catalog.ExtractPending(context.Background(), maxTries); err != nil || len(left) != 0 {
		t.Fatalf("left %v, %v", left, err)
	}
}

func TestOneStepClaimsOneFilmStartingWithTheNewest(t *testing.T) {
	w, forum, _, _ := laneRig(t, 1, 2, 3)
	step(t, w.RunOnce, true)
	if !slices.Equal(forum.claims, []int{3}) {
		t.Fatalf("claimed %v", forum.claims)
	}
}

func TestAFilmClaimedElsewhereIsNotAskedAboutAgainAtOnce(t *testing.T) {
	w, forum, channel, _ := laneRig(t, 1, 2)
	cached(t, w, 1)
	forum.elsewhere[2] = true
	step(t, w.RunOnce, true)
	step(t, w.RunOnce, false)
	if !slices.Equal(forum.claims, []int{2}) || !slices.Equal(channel.sent, []int{1}) {
		t.Fatalf("claims %v, archived %v", forum.claims, channel.sent)
	}
	files := []media.File{{MessageID: 2}}
	if got := w.parked.ready(files, false, time.Now().Add(claimedElsewhere+time.Second)); len(got) != 1 {
		t.Fatal("the film never comes back")
	}
	// Waiting for somebody else is not a failed try.
	left, err := w.Catalog.ExtractPending(context.Background(), 1)
	if err != nil || len(left) != 1 {
		t.Fatalf("left %v, %v", left, err)
	}
}

// The service runs both lanes and the hourly check at the same time on one worker.
func TestLanesRunningTogetherDoEachFilmOnce(t *testing.T) {
	films := []int{1, 2, 3, 4, 5, 6, 7, 8}
	w, _, channel, extractor := laneRig(t, films...)
	for _, id := range films {
		if id%2 == 0 {
			cached(t, w, id)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	left := func() int {
		files, err := w.Catalog.ExtractPending(ctx, maxTries)
		if err != nil {
			t.Error(err)
			return 0
		}
		return len(files)
	}
	var jobs sync.WaitGroup
	for _, run := range []func(context.Context) (bool, error){w.RunOnce, w.RunWhole} {
		jobs.Go(func() {
			for left() > 0 {
				did, err := run(ctx)
				if err != nil {
					t.Error(err)
					return
				}
				if !did {
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
	jobs.Go(func() {
		for left() > 0 {
			if err := w.Verify(ctx); err != nil {
				t.Error(err)
				return
			}
		}
	})
	jobs.Wait()
	slices.Sort(channel.sent)
	if !slices.Equal(channel.sent, films) {
		t.Fatalf("archived %v", channel.sent)
	}
	if len(extractor.urls) != 4 {
		t.Fatalf("whole reads %v", extractor.urls)
	}
}
