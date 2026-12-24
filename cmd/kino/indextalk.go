package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/indextalk"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

// indexTalk sends index messages from a library bot, and from the signed-in account only when
// that bot cannot talk to other bots.
func indexTalk(pool *tgpool.Pool, users *tguser.Manager, log *slog.Logger) *indextalk.Fallback {
	f := &indextalk.Fallback{Log: log}
	if pool != nil {
		f.Bot = pool
	}
	if users != nil {
		f.Account = users
	}
	return f
}

// botMode is a switch in @BotFather that the library bots need. Only the owner of a bot can turn it on.
type botMode struct {
	name   string
	key    string
	turnOn func(*tgsetup.Runner, context.Context, string) error
}

var (
	// The answers under the older key "bot_to_bot:" are wrong: every bot was noted as not ours.
	botTalkMode   = botMode{"bot-to-bot mode", "bot_to_bot_mode:", (*tgsetup.Runner).AllowBotTalk}
	botInlineMode = botMode{"bot inline mode", "bot_inline:", (*tgsetup.Runner).EnableInline}
)

// allowBotTalk turns on Bot-to-Bot Communication Mode for the library bots and for the index
// bots this account owns. A name that is already done is left alone. Failure does not stop
// the program: the account remains the fallback sender.
func allowBotTalk(ctx context.Context, pool *tgpool.Pool, users *tguser.Manager, cat *catalog.Catalog, extra []string, log *slog.Logger) {
	if users == nil {
		return
	}
	go func() {
		if pool != nil {
			wait, cancel := context.WithTimeout(ctx, 2*time.Minute)
			pool.WaitSettled(wait)
			cancel()
		}
		// The accounts connect in the background too. Without one, nobody can ask @BotFather.
		if !waitForAccount(ctx, users, startupTimeout) {
			return
		}
		names := map[string]bool{}
		if pool != nil {
			for _, st := range pool.Statuses() {
				addBotName(names, st.Username)
			}
		}
		for _, name := range extra {
			addBotName(names, name)
		}
		for name := range names {
			if ctx.Err() != nil {
				return
			}
			if have, err := cat.StateValue(ctx, botTalkMode.key+name); err == nil && have == "on" {
				continue
			}
			botTalkMode.enable(ctx, users, cat, name, log)
		}
	}()
}

// botAccounts are the signed-in accounts that may own the bots. *tguser.Manager is one.
type botAccounts interface {
	tguser.Runner
	Views() []tguser.View
}

// botModeState remembers what is done. *catalog.Catalog is one.
type botModeState interface {
	StateValue(ctx context.Context, key string) (string, error)
	SetStateValue(ctx context.Context, key, value string) error
}

// enable turns the mode on for one bot and remembers the outcome. A bot that belongs to none of
// the accounts is not asked about again until another account signs in.
func (m botMode) enable(ctx context.Context, users botAccounts, state botModeState, bot string, log *slog.Logger) {
	key := m.key + strings.ToLower(bot)
	notOurs := "no:" + accountIDs(users)
	if have, err := state.StateValue(ctx, key); err == nil && have == notOurs {
		return
	}
	switch err := m.apply(ctx, users, state, bot); {
	case err == nil:
		log.Info(m.name+" on", "bot", bot)
	case errors.Is(err, tgsetup.ErrNotOwner):
		log.Info(m.name+" left alone, no signed-in account owns the bot", "bot", bot)
	default:
		log.Warn(m.name, "bot", bot, "err", err)
	}
}

// apply turns the mode on now, whatever was noted before, and notes the outcome. A failure that may
// pass is not noted.
func (m botMode) apply(ctx context.Context, users botAccounts, state botModeState, bot string) error {
	key := m.key + strings.ToLower(bot)
	err := m.asOwner(ctx, users, bot)
	switch {
	case err == nil:
		_ = state.SetStateValue(ctx, key, "on")
	case errors.Is(err, tgsetup.ErrNotOwner):
		_ = state.SetStateValue(ctx, key, "no:"+accountIDs(users))
	}
	return err
}

// asOwner asks every account in turn, because any of them may own the bot. ErrNotOwner means that
// all of them answered and none does.
func (m botMode) asOwner(ctx context.Context, users botAccounts, bot string) error {
	var failed error
	for _, v := range users.Views() {
		if !v.Connected {
			failed = errors.Join(failed, fmt.Errorf("account %d is not connected", v.UserID))
			continue
		}
		runner := &tgsetup.Runner{S: tguser.Account{Of: users, ID: v.UserID}}
		err := m.turnOn(runner, ctx, bot)
		if err == nil {
			return nil
		}
		if !errors.Is(err, tgsetup.ErrNotOwner) {
			failed = errors.Join(failed, err)
		}
	}
	if failed != nil {
		return failed
	}
	return tgsetup.ErrNotOwner
}

func accountIDs(users botAccounts) string {
	var ids []string
	for _, v := range users.Views() {
		ids = append(ids, strconv.FormatInt(v.UserID, 10))
	}
	slices.Sort(ids)
	return strings.Join(ids, ",")
}

func addBotName(names map[string]bool, raw string) {
	name := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if name != "" {
		names[strings.ToLower(name)] = true
	}
}

// allowBotInline turns on inline mode (/setinline via @BotFather) for any library bot that does
// not already report BotInlinePlaceholder on Telegram. Failure never stops the server.
func allowBotInline(ctx context.Context, pool *tgpool.Pool, users *tguser.Manager, cat *catalog.Catalog, log *slog.Logger) {
	if users == nil || pool == nil {
		return
	}
	go func() {
		wait, cancel := context.WithTimeout(ctx, 2*time.Minute)
		pool.WaitSettled(wait)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if !waitForAccount(ctx, users, 30*time.Second) {
			return
		}
		for _, st := range pool.Statuses() {
			if ctx.Err() != nil {
				return
			}
			name := strings.TrimPrefix(strings.TrimSpace(st.Username), "@")
			if name == "" || !st.Ready {
				continue
			}
			if st.InlineReady {
				_ = cat.SetStateValue(ctx, botInlineMode.key+strings.ToLower(name), "on")
				continue
			}
			botInlineMode.enable(ctx, users, cat, name, log)
		}
	}()
}

func waitForAccount(ctx context.Context, users *tguser.Manager, limit time.Duration) bool {
	if users == nil {
		return false
	}
	if users.HasAccount() {
		return true
	}
	if !users.HasSaved() {
		return false
	}
	deadline := time.NewTimer(limit)
	defer deadline.Stop()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-deadline.C:
			return users.HasAccount()
		case <-tick.C:
			if users.HasAccount() {
				return true
			}
		}
	}
}
