package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/tgpool"
)

func TestBotProblemNamesTheReason(t *testing.T) {
	login := func(code int, message string) error {
		return fmt.Errorf("bot login: %w", tgerr.New(code, message))
	}
	for name, c := range map[string]struct {
		status tgpool.BotStatus
		want   string
	}{
		"admin":      {tgpool.BotStatus{Username: "a", Ready: true, IsAdmin: true}, ""},
		"not admin":  {tgpool.BotStatus{Username: "a", Ready: true}, "not an admin"},
		"no channel": {tgpool.BotStatus{Username: "a", Err: errors.New("cannot see")}, "cannot read the channel"},
		"bad token":  {tgpool.BotStatus{Err: login(400, "ACCESS_TOKEN_INVALID")}, "does not accept this token"},
		"flood":      {tgpool.BotStatus{Err: login(420, "FLOOD_WAIT_30")}, "wait 30s"},
		"no answer":  {tgpool.BotStatus{}, "did not answer"},
	} {
		got := botProblem(c.status)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestOnlyASignedInBotCanBeMadeAdmin(t *testing.T) {
	report := botReport([]tgpool.BotStatus{
		{Username: "fine", Ready: true, IsAdmin: true},
		{Username: "plain", Ready: true},
		{Username: "outside"},
		{ID: 7},
	})
	for i, want := range []bool{false, true, true, false} {
		if got := report.Bots[i].NeedsAdmin; got != want {
			t.Errorf("%s: NeedsAdmin = %v, want %v", report.Bots[i].Name, got, want)
		}
	}
}
