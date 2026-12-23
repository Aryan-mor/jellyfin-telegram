package seerrapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/jfapi"
)

// badges maps the titles of a list to the status an app shows. Zero means no badge.
func badges(p pageDTO) map[int]mediaStatus {
	out := map[int]mediaStatus{}
	for _, item := range p.Results {
		out[item.ID] = 0
		if item.MediaInfo != nil {
			out[item.ID] = item.MediaInfo.Status
		}
	}
	return out
}

func TestListsShowWhatIsThereAndWhatWasAsked(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	app.do(http.StatusCreated, http.MethodPost, "/api/v1/request", `{"mediaType":"movie","mediaId":27205}`, nil)
	for path, want := range map[string]map[int]mediaStatus{
		"discover/movies?page=2&language=de": {matrix: statusAvailable, inception: statusPending},
		"discover/tv":                        {someShow: statusPartial, newShow: 0},
		"discover/trending":                  {matrix: statusAvailable, someShow: statusPartial},
		"search?query=in%20space":            {inception: statusPending, newShow: 0},
	} {
		var page pageDTO
		app.get("/api/v1/"+path, &page)
		got := badges(page)
		if len(got) != len(want) {
			t.Errorf("%s listed %v, want %v", path, got, want)
		}
		for id, status := range want {
			if got[id] != status {
				t.Errorf("%s: title %d has status %d, want %d", path, id, got[id], status)
			}
		}
		if page.TotalPages != 500 {
			t.Errorf("%s has %d pages, more than TMDB answers", path, page.TotalPages)
		}
	}
	app.get("/api/v1/discover/movies?page=2&language=de", nil)
	if asked := r.tmdb.last(); !strings.Contains(asked, "page=2") || !strings.Contains(asked, "language=de") {
		t.Errorf("TMDB was asked for %s", asked)
	}
	app.get("/api/v1/search?query=in%20space", nil)
	if asked := r.tmdb.last(); !strings.Contains(asked, "query=in+space") {
		t.Errorf("TMDB was asked for %s", asked)
	}
}

func TestDetailsCarryTheBadgeOfEachSeason(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	var film movieDTO
	app.get("/api/v1/movie/603", &film)
	if film.Title != "The Matrix" || film.MediaType != Movie || film.MediaInfo == nil || film.MediaInfo.Status != statusAvailable || film.MediaInfo.JellyfinMediaID == "" {
		t.Errorf("film = %+v", film)
	}

	app.do(http.StatusCreated, http.MethodPost, "/api/v1/request", `{"mediaType":"tv","mediaId":500,"seasons":[3]}`, nil)
	var show tvDTO
	app.get("/api/v1/tv/500", &show)
	if show.Name != "Some Show" || len(show.Seasons) != 4 || show.MediaInfo.Status != statusPartial || len(show.MediaInfo.Requests) != 1 {
		t.Fatalf("show = %+v", show)
	}
	got := map[int]mediaStatus{}
	for _, s := range show.MediaInfo.Seasons {
		got[s.SeasonNumber] = s.Status
	}
	if len(got) != 3 || got[1] != statusAvailable || got[2] != statusPartial || got[3] != statusPending {
		t.Errorf("seasons = %v", got)
	}

	var season struct {
		Episodes []struct {
			Name          string
			EpisodeNumber int
		}
	}
	app.get("/api/v1/tv/500/season/1", &season)
	if len(season.Episodes) != 1 || season.Episodes[0].Name != "Pilot" {
		t.Errorf("season = %+v", season)
	}
	app.do(http.StatusNotFound, http.MethodGet, "/api/v1/movie/1", "", nil)
	app.do(http.StatusNotFound, http.MethodGet, "/api/v1/movie/none", "", nil)
	app.do(http.StatusNotFound, http.MethodGet, "/api/v1/tv/500/season/none", "", nil)
}

func TestWithoutTMDBListsAreEmpty(t *testing.T) {
	r := newRig(t, false)
	app := r.signIn(adminName)
	for _, path := range []string{"discover/movies", "discover/tv", "discover/trending", "search?query=x"} {
		res := app.send(http.MethodGet, "/api/v1/"+path, "")
		if res.StatusCode != http.StatusOK || !strings.Contains(res.body, `"results":[]`) {
			t.Errorf("%s answered %d: %s", path, res.StatusCode, res.body)
		}
	}
	for _, path := range []string{"movie/603", "tv/500", "tv/500/season/1"} {
		var body map[string]any
		app.do(http.StatusServiceUnavailable, http.MethodGet, "/api/v1/"+path, "", &body)
		if body["message"] == "" {
			t.Errorf("%s gave no message", path)
		}
	}
}

func TestATMDBFailureIsAnswered(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	r.tmdb.setDown(true)
	app.do(http.StatusBadGateway, http.MethodGet, "/api/v1/discover/movies", "", nil)
	app.do(http.StatusBadGateway, http.MethodGet, "/api/v1/tv/500", "", nil)
}

func TestHeld(t *testing.T) {
	show := func(seasons ...jfapi.SeasonCount) *jfapi.Title { return &jfapi.Title{Series: true, Seasons: seasons} }
	for name, c := range map[string]struct {
		title *jfapi.Title
		want  mediaStatus
	}{
		"nothing":               {nil, statusUnknown},
		"film":                  {&jfapi.Title{}, statusAvailable},
		"sizes unknown":         {show(jfapi.SeasonCount{Number: 1, Have: 3}), statusAvailable},
		"complete":              {show(jfapi.SeasonCount{Number: 1, Have: 3, Total: 3}), statusAvailable},
		"missing episode":       {show(jfapi.SeasonCount{Number: 1, Have: 2, Total: 3}), statusPartial},
		"missing season":        {show(jfapi.SeasonCount{Number: 1, Have: 3, Total: 3}, jfapi.SeasonCount{Number: 2, Total: 3}), statusPartial},
		"missing specials":      {show(jfapi.SeasonCount{Number: 1, Have: 3, Total: 3}, jfapi.SeasonCount{Number: 0, Total: 3}), statusAvailable},
		"announced season":      {show(jfapi.SeasonCount{Number: 1, Have: 3, Total: 3}, jfapi.SeasonCount{Number: 2}), statusAvailable},
		"nothing but its sizes": {show(jfapi.SeasonCount{Number: 1, Total: 3}), statusUnknown},
	} {
		if got := held(c.title); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}
