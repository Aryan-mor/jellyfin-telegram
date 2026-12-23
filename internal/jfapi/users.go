package jfapi

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Account is a user with what the people who manage the server want to know.
type Account struct {
	User
	// Devices is how many devices are signed in.
	Devices int
	// LastSeen is the last use of any of them, zero without one.
	LastSeen time.Time
}

// User returns the account with this id, or ErrNoUser.
func (s *Store) User(ctx context.Context, id string) (User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoUser
	}
	return u, err
}

// Accounts lists every account with its devices, oldest first.
func (s *Store) Accounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.id, u.name, u.is_admin, u.created_at, COUNT(t.token_hash), COALESCE(MAX(t.last_seen_at), 0)
		FROM users u LEFT JOIN tokens t ON t.user_id=u.id GROUP BY u.id ORDER BY u.created_at, u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var a Account
		var seen int64
		if a.User, err = scanUser(rows, &a.Devices, &seen); err != nil {
			return nil, err
		}
		if seen > 0 {
			a.LastSeen = time.Unix(seen, 0).UTC()
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SetPassword changes a password and signs every device of the user out.
func (s *Store) SetPassword(ctx context.Context, id, password string) error {
	if password == "" {
		return errNoPassword
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return s.changeUser(ctx, id, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=? WHERE id=?`, hash, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM tokens WHERE user_id=?`, id)
		return err
	})
}

// SetAdmin gives or takes the right to manage the server.
func (s *Store) SetAdmin(ctx context.Context, id string, admin bool) error {
	return s.changeUser(ctx, id, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE users SET is_admin=? WHERE id=?`, admin, id)
		return err
	})
}

// DeleteUser removes an account, its devices and what it watched.
func (s *Store) DeleteUser(ctx context.Context, id string) error {
	return s.changeUser(ctx, id, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id=?`, id)
		return err
	})
}

// changeUser runs one change of an existing account, and takes it back when no administrator is left.
func (s *Store) changeUser(ctx context.Context, id string, change func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var found int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id=?`, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoUser
	}
	if err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return err
	}
	var admins int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_admin=1`).Scan(&admins); err != nil {
		return err
	}
	if admins == 0 {
		return ErrLastAdmin
	}
	return tx.Commit()
}
