package jfapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/Aryan-mor/kino/internal/tmdb"
)

const (
	// foundTTL is how long details are kept before they are read again.
	foundTTL = 30 * 24 * time.Hour
	// missingTTL is how soon a title or an episode TMDB did not have is looked up again.
	missingTTL = 24 * time.Hour
	// titleVersion goes up when tmdb.Title gains a field, so titles kept without it are read again.
	titleVersion = 1
)

// Metadata looks titles up. *tmdb.Client does.
type Metadata interface {
	Find(ctx context.Context, title string, year int, series bool) (id int, ok bool, err error)
	Title(ctx context.Context, id int, series bool) (tmdb.Title, error)
	Season(ctx context.Context, series, number int) (tmdb.Season, error)
}

// record is the stored answer for one film, series or season. ID is zero when TMDB has none.
// Asked is the TMDB id the item itself named then, so naming another one asks again.
type record struct {
	ID      int          `json:"id"`
	Asked   int          `json:"asked,omitempty"`
	Version int          `json:"version,omitempty"`
	Title   *tmdb.Title  `json:"title,omitempty"`
	Season  *tmdb.Season `json:"season,omitempty"`
	fetched time.Time
}

func (r record) episode(number int) *tmdb.Episode {
	if r.Season == nil {
		return nil
	}
	for i := range r.Season.Episodes {
		if r.Season.Episodes[i].Number == number {
			return &r.Season.Episodes[i]
		}
	}
	return nil
}

// details keeps what TMDB says about the library. Pages are drawn from memory, and a background
// pass fills it, so a slow TMDB never slows a client.
type details struct {
	source Metadata // nil without an API key
	store  *Store
	log    *slog.Logger
	flight singleflight.Group

	mu      sync.RWMutex
	records map[string]record
	saves   int
}

func loadDetails(ctx context.Context, store *Store, source Metadata, log *slog.Logger) (*details, error) {
	d := &details{source: source, store: store, log: log, records: map[string]record{}}
	err := store.loadMetadata(ctx, func(key, data string, fetched time.Time) {
		var r record
		if json.Unmarshal([]byte(data), &r) == nil {
			r.fetched = fetched
			d.records[key] = r
		}
	})
	return d, err
}

func (d *details) get(n *node) record {
	if n == nil {
		return record{}
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.records[n.Key]
}

// tmdbID is the id of a film or series, from its name or from a lookup.
func (d *details) tmdbID(n *node) int {
	if n == nil {
		return 0
	}
	if n.TMDB > 0 {
		return n.TMDB
	}
	return d.get(n).ID
}

// asks is the TMDB id a lookup of n starts from. Zero means it has to search by title.
func (d *details) asks(n *node) int {
	if n.Kind == kindSeason {
		return d.tmdbID(n.Parent)
	}
	return n.TMDB
}

func (d *details) stale(n *node) bool {
	r := d.get(n)
	age := time.Since(r.fetched)
	if age > foundTTL || r.Asked != d.asks(n) || (r.Title != nil && r.Version != titleVersion) {
		return true
	}
	missing := r.ID == 0
	if n.Kind == kindSeason {
		for _, episode := range n.Children {
			missing = missing || r.episode(episode.Number) == nil
		}
	}
	return missing && age > missingTTL
}

// refresh looks up everything that is new or old. It stops at the first failed lookup, because the
// next one would most likely fail as well.
func (d *details) refresh(ctx context.Context, snap *snapshot) error {
	if d.source == nil {
		return nil
	}
	for _, n := range snap.all() {
		if err := d.ensure(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

// ensure looks up one item if needed. A season needs its series first.
func (d *details) ensure(ctx context.Context, n *node) error {
	if d.source == nil || n == nil || (n.Kind != kindMovie && n.Kind != kindSeries && n.Kind != kindSeason) || !d.stale(n) {
		return nil
	}
	if n.Kind == kindSeason {
		if err := d.ensure(ctx, n.Parent); err != nil {
			return err
		}
	}
	_, err, _ := d.flight.Do(n.Key, func() (any, error) {
		asked := d.asks(n)
		r, err := d.fetch(ctx, n)
		if err != nil && !errors.Is(err, tmdb.ErrNotFound) {
			return nil, err
		}
		r.Asked, r.Version = asked, titleVersion
		return nil, d.save(ctx, n.Key, r)
	})
	return err
}

func (d *details) fetch(ctx context.Context, n *node) (record, error) {
	if n.Kind == kindSeason {
		id := d.tmdbID(n.Parent)
		if id == 0 {
			return record{}, nil
		}
		season, err := d.source.Season(ctx, id, n.Season)
		if err != nil {
			return record{}, err
		}
		return record{ID: id, Season: &season}, nil
	}
	series := n.Kind == kindSeries
	id := n.TMDB
	if id == 0 {
		found, ok, err := d.source.Find(ctx, n.Name, n.Year, series)
		if err != nil || !ok {
			return record{}, err
		}
		id = found
	}
	title, err := d.source.Title(ctx, id, series)
	if err != nil {
		return record{}, err
	}
	d.log.Info("title details read", "title", title.Name, "tmdb", id)
	return record{ID: id, Title: &title}, nil
}

func (d *details) save(ctx context.Context, key string, r record) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	r.fetched = time.Now()
	if err := d.store.saveMetadata(ctx, key, string(raw), r.fetched); err != nil {
		return fmt.Errorf("keep title details: %w", err)
	}
	d.mu.Lock()
	d.records[key] = r
	d.saves++
	d.mu.Unlock()
	return nil
}

// revision changes whenever a record does.
func (d *details) revision() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.saves
}
