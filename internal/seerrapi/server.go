package seerrapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Aryan-mor/kino/internal/tmdb"
)

const (
	// serverVersion is the Seerr release whose API Kino speaks. Apps refuse versions they do not
	// know, so this is not Kino's own version.
	serverVersion = "2.7.3"
	// maxBody is more than any request of an app needs.
	maxBody = 1 << 20
)

// Handler serves /api/v1/.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	user := func(pattern string, h userHandler) { mux.HandleFunc(pattern, s.signedIn(h)) }

	mux.HandleFunc("GET /api/v1/status", handleStatus)
	mux.HandleFunc("GET /api/v1/settings/public", handlePublicSettings)
	mux.HandleFunc("POST /api/v1/auth/jellyfin", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/jellyfin/quickconnect/initiate", s.handleQuickStart)
	mux.HandleFunc("GET /api/v1/auth/jellyfin/quickconnect/check", s.handleQuickCheck)
	mux.HandleFunc("POST /api/v1/auth/jellyfin/quickconnect/authenticate", s.handleQuickLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
	user("GET /api/v1/auth/me", s.handleMe)

	// Streamyfin builds its discover page from this list of rows.
	user("GET /api/v1/settings/discover", handleDiscoverRows)
	user("GET /api/v1/discover/movies", s.handleList(Titles.DiscoverMovies))
	user("GET /api/v1/discover/tv", s.handleList(Titles.DiscoverTV))
	user("GET /api/v1/discover/trending", s.handleList(Titles.Trending))
	user("GET /api/v1/search", s.handleSearch)
	user("GET /api/v1/movie/{id}", s.handleDetails(Movie))
	user("GET /api/v1/tv/{id}", s.handleDetails(TV))
	user("GET /api/v1/tv/{id}/season/{number}", s.handleSeason)

	user("POST /api/v1/request", s.handleCreate)
	user("GET /api/v1/request", s.handleRequests)
	user("GET /api/v1/request/count", s.handleCount)
	user("DELETE /api/v1/request/{id}", s.handleDelete)
	user("POST /api/v1/request/{id}/approve", s.handleDecide(true))
	user("POST /api/v1/request/{id}/decline", s.handleDecide(false))

	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, _ *http.Request) {
		writeMessage(w, http.StatusNotFound, "Kino does not have this part of the Seerr API")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		mux.ServeHTTP(w, r)
	})
}

func handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": serverVersion, "commitTag": "kino", "updateAvailable": false, "commitsBehind": 0, "restartRequired": false,
	})
}

func handlePublicSettings(w http.ResponseWriter, _ *http.Request) {
	const jellyfin = 2 // Seerr's number for the kind of media server
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized": true, "applicationTitle": "Kino", "applicationUrl": "", "hideAvailable": false,
		"mediaServerType": jellyfin, "localLogin": false, "mediaServerLogin": true, "movie4kEnabled": false,
		"series4kEnabled": false, "discoverRegion": "US", "streamingRegion": "US", "originalLanguage": "en",
		"partialRequestsEnabled": true, "enableSpecialEpisodes": false, "cacheImages": false, "locale": "en",
		"emailEnabled": false,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeMessage answers an error in Seerr's form.
func writeMessage(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]any{"message": message, "status": code})
}

// explain turns an error into an answer. The details of an unexpected one go to the log only.
func (s *Service) explain(err error) (code int, message string) {
	switch {
	case errors.Is(err, errBadMedia), errors.Is(err, errBadSeasons):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrNotFound), errors.Is(err, tmdb.ErrNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, ErrNoTMDB):
		return http.StatusServiceUnavailable, err.Error()
	case errors.Is(err, errTMDBFailed):
		s.o.Log.Warn("cannot read titles", "err", err)
		return http.StatusBadGateway, "TMDB does not answer, try again later"
	default:
		s.o.Log.Error("request queue failed", "err", err)
		return http.StatusInternalServerError, "internal error"
	}
}

func (s *Service) fail(w http.ResponseWriter, err error) {
	code, message := s.explain(err)
	writeMessage(w, code, message)
}

func intOf(text string, fallback int) int {
	n, err := strconv.Atoi(text)
	if err != nil {
		return fallback
	}
	return n
}
