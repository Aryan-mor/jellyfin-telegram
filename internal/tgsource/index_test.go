package tgsource

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/mirrorindex"
	"github.com/Aryan-mor/kino/internal/sign"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const indexID = 1000

// mirrorTG is a source that posted an index of itself.
type mirrorTG struct {
	*fakeTG
	data    []byte
	caption string
	down    error
	asked   [][]int
	history []int // cursors history was read from
}

func (f *mirrorTG) History(ctx context.Context, ref tguser.SourceRef, offset, limit int) (tguser.Page, error) {
	if limit > 1 {
		f.history = append(f.history, offset)
	}
	return f.fakeTG.History(ctx, ref, offset, limit)
}

func (f *mirrorTG) Newest(context.Context, tguser.SourceRef, string) (tguser.Post, bool, error) {
	return tguser.Post{ID: indexID, Name: mirrorindex.Name, Caption: f.caption}, f.data != nil, f.down
}

func (f *mirrorTG) DownloadMessage(context.Context, tguser.SourceRef, int, int64) (string, []byte, error) {
	return mirrorindex.Name, f.data, nil
}

func (f *mirrorTG) Posts(_ context.Context, _ tguser.SourceRef, ids []int) (tguser.Page, error) {
	f.asked = append(f.asked, ids)
	var out tguser.Page
	for _, p := range f.posts {
		if slices.Contains(ids, p.ID) {
			out.Posts, out.IDs = append(out.Posts, p), append(out.IDs, p.ID)
		}
	}
	slices.SortFunc(out.Posts, func(a, b tguser.Post) int { return b.ID - a.ID })
	return out, nil
}

// indexed is a channel of 250 movies whose index lists ids up to top.
func indexed(t *testing.T, top int, change func(*mirrorindex.Entry)) (*mirrorTG, *Service) {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tg := &mirrorTG{fakeTG: &fakeTG{free: true}}
	var entries []mirrorindex.Entry
	for id := 1; id <= 250; id++ {
		p := movie(id, now)
		tg.posts = append(tg.posts, p)
		if id <= top {
			entry := mirrorindex.Entry{Message: id, Doc: p.DocID, Size: p.Size}
			if change != nil {
				change(&entry)
			}
			entries = append(entries, entry)
		}
	}
	key, err := sign.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// The fake channel of newService has the id 500.
	tg.data, tg.caption, err = mirrorindex.Seal(key, 500, mirrorindex.New(top, entries))
	if err != nil {
		t.Fatal(err)
	}
	s, _ := newService(t, tg.fakeTG, now)
	s.TG = tg
	enable(t, s, func(set *Settings) { set.MaxPerDay = 0 })
	return tg, s
}

func TestAnIndexedChannelIsAskedForItsFilesAndStillGivesAllOfThem(t *testing.T) {
	tg, s := indexed(t, 200, nil)

	drain(t, s)

	if got := len(tg.all()); got != 250 {
		t.Errorf("copied %d of 250", got)
	}
	// Reads from the top look for new posts. No older page may come from the history.
	if slices.ContainsFunc(tg.history, func(cursor int) bool { return cursor != 0 }) {
		t.Errorf("history read from %v", tg.history)
	}
}

func TestADeletedPostDoesNotEndTheWalk(t *testing.T) {
	tg, s := indexed(t, 250, nil)
	tg.posts = slices.DeleteFunc(tg.posts, func(p tguser.Post) bool { return p.ID > 40 && p.ID <= 160 })

	drain(t, s)

	if got := len(tg.all()); got != 130 {
		t.Errorf("copied %d of 130", got)
	}
}

func TestAnIndexThatDoesNotMatchTheChannelIsDropped(t *testing.T) {
	tg, s := indexed(t, 250, func(e *mirrorindex.Entry) { e.Doc++ })

	drain(t, s)

	if got := len(tg.all()); got != 250 {
		t.Errorf("copied %d of 250", got)
	}
	if len(tg.asked) != 1 || len(tg.history) < 3 {
		t.Errorf("asked %d times, history from %v", len(tg.asked), tg.history)
	}
}

func TestAnIndexOfAnotherChannelIsIgnored(t *testing.T) {
	tg, s := indexed(t, 250, nil)
	tg.caption = "#kinoindex"

	drain(t, s)

	if len(tg.asked) != 0 || len(tg.all()) != 250 {
		t.Errorf("asked %d times, copied %d", len(tg.asked), len(tg.all()))
	}
}

func TestFilesAlreadyCopiedAreNotAskedFor(t *testing.T) {
	tg, s := indexed(t, 250, nil)
	for _, p := range tg.posts[:120] {
		if err := s.Cat.MarkCopied(context.Background(), s.now(), p.DocID, 1, p.ID, p.Name, p.Size, "copied", ""); err != nil {
			t.Fatal(err)
		}
	}

	drain(t, s)

	for _, ids := range tg.asked {
		if slices.Min(ids) <= 120 {
			t.Errorf("asked for %d, which was copied", slices.Min(ids))
		}
	}
	if got := len(tg.all()); got != 130 {
		t.Errorf("copied %d of 130", got)
	}
}

func TestATemporaryErrorDoesNotGiveUpOnTheIndex(t *testing.T) {
	tg, s := indexed(t, 250, nil)
	tg.down = errors.New("flood")
	s.Pass(context.Background())
	s.Pass(context.Background())
	tg.down = nil

	drain(t, s)

	if len(tg.asked) == 0 || len(tg.all()) != 250 {
		t.Errorf("asked %d times, copied %d", len(tg.asked), len(tg.all()))
	}
}
