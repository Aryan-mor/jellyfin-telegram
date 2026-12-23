package jfapi

import (
	"context"
	"fmt"
)

// Login is the account made on the first start.
type Login struct {
	User     string `json:"user"`
	Password string `json:"password"`
}

// EnsureAdmin makes the first account when there is none. An empty password means a random one. The
// login is written to file, so the person can look it up. Later starts read it back, and take over a
// password that was changed in it. The login is empty when the file is gone. ErrLoginFile means that
// only the file is wrong.
func EnsureAdmin(ctx context.Context, store *Store, file, name, password string) (Login, error) {
	users, err := store.Users(ctx)
	if err != nil {
		return Login{}, err
	}
	if len(users) > 0 {
		return adoptLogin(ctx, store, file)
	}
	login := Login{User: name, Password: password}
	if login.Password == "" {
		login.Password = randomHex(8)
	}
	// The file comes first. An account whose random password was lost could never be used.
	if err := login.write(file); err != nil {
		return Login{}, fmt.Errorf("keep the first login: %w", err)
	}
	if _, err := store.CreateUser(ctx, login.User, login.Password, true); err != nil {
		return Login{}, fmt.Errorf("create the first user: %w", err)
	}
	return login, nil
}
