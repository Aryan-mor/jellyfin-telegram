package tguser

import (
	"slices"
	"testing"

	"github.com/gotd/td/tg"
)

func TestSavedNotesSkipsDeletedMessages(t *testing.T) {
	got := savedNotes(&tg.MessagesMessages{Messages: []tg.MessageClass{
		&tg.MessageEmpty{ID: 1}, &tg.Message{ID: 2, Message: "a note"},
	}})
	if want := []Saved{{ID: 2, Text: "a note"}}; !slices.Equal(got, want) {
		t.Errorf("notes = %+v", got)
	}
}
