package jfapi

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"sync"
)

// FirstLogin is the account made on the first start. The apps show it until its password changes,
// because an old password on the screen only misleads.
type FirstLogin struct {
	file string

	mu    sync.Mutex
	login Login
}

// NewFirstLogin holds a login that is kept in file.
func NewFirstLogin(file string, login Login) *FirstLogin {
	return &FirstLogin{file: file, login: login}
}

// Get returns the login. It is empty once the password was changed or the account is gone.
func (f *FirstLogin) Get() Login {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.login
}

// forget removes the login, also from the disk, when it is the one of this user.
func (f *FirstLogin) forget(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !strings.EqualFold(f.login.User, name) {
		return nil
	}
	f.login = Login{}
	if err := os.Remove(f.file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
