package seerrapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const schema = `
CREATE TABLE IF NOT EXISTS requests (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	media_type     TEXT NOT NULL CHECK (media_type IN ('movie', 'tv')),
	tmdb_id        INTEGER NOT NULL,
	title          TEXT NOT NULL DEFAULT '',
	year           INTEGER NOT NULL DEFAULT 0,
	poster_path    TEXT NOT NULL DEFAULT '',
	seasons_json   TEXT NOT NULL DEFAULT '[]',
	status         TEXT NOT NULL CHECK (status IN ('pending', 'searching', 'available', 'failed')),
	status_message TEXT NOT NULL DEFAULT '',
	requested_by   TEXT NOT NULL DEFAULT '',
	created_at     INTEGER NOT NULL,
	updated_at     INTEGER NOT NULL,
	UNIQUE (media_type, tmdb_id)
);
CREATE TABLE IF NOT EXISTS seerr_users (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id TEXT NOT NULL UNIQUE
);
`

// MediaType is what a request is about.
type MediaType string

// The media types, as Seerr names them.
const (
	Movie MediaType = "movie"
	TV    MediaType = "tv"
)

func typeOf(series bool) MediaType {
	if series {
		return TV
	}
	return Movie
}

// Status is how far a request is.
type Status string

// The states of a request.
const (
	// Pending waits for a search.
	Pending Status = "pending"
	// Searching is being looked for, or was found and is on its way into the library.
	Searching Status = "searching"
	// Available is in the library.
	Available Status = "available"
	// Failed was not found. Kino looks again later.
	Failed Status = "failed"
)

// ErrNotFound means there is no such request.
var ErrNotFound = errors.New("no such request")

// Season is one season of a request. Episodes is zero when nobody could tell how many it has.
type Season struct {
	Number   int `json:"number"`
	Episodes int `json:"episodes,omitempty"`
}

// Request is one title a person asked for. A series without seasons means the whole series.
type Request struct {
	ID         int64
	Type       MediaType
	TMDB       int
	Title      string
	Year       int
	PosterPath string
	Seasons    []Season
	Status     Status
	Message    string
	// RequestedBy is the id of a user of the media server.
	RequestedBy string
	Created     time.Time
	Updated     time.Time
}

func (r Request) key() mediaKey { return mediaKey{r.Type, r.TMDB} }

type mediaKey struct {
	kind MediaType
	tmdb int
}

// store keeps the requests. It shares the database of the media server.
type store struct {
	db  *sql.DB
	now func() time.Time
}

func openStore(ctx context.Context, db *sql.DB) (*store, error) {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, fmt.Errorf("apply request schema: %w", err)
	}
	return &store{db: db, now: time.Now}, nil
}

const columns = `id, media_type, tmdb_id, title, year, poster_path, seasons_json, status, status_message, requested_by, created_at, updated_at`

func scanRequest(row interface{ Scan(...any) error }) (Request, error) {
	var r Request
	var seasons string
	var created, updated int64
	err := row.Scan(&r.ID, &r.Type, &r.TMDB, &r.Title, &r.Year, &r.PosterPath, &seasons, &r.Status, &r.Message, &r.RequestedBy, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, ErrNotFound
	}
	if err != nil {
		return Request{}, err
	}
	r.Created, r.Updated = time.Unix(created, 0).UTC(), time.Unix(updated, 0).UTC()
	return r, json.Unmarshal([]byte(seasons), &r.Seasons)
}

