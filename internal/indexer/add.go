package indexer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Aryan-mor/jellyfin-telegram/internal/catalog"
	"github.com/Aryan-mor/jellyfin-telegram/internal/media"
)

// Add puts one post in the library at once, without waiting for the scan. A post that was there
// under another title moves to the new one, and everything learned about the old title is dropped.
func (x *Indexer) Add(ctx context.Context, f media.File) (media.File, error) {
	old, err := x.cat.Get(ctx, f.MessageID)
	if err != nil && !errors.Is(err, catalog.ErrNotFound) {
		return media.File{}, err
	}
	if err := x.add(ctx, f); err != nil {
		if errors.Is(err, errSkip) {
			return media.File{}, fmt.Errorf("the library does not take message %d", f.MessageID)
		}
		return media.File{}, err
	}
	added, err := x.cat.Get(ctx, f.MessageID)
	if err != nil || old.RelPath == "" || old.RelPath == added.RelPath {
		return added, err
	}
	return added, x.forgetTitle(ctx, old)
}

func (x *Indexer) forgetTitle(ctx context.Context, old media.File) error {
	if err := x.lib.Remove(old.RelPath); err != nil {
		return err
	}
	if err := x.cat.MarkProbed(ctx, old.MessageID, time.Unix(0, 0)); err != nil {
		return err
	}
	if err := x.cat.SetSubtitleOutcome(ctx, old.MessageID, ""); err != nil {
		return err
	}
	// The archive in the channel is used again. Going through it marks the new caption ready.
	if err := x.cat.SetExtractState(ctx, old.MessageID, ""); err != nil {
		return err
	}
	if x.OnLibraryChange != nil {
		x.OnLibraryChange(ctx)
	}
	x.log.Info("file moved to another title", "message", old.MessageID, "from", old.RelPath)
	return nil
}
