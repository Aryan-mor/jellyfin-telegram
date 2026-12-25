// Package cachepanel lets the desktop app see, limit and empty the video cache.
package cachepanel

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Aryan-mor/kino/internal/blockstore"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/setup"
)

// The kinds a cached title can be. They are what a person can empty in one step.
const (
	kindMovie = "movie"
	kindShow  = "show"
	kindHome  = "home"
	kindOther = "other"
)

const (
	maxLimitGB    = 10_000
	maxExpireDays = 3650
)

// Catalog names the files the cached documents belong to.
type Catalog interface {
	All(ctx context.Context) ([]media.File, error)
}

// Panel serves the video cache to the desktop app.
type Panel struct {
	Store    *blockstore.Store
	Catalogs []Catalog
	EnvPath  string
}

// Mount adds the routes under prefix, behind guard.
func (p *Panel) Mount(mux *http.ServeMux, prefix string, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET "+prefix+"/cache", guard(p.handleGet))
	mux.HandleFunc("POST "+prefix+"/cache/clear", guard(p.handleClear))
	mux.HandleFunc("POST "+prefix+"/cache/settings", guard(p.handleSettings))
}

type title struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
	// LastUsed is in Unix seconds.
	LastUsed int64 `json:"last_used"`
}

type view struct {
	UsedBytes  int64   `json:"used_bytes"`
	LimitBytes int64   `json:"limit_bytes"`
	ExpireDays int     `json:"expire_days"`
	Titles     []title `json:"titles"`
}

// titleOf reads the kind and the title from the library path, such as
// "Shows/Name/Season 01/episode.strm".
func titleOf(relPath string) (kind, name string) {
	parts := strings.Split(relPath, "/")
	kinds := map[string]string{"Movies": kindMovie, "Shows": kindShow, "Home": kindHome}
	kind, ok := kinds[parts[0]]
	if !ok || len(parts) < 2 {
		return kindOther, ""
	}
	return kind, strings.TrimSuffix(parts[1], ".strm")
}

// titles groups what is cached by movie or show. Documents no catalog knows share one entry.
func (p *Panel) titles(ctx context.Context) ([]title, map[int64]string, error) {
	named := map[int64]title{}
	for _, c := range p.Catalogs {
		files, err := c.All(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, f := range files {
			kind, name := titleOf(f.RelPath)
			named[f.DocID] = title{ID: kind + ":" + name, Kind: kind, Name: name}
		}
	}
	byID := map[string]*title{}
	ids := map[int64]string{}
	for _, u := range p.Store.Usage() {
		entry, ok := named[u.Doc]
		if !ok {
			entry = title{ID: kindOther + ":", Kind: kindOther}
		}
		ids[u.Doc] = entry.ID
		t := byID[entry.ID]
		if t == nil {
			t = &entry
			byID[entry.ID] = t
		}
		t.Bytes += u.Bytes
		t.LastUsed = max(t.LastUsed, u.LastUsed.Unix())
	}
	out := make([]title, 0, len(byID))
	for _, t := range byID {
		out = append(out, *t)
	}
	slices.SortFunc(out, func(a, b title) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.ID, b.ID))
	})
	return out, ids, nil
}

func (p *Panel) handleGet(w http.ResponseWriter, r *http.Request) {
	titles, _, err := p.titles(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot read the library")
		return
	}
	limit, idle := p.Store.Limits()
	writeJSON(w, http.StatusOK, view{
		UsedBytes: p.Store.Total(), LimitBytes: limit, ExpireDays: int(idle / (24 * time.Hour)), Titles: titles,
	})
}

// handleClear empties one title, one kind, or with "all" everything.
func (p *Panel) handleClear(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
		All  bool   `json:"all"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || (body.ID == "" && body.Kind == "" && !body.All) {
		writeError(w, http.StatusBadRequest, "say what to delete")
		return
	}
	_, ids, err := p.titles(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot read the library")
		return
	}
	freed := p.Store.Clear(func(doc int64) bool {
		id := ids[doc]
		return body.All || (id != "" && (id == body.ID || strings.HasPrefix(id, body.Kind+":")))
	})
	writeJSON(w, http.StatusOK, map[string]int64{"freed_bytes": freed})
}

func (p *Panel) handleSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		MaxGB      int `json:"max_gb"`
		ExpireDays int `json:"expire_days"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		body.MaxGB < 1 || body.MaxGB > maxLimitGB || body.ExpireDays < 0 || body.ExpireDays > maxExpireDays {
		writeError(w, http.StatusBadRequest, "the limit is at least 1 GB, and the days are 0 to 3650")
		return
	}
	if err := setup.UpdateEnv(p.EnvPath, map[string]string{
		"CACHE_MAX_GB": strconv.Itoa(body.MaxGB), "CACHE_EXPIRE_DAYS": strconv.Itoa(body.ExpireDays),
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "cannot write the settings file")
		return
	}
	p.Store.SetLimits(int64(body.MaxGB)<<30, time.Duration(body.ExpireDays)*24*time.Hour)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