// list returns every request, newest first.
func (s *store) list(ctx context.Context) ([]Request, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+columns+` FROM requests ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *store) get(ctx context.Context, id int64) (Request, error) {
	return scanRequest(s.db.QueryRowContext(ctx, `SELECT `+columns+` FROM requests WHERE id=?`, id))
}

// save adds a request. There is one per title, so asking again adds the new seasons to it. inLibrary
// tells whether these seasons, or the film, are already there. fresh reports that something has to
// be looked for: the request is new, asks for more, failed before, or its files are gone.
func (s *store) save(ctx context.Context, want Request, inLibrary func([]Season) bool) (saved Request, fresh bool, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Request{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	now := s.now().UTC().Truncate(time.Second)
	old, err := scanRequest(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM requests WHERE media_type=? AND tmdb_id=?`, want.Type, want.TMDB))
	switch {
	case errors.Is(err, ErrNotFound):
		want.Created = now
	case err != nil:
		return Request{}, false, err
	default:
		want.Seasons, want.RequestedBy, want.Created = mergeSeasons(old.Seasons, want.Seasons), old.RequestedBy, old.Created
	}
	want.Status = Pending
	if inLibrary(want.Seasons) {
		want.Status = Available
	}
	active := old.Status == Pending || old.Status == Searching
	if slices.Equal(want.Seasons, old.Seasons) && (want.Status == old.Status || (active && want.Status == Pending)) {
		return old, false, nil
	}
	seasons, err := seasonsJSON(want.Seasons)
	if err != nil {
		return Request{}, false, err
	}
	saved, err = scanRequest(tx.QueryRowContext(ctx, `
		INSERT INTO requests(media_type, tmdb_id, title, year, poster_path, seasons_json, status, status_message, requested_by, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(media_type, tmdb_id) DO UPDATE SET
			title=CASE WHEN excluded.title<>'' THEN excluded.title ELSE title END,
			year=CASE WHEN excluded.year<>0 THEN excluded.year ELSE year END,
			poster_path=CASE WHEN excluded.poster_path<>'' THEN excluded.poster_path ELSE poster_path END,
			seasons_json=excluded.seasons_json, status=excluded.status, status_message=excluded.status_message,
			updated_at=excluded.updated_at
		RETURNING `+columns,
		want.Type, want.TMDB, want.Title, want.Year, want.PosterPath, seasons, want.Status, want.Message, want.RequestedBy,
		want.Created.Unix(), now.Unix()))
	if err != nil {
		return Request{}, false, err
	}
	return saved, saved.Status == Pending, tx.Commit()
}

func seasonsJSON(seasons []Season) (string, error) {
	if len(seasons) == 0 {
		return "[]", nil
	}
	raw, err := json.Marshal(seasons)
	return string(raw), err
}

// mergeSeasons adds the seasons of a second request to those of the first. No seasons means the
// whole series, which already covers every other one.
func mergeSeasons(old, more []Season) []Season {
	if len(old) == 0 || len(more) == 0 {
		return nil
	}
	size := map[int]int{}
	for _, s := range slices.Concat(old, more) {
		size[s.Number] = max(size[s.Number], s.Episodes)
	}
	out := make([]Season, 0, len(size))
	for number, episodes := range size {
		out = append(out, Season{Number: number, Episodes: episodes})
	}
	slices.SortFunc(out, func(a, b Season) int { return a.Number - b.Number })
	return out
}

// setStatus moves a request on. One that is in the library stays there.
func (s *store) setStatus(ctx context.Context, key mediaKey, status Status, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE requests SET status=?, status_message=?, updated_at=?
		WHERE media_type=? AND tmdb_id=? AND status<>'available' AND (status<>? OR status_message<>?)`,
		status, message, s.now().Unix(), key.kind, key.tmdb, status, message)
	return err
}

// describe fills in the name of a request that was made while TMDB did not answer.
func (s *store) describe(ctx context.Context, r Request) error {
	seasons, err := seasonsJSON(r.Seasons)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE requests SET title=?, year=?, poster_path=?,
		seasons_json=CASE WHEN seasons_json='[]' THEN ? ELSE seasons_json END WHERE id=?`,
		r.Title, r.Year, r.PosterPath, seasons, r.ID)
	return err
}

func (s *store) delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM requests WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// userNumber is the number Seerr clients know a user by. It is made once and then kept.
func (s *store) userNumber(ctx context.Context, userID string) (int64, error) {
	var n int64
	find := func() error {
		return s.db.QueryRowContext(ctx, `SELECT id FROM seerr_users WHERE user_id=?`, userID).Scan(&n)
	}
	if err := find(); !errors.Is(err, sql.ErrNoRows) {
		return n, err
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO seerr_users(user_id) VALUES(?) ON CONFLICT(user_id) DO NOTHING`, userID); err != nil {
		return 0, err
	}
	err := find()
	return n, err
}
