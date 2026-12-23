package jfapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/subtitles"
)

// Kinds of segments, as Jellyfin names them.
const (
	segmentIntro   = "Intro"
	segmentOutro   = "Outro"
	segmentRecap   = "Recap"
	segmentPreview = "Preview"
)

const (
	// chapterTimeout is how long an app waits for the header of a file. It asks while it starts to play.
	chapterTimeout = 15 * time.Second
	// maxOpening leaves out a first act that is called an introduction.
	maxOpening = 5 * time.Minute
)

// The whole title has to match. A chapter such as "The Opening of the Gate" is part of the story.
var (
	reTheme   = regexp.MustCompile(`^(op|opening|(opening|main) (credits|titles?|theme|song)|title sequence|theme song)( ?\d+)?$`)
	reIntro   = regexp.MustCompile(`^(intro|introduction)$`)
	reOutro   = regexp.MustCompile(`^(ed|ending|outro|credits|(end|ending|closing) (credits|titles?|theme|song))( ?\d+)?$`)
	reRecap   = regexp.MustCompile(`^(recap|previously( on .+)?)$`)
	rePreview = regexp.MustCompile(`^(preview|next time( on .+)?|next episode( preview)?)$`)
)

// segmentDTO is Jellyfin's MediaSegmentDto.
type segmentDTO struct {
	ID     string `json:"Id"`
	ItemID string `json:"ItemId"`
	Type   string `json:"Type"`
	Start  int64  `json:"StartTicks"`
	End    int64  `json:"EndTicks"`
}

// handleSegments tells a player which parts of a video it may offer to skip.
func (s *Server) handleSegments(w http.ResponseWriter, r *http.Request) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	v, ok := n.version(normalID(r.PathValue("itemid")))
	if !ok {
		writeJSON(w, resultOf[segmentDTO](nil))
		return
	}
	wanted := queryOf(r).set("includesegmenttypes")
	length := time.Duration(s.seconds(n, v.File)) * time.Second
	var out []segmentDTO
	for _, seg := range segmentsOf(s.chapters(r.Context(), v.File), length) {
		if len(wanted) > 0 && !wanted[strings.ToLower(seg.Type)] {
			continue
		}
		seg.ItemID = normalID(r.PathValue("itemid"))
		seg.ID = s.lib.id("segment:" + v.ID + "/" + seg.Type + "/" + itoa(int(seg.Start/ticksPerSecond)))
		out = append(out, seg)
	}
	writeJSON(w, resultOf(out))
}

// chapters reads the chapters of a file once and keeps them. A failed read is tried again next time.
func (s *Server) chapters(ctx context.Context, f media.File) []subtitles.Chapter {
	if known, ok := s.subs.Chapters(f); ok {
		return known
	}
	ctx, cancel := context.WithTimeout(ctx, chapterTimeout)
	defer cancel()
	found, err := subtitles.ReadChapters(ctx, s.opts.Streams.Open(ctx, f), f.Size)
	if err != nil && !errors.Is(err, subtitles.ErrSparseUnsupported) {
		s.log.Debug("cannot read the chapters", "message", f.MessageID, "err", err)
		return nil
	}
	if err := s.subs.SaveChapters(f, found); err != nil {
		s.log.Warn("cannot keep the chapters", "message", f.MessageID, "err", err)
	}
	return found
}

// segmentsOf finds the parts to skip by the names of the chapters. length is zero when unknown.
func segmentsOf(chapters []subtitles.Chapter, length time.Duration) []segmentDTO {
	themed := false
	for _, c := range chapters {
		themed = themed || reTheme.MatchString(chapterName(c))
	}
	var out []segmentDTO
	for i, c := range chapters {
		kind := segmentKind(chapterName(c), themed)
		end := c.End
		if end <= c.Start && i+1 < len(chapters) {
			end = chapters[i+1].Start
		}
		if end <= c.Start {
			end = length
		}
		opening := kind == segmentIntro || kind == segmentRecap
		if kind == "" || end <= c.Start || opening && end-c.Start > maxOpening {
			continue
		}
		out = append(out, segmentDTO{Type: kind, Start: ticks(c.Start), End: ticks(end)})
	}
	return out
}

// segmentKind reads one name. A file with an opening theme often calls the scene before it the
// intro, and that scene is worth watching.
func segmentKind(name string, themed bool) string {
	switch {
	case reTheme.MatchString(name), !themed && reIntro.MatchString(name):
		return segmentIntro
	case reOutro.MatchString(name):
		return segmentOutro
	case reRecap.MatchString(name):
		return segmentRecap
	case rePreview.MatchString(name):
		return segmentPreview
	}
	return ""
}

func chapterName(c subtitles.Chapter) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(c.Title), ".:-…[]()"))
}

func ticks(d time.Duration) int64 { return int64(d / 100) }
