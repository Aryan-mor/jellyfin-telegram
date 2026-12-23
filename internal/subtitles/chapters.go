package subtitles

import (
	"bytes"
	"cmp"
	"context"
	"io"
	"slices"
	"time"
)

const (
	idChapters       = 0x1043A770
	idEdition        = 0x45B9
	idEditionDefault = 0x45DB
	idEditionOrdered = 0x45DD
	idChapterAtom    = 0xB6
	idChapterStart   = 0x91
	idChapterEnd     = 0x92
	idChapterHidden  = 0x98
	idChapterDisplay = 0x80
	idChapterString  = 0x85

	// maxHeadElements bounds the walk through a broken header.
	maxHeadElements = 1000
)

var chaptersID = []byte{0x10, 0x43, 0xA7, 0x70}

// Chapter is a named part of a video. End is zero when the file does not say.
type Chapter struct {
	Title string
	Start time.Duration
	End   time.Duration
}

// ReadChapters lists the chapters of a Matroska file in order, reading only its header. Any other
// container is ErrSparseUnsupported.
func ReadChapters(ctx context.Context, r io.ReaderAt, size int64) ([]Chapter, error) {
	if size < 16 {
		return nil, unsupported("file is too small")
	}
	magic, err := readFullAt(r, 0, 4)
	if err != nil {
		return nil, err
	}
	if uintBE(magic) != idEBML {
		return nil, unsupported("container is not matroska")
	}
	start, end, err := openSegment(r, size)
	if err != nil {
		return nil, err
	}
	off := start
	for range maxHeadElements {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if off >= end {
			return nil, nil
		}
		id, data, length, unknown, err := pullHead(r, off, end)
		if err != nil {
			return nil, err
		}
		switch id {
		case idCluster:
			return nil, nil // the video starts, and nothing named chapters before it
		case idChapters:
			body, err := readBody(r, data, length, maxMeta)
			if err != nil {
				return nil, err
			}
			return parseChapters(body)
		case idSeekHead:
			body, err := readBody(r, data, length, maxMeta)
			if err != nil {
				return nil, err
			}
			if at, ok := seekPos(body, chaptersID); ok {
				if body, err = elementBody(r, start+at, end, idChapters, maxMeta); err != nil {
					return nil, err
				}
				return parseChapters(body)
			}
		}
		if unknown || data+length <= off {
			return nil, unsupported("element size is unknown")
		}
		off = data + length
	}
	return nil, unsupported("container header does not end")
}

// parseChapters reads the default edition, or else the first. An ordered edition plays parts of the
// file in another order, so its times do not fit the video.
func parseChapters(body []byte) ([]Chapter, error) {
	editions, err := iterBuf(body)
	if err != nil {
		return nil, err
	}
	var picked []byte
	for _, e := range editions {
		if e.id != idEdition || flagSet(e.body, idEditionOrdered) {
			continue
		}
		if picked == nil {
			picked = e.body
		}
		if flagSet(e.body, idEditionDefault) {
			picked = e.body
			break
		}
	}
	atoms, err := iterBuf(picked)
	if err != nil {
		return nil, err
	}
	var out []Chapter
	for _, a := range atoms {
		if a.id != idChapterAtom || flagSet(a.body, idChapterHidden) {
			continue
		}
		c, err := parseChapter(a.body)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Chapter) int { return cmp.Compare(a.Start, b.Start) })
	return out, nil
}

func flagSet(body []byte, id uint64) bool {
	v, ok := childUint(body, id)
	return ok && v == 1
}

func parseChapter(body []byte) (Chapter, error) {
	parts, err := iterBuf(body)
	if err != nil {
		return Chapter{}, err
	}
	var c Chapter
	for _, p := range parts {
		switch p.id {
		case idChapterStart:
			c.Start = time.Duration(uintBE(p.body)) // nanoseconds, whatever the scale of the file
		case idChapterEnd:
			c.End = time.Duration(uintBE(p.body))
		case idChapterDisplay:
			if c.Title != "" {
				continue
			}
			names, err := iterBuf(p.body)
			if err != nil {
				return Chapter{}, err
			}
			for _, n := range names {
				if n.id == idChapterString {
					c.Title = string(bytes.TrimRight(n.body, "\x00"))
				}
			}
		}
	}
	return c, nil
}
