package intake

import (
	"context"
	"testing"
	"time"

	"github.com/Aryan-mor/jellyfin-telegram/internal/indexqual"
)

func onlySizes(t *testing.T, raw string) func() indexqual.Set {
	t.Helper()
	set, err := indexqual.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return func() indexqual.Set { return set }
}

func inboxState(t *testing.T, s *Service, id int) string {
	t.Helper()
	state, _, err := s.Cat.InboxState(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func TestExpiredClaimsAreRenewedSoTheQueueMovesOn(t *testing.T) {
	w := newWorld()
	w.next = 500
	const files = 2*maxPerPass + 2
	for id := 1; id <= files; id++ {
		w.put(film(id, int64(1000+id), "The Matrix (1999).mkv", ""))
	}
	svc := newInstall(t, w, 11, newKey(t))
	// The program stops twice right after it claimed files, for longer than a claim lasts.
	for range 2 {
		passes(t, 1, svc)
		w.advance(claimFor + time.Hour)
	}
	for range 2 * files {
		passes(t, 1, svc)
		w.advance(time.Minute)
	}
	if got := len(posts(w)); got != files {
		t.Fatalf("published %d of %d files", got, files)
	}
}

func TestUnwantedSizesAreNotPostedAgain(t *testing.T) {
	w := newWorld()
	w.put(film(1, 1001, "The Matrix (1999) 720p.mkv", ""))
	w.put(film(2, 1002, "The Matrix (1999) 1080p.mkv", ""))
	svc := newInstall(t, w, 11, newKey(t))
	svc.Sizes = onlySizes(t, "1080")
	passes(t, 3, svc)
	if got := inboxState(t, svc, 1); got != stateSkipped {
		t.Fatalf("the 720p file is %q", got)
	}
	if got := caption(w, 1); got != "" {
		t.Fatalf("the caption of a skipped file changed to %q", got)
	}
	if got := inboxState(t, svc, 2); got != "ready" {
		t.Fatalf("the 1080p file is %q", got)
	}
}

func TestAnOldQueueIsSiftedAndOpensAgainWhenTheSizesChange(t *testing.T) {
	w := newWorld()
	for id := 1; id <= 40; id++ {
		w.put(film(id, int64(1000+id), "The Matrix (1999) 720p.mkv", ""))
	}
	svc := newInstall(t, w, 11, newKey(t))
	ctx := context.Background()
	for id := 1; id <= 40; id++ {
		if err := svc.Cat.SetInbox(ctx, id, "open", 0, int64(1000+id)); err != nil {
			t.Fatal(err)
		}
	}
	svc.Sizes = onlySizes(t, "1080")
	passes(t, 1, svc)
	if open, err := svc.Cat.OpenInbox(ctx); err != nil || len(open) != 0 {
		t.Fatalf("%d files are still open, err %v", len(open), err)
	}
	if w.edits != 0 {
		t.Fatalf("sifting edited %d captions", w.edits)
	}
	svc.Sizes = onlySizes(t, "720,1080")
	passes(t, 2, svc)
	if got := len(posts(w)); got == 0 {
		t.Fatal("no file was published after 720p was allowed")
	}
}
