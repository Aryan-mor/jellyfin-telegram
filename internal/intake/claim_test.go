package intake

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Aryan-mor/jellyfin-telegram/internal/media"
	"github.com/Aryan-mor/jellyfin-telegram/internal/sign"
)

// waitingPost publishes one film whose subtitles are still to do.
func waitingPost(t *testing.T, w *world, svc *Service) media.File {
	t.Helper()
	w.put(film(10, 1000, "The Matrix (1999).mkv", ""))
	svc.Subtitles = true
	passes(t, 4, svc)
	all := posts(w)
	if len(all) != 1 {
		t.Fatalf("signed posts = %d", len(all))
	}
	return *all[0].File
}

func claimTTL(t *testing.T, w *world, id int) int {
	t.Helper()
	h, _ := sign.SplitHeader(caption(w, id))
	if h.Claim == nil {
		t.Fatalf("no claim on the post: %q", caption(w, id))
	}
	return h.Claim.TTL
}

// Real case: 372 films kept a lapsed claim of this installation. Writing the same claim again
// changed nothing, so it never became live and the films were never done.
func TestALapsedClaimIsRenewedAndWonInOneCall(t *testing.T) {
	ctx := context.Background()
	w := newWorld()
	svc := newInstall(t, w, 11, newKey(t))
	file := waitingPost(t, w, svc)

	last := 0
	for round := range 3 {
		won, err := svc.Claim(ctx, file)
		if err != nil || !won {
			t.Fatalf("round %d: won=%v err=%v", round, won, err)
		}
		ttl := claimTTL(t, w, file.MessageID)
		if ttl == last {
			t.Fatalf("round %d wrote the same claim again, ttl %d", round, ttl)
		}
		last = ttl
		w.advance(claimFor + time.Hour)
	}
}

func TestAClaimHeldElsewhereIsLeftAlone(t *testing.T) {
	ctx := context.Background()
	w := newWorld()
	a := newInstall(t, w, 11, newKey(t))
	b := newInstall(t, w, 22, newKey(t))
	file := waitingPost(t, w, a)
	if won, err := a.Claim(ctx, file); err != nil || !won {
		t.Fatalf("claim: %v %v", won, err)
	}
	before := w.edits
	if won, err := b.Claim(ctx, file); err != nil || won {
		t.Fatalf("another installation took a claimed file: %v %v", won, err)
	}
	if w.edits != before {
		t.Fatalf("the loser edited the post %d times", w.edits-before)
	}
}

// overwritten lets another installation write its claim right after ours, as when both edit at once.
type overwritten struct {
	Telegram
	after func()
}

func (o *overwritten) EditCaption(ctx context.Context, bot int64, id int, caption string) error {
	err := o.Telegram.EditCaption(ctx, bot, id, caption)
	if o.after != nil {
		after := o.after
		o.after = nil
		after()
	}
	return err
}

func TestTheLastOfTwoClaimsWins(t *testing.T) {
	ctx := context.Background()
	w := newWorld()
	key, rival := newKey(t), newKey(t)
	svc := newInstall(t, w, 11, key)
	file := waitingPost(t, w, svc)
	svc.TG = &overwritten{Telegram: svc.TG, after: func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		m := w.msgs[file.MessageID]
		h, body := sign.SplitHeader(m.File.Caption)
		m.File.Caption = sign.WithHeader(h.Status, "", rival.SignClaim("subs", file.MessageID, 7200), body)
		w.msgs[file.MessageID] = m
	}}
	if won, err := svc.Claim(ctx, file); err != nil || won {
		t.Fatalf("a claim that was overwritten still won: %v %v", won, err)
	}
}

func TestClaimStopsWaitingWhenWorkIsCancelled(t *testing.T) {
	w := newWorld()
	svc := newInstall(t, w, 11, newKey(t))
	file := waitingPost(t, w, svc)
	svc.Settle = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	svc.TG = &overwritten{Telegram: svc.TG, after: cancel}
	if won, err := svc.Claim(ctx, file); won || !errors.Is(err, context.Canceled) {
		t.Fatalf("won=%v err=%v", won, err)
	}
}
