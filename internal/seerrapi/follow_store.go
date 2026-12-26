package seerrapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// request_follows is what a series is followed by. future is when somebody turned on the seasons that
// come out later, or 0. seasons_json holds the seasons as TMDB lists
// them, and held_json what an administrator still has to decide. request_episodes lists the episodes
// that ever were in the library, so one that somebody removed is not taken for a new one.
const followSchema = `
CREATE TABLE IF NOT EXISTS request_follows (
	request_id   INTEGER PRIMARY KEY,
	future       INTEGER NOT NULL DEFAULT 0,
	checked_at   INTEGER NOT NULL DEFAULT 0,
	seasons_json TEXT NOT NULL DEFAULT '[]',
	held_json    TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS request_episodes (
	request_id INTEGER NOT NULL,
	season     INTEGER NOT NULL,
	episode    INTEGER NOT NULL,
	PRIMARY KEY (request_id, season, episode)
) WITHOUT ROWID;
`

// follow is what is known about a requested series.
type follow struct {
	checked time.Time
	seasons []listedSeason
	had     map[Episode]bool
}

// follows reads what is known about every requested series, by the id of the request.
func (s *store) follows(ctx context.Context) (map[int64]*follow, error) {
	out := map[int64]*follow{}
	rows, err := s.db.QueryContext(ctx, `SELECT request_id, checked_at, seasons_json FROM request_follows`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, checked int64
		var seasons string
		if err := rows.Scan(&id, &checked, &seasons); err != nil {
			return nil, err
		}
		f := &follow{checked: time.Unix(checked, 0), had: map[Episode]bool{}}
		if err := json.Unmarshal([]byte(seasons), &f.seasons); err != nil {
			return nil, err
		}
		out[id] = f
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	episodes, err := s.db.QueryContext(ctx, `SELECT request_id, season, episode FROM request_episodes`)
	if err != nil {
		return nil, err
	}
	defer episodes.Close()
	for episodes.Next() {
		var id int64
		var e Episode
		if err := episodes.Scan(&id, &e.Season, &e.Number); err != nil {
			return nil, err
		}
		if f := out[id]; f != nil {
			f.had[e] = true
		}
	}
	return out, episodes.Err()
}

// remember records episodes that are in the library.
func (s *store) remember(ctx context.Context, id int64, episodes []Episode) error {
	if len(episodes) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := addEpisodes(ctx, tx, id, episodes); err != nil {
		return err
	}
	return tx.Commit()
}

func addEpisodes(ctx context.Context, db execer, id int64, episodes []Episode) error {
	for _, e := range episodes {
		if _, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO request_episodes(request_id, season, episode) VALUES(?,?,?)`,
			id, e.Season, e.Number); err != nil {
			return err
		}
	}
	return nil
}

// forgetEpisodes lets removed episodes of these seasons be searched again. No seasons means all.
// The next look at the library records those that are still there.
func forgetEpisodes(ctx context.Context, db execer, id int64, seasons []int) error {
	if len(seasons) == 0 {
		_, err := db.ExecContext(ctx, `DELETE FROM request_episodes WHERE request_id=?`, id)
		return err
	}
	for _, season := range seasons {
		if _, err := db.ExecContext(ctx, `DELETE FROM request_episodes WHERE request_id=? AND season=?`, id, season); err != nil {
			return err
		}
	}
	return nil
}

// setFuture turns the seasons that come out later than now on or off. A change makes the next check
// due. Seasons that are on already count from the first time.
func setFuture(ctx context.Context, db execer, id int64, on bool, now time.Time) error {
	var since int64
	if on {
		since = now.Unix()
	}
	_, err := db.ExecContext(ctx, `INSERT INTO request_follows(request_id, future) VALUES(?,?)
		ON CONFLICT(request_id) DO UPDATE SET future=excluded.future, checked_at=0
			WHERE (future<>0)<>(excluded.future<>0)`, id, since)
	return err
}

// follow turns the seasons that come out later on or off for one series.
func (s *store) follow(ctx context.Context, id int64, on bool) error {
	r, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if r.Type != TV {
		return errBadMedia
	}
	return setFuture(ctx, s.db, id, on, s.now())
}

// checked records when TMDB was asked about a request.
func (s *store) checked(ctx context.Context, id int64, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO request_follows(request_id, checked_at) VALUES(?,?)
		ON CONFLICT(request_id) DO UPDATE SET checked_at=excluded.checked_at`, id, at.Unix())
	return err
}

// reopen makes a finished series searched again.
func (s *store) reopen(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE requests SET status=?, status_message='', updated_at=? WHERE id=? AND status='available'`,
		Pending, s.now().Unix(), id)
	return err
}

// learned is what a look at TMDB brought.
type learned struct {
	seasons []listedSeason
	// wanted are the requested seasons with their size now, and those that came out since.
	wanted []Season
	// had are episodes that were in the library before Kino kept a list of them.
	had []Episode
	// approve makes seasons that came out since wait for an administrator.
	approve bool
}

// learn stores what TMDB says about a series.
func (s *store) learn(ctx context.Context, id int64, l learned) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	old, err := scanRequest(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM requests WHERE id=?`, id))
	if err != nil {
		return err
	}
	seasons, added := slices.Clone(l.wanted), []int{}
	for _, season := range old.Seasons {
		if !slices.Contains(numbersOf(l.wanted), season.Number) {
			seasons = append(seasons, season)
		}
	}
	slices.SortFunc(seasons, func(a, b Season) int { return a.Number - b.Number })
	for _, season := range l.wanted {
		if len(old.Seasons) > 0 && !slices.Contains(numbersOf(old.Seasons), season.Number) {
			added = append(added, season.Number)
		}
	}
	listed, err := json.Marshal(l.seasons)
	if err != nil {
		return err
	}
	raw, err := seasonsJSON(seasons)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET seasons_json=? WHERE id=?`, raw, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO request_follows(request_id, checked_at, seasons_json) VALUES(?,?,?)
		ON CONFLICT(request_id) DO UPDATE SET checked_at=excluded.checked_at, seasons_json=excluded.seasons_json`,
		id, s.now().Unix(), string(listed)); err != nil {
		return err
	}
	if err := addEpisodes(ctx, tx, id, l.had); err != nil {
		return err
	}
	if len(added) > 0 && l.approve {
		// A declined season must not come back the next day.
		old.Future = false
		if err := hold(ctx, tx, id, old, added); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// heldBack is what waits for an administrator.
type heldBack struct {
	// Asked are the seasons somebody asked for. None means all.
	Asked []int `json:"asked"`
	// Before is the request as it was approved. It is nil when nothing was approved yet.
	Before *approved `json:"before,omitempty"`
}

type approved struct {
	Seasons []Season `json:"seasons"`
	Future  bool     `json:"future"`
}

type txer interface {
	execer
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func readHeld(ctx context.Context, db txer, id int64) (heldBack, error) {
	var h heldBack
	var raw string
	err := db.QueryRowContext(ctx, `SELECT held_json FROM request_follows WHERE request_id=?`, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && raw == "") {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	return h, json.Unmarshal([]byte(raw), &h)
}

func writeHeld(ctx context.Context, db execer, id int64, raw string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO request_follows(request_id, held_json) VALUES(?,?)
		ON CONFLICT(request_id) DO UPDATE SET held_json=excluded.held_json`, id, raw)
	return err
}

// hold makes a request wait. old is the request before these seasons were asked for.
func hold(ctx context.Context, db txer, id int64, old Request, asked []int) error {
	h := heldBack{Asked: asked}
	switch {
	case old.ID != 0 && old.Approval == "":
		h.Before = &approved{Seasons: old.Seasons, Future: old.Future}
	case old.Approval == Waiting:
		earlier, err := readHeld(ctx, db, id)
		if err != nil {
			return err
		}
		h.Before = earlier.Before
		if len(asked) > 0 && len(earlier.Asked) > 0 {
			h.Asked = append(earlier.Asked, asked...)
		} else {
			h.Asked = nil
		}
	}
	raw, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if err := writeHeld(ctx, db, id, string(raw)); err != nil {
		return err
	}
	return setApproval(ctx, db, id, Waiting)
}

// settleHeld carries out the decision about what waits. It returns the seasons that were asked for.
func settleHeld(ctx context.Context, db txer, id int64, approve bool, now time.Time) ([]int, error) {
	h, err := readHeld(ctx, db, id)
	if err != nil {
		return nil, err
	}
	if err := writeHeld(ctx, db, id, ""); err != nil {
		return nil, err
	}
	if approve {
		return h.Asked, forgetEpisodes(ctx, db, id, h.Asked)
	}
	if h.Before == nil {
		return nil, nil
	}
	raw, err := seasonsJSON(h.Before.Seasons)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `UPDATE requests SET seasons_json=? WHERE id=?`, raw, id); err != nil {
		return nil, err
	}
	if err := setFuture(ctx, db, id, h.Before.Future, now); err != nil {
		return nil, err
	}
	return nil, setApproval(ctx, db, id, "")
}
