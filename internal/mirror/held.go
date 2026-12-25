package mirror

import (
	"context"

	"github.com/Aryan-mor/kino/internal/catalog"
)

// heldOverlap is how far before the last recorded copy the mirror is read again, because copies
// that run together do not finish in order.
const heldOverlap = 200

// holdings is what a mirror already has: document id to the message in the mirror. The record of
// copies can be behind the channel, as after a restored backup, so the channel is read once from
// the last copy on record. Only the mirror loop uses it, between the copies of one pass.
func (s *Service) holdings(ctx context.Context, m catalog.Mirror) (map[int64]int, error) {
	if held, ok := s.held[m.ChannelID]; ok {
		return held, nil
	}
	held := map[int64]int{}
	if s.Indexes != nil {
		last, err := s.Cat.LastMirrored(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		found, err := s.Indexes.read(ctx, m.ChannelID, max(1, last-heldOverlap))
		if err != nil {
			return nil, err
		}
		for _, e := range found.Entries {
			held[e.Doc] = e.Message
		}
	}
	if s.held == nil {
		s.held = map[int64]map[int64]int{}
	}
	s.held[m.ChannelID] = held
	return held, nil
}

// adopt records a message as copied when the mirror already has its file, and reports that it did.
func (s *Service) adopt(ctx context.Context, mirrorID int64, held map[int64]int, messageID int, docID int64) (bool, error) {
	dest, ok := held[docID]
	if !ok || docID == 0 {
		return false, nil
	}
	return true, s.Cat.MarkSent(ctx, mirrorID, messageID, dest)
}
