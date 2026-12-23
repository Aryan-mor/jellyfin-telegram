package jfapi

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/subtitles"
)

func chapter(title string, start, end int) subtitles.Chapter {
	return subtitles.Chapter{Title: title, Start: time.Duration(start) * time.Second, End: time.Duration(end) * time.Second}
}

func describe(segments []segmentDTO) string {
	var out []string
	for _, s := range segments {
		out = append(out, fmt.Sprintf("%s %d-%d", s.Type, s.Start/ticksPerSecond, s.End/ticksPerSecond))
	}
	return strings.Join(out, ", ")
}

func TestSegmentsOfChapters(t *testing.T) {
	for name, c := range map[string]struct {
		chapters []subtitles.Chapter
		want     string
	}{
		"a series": {[]subtitles.Chapter{chapter("Recap", 0, 0), chapter("Intro", 60, 0), chapter("Part 1", 150, 0), chapter("End Credits", 900, 0)},
			"Recap 0-60, Intro 60-150, Outro 900-1000"},
		"anime calls the first scene the intro": {[]subtitles.Chapter{chapter("Intro", 0, 0), chapter("OP", 90, 0), chapter("Part A", 180, 0), chapter("ED 2", 800, 890), chapter("Preview", 890, 0)},
			"Intro 90-180, Outro 800-890, Preview 890-1000"},
		"words inside a title":  {[]subtitles.Chapter{chapter("The Opening of the Gate", 0, 0), chapter("Credits Roll On", 100, 0), chapter("Ed", 900, 0)}, "Outro 900-1000"},
		"an act named so":       {[]subtitles.Chapter{chapter("Introduction", 0, 0), chapter("Act 1", 600, 0)}, ""},
		"numbers instead":       {[]subtitles.Chapter{chapter("Chapter 1", 0, 0), chapter("Chapter 2", 300, 0)}, ""},
		"an end after the film": {[]subtitles.Chapter{chapter("Credits", 1000, 0)}, ""},
	} {
		if got := describe(segmentsOf(c.chapters, 1000*time.Second)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestMediaSegments(t *testing.T) {
	r := newRig(t)
	n := r.node(showS1E1)
	if err := r.server.subs.SaveChapters(n.Files[0].File, []subtitles.Chapter{chapter("Opening", 0, 90), chapter("Credits", 950, 0)}); err != nil {
		t.Fatal(err)
	}
	ask := func(query string) queryResult[segmentDTO] {
		var got queryResult[segmentDTO]
		r.get("/MediaSegments/"+n.ID+query, &got)
		return got
	}
	all := ask("")
	if describe(all.Items) != "Intro 0-90, Outro 950-1000" || all.Items[0].ItemID != n.ID || all.Items[0].ID == all.Items[1].ID {
		t.Errorf("segments = %+v", all)
	}
	if got := describe(ask("?includeSegmentTypes=Outro").Items); got != "Outro 950-1000" {
		t.Errorf("only the outro gave %q", got)
	}
}

func TestAFileWithoutChaptersIsReadOnce(t *testing.T) {
	r := newRig(t)
	n := r.node(arrival)
	var got queryResult[segmentDTO]
	r.get("/MediaSegments/"+n.ID, &got)
	if got.Items == nil || len(got.Items) != 0 {
		t.Errorf("segments = %+v", got)
	}
	if _, ok := r.server.subs.Chapters(n.Files[0].File); !ok {
		t.Error("the file is read again every time")
	}
}
