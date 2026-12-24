package tgsetup

import (
	"sync"
	"time"
)

// NewBotPause is the rest between two new bots.
const NewBotPause = 20 * time.Second

// MessageGap is the shortest time between two messages, or button presses, to @BotFather from one
// account. Telegram publishes no limit for that chat, so this stays at no more than 20 a minute.
// Tests set it to zero.
var MessageGap = 3 * time.Second

// pacer hands out the moments at which an account may write to @BotFather. It outlives a single
// chat, because every step of a setup opens its own.
type pacer struct {
	mu   sync.Mutex
	next map[int64]time.Time
}

var fatherPace = pacer{next: map[int64]time.Time{}}

// reserve books the next free moment of an account and returns how long to wait for it.
func (p *pacer) reserve(account int64, gap time.Duration) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	at := p.next[account]
	if at.Before(now) {
		at = now
	}
	p.next[account] = at.Add(gap)
	return at.Sub(now)
}
