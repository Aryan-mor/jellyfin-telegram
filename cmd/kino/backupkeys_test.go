package main

import (
	"context"
	"errors"
	"testing"

	"github.com/Aryan-mor/kino/internal/backup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const testBackupKey = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

type fakeNotes struct {
	accounts []tguser.View
	texts    map[int]string
	down     error
}

func (f *fakeNotes) Views() []tguser.View   { return f.accounts }
func (f *fakeNotes) Healthy() []tguser.View { return f.accounts }

func (f *fakeNotes) SendSaved(_ context.Context, text string) (int, error) {
	if f.down != nil {
		return 0, f.down
	}
	id := len(f.texts) + 1
	f.texts[id] = text
	return id, nil
}

func (f *fakeNotes) SearchSaved(context.Context, string) ([]tguser.Saved, error) {
	var out []tguser.Saved
	for id, text := range f.texts {
		out = append(out, tguser.Saved{ID: id, Text: text})
	}
	return out, f.down
}

func (f *fakeNotes) SavedText(_ context.Context, id int) (string, error) { return f.texts[id], f.down }

func TestBackupKeysLiveInSavedMessages(t *testing.T) {
	ctx := t.Context()
	notes := &fakeNotes{accounts: []tguser.View{{UserID: 7}}, texts: map[int]string{1: "look up #kinobackupkey later"}}
	keys := &backupKeys{accounts: notes}
	held, err := keys.Keep(ctx, testBackupKey)
	if err != nil || held != (backup.HeldKey{Key: testBackupKey, Account: 7, Message: 2}) {
		t.Fatalf("held = %+v, %v", held, err)
	}
	if found, err := keys.Find(ctx); err != nil || len(found) != 1 || found[0] != held {
		t.Errorf("found = %+v, %v", found, err)
	}
	if ok, err := keys.Holds(ctx, held); !ok || err != nil {
		t.Errorf("holds = %t, %v", ok, err)
	}
	delete(notes.texts, held.Message)
	if ok, err := keys.Holds(ctx, held); ok || err != nil {
		t.Errorf("a deleted message counts: %t, %v", ok, err)
	}
	notes.down = errors.New("offline")
	if _, err := keys.Holds(ctx, held); err == nil {
		t.Error("an account that does not answer looks like a deleted key")
	}
	notes.accounts = []tguser.View{{UserID: 8}}
	if ok, err := keys.Holds(ctx, held); ok || err != nil {
		t.Errorf("an account that signed out: %t, %v", ok, err)
	}
}

func TestBackupKeysNeedAnAccount(t *testing.T) {
	for _, keys := range []*backupKeys{{}, {accounts: &fakeNotes{}}} {
		if _, err := keys.Keep(t.Context(), testBackupKey); !errors.Is(err, backup.ErrNoAccount) {
			t.Errorf("keep gave %v", err)
		}
		if _, err := keys.Find(t.Context()); !errors.Is(err, backup.ErrNoAccount) {
			t.Errorf("find gave %v", err)
		}
	}
}
