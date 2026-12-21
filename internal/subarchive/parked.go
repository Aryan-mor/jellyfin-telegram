package subarchive

import (
	"sync"
	"time"

	"github.com/Aryan-mor/jellyfin-telegram/internal/media"
)

// claimedElsewhere is how long a file held by another installation is left alone. Every look at it
// costs a Telegram call and a Jellyfin call, and the claim may stand for two hours.
const claimedElsewhere = 15 * time.Minute

// parked remembers the files a lane should step over. It lives in memory: after a restart each file
// is looked at once more. The zero value is ready to use.
type parked struct {
	mu        sync.Mutex
	until     map[int]time.Time
	wholeRead map[int]bool
}

// ready returns the files one lane may work on now, in the same order.
func (p *parked) ready(files []media.File, whole bool, now time.Time) []media.File {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]media.File, 0, len(files))
	for _, f := range files {
		if p.wholeRead[f.MessageID] == whole && !now.Before(p.until[f.MessageID]) {
			out = append(out, f)
		}
	}
	return out
}

// wait keeps a file out of both lanes until the given time.
func (p *parked) wait(messageID int, until time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.until == nil {
		p.until = map[int]time.Time{}
	}
	p.until[messageID] = until
}

// whole moves a file to the lane that reads whole videos.
func (p *parked) whole(messageID int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.wholeRead == nil {
		p.wholeRead = map[int]bool{}
	}
	p.wholeRead[messageID] = true
}

// forget drops what is remembered about a finished file, so putting a lost cache back later starts
// in the quick lane again.
func (p *parked) forget(messageID int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.until, messageID)
	delete(p.wholeRead, messageID)
}
