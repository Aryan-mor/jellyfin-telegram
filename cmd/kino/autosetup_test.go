package main

import (
	"testing"

	"github.com/Aryan-mor/kino/internal/tguser"
)

// During setup there is no channel, so an account is picked for being connected, not for its rights.
func TestFirstConnected(t *testing.T) {
	views := []tguser.View{{UserID: 1}, {UserID: 2, Connected: true}}
	if got := firstConnected(views); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
	if got := firstConnected(nil); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}
