package botinbox

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/intake"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/naming"
)

// fakeChannel is a plain channel that also stands in for the shared library.
type fakeChannel struct {
	files                    map[int]media.File
	posted, edited, retitled int
	submitted                int
	video                    media.File
}

func (c *fakeChannel) PostPrivate(_ context.Context, _ int64, _ int, caption string) (int, error) {
	c.posted++
	f := c.video
	f.MessageID, f.Caption = 50+c.posted, caption
	c.files[f.MessageID] = f
	return f.MessageID, nil
}

func (c *fakeChannel) EditCaption(_ context.Context, _ int64, id int, caption string) error {
	c.edited++
	f := c.files[id]
	f.Caption = caption
	c.files[id] = f
	return nil
}

func (c *fakeChannel) Messages(_ context.Context, ids []int) ([]media.Message, error) {
	f, ok := c.files[ids[0]]
	if !ok {
		return []media.Message{{ID: ids[0]}}, nil
	}
	return []media.Message{{ID: ids[0], Exists: true, File: &f}}, nil
}

type fakeSigner struct{ c *fakeChannel }

func (s fakeSigner) Submit(ctx context.Context, _ int64, caption string, post func(context.Context) (int, error)) (media.File, error) {
	s.c.submitted++
	id, err := post(ctx)
	f := s.c.files[id]
	f.Caption = caption
	return f, err
}

func (s fakeSigner) Retitle(_ context.Context, id int, caption string) (media.File, error) {
	f, ok := s.c.files[id]
	if !ok {
		return f, intake.ErrGone
	}
	s.c.retitled++
	f.Caption = caption
	return f, nil
}

// shelf is a library that stores what it is given.
type shelf struct{ cat *catalog.Catalog }

func (s shelf) Add(ctx context.Context, f media.File) (media.File, error) {
	if title := naming.HomeTitle(f.Caption); title != "" {
		f.RelPath = "Home/" + title + ".strm"
	} else {
		f.RelPath = f.Caption
	}
	return f, s.cat.Put(ctx, f)
}

func newPublisher(t *testing.T, signed bool) (*Publisher, *fakeChannel, *int) {
	t.Helper()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cat.Close() })
	c := &fakeChannel{files: map[int]media.File{}, video: media.File{DocID: 9, FileName: "a.480p.mkv"}}
	woke := 0
	return &Publisher{
		Catalog: cat, Channel: c, Indexer: shelf{cat},
		Signer: func() Signer {
			if signed {
				return fakeSigner{c}
			}
			return nil
		},
		Added: func(context.Context) { woke++ },
	}, c, &woke
}

func TestPublishPostsOnceThenCorrects(t *testing.T) {
	for _, signed := range []bool{true, false} {
		p, c, woke := newPublisher(t, signed)
		ctx := t.Context()
		it := Item{BotID: botID, MessageID: 1, Video: c.video, Title: "Heat", Year: 1995, Ref: naming.Ref{TMDB: 949, Movie: true}}
		first, already, err := p.Publish(ctx, it)
		if err != nil || already || c.posted != 1 || *woke != 1 {
			t.Fatalf("signed %v: %+v already %v posted %d woke %d err %v", signed, first, already, c.posted, *woke, err)
		}
		if _, already, err = p.Publish(ctx, it); err != nil || !already || c.posted != 1 {
			t.Errorf("signed %v: the same title again: already %v posted %d err %v", signed, already, c.posted, err)
		}
		it.Title, it.Year, it.Ref.TMDB = "The Matrix", 1999, 603
		fixed, already, err := p.Publish(ctx, it)
		if err != nil || already || fixed.MessageID != first.MessageID || c.posted != 1 {
			t.Errorf("signed %v: corrected %+v already %v posted %d err %v", signed, fixed, already, c.posted, err)
		}
		if got := naming.Parse(fixed.FileName, fixed.Caption); got.TMDBID != 603 || got.Label != "480p" {
			t.Errorf("signed %v: read back %+v", signed, got)
		}
		delete(c.files, first.MessageID)
		it.Title, it.Year, it.Ref.TMDB = "Heat", 1995, 949
		if _, _, err := p.Publish(ctx, it); err != nil || c.posted != 2 {
			t.Errorf("signed %v: a deleted post was not made again: posted %d err %v", signed, c.posted, err)
		}
	}
}

func TestPublishHomeVideo(t *testing.T) {
	for _, signed := range []bool{true, false} {
		p, c, woke := newPublisher(t, signed)
		ctx := t.Context()
		it := Item{BotID: botID, MessageID: 1, Video: c.video, Title: "Summer Trip", Home: true}
		first, already, err := p.Publish(ctx, it)
		if err != nil || already || c.posted != 1 || c.submitted != 0 || *woke != 1 {
			t.Fatalf("signed %v: %+v already %v posted %d submitted %d woke %d err %v", signed, first, already, c.posted, c.submitted, *woke, err)
		}
		if naming.HomeTitle(first.Caption) != "Summer Trip" || first.RelPath != "Home/Summer Trip.strm" {
			t.Errorf("signed %v: got caption %q path %q", signed, first.Caption, first.RelPath)
		}
		if _, already, err = p.Publish(ctx, it); err != nil || !already || c.posted != 1 {
			t.Errorf("signed %v: repeat home video: already %v posted %d err %v", signed, already, c.posted, err)
		}
	}
}
