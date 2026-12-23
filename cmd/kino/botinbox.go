package main

import (
	"context"
	"log/slog"

	"github.com/Aryan-mor/kino/internal/botinbox"
	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/indexer"
	"github.com/Aryan-mor/kino/internal/jellyfin"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/newsfeed"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tguser"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

// startBotInbox lets people send videos to the bots. The result carries a mark after each added
// file, so the sync loop probes it and prepares its subtitles without waiting for its next turn.
func startBotInbox(ctx context.Context, cfg config.Config, envPath string, pool *tgpool.Pool, cat *catalog.Catalog, users *tguser.Manager, hub *groupHub, idx *indexer.Indexer, resolver *newsfeed.Resolver, turn *newsfeed.Turn, log *slog.Logger) <-chan struct{} {
	added := make(chan struct{}, 1)
	if err := clearHeld(ctx, cat, pool); err != nil {
		log.Warn("cannot clear staging posts", "err", err)
	}
	fetch := &linkFetch{users: users, pool: pool, cat: cat, resolver: resolver, turn: turn}
	var jf *jellyfin.Client
	var titles botinbox.Titles
	if cfg.JellyfinEnabled() {
		jf = jellyfin.New(cfg.JellyfinURL, cfg.JellyfinAPIKey)
		titles = jellyfin.Identifier{Client: jf}
	} else if own := titleLookup(cfg); own != nil {
		titles = own
	}
	publisher := &botinbox.Publisher{
		Catalog: cat, Channel: pool, Indexer: idx,
		Signer: func() botinbox.Signer {
			// A nil service inside a non-nil interface would look like a running library.
			if svc := hub.Get(); svc != nil {
				return svc
			}
			return nil
		},
		Added: func(ctx context.Context) {
			if jf != nil {
				if err := jf.RefreshLibrary(ctx); err != nil {
					log.Warn("cannot ask Jellyfin to read the library", "err", err)
				}
			}
			select {
			case added <- struct{}{}:
			default:
			}
		},
	}
	svc := botinbox.New(botinbox.Service{
		Bot: pool, Titles: titles, Search: tmdb.New(cfg.TMDBAPIKey), Log: log,
		Publish: func(ctx context.Context, it botinbox.Item) (media.File, bool, error) {
			return publisher.Publish(tguser.Prioritise(ctx), it)
		},
		Allowed: func(userID int64, username string) bool {
			return signedIn(users, userID) || botinbox.LoadSenders(envPath).Allows(userID, username)
		},
		Fetch: fetch.Open,
		NewsWait: func() {
			if turn != nil {
				turn.Ask()
			}
		},
		NewsDone: func() {
			if turn != nil {
				turn.Release()
			}
		},
	})
	go svc.Run(ctx)
	pool.OnPrivate(ctx, svc.Receive)
	return added
}

func signedIn(users *tguser.Manager, userID int64) bool {
	if users == nil {
		return false
	}
	for _, v := range users.Views() {
		if v.UserID == userID {
			return true
		}
	}
	return false
}
