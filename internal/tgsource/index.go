package tgsource

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/Aryan-mor/kino/internal/mirrorindex"
	"github.com/Aryan-mor/kino/internal/tguser"
)

// indexAge is how long an index, or the lack of one, is remembered.
const indexAge = 6 * time.Hour

// indexReader is what reading a mirror through its index needs. *tguser.Manager is one.
type indexReader interface {
	Newest(ctx context.Context, ref tguser.SourceRef, query string) (tguser.Post, bool, error)
	DownloadMessage(ctx context.Context, ref tguser.SourceRef, messageID int, maxBytes int64) (string, []byte, error)
	Posts(ctx context.Context, ref tguser.SourceRef, ids []int) (tguser.Page, error)
}

type cachedIndex struct {
	index *mirrorindex.Index // nil when the channel has none
	at    time.Time
}

// page reads the history below cursor. A mirror that posted an index of itself is not read message
// by message: only the posts it lists, and that were not copied yet, are asked for. Posts newer
// than the index, and channels without one, are read as ever.
func (s *Service) page(ctx context.Context, source int64, ref tguser.SourceRef, cursor int) (tguser.Page, error) {
	reader, ok := s.TG.(indexReader)
	if ok && cursor > 0 {
		index, err := s.index(ctx, reader, source, ref)
		if err != nil {
			return tguser.Page{}, err
		}
		if index != nil && cursor <= index.Top+1 {
			page, matches, err := s.indexPage(ctx, reader, ref, index, cursor)
			if err != nil || matches {
				return page, err
			}
			s.logf("the index does not match the channel, reading its history", "channel", ref.ChannelID)
			s.indexes[source] = cachedIndex{at: s.now()}
		}
	}
	return s.TG.History(ctx, ref, cursor, pageSize)
}

// index finds the index of a source, nil when it has none that can be used. An error means that
// Telegram could not be asked, which says nothing about the index.
func (s *Service) index(ctx context.Context, reader indexReader, source int64, ref tguser.SourceRef) (*mirrorindex.Index, error) {
	if got, ok := s.indexes[source]; ok && s.now().Sub(got.at) < indexAge {
		return got.index, nil
	}
	index, err := readIndex(ctx, reader, ref)
	if errors.Is(err, mirrorindex.ErrInvalid) {
		s.logf("cannot use the index of a channel", "channel", ref.ChannelID, "err", err)
	} else if err != nil {
		return nil, err
	}
	if s.indexes == nil {
		s.indexes = map[int64]cachedIndex{}
	}
	s.indexes[source] = cachedIndex{index: index, at: s.now()}
	return index, nil
}

func readIndex(ctx context.Context, reader indexReader, ref tguser.SourceRef) (*mirrorindex.Index, error) {
	post, found, err := reader.Newest(ctx, ref, mirrorindex.Tag)
	if err != nil || !found || post.Name != mirrorindex.Name {
		return nil, err
	}
	_, data, err := reader.DownloadMessage(ctx, ref, post.ID, mirrorindex.MaxPacked)
	if err != nil {
		return nil, err
	}
	index, err := mirrorindex.Open(data, post.Caption, ref.ChannelID, post.ID)
	if err != nil {
		return nil, err
	}
	return &index, nil
}

// indexPage is one page made from the index. matches is false when a post is not the file the
// index names, and then nothing in the index is believed.
func (s *Service) indexPage(ctx context.Context, reader indexReader, ref tguser.SourceRef, index *mirrorindex.Index, cursor int) (tguser.Page, bool, error) {
	var ids []int
	listed := map[int]mirrorindex.Entry{}
	more := false
	for _, entry := range slices.Backward(index.Entries) {
		if entry.Message >= cursor {
			continue
		}
		done, err := s.copied(ctx, index, entry)
		if err != nil {
			return tguser.Page{}, false, err
		}
		if done {
			continue
		}
		if len(ids) == pageSize {
			more = true
			break
		}
		ids = append(ids, entry.Message)
		listed[entry.Message] = entry
	}
	if len(ids) == 0 {
		return tguser.Page{}, true, nil
	}
	page, err := reader.Posts(ctx, ref, ids)
	if err != nil {
		return tguser.Page{}, false, err
	}
	for _, post := range page.Posts {
		if entry := listed[post.ID]; entry.Doc != post.DocID || entry.Size != post.Size {
			return tguser.Page{}, false, nil
		}
	}
	// A deleted post must not end the walk, so the marks follow what was asked for.
	page.Lowest, page.Highest, page.More = ids[len(ids)-1], ids[0], more
	return page, true, nil
}

// copied reports that nothing has to be asked for: the file was copied, or it is the subtitle file
// of a video that was, and was taken along with it.
func (s *Service) copied(ctx context.Context, index *mirrorindex.Index, entry mirrorindex.Entry) (bool, error) {
	if done, err := s.Cat.CopiedDoc(ctx, entry.Doc); err != nil || done || entry.Video == 0 {
		return done, err
	}
	at, listed := slices.BinarySearchFunc(index.Entries, entry.Video, func(e mirrorindex.Entry, message int) int {
		return e.Message - message
	})
	if !listed {
		return false, nil
	}
	return s.Cat.CopiedDoc(ctx, index.Entries[at].Doc)
}
