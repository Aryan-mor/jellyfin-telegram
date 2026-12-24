package main

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/setup"
	"github.com/Aryan-mor/kino/internal/tgpool"
)

// connectTimeout is short, because a person waits for the panel to answer.
const connectTimeout = 45 * time.Second

// verifyTelegram connects the bots and counts the videos of the channel, for the first setup.
func verifyTelegram(dataDir string, log *slog.Logger) setup.Verifier {
	return func(ctx context.Context, apiID int, apiHash string, channel int64, tokens []string) (setup.Report, error) {
		ctx, cancel := context.WithTimeout(ctx, startupTimeout)
		defer cancel()
		pool, err := startVerifyPool(ctx, dataDir, log, apiID, apiHash, channel, tokens)
		if err != nil {
			return setup.Report{}, err
		}
		report := botReport(pool.Statuses())
		if pool.ReadyCount() == 0 {
			return report, nil
		}
		files, _, err := scanChannel(ctx, pool)
		if err != nil {
			return report, err
		}
		report.Videos = len(files)
		return report, nil
	}
}

// connectBots only connects the bots. The panel does not use the video count, and reading the
// whole channel for it takes minutes while the bots are in a flood wait.
func connectBots(dataDir string, log *slog.Logger) setup.Verifier {
	return func(ctx context.Context, apiID int, apiHash string, channel int64, tokens []string) (setup.Report, error) {
		ctx, cancel := context.WithTimeout(ctx, connectTimeout)
		defer cancel()
		pool, err := startVerifyPool(ctx, dataDir, log, apiID, apiHash, channel, tokens)
		if err != nil {
			return setup.Report{}, err
		}
		return botReport(pool.Statuses()), nil
	}
}

// startVerifyPool connects the bots. The connections close when ctx ends.
func startVerifyPool(ctx context.Context, dataDir string, log *slog.Logger, apiID int, apiHash string, channel int64, tokens []string) (*tgpool.Pool, error) {
	pool, err := tgpool.New(tgpool.Options{
		APIID: apiID, APIHash: apiHash, ChannelID: channel, Tokens: tokens, Concurrency: 1,
		SessionDir: filepath.Join(dataDir, "sessions"), Log: log,
	})
	if err != nil {
		return nil, err
	}
	pool.Start(ctx)
	pool.WaitSettled(ctx)
	return pool, nil
}

func botReport(statuses []tgpool.BotStatus) setup.Report {
	var report setup.Report
	for _, st := range statuses {
		name := "@" + st.Username
		if st.Username == "" {
			name = fmt.Sprintf("bot %d", st.ID)
		}
		problem := botProblem(st)
		if problem == "" {
			report.Channel = st.ChannelTitle
		}
		// A bot with a username did sign in, so whatever is wrong is about the channel.
		needsAdmin := problem != "" && st.Username != ""
		report.Bots = append(report.Bots, setup.BotReport{Name: name, OK: problem == "", Error: problem, NeedsAdmin: needsAdmin})
	}
	return report
}

// botProblem says why a bot cannot be used. Empty means it can.
func botProblem(st tgpool.BotStatus) string {
	if st.Ready {
		if !st.IsAdmin {
			return "is not an admin of the channel"
		}
		return ""
	}
	// A bot with a username did sign in, so only the channel is closed to it.
	if st.Username != "" {
		return "cannot read the channel, make it an admin"
	}
	if st.Err == nil {
		return "Telegram did not answer in time, try again"
	}
	if tgerr.Is(st.Err, "ACCESS_TOKEN_INVALID", "ACCESS_TOKEN_EXPIRED") {
		return "Telegram does not accept this token"
	}
	if wait, ok := tgerr.AsFloodWait(st.Err); ok {
		return fmt.Sprintf("Telegram asks to wait %s, then try again", wait)
	}
	return "could not connect: " + st.Err.Error()
}
