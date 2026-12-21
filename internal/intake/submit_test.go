package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Aryan-mor/jellyfin-telegram/internal/naming"
	"github.com/Aryan-mor/jellyfin-telegram/internal/sign"
)

const (
	matrixCaption = "The Matrix (1999)\nhttps://www.themoviedb.org/movie/603"
	heatCaption   = "Heat (1995)\nhttps://www.themoviedb.org/movie/949"
)

// byHand posts a document the way a bot posts what a person sent to it.
func byHand(w *world, id int, doc int64, name, caption string) func(context.Context) (int, error) {
	return func(context.Context) (int, error) {
		w.put(film(id, doc, name, RawCaption(caption)))
		return id, nil
	}
}

func TestAFileSentByHandIsSignedInItsOwnPost(t *testing.T) {
	w := newWorld()
	w.put(film(1, 77, "wrong.name.480p.mkv", "")) // the same document already waits in the queue
	svc := newInstall(t, w, 11, newKey(t))
	svc.Sizes = onlySizes(t, "1080")
	ctx := context.Background()
	if err := svc.Cat.KeepDoc(ctx, 77); err != nil {
		t.Fatal(err)
	}
	post := byHand(w, 40, 77, "wrong.name.480p.mkv", matrixCaption)
	got, err := svc.Submit(ctx, 77, matrixCaption, func(ctx context.Context) (int, error) {
		id, err := post(ctx)
		// The queue runs at the same moment and has to keep its hands off.
		passes(t, 2, svc)
		return id, err
	})
	if err != nil {
		t.Fatal(err)
	}
	meta, ok := sign.ParseCaption(got.Caption)
	if got.MessageID != 40 || !ok || meta.TMDB != 603 || !strings.Contains(got.Caption, "The Matrix (1999)") {
		t.Fatalf("signed %+v", got)
	}
	if caption(w, 40) != got.Caption {
		t.Errorf("the channel holds %q", caption(w, 40))
	}
	passes(t, 3, svc)
	if n := len(posts(w)); n != 1 {
		t.Errorf("%d signed posts, want 1", n)
	}
	if id, err := svc.Cat.PostOf(ctx, 77); err != nil || id != 40 {
		t.Errorf("post of the document is %d, %v", id, err)
	}
}

func TestAFailedSigningIsFinishedByTheQueue(t *testing.T) {
	w := newWorld()
	svc := newInstall(t, w, 11, newKey(t))
	svc.Sizes = onlySizes(t, "1080")
	ctx := context.Background()
	if err := svc.Cat.KeepDoc(ctx, 77); err != nil {
		t.Fatal(err)
	}
	bots := svc.Bots
	svc.Bots = nil // nobody can edit
	if _, err := svc.Submit(ctx, 77, matrixCaption, byHand(w, 40, 77, "a.480p.mkv", matrixCaption)); err == nil {
		t.Fatal("no error")
	}
	svc.Bots = bots
	passes(t, 3, svc)
	if got := posts(w); len(got) != 1 {
		t.Fatalf("%d signed posts, want 1", len(got))
	}
}

func TestRetitleMovesAPostToAnotherTitle(t *testing.T) {
	w := newWorld()
	svc := newInstall(t, w, 11, newKey(t))
	ctx := context.Background()
	if _, err := svc.Submit(ctx, 77, matrixCaption, byHand(w, 40, 77, "a.mkv", matrixCaption)); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Retitle(ctx, 40, heatCaption)
	if err != nil {
		t.Fatal(err)
	}
	if p := naming.Parse(got.FileName, got.Caption); p.TMDBID != 949 || p.Title != "Heat" {
		t.Errorf("read back %+v", p)
	}
	if ok, err := svc.Check.Allow(ctx, got); err != nil || !ok {
		t.Errorf("the new caption does not verify: %v %v", ok, err)
	}
	if _, err := svc.Retitle(ctx, 999, heatCaption); !errors.Is(err, ErrGone) {
		t.Errorf("a missing post gives %v", err)
	}
}
