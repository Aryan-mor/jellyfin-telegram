package jfapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// errNoAccounts means a file is not a database of this server, or one nobody could manage.
var errNoAccounts = errors.New("the file holds no administrator")

// Snapshot writes a copy of the database to a new file, also while it is in use. The title details
// are left out, because they are large and come back by themselves.
func (s *Store) Snapshot(ctx context.Context, file string) error {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, file); err != nil {
		return fmt.Errorf("copy the database: %w", err)
	}
	return withDatabase(file, func(db *sql.DB) error {
		_, err := db.ExecContext(ctx, `DELETE FROM metadata; VACUUM`)
		return err
	})
}

// CheckSnapshot reports whether file is a whole database with somebody who can manage the server.
func CheckSnapshot(ctx context.Context, file string) error {
	return withDatabase(file, func(db *sql.DB) error {
		var state string
		if err := db.QueryRowContext(ctx, `PRAGMA quick_check(1)`).Scan(&state); err != nil {
			return err
		}
		if state != "ok" {
			return errors.New("the database is damaged: " + state)
		}
		var admins int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_admin=1`).Scan(&admins); err != nil {
			return errNoAccounts
		}
		if admins == 0 {
			return errNoAccounts
		}
		return nil
	})
}

// withDatabase opens a file that nothing else uses. It leaves no journal beside it.
func withDatabase(file string, use func(*sql.DB) error) (err error) {
	db, err := sql.Open("sqlite", "file:"+file+"?_pragma=journal_mode(DELETE)")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer func() { err = errors.Join(err, db.Close()) }()
	return use(db)
}
