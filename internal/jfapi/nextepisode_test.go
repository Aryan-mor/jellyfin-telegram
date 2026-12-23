package jfapi

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/media"
)

// warmLog notes the files that are read ahead.
type warmLog struct {
	Streamer
	files chan int
}

func (w warmLog) Warm(_ context.Context, f media.File) error {
	w.files <- f.MessageID
	return nil
}

func TestTheNextEpisodeIsReadAhead(t *testing.T) {
	r := newRig(t)
	log := warmLog{Streamer: r.server.opts.Streams, files: make(chan int, 10)}
	r.server.opts.Streams = log
	report := func(message, percent int) {
		t.Helper()
		body := fmt.Sprintf(`{"ItemId":%q,"PositionTicks":%d}`, r.id(message), int64(percent)*10*ticksPerSecond)
		r.do(http.StatusNoContent, http.MethodPost, "/Sessions/Playing/Progress", body)
	}
	expect := func(want int) {
		t.Helper()
		select {
		case got := <-log.files:
			if got != want {
				t.Errorf("read file %d ahead, want %d", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("file %d was not read ahead", want)
		}
	}
	report(showS1E1, 50)
	report(showS1E1, 81)
	expect(showS1E2)
	report(showS1E1, 85)
	report(showS1E2, 95)
	expect(showS2E1) // the next season
	report(showS2E1, 95)
	report(showSpecial, 95)
	report(matrixHD, 95)
	select {
	case got := <-log.files:
		t.Errorf("file %d was read ahead for no reason", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestTheNextEpisodeHasTheSamePicture(t *testing.T) {
	small, big := version{File: media.File{MessageID: 1, Height: 720}}, version{File: media.File{MessageID: 2, Height: 2160}}
	n := &node{Files: []version{big, small}}
	if got := n.likeVersion(small); got.MessageID != 1 {
		t.Errorf("picked %d", got.MessageID)
	}
	if got := n.likeVersion(version{File: media.File{Height: 480}}); got.MessageID != 2 {
		t.Errorf("without a match it picked %d", got.MessageID)
	}
}
