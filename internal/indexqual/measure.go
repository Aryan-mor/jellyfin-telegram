package indexqual

import (
	"context"

	"github.com/Aryan-mor/kino/internal/media"
)

// measureBlocks is how many blocks are read from each end of a file to find its picture size.
const measureBlocks = 2

// BlockReader reads one slice of a document without taking the whole file.
type BlockReader interface {
	FetchBlock(ctx context.Context, messageID int, docID, block, size int64) ([]byte, error)
}

// Decision is whether a file is left out, and whether its header had to be read to know.
type Decision struct {
	Skip     bool
	Measured bool
}

// Decide applies the list to one file. The name wins. With no size in the name, Telegram's picture
// size is used, then a short read of the header, which fills f.Width and f.Height. A header that
// cannot be read returns the error, so the same file is tried again. A header with no picture size
// is left out.
func (s Set) Decide(ctx context.Context, src BlockReader, f *media.File) (Decision, error) {
	if f.Kept {
		return Decision{}, nil
	}
	if s.All() {
		return Decision{}, nil
	}
	if s.SkipCAM && IsCAM(f.FileName, f.Caption) {
		return Decision{Skip: true}, nil
	}
	if len(s.ids) == 0 {
		return Decision{}, nil
	}
	if Bucket(f.FileName, f.Caption) != "" || BucketOf(f.Width, f.Height) != "" {
		return Decision{Skip: !s.AllowsSize(f.FileName, f.Caption, f.Width, f.Height)}, nil
	}
	w, h, ok, err := Measure(ctx, src, *f)
	if err != nil {
		return Decision{}, err
	}
	if !ok {
		return Decision{Skip: true, Measured: true}, nil
	}
	f.Width, f.Height = w, h
	return Decision{Skip: !s.AllowsSize(f.FileName, f.Caption, w, h), Measured: true}, nil
}

// Measure reads the picture size from the first blocks of a file, then from the last ones. ok is
// false when neither end holds it.
func Measure(ctx context.Context, src BlockReader, f media.File) (width, height int, ok bool, err error) {
	if src == nil || f.Size <= 0 || f.MessageID <= 0 {
		return 0, 0, false, nil
	}
	head, err := readBlocks(ctx, src, f, 0, measureBlocks)
	if err != nil {
		return 0, 0, false, err
	}
	if w, h, ok := PictureSize(head); ok {
		return w, h, true, nil
	}
	total := int((f.Size + media.BlockSize - 1) / media.BlockSize)
	start := max(total-measureBlocks, measureBlocks)
	if start >= total {
		return 0, 0, false, nil
	}
	tail, err := readBlocks(ctx, src, f, start, total-start)
	if err != nil {
		return 0, 0, false, err
	}
	w, h, ok := PictureSize(tail)
	return w, h, ok, nil
}

func readBlocks(ctx context.Context, src BlockReader, f media.File, start, n int) ([]byte, error) {
	var buf []byte
	for block := int64(start); block < int64(start+n) && block*media.BlockSize < f.Size; block++ {
		part, err := src.FetchBlock(ctx, f.MessageID, f.DocID, block, f.Size)
		if err != nil {
			return nil, err
		}
		buf = append(buf, part...)
	}
	return buf, nil
}
