package main

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/Aryan-mor/kino/internal/backup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const (
	backupKeyTag     = "#kinobackupkey"
	backupKeyTimeout = 45 * time.Second
	backupKeyNote    = "\n\nKino made this key for its encrypted backups. Do not delete this message. " +
		"Without it a backup cannot be restored on another computer."
)

var reBackupKey = regexp.MustCompile(backupKeyTag + `\s+([A-Z2-7]{26,})`)

// savedNotes is the Saved Messages of the signed-in accounts. *tguser.Manager is one.
type savedNotes interface {
	Views() []tguser.View
	Healthy() []tguser.View
	SendSaved(ctx context.Context, text string) (int, error)
	SearchSaved(ctx context.Context, query string) ([]tguser.Saved, error)
	SavedText(ctx context.Context, id int) (string, error)
}

// backupKeys keeps the key of the backups in Saved Messages. Only the owner of the account reads
// that chat, and it is still there when this computer is gone.
type backupKeys struct {
	accounts savedNotes // nil when accounts are off
}

func (k *backupKeys) healthy() []tguser.View {
	if k.accounts == nil {
		return nil
	}
	return k.accounts.Healthy()
}

func (k *backupKeys) Find(ctx context.Context) ([]backup.HeldKey, error) {
	ctx, cancel := context.WithTimeout(ctx, backupKeyTimeout)
	defer cancel()
	accounts := k.healthy()
	if len(accounts) == 0 {
		return nil, backup.ErrNoAccount
	}
	var out []backup.HeldKey
	var failed error
	for _, account := range accounts {
		notes, err := k.accounts.SearchSaved(tguser.WithUser(ctx, account.UserID), backupKeyTag)
		failed = errors.Join(failed, err)
		for _, note := range notes {
			if key := backupKeyIn(note.Text); key != "" {
				out = append(out, backup.HeldKey{Key: key, Account: account.UserID, Message: note.ID})
			}
		}
	}
	return out, failed
}

func (k *backupKeys) Keep(ctx context.Context, key string) (backup.HeldKey, error) {
	ctx, cancel := context.WithTimeout(ctx, backupKeyTimeout)
	defer cancel()
	accounts := k.healthy()
	if len(accounts) == 0 {
		return backup.HeldKey{}, backup.ErrNoAccount
	}
	account := accounts[0].UserID
	id, err := k.accounts.SendSaved(tguser.WithUser(ctx, account), backupKeyTag+"\n"+key+backupKeyNote)
	if err != nil {
		return backup.HeldKey{}, err
	}
	if id == 0 {
		return backup.HeldKey{}, errors.New("telegram did not say where it put the key of the backup")
	}
	return backup.HeldKey{Key: key, Account: account, Message: id}, nil
}

func (k *backupKeys) Holds(ctx context.Context, held backup.HeldKey) (bool, error) {
	if k.accounts == nil {
		return false, nil
	}
	signedIn := slices.ContainsFunc(k.accounts.Views(), func(v tguser.View) bool { return v.UserID == held.Account })
	if !signedIn {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, backupKeyTimeout)
	defer cancel()
	text, err := k.accounts.SavedText(tguser.WithUser(ctx, held.Account), held.Message)
	return backupKeyIn(text) == held.Key, err
}

func backupKeyIn(text string) string {
	if m := reBackupKey.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}
