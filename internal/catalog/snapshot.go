package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Snapshot writes a copy of the catalog to a new file, also while it is in use.
func (c *Catalog) Snapshot(ctx context.Context, file string) error {
	if _, err := c.db.ExecContext(ctx, `VACUUM INTO ?`, file); err != nil {
		return fmt.Errorf("copy the catalog: %w", err)
	}
	return nil
}

// AdoptSnapshot readies a restored copy for this computer. It refuses a damaged one and one of
// another channel. What was measured is forgotten, because the measurements stayed on the old disk.
func AdoptSnapshot(ctx context.Context, file string, channelID int64) (err error) {
	db, err := sql.Open("sqlite", "file:"+file+"?_pragma=journal_mode(DELETE)")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer func() { err = errors.Join(err, db.Close()) }()

	var health string
	if err := db.QueryRowContext(ctx, `PRAGMA quick_check(1)`).Scan(&health); err != nil {
		return err
	}
	if health != "ok" {
		return errors.New("the catalog is damaged: " + health)
	}
	var foreign int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM files WHERE channel_id<>?`, channelID).Scan(&foreign); err != nil {
		return err
	}
	if foreign > 0 {
		return errors.New("the catalog belongs to another channel")
	}
	_, err = db.ExecContext(ctx, `UPDATE files SET probed_at=0, subtitle_outcome='', extract_state='', extract_tries=0`)
	return err
}
