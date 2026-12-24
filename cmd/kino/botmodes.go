package main

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Aryan-mor/kino/internal/panel"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

// botModes are the @BotFather switches the bots page shows, by the name the panel uses.
var botModes = map[string]botMode{
	panel.BotModeTalk:   botTalkMode,
	panel.BotModeInline: botInlineMode,
}

// status is what was last noted about one bot. Telegram does not tell an account whether
// bot-to-bot mode is on, so anything not noted is unknown rather than off.
func (m botMode) status(ctx context.Context, users botAccounts, state botModeState, bot string) string {
	if bot == "" {
		return panel.BotModeUnknown
	}
	have, err := state.StateValue(ctx, m.key+strings.ToLower(bot))
	switch {
	case err != nil:
		return panel.BotModeUnknown
	case have == "on":
		return panel.BotModeOn
	case users != nil && have == "no:"+accountIDs(users):
		return panel.BotModeNotOwner
	}
	return panel.BotModeUnknown
}

// botModeStatuses reads both switches of one bot. Telegram reports inline mode itself when the bot
// connects, and the note covers a switch turned on since then.
func botModeStatuses(ctx context.Context, users botAccounts, state botModeState, st tgpool.BotStatus) (talk, inline string) {
	name := strings.TrimPrefix(st.Username, "@")
	talk = botTalkMode.status(ctx, users, state, name)
	if st.InlineReady {
		return talk, panel.BotModeOn
	}
	return talk, botInlineMode.status(ctx, users, state, name)
}

// setBotMode turns one switch on for a listed bot, because a person pressed the button.
func setBotMode(pool *tgpool.Pool, users *tguser.Manager, state botModeState) func(*http.Request, int64, string) error {
	return func(r *http.Request, id int64, mode string) error {
		m, ok := botModes[mode]
		if !ok {
			return errors.New("unknown setting")
		}
		if users == nil || !users.HasAccount() {
			return errors.New("sign in a Telegram account first")
		}
		name := ""
		for _, st := range pool.Statuses() {
			if st.ID == id {
				name = strings.TrimPrefix(st.Username, "@")
			}
		}
		if name == "" {
			return errors.New("that bot has not connected yet")
		}
		err := m.apply(tguser.Prioritise(r.Context()), users, state, name)
		if errors.Is(err, tgsetup.ErrNotOwner) {
			return errors.New("no signed-in account owns this bot. Sign in the account that made it")
		}
		return err
	}
}
