package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/chanindex"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/newsfeed"
	"github.com/Aryan-mor/kino/internal/setup"
	"github.com/Aryan-mor/kino/internal/tgsource"
	"github.com/Aryan-mor/kino/internal/tguser"
)

// setupDiscover lets first-run setup search the channel index with the signed-in account.
func setupDiscover(auto *autoSetup, log *slog.Logger) setup.DiscoverFunc {
	return func(ctx context.Context, tag string, page int) (any, error) {
		if auto == nil || !auto.SignedIn() {
			return nil, errSignInFirst
		}
		idx := &chanindex.Client{Bot: config.DefaultChannelIndexBot, TG: auto}
		if log != nil {
			log.Info("setup channel index", "tag", tag, "page", page)
		}
		return discoverChannels(ctx, idx, tag, page)
	}
}

var errSignInFirst = errors.New("sign in first")

type directOnboard interface {
	Settings(ctx context.Context) (tgsource.Settings, error)
	Save(ctx context.Context, next tgsource.Settings) error
	Add(ctx context.Context, input string) (catalog.Source, error)
}

type newsOnboard interface {
	Settings(ctx context.Context) (newsfeed.Settings, error)
	Save(ctx context.Context, next newsfeed.Settings) error
	Add(ctx context.Context, input string) (catalog.Source, error)
}

// applyOnboardingSources reads the first-run channel choices, applies them once, then deletes the file.
func applyOnboardingSources(ctx context.Context, dataDir string, sources directOnboard, news newsOnboard, users *tguser.Manager, log *slog.Logger) {
	src, ok, err := setup.ReadOnboarding(dataDir)
	if err != nil {
		if log != nil {
			log.Warn("onboarding channels", "err", err)
		}
		return
	}
	if !ok {
		return
	}
	needDirect := src.Direct.Enabled || len(src.Direct.Channels) > 0
	needNews := src.News.Enabled || len(src.News.Channels) > 0
	if (needDirect && sources == nil) || (needNews && news == nil) {
		if log != nil {
			log.Warn("onboarding channels wait for a signed-in account")
		}
		return
	}
	if users != nil && (len(src.Direct.Channels) > 0 || len(src.News.Channels) > 0) {
		waitForAccount(ctx, users, startupTimeout)
	}
	if err := applyDirectOnboarding(ctx, sources, src.Direct, log); err != nil {
		if log != nil {
			log.Warn("onboarding direct channels", "err", err)
		}
		return
	}
	if err := applyNewsOnboarding(ctx, news, src.News, log); err != nil {
		if log != nil {
			log.Warn("onboarding news channels", "err", err)
		}
		return
	}
	if err := setup.RemoveOnboarding(dataDir); err != nil && log != nil {
		log.Warn("onboarding channels file", "err", err)
	}
}

func applyDirectOnboarding(ctx context.Context, sources directOnboard, pick setup.ChannelPick, log *slog.Logger) error {
	if sources == nil {
		return nil
	}
	cur, err := sources.Settings(ctx)
	if err != nil {
		return err
	}
	if pick.Enabled || len(pick.Channels) > 0 {
		cur.Enabled = pick.Enabled
		cur.AutoAdd = pick.AutoAdd
		if err := sources.Save(ctx, cur); err != nil {
			return err
		}
	}
	for _, ch := range pick.Channels {
		if _, err := sources.Add(ctx, ch); err != nil && log != nil {
			log.Warn("onboarding direct channel", "channel", ch, "err", err)
		}
	}
	return nil
}

func applyNewsOnboarding(ctx context.Context, news newsOnboard, pick setup.ChannelPick, log *slog.Logger) error {
	if news == nil {
		return nil
	}
	cur, err := news.Settings(ctx)
	if err != nil {
		return err
	}
	if pick.Enabled || len(pick.Channels) > 0 {
		cur.Enabled = pick.Enabled
		cur.AutoAdd = pick.AutoAdd
		if err := news.Save(ctx, cur); err != nil {
			return err
		}
	}
	for _, ch := range pick.Channels {
		if _, err := news.Add(ctx, ch); err != nil && log != nil {
			log.Warn("onboarding news channel", "channel", ch, "err", err)
		}
	}
	return nil
}
