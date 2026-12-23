package subtitles

import (
	"io"
	"slices"
	"sort"
	"sync"
)

const (
	// mergeGap is how far apart two pieces may be and still come in one read. Measured on films with
	// 43 tracks, 4 KiB halves the reads for almost no extra bytes. A wider gap mostly adds video.
	mergeGap = 4 << 10
	// maxWindow keeps one read well under a block.
	maxWindow = 256 << 10
	// indexReads is how many reads of one file run at once.
	indexReads = 8
)

// piece is a range of the file that will be needed.
type piece struct{ off, end int64 }

// window is one read that covers neighbouring pieces. The first caller fetches it.
type window struct {
	piece
	once sync.Once
	data []byte
	err  error
}

func (w *window) load(r io.ReaderAt) ([]byte, error) {
	w.once.Do(func() { w.data, w.err = readFullAt(r, w.off, int(w.end-w.off)) })
	return w.data, w.err
}

// mergedReader serves many small reads from a few larger ones. The tracks of one film lie side by
// side in it, so a line of dialogue in forty languages is one read and not forty. A read outside
// the windows goes straight to the file.
type mergedReader struct {
	r       io.ReaderAt
	windows []*window // sorted, never overlapping
}

func mergeReads(r io.ReaderAt, size int64, pieces []piece) *mergedReader {
	pieces = slices.Clone(pieces)
	slices.SortFunc(pieces, func(a, b piece) int { return int(min(max(a.off-b.off, -1), 1)) })
	m := &mergedReader{r: r}
	for _, p := range pieces {
		p.off, p.end = max(p.off, 0), min(p.end, size)
		if p.end <= p.off {
			continue
		}
		if n := len(m.windows); n > 0 {
			last := m.windows[n-1]
			if p.off <= last.end+mergeGap && max(p.end, last.end)-last.off <= maxWindow {
				last.end = max(p.end, last.end)
				continue
			}
			p.off = max(p.off, last.end)
			if p.end <= p.off {
				continue
			}
		}
		m.windows = append(m.windows, &window{piece: p})
	}
	return m
}

func (m *mergedReader) ReadAt(p []byte, off int64) (int, error) {
	i := sort.Search(len(m.windows), func(i int) bool { return m.windows[i].end > off })
	if i == len(m.windows) || off < m.windows[i].off || off+int64(len(p)) > m.windows[i].end {
		return m.r.ReadAt(p, off)
	}
	data, err := m.windows[i].load(m.r)
	if err != nil {
		return 0, err
	}
	return copy(p, data[off-m.windows[i].off:]), nil
}
