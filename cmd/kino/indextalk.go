package main

import (
	"context"
	"errors"
	"log/slog"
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
		if ctx.Err() != nil {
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
		runner := &tgsetup.Runner{S: users}
		for name := range names {
			if ctx.Err() != nil {
				return
			}
			key := "bot_to_bot:" + strings.ToLower(name)
			if cat != nil {
				have, err := cat.StateValue(ctx, key)
				if err == nil && (have == "on" || have == "no") {
					continue
				}
			}
			err := runner.AllowBotTalk(ctx, name)
			switch {
			case err == nil:
				if log != nil {
					log.Info("bot-to-bot mode on", "bot", name)
				}
				rememberBotTalk(ctx, cat, key, "on")
			case errors.Is(err, tgsetup.ErrNotOwner):
				if log != nil {
					log.Info("bot-to-bot mode left alone, this account does not own the bot", "bot", name)
				}
				rememberBotTalk(ctx, cat, key, "no")
			default:
				if log != nil {
					log.Warn("bot-to-bot mode", "bot", name, "err", err)
				}
			}
		}
	}()
}

func addBotName(names map[string]bool, raw string) {
	name := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if name != "" {
		names[strings.ToLower(name)] = true
	}
}

func rememberBotTalk(ctx context.Context, cat *catalog.Catalog, key, value string) {
	if cat == nil {
		return
	}
	_ = cat.SetStateValue(ctx, key, value)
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
		runner := &tgsetup.Runner{S: users}
		for _, st := range pool.Statuses() {
			if ctx.Err() != nil {
				return
			}
			name := strings.TrimPrefix(strings.TrimSpace(st.Username), "@")
			if name == "" || !st.Ready {
				continue
			}
			key := "bot_inline:" + strings.ToLower(name)
			if st.InlineReady {
				rememberBotTalk(ctx, cat, key, "on")
				continue
			}
			if cat != nil {
				if have, err := cat.StateValue(ctx, key); err == nil && have == "no" {
					continue
				}
			}
			enableInlineForBot(ctx, runner, cat, name, log)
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

// enableInlineForBot calls @BotFather /setinline for one bot and logs the outcome gracefully.
func enableInlineForBot(ctx context.Context, runner *tgsetup.Runner, cat *catalog.Catalog, username string, log *slog.Logger) {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if name == "" || runner == nil {
		return
	}
	key := "bot_inline:" + strings.ToLower(name)
	err := runner.EnableInline(ctx, name)
	switch {
	case err == nil:
		if log != nil {
			log.Info("bot inline mode on", "bot", name)
		}
		rememberBotTalk(ctx, cat, key, "on")
	case errors.Is(err, tgsetup.ErrNotOwner):
		if log != nil {
			log.Info("bot inline mode left alone, this account does not own the bot", "bot", name)
		}
		rememberBotTalk(ctx, cat, key, "no")
	default:
		if log != nil {
			log.Warn("bot inline mode", "bot", name, "err", err)
		}
	}
}
