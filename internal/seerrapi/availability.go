package seerrapi

import (
	"context"

	"github.com/Aryan-mor/kino/internal/jfapi"
)

// mediaStatus is Seerr's number for how much of a title is there.
type mediaStatus int

const (
	statusUnknown    mediaStatus = 1
	statusPending    mediaStatus = 2
	statusProcessing mediaStatus = 3
	statusPartial    mediaStatus = 4
	statusAvailable  mediaStatus = 5
)

// shelf is the library by TMDB id.
type shelf map[mediaKey]*jfapi.Title

func (s *Service) shelf(ctx context.Context) (shelf, error) {
	titles, err := s.o.Library.Titles(ctx)
	if err != nil {
		return nil, err
	}
	out := shelf{}
	for i, t := range titles {
		if t.TMDB > 0 {
			out[mediaKey{typeOf(t.Series), t.TMDB}] = &titles[i]
		}
	}
	return out, nil
}

// complete says how much of a season is there. An unknown size counts as complete.
func complete(have, total int) mediaStatus {
	switch {
	case have == 0:
		return statusUnknown
	case have < total:
		return statusPartial
	default:
		return statusAvailable
	}
}

// seasonsHeld maps the seasons of a series to how much of each is there.
func seasonsHeld(t *jfapi.Title) map[int]mediaStatus {
	out := map[int]mediaStatus{}
	if t != nil {
		for _, s := range t.Seasons {
			out[s.Number] = complete(s.Have, s.Total)
		}
	}
	return out
}

// held says how much of a title is in the library. Missing specials do not make a series partial.
func held(t *jfapi.Title) mediaStatus {
	if t == nil {
		return statusUnknown
	}
	if !t.Series {
		return statusAvailable
	}
	some, all := false, true
	for _, s := range t.Seasons {
		some = some || s.Have > 0
		if s.Number > 0 && (s.Total > 0 || s.Have > 0) {
			all = all && complete(s.Have, s.Total) == statusAvailable
		}
	}
	switch {
	case !some:
		return statusUnknown
	case !all:
		return statusPartial
	default:
		return statusAvailable
	}
}

// holds reports that everything a request asks for is in the library.
func holds(t *jfapi.Title, seasons []Season) bool {
	if t == nil {
		return false
	}
	if len(seasons) == 0 || !t.Series {
		return held(t) == statusAvailable
	}
	have := map[int]int{}
	for _, s := range t.Seasons {
		have[s.Number] = s.Have
	}
	for _, s := range seasons {
		if complete(have[s.Number], s.Episodes) != statusAvailable {
			return false
		}
	}
	return true
}

// media is the badge of a request that is not in the library. A failed one counts as unknown, so an
// app offers to ask again.
func (s Status) media() mediaStatus {
	switch s {
	case Pending, Waiting:
		return statusPending
	case Searching:
		return statusProcessing
	default:
		return statusUnknown
	}
}

// badge is the status an app shows for a title.
func badge(t *jfapi.Title, r *Request) mediaStatus {
	if in := held(t); in != statusUnknown || r == nil {
		return in
	}
	return r.Status.media()
}
