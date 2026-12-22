package newsfeed

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Turn shares one resolver between news channels and the private inbox.
// An inbox request waits for the news link that is already opening, then runs
// before news opens the next link.
type Turn struct {
	mu    sync.Mutex
	inbox atomic.Int32
}

// InboxWanted reports that a person is waiting for a link they sent to a bot.
func (t *Turn) InboxWanted() bool {
	return t != nil && t.inbox.Load() > 0
}

// Ask marks that an inbox link is queued. News yields before that job takes the turn.
func (t *Turn) Ask() {
	if t != nil {
		t.inbox.Add(1)
	}
}

// Release drops one Ask. A missing Ask is left alone.
func (t *Turn) Release() {
	if t == nil {
		return
	}
	for {
		n := t.inbox.Load()
		if n <= 0 {
			return
		}
		if t.inbox.CompareAndSwap(n, n-1) {
			return
		}
	}
}

// News takes the turn for one news link. ok is false when an inbox request is waiting.
func (t *Turn) News(ctx context.Context) (unlock func(), ok bool) {
	if t == nil {
		return func() {}, true
	}
	if t.inbox.Load() > 0 {
		return nil, false
	}
	t.mu.Lock()
	if t.inbox.Load() > 0 {
		t.mu.Unlock()
		return nil, false
	}
	return t.mu.Unlock, true
}

// Hold waits until the current news or inbox job finishes, then takes the turn.
// FinishStart uses it so a link that already opened can still forward its files.
func (t *Turn) Hold(ctx context.Context) (unlock func(), err error) {
	if t == nil {
		return func() {}, nil
	}
	for {
		if t.mu.TryLock() {
			return t.mu.Unlock, nil
		}
		timer := time.NewTimer(200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// Inbox takes the turn for a person's request. News links that have not started wait.
func (t *Turn) Inbox(ctx context.Context) (unlock func(), err error) {
	if t == nil {
		return func() {}, nil
	}
	t.inbox.Add(1)
	for {
		if t.mu.TryLock() {
			return func() {
				t.mu.Unlock()
				t.inbox.Add(-1)
			}, nil
		}
		timer := time.NewTimer(200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			t.inbox.Add(-1)
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}
