package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/gotd/td/tg"

	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

type fakeOwners struct {
	views []tguser.View
	asked []int64
}

func (f *fakeOwners) Views() []tguser.View { return f.views }

func (f *fakeOwners) Run(ctx context.Context, _ func(context.Context, *tg.Client) (any, error)) (any, error) {
	f.asked = append(f.asked, tguser.UserOf(ctx))
	return nil, nil
}

type fakeState map[string]string

func (s fakeState) StateValue(_ context.Context, key string) (string, error) { return s[key], nil }

func (s fakeState) SetStateValue(_ context.Context, key, value string) error {
	s[key] = value
	return nil
}

func TestABotModeIsTurnedOnByTheAccountThatOwnsTheBot(t *testing.T) {
	const owner = int64(2)
	mode := botMode{name: "mode", key: "mode:", turnOn: func(r *tgsetup.Runner, ctx context.Context, _ string) error {
		account := r.S.(tguser.Account)
		_, _ = r.S.Run(ctx, nil)
		if account.ID != owner {
			return tgsetup.ErrNotOwner
		}
		return nil
	}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	state := fakeState{}
	stranger, away := tguser.View{UserID: 1, Connected: true}, tguser.View{UserID: owner}

	users := &fakeOwners{views: []tguser.View{stranger, away}}
	mode.enable(t.Context(), users, state, "A_bot", log)
	if len(state) != 0 {
		t.Fatalf("the owner was not connected yet, but the answer was kept: %v", state)
	}

	users.views = []tguser.View{stranger}
	mode.enable(t.Context(), users, state, "A_bot", log)
	mode.enable(t.Context(), users, state, "A_bot", log)
	if state["mode:a_bot"] != "no:1" || !slices.Equal(users.asked, []int64{1, 1}) {
		t.Fatalf("state %v, asked %v", state, users.asked)
	}

	away.Connected = true
	users.views = []tguser.View{stranger, away}
	mode.enable(t.Context(), users, state, "A_bot", log)
	if state["mode:a_bot"] != "on" {
		t.Fatalf("the owner signed in, but the state is %v", state)
	}
}

func TestABotWithoutAnyAccountIsNotAnAnswer(t *testing.T) {
	err := botTalkMode.asOwner(t.Context(), &fakeOwners{views: []tguser.View{{UserID: 1}}}, "a_bot")
	if err == nil || errors.Is(err, tgsetup.ErrNotOwner) {
		t.Fatalf("err = %v", err)
	}
}
