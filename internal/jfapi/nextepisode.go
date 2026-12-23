package jfapi

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/Aryan-mor/kino/internal/media"
)

const (
	// warmPercent is how far into an episode the next one is made ready.
	warmPercent = 80
	warmTimeout = 10 * time.Minute
)

// warmed remembers the last file made ready for each user, because players report every few seconds.
type warmed struct {
	mu   sync.Mutex
	last map[string]int64
}

func (w *warmed) isNew(userID string, docID int64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.last[userID] == docID {
		return false
	}
	w.last[userID] = docID
	return true
}

// following is the episode a player goes on with after n. Specials are outside that order.
func (n *node) following() *node {
	series := n.series()
	if n.Kind != kindEpisode || n.Season == 0 || series == nil {
		return nil
	}
	episodes := series.leaves()
	i := slices.Index(episodes, n) + 1
	if i == 0 || i >= len(episodes) || episodes[i].Season == 0 {
		return nil
	}
	return episodes[i]
}

// likeVersion is the file of n with the picture height of the one that plays, or else the best one.
func (n *node) likeVersion(playing version) media.File {
	for _, v := range n.Files {
		if v.File.Height == playing.File.Height {
			return v.File
		}
	}
	return n.Files[0].File
}

// warmNext reads the start of the next episode ahead, near the end of the one that plays.
func (s *Server) warmNext(ctx context.Context, userID string, n *node, sourceID string, position, total int64) {
	if total <= 0 || position*100/total < warmPercent {
		return
	}
	next := n.following()
	if next == nil {
		return
	}
	playing, _ := n.version(sourceID)
	file := next.likeVersion(playing)
	if !s.warmed.isNew(userID, file.DocID) {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), warmTimeout)
		defer cancel()
		if err := s.opts.Streams.Warm(ctx, file); err != nil {
			s.log.Debug("cannot read the next episode ahead", "message", file.MessageID, "err", err)
		}
	}()
}
