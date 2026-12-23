package jfapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Login is the account made on the first start.
type Login struct {
	User     string `json:"user"`
	Password string `json:"password"`
}

// EnsureAdmin makes the first account when there is none. An empty password means a random one. The
// login is written to file, so the person can look it up. Later starts read it back. It is empty
// when the file is gone.
func EnsureAdmin(ctx context.Context, store *Store, file, name, password string) (Login, error) {
	users, err := store.Users(ctx)
	if err != nil {
		return Login{}, err
	}
	if len(users) > 0 {
		return readLogin(file)
	}
	login := Login{User: name, Password: password}
	if login.Password == "" {
		login.Password = randomHex(8)
	}
	raw, err := json.MarshalIndent(login, "", "  ")
	if err != nil {
		return Login{}, err
	}
	// The file comes first. An account whose random password was lost could never be used.
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		return Login{}, fmt.Errorf("keep the first login: %w", err)
	}
	if _, err := store.CreateUser(ctx, login.User, login.Password, true); err != nil {
		return Login{}, fmt.Errorf("create the first user: %w", err)
	}
	return login, nil
}

func readLogin(file string) (Login, error) {
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return Login{}, nil
	}
	if err != nil {
		return Login{}, err
	}
	var login Login
	return login, json.Unmarshal(raw, &login)
}
