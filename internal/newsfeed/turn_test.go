package newsfeed

import (
	"context"
	"testing"
	"time"
)

func TestInboxTurnBlocksTheNextNewsLink(t *testing.T) {
	turn := &Turn{}
	unlock, err := turn.Inbox(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !turn.InboxWanted() {
		t.Fatal("inbox was not marked waiting")
	}
	if _, ok := turn.News(context.Background()); ok {
		t.Fatal("news took the turn while inbox was waiting")
	}
	unlock()
	if turn.InboxWanted() {
		t.Fatal("inbox still marked waiting")
	}
	newsUnlock, ok := turn.News(context.Background())
	if !ok {
		t.Fatal("news could not take the turn after inbox finished")
	}
	newsUnlock()
}

func TestQueuedInboxAskBlocksNewsBeforeTheTurn(t *testing.T) {
	turn := &Turn{}
	turn.Ask()
	if _, ok := turn.News(context.Background()); ok {
		t.Fatal("news took the turn while an inbox link was queued")
	}
	turn.Release()
	unlock, ok := turn.News(context.Background())
	if !ok {
		t.Fatal("news could not take the turn after the queued ask ended")
	}
	unlock()
}

func TestInboxWaitsForTheNewsLinkAlreadyOpen(t *testing.T) {
	turn := &Turn{}
	newsUnlock, ok := turn.News(context.Background())
	if !ok {
		t.Fatal("news turn")
	}
	done := make(chan struct{})
	go func() {
		unlock, err := turn.Inbox(context.Background())
		if err != nil {
			t.Errorf("inbox: %v", err)
			close(done)
			return
		}
		unlock()
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("inbox ran while news still held the turn")
	default:
	}
	newsUnlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("inbox did not run after news finished")
	}
}
