package seerrapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/Aryan-mor/kino/internal/jfapi"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

// errTMDBFailed marks an error that came from TMDB and not from Kino.
var errTMDBFailed = errors.New("TMDB failed")

func fromTMDB(err error) error {
	if err == nil || errors.Is(err, tmdb.ErrNotFound) {
		return err
	}
	return errors.Join(errTMDBFailed, err)
}

func viewOf(r *http.Request) tmdb.View {
	q := r.URL.Query()
	return tmdb.View{Page: intOf(q.Get("page"), 1), Language: q.Get("language")}
}

func (s *Service) handleList(list func(Titles, context.Context, tmdb.View) (tmdb.Page, error)) userHandler {
	return func(w http.ResponseWriter, r *http.Request, _ jfapi.User) {
		s.answerPage(w, r, func(ctx context.Context) (tmdb.Page, error) { return list(s.o.Titles, ctx, viewOf(r)) })
	}
}

func (s *Service) handleSearch(w http.ResponseWriter, r *http.Request, _ jfapi.User) {
	s.answerPage(w, r, func(ctx context.Context) (tmdb.Page, error) {
		return s.o.Titles.Search(ctx, r.URL.Query().Get("query"), viewOf(r))
	})
}

// answerPage sends a list with what is known here about each title. Without a TMDB key the list is
// empty, so the page of the app still opens.
func (s *Service) answerPage(w http.ResponseWriter, r *http.Request, read func(context.Context) (tmdb.Page, error)) {
	if s.o.Titles == nil {
		writeJSON(w, http.StatusOK, pageDTO{Page: 1, TotalPages: 1, Results: []resultDTO{}})
		return
	}
	page, err := read(r.Context())
	if err != nil {
		s.fail(w, fromTMDB(err))
		return
	}
	known, err := s.known(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	out := pageDTO{Page: page.Page, TotalPages: page.TotalPages, TotalResults: page.TotalResults, Results: []resultDTO{}}
	for _, e := range page.Results {
		out.Results = append(out.Results, resultOf(e, known.media(mediaKey{typeOf(e.Series()), e.ID})))
	}
	writeJSON(w, http.StatusOK, out)
}

func handleDiscoverRows(w http.ResponseWriter, _ *http.Request, _ jfapi.User) {
	// The numbers are Seerr's kinds of rows: trending, popular films and popular series.
	rows := []map[string]any{}
	for i, kind := range []int{4, 5, 9} {
		rows = append(rows, map[string]any{"id": i + 1, "type": kind, "order": i, "isBuiltIn": true, "enabled": true})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Service) handleDetails(kind MediaType) userHandler {
	return func(w http.ResponseWriter, r *http.Request, _ jfapi.User) {
		if s.o.Titles == nil {
			s.fail(w, ErrNoTMDB)
			return
		}
		id := intOf(r.PathValue("id"), 0)
		if id <= 0 {
			s.fail(w, tmdb.ErrNotFound)
			return
		}
		d, err := s.o.Titles.Details(r.Context(), id, kind == TV, r.URL.Query().Get("language"))
		if err != nil {
			s.fail(w, fromTMDB(err))
			return
		}
		known, err := s.known(r.Context())
		if err != nil {
			s.fail(w, err)
			return
		}
		if kind == Movie {
			writeJSON(w, http.StatusOK, movieOf(d, known.media(mediaKey{Movie, id})))
			return
		}
		// The page has the newest season sizes, so the badges are worked out from those.
		known.resize(id, d.Seasons)
		writeJSON(w, http.StatusOK, tvOf(d, known.media(mediaKey{TV, id})))
	}
}

func (s *Service) handleSeason(w http.ResponseWriter, r *http.Request, _ jfapi.User) {
	if s.o.Titles == nil {
		s.fail(w, ErrNoTMDB)
		return
	}
	id, number := intOf(r.PathValue("id"), 0), intOf(r.PathValue("number"), -1)
	if id <= 0 || number < 0 {
		s.fail(w, tmdb.ErrNotFound)
		return
	}
	season, err := s.o.Titles.Season(r.Context(), id, number)
	if err != nil {
		s.fail(w, fromTMDB(err))
		return
	}
	episodes := []map[string]any{}
	for _, e := range season.Episodes {
		episodes = append(episodes, map[string]any{
			"id": number*10_000 + e.Number, "seasonNumber": number, "episodeNumber": e.Number, "name": e.Name,
			"overview": e.Overview, "airDate": optional(e.Date), "stillPath": optional(e.Still), "voteAverage": e.Rating,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": number, "seasonNumber": number, "name": season.Name, "overview": season.Overview, "airDate": optional(season.Date),
		"posterPath": optional(season.Poster), "episodes": episodes,
	})
}
