package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Aryan-mor/kino/internal/backup"
	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/jfapi"
	"github.com/Aryan-mor/kino/internal/setup"
	"github.com/Aryan-mor/kino/internal/tgpool"
)

const (
	restoreRetry = 30 * time.Second
	restorePace  = 150 * time.Millisecond
)

func catalogFile(cfg config.Config) string { return filepath.Join(cfg.DataDir, "catalog.db") }

func backupStateFile(cfg config.Config) string { return filepath.Join(cfg.DataDir, "backup.json") }

// backupDatabases are what a backup holds: the catalog, and the users of the built-in media server.
// cat and store are nil for a restore, which runs before they are opened.
func backupDatabases(cfg config.Config, cat *catalog.Catalog, store *jfapi.Store) []backup.Database {
	library := backup.Database{
		File: catalogFile(cfg),
		Adopt: func(ctx context.Context, file string) error {
			return catalog.AdoptSnapshot(ctx, file, cfg.ChannelID)
		},
	}
	if cat != nil {
		library.Snapshot = cat.Snapshot
	}
	if !cfg.Standalone() {
		return []backup.Database{library}
	}
	users := backup.Database{File: databaseFile(cfg), Adopt: jfapi.CheckSnapshot}
	if store != nil {
		users.Snapshot = store.Snapshot
	}
	return []backup.Database{library, users}
}

// restoreBackup brings the databases of an earlier installation back from the channel. It returns
// nil when there is nothing to restore. It does not give up while the channel cannot be read,
// because an empty server would then back itself up over the good copy.
func restoreBackup(ctx context.Context, cfg config.Config, pool *tgpool.Pool, wizard *setup.Wizard, log *slog.Logger) (*backup.Copy, error) {
	options := backup.RestoreOptions{
		Databases: backupDatabases(cfg, nil, nil), Source: pool, ChannelID: cfg.ChannelID, Pace: restorePace, Log: log,
	}
	missing, err := backup.Missing(options.Databases)
	if err != nil || len(missing) == 0 {
		return nil, err
	}
	wizard.SetStatus(setup.Status{Stage: "Looking for a backup", Percent: 5, Detail: "Reading your channel."})
	for {
		restored, err := backup.Restore(ctx, options)
		if err == nil {
			return restored, forgetOldLogin(cfg, missing, restored, log)
		}
		log.Warn("cannot read the backup yet, trying again", "err", err)
		wizard.SetStatus(setup.Status{Stage: "Looking for a backup", Percent: 5, Detail: "The channel cannot be read yet: " + err.Error()})
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(restoreRetry):
		}
	}
}

// forgetOldLogin removes a first login that described the users before a restore replaced them.
func forgetOldLogin(cfg config.Config, missing []backup.Database, restored *backup.Copy, log *slog.Logger) error {
	if restored == nil {
		return nil
	}
	log.Info("a backup was restored", "made", restored.At)
	users := slices.ContainsFunc(missing, func(db backup.Database) bool { return db.File == databaseFile(cfg) })
	if !users {
		return nil
	}
	if err := os.Remove(builtinCredentialsFile(cfg)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// openBackup makes the daily backups ready. restored is the copy this start came from, or nil.
func openBackup(cfg config.Config, cat *catalog.Catalog, own *builtin, pool *tgpool.Pool, restored *backup.Copy, log *slog.Logger) (*backup.Service, error) {
	var store *jfapi.Store
	if own != nil {
		store = own.store
	}
	service, err := backup.New(backup.Options{
		Databases: backupDatabases(cfg, cat, store), Channel: pool, ChannelID: cfg.ChannelID,
		StateFile: backupStateFile(cfg), Log: log,
	})
	if err != nil || restored == nil {
		return service, err
	}
	return service, service.Remember(*restored)
}

// runBackups makes a backup whenever one is due, at once after a start too. The very first one
// waits for the library to be read, so that it does not hold an empty catalog.
func runBackups(ctx context.Context, service *backup.Service, synced <-chan struct{}) {
	if !service.HasCopy() {
		select {
		case <-ctx.Done():
			return
		case <-synced:
		}
	}
	repeatWork(ctx, backup.CheckEvery, service.RunDue)
}
