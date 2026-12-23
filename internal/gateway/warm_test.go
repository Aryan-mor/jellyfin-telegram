package gateway

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/Aryan-mor/kino/internal/media"
)

func TestWarmReadsTheStartAndTheIndexOnce(t *testing.T) {
	const size = 20*media.BlockSize + 7
	b := setup(t, size, 0)
	files := NewFileServer(b.engine, Options{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	file := media.File{MessageID: testMessage, DocID: 99, Size: size}
	for range 2 {
		if err := files.Warm(t.Context(), file); err != nil {
			t.Fatal(err)
		}
	}
	var got []int64
	for block, times := range b.fetcher.blocks {
		if times != 1 {
			t.Errorf("block %d was read %d times", block, times)
		}
		got = append(got, block)
	}
	slices.Sort(got)
	if want := []int64{0, 1, 2, 3, 4, 5, 20}; !slices.Equal(got, want) {
		t.Errorf("read blocks %v, want %v", got, want)
	}
	if b.engine.Playing() {
		t.Error("reading ahead counts as somebody watching")
	}
}

func TestWarmOfAShortFile(t *testing.T) {
	if got := warmBlocks(2 * media.BlockSize); !slices.Equal(got, []int64{0, 1}) {
		t.Errorf("blocks = %v", got)
	}
	if got := warmBlocks(0); got != nil {
		t.Errorf("an empty file has blocks %v", got)
	}
}

func TestOpenReadsAcrossBlocks(t *testing.T) {
	const size = 2*media.BlockSize + 10
	b := setup(t, size, 0)
	r := NewFileServer(b.engine, Options{}, slog.New(slog.NewTextHandler(io.Discard, nil))).
		Open(t.Context(), media.File{MessageID: testMessage, DocID: 99, Size: size})
	buf := make([]byte, 100)
	if _, err := r.ReadAt(buf, media.BlockSize-50); err != nil || !bytes.Equal(buf, b.data[media.BlockSize-50:media.BlockSize+50]) {
		t.Errorf("wrong bytes, %v", err)
	}
	if n, err := r.ReadAt(buf, size-4); n != 4 || !errors.Is(err, io.EOF) {
		t.Errorf("the end gave %d bytes, %v", n, err)
	}
}
