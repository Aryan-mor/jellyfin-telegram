package main

import (
	"context"
	"testing"

	"github.com/Aryan-mor/kino/internal/panel"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

type noteState map[string]string

func (n noteState) StateValue(_ context.Context, key string) (string, error) { return n[key], nil }

func (n noteState) SetStateValue(_ context.Context, key, value string) error {
	n[key] = value
	return nil
}

type viewsOnly struct {
	botAccounts
	ids []int64
}

func (v viewsOnly) Views() []tguser.View {
	out := make([]tguser.View, 0, len(v.ids))
	for _, id := range v.ids {
		out = append(out, tguser.View{UserID: id, Connected: true})
	}
	return out
}

func TestBotModeStatuses(t *testing.T) {
	users := viewsOnly{ids: []int64{7}}
	cases := []struct {
		name         string
		state        noteState
		status       tgpool.BotStatus
		talk, inline string
	}{
		{"nothing noted", noteState{}, tgpool.BotStatus{Username: "a_bot"}, panel.BotModeUnknown, panel.BotModeUnknown},
		{"noted on", noteState{"bot_to_bot_mode:a_bot": "on", "bot_inline:a_bot": "on"}, tgpool.BotStatus{Username: "A_Bot"}, panel.BotModeOn, panel.BotModeOn},
		{"telegram reports inline", noteState{}, tgpool.BotStatus{Username: "a_bot", InlineReady: true}, panel.BotModeUnknown, panel.BotModeOn},
		{"not owned", noteState{"bot_to_bot_mode:a_bot": "no:7"}, tgpool.BotStatus{Username: "a_bot"}, panel.BotModeNotOwner, panel.BotModeUnknown},
		{"other accounts since", noteState{"bot_to_bot_mode:a_bot": "no:3"}, tgpool.BotStatus{Username: "a_bot"}, panel.BotModeUnknown, panel.BotModeUnknown},
	}
	for _, c := range cases {
		talk, inline := botModeStatuses(context.Background(), users, c.state, c.status)
		if talk != c.talk || inline != c.inline {
			t.Errorf("%s: got %s %s, want %s %s", c.name, talk, inline, c.talk, c.inline)
		}
	}
}

func TestBotModeApplyNotesSuccessAndRefusal(t *testing.T) {
	for _, c := range []struct {
		answer error
		want   string
	}{{nil, "on"}, {tgsetup.ErrNotOwner, "no:1"}} {
		m := botMode{key: "k:", turnOn: func(*tgsetup.Runner, context.Context, string) error { return c.answer }}
		state := noteState{"k:a_bot": "no:9"}
		users := &fakeOwners{views: []tguser.View{{UserID: 1, Connected: true}}}
		_ = m.apply(context.Background(), users, state, "a_bot")
		if got := state["k:a_bot"]; got != c.want {
			t.Errorf("answer %v: noted %q, want %q", c.answer, got, c.want)
		}
	}
}

// A person pressing the button asks again, even for a bot noted as not ours.
func TestBotModeApplyIgnoresTheNoteAndRecordsTheAnswer(t *testing.T) {
	state := noteState{"bot_to_bot_mode:a_bot": "no:1"}
	users := &fakeOwners{views: []tguser.View{{UserID: 1}}}
	if err := botTalkMode.apply(context.Background(), users, state, "A_Bot"); err == nil {
		t.Fatal("an account that is not connected must give an error")
	}
	if got := state["bot_to_bot_mode:a_bot"]; got != "no:1" {
		t.Errorf("a passing failure changed the note to %q", got)
	}
}
