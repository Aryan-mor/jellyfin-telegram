package main

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/Aryan-mor/kino/internal/blockstore"
	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/extsubs"
	"github.com/Aryan-mor/kino/internal/gateway"
	"github.com/Aryan-mor/kino/internal/jfapi"
	"github.com/Aryan-mor/kino/internal/library"
	"github.com/Aryan-mor/kino/internal/managed"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/prepare"
	"github.com/Aryan-mor/kino/internal/seerrapi"
	"github.com/Aryan-mor/kino/internal/subtitles"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tguser"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

// metadataEvery is how often new titles are looked up.
const metadataEvery = time.Minute

// preparer gets new files ready for playback. *jellyfin.Prober does it through an external
// Jellyfin, and ownFiles for the built-in media server.
type preparer interface {
	Run(ctx context.Context, refresh bool) error
	RefreshMetadata(ctx context.Context, changed []media.File) error
}

// ownFiles prepares files for the built-in media server.
type ownFiles struct {
	worker *prepare.Worker
	api    *jfapi.Server
}

func (o ownFiles) Run(ctx context.Context, _ bool) error { return o.worker.Run(ctx) }

func (o ownFiles) RefreshMetadata(ctx context.Context, _ []media.File) error {
	return o.api.RefreshMetadata(ctx)
}

// builtin is Kino's own media server and what belongs to it.
type builtin struct {
	api   *jfapi.Server
	store *jfapi.Store
	subs  *extsubs.Store
	login managed.Credentials
	// queue holds what people ask for, and asked hands it to the Telegram search.
	queue *seerrapi.Service
	asked *requestQueue
}

func builtinCredentialsFile(cfg config.Config) string {
	return filepath.Join(cfg.DataDir, "kino-credentials.json")
}

// openBuiltin starts the built-in media server over the main catalog and, when there is one, the
// personal one. The caller closes its store.
func openBuiltin(ctx context.Context, cfg config.Config, cat, homeCat *catalog.Catalog, pool *tgpool.Pool, streams *gateway.FileServer, log *slog.Logger) (*builtin, error) {
	store, err := jfapi.OpenStore(filepath.Join(cfg.DataDir, "kino.db"))
	if err != nil {
		return nil, fmt.Errorf("open the user database: %w", err)
	}
	b := &builtin{store: store}
	if err := b.start(ctx, cfg, cat, homeCat, pool, streams, log); err != nil {
		store.Close()
		return nil, err
	}
	return b, nil
}

func (b *builtin) start(ctx context.Context, cfg config.Config, cat, homeCat *catalog.Catalog, pool *tgpool.Pool, streams *gateway.FileServer, log *slog.Logger) error {
	login, err := jfapi.EnsureAdmin(ctx, b.store, builtinCredentialsFile(cfg), cfg.AdminUser, cfg.AdminPassword)
	if err != nil {
		return err
	}
	b.login = managed.Credentials{User: login.User, Password: login.Password}
	b.subs = &extsubs.Store{
		Dir: filepath.Join(cfg.DataDir, "subtitles"), Catalog: cat, Channel: pool, ChannelID: cfg.ChannelID,
		Language: cfg.SubtitleLanguage, Log: log,
	}
	options := jfapi.Options{
		Store: b.store, Files: []jfapi.Files{cat}, Streams: streams, Subtitles: b.subs, ChannelID: cfg.ChannelID,
		Thumbnail: pool.Thumbnail, ImageDir: filepath.Join(cfg.DataDir, "images"), LibraryDir: cfg.LibraryDir,
		Language: cfg.SubtitleLanguage, Log: log,
	}
	if homeCat != nil {
		options.Files = append(options.Files, homeCat)
	}
	requests := seerrapi.Options{Accounts: b.store, Log: log}
	titles := titleLookup(cfg)
	if titles != nil {
		options.Metadata, requests.Titles = titles, titles
	} else {
		log.Info("TMDB_API_KEY is not set, so titles have no posters or descriptions")
	}
	if b.api, err = jfapi.New(ctx, options); err != nil {
		return err
	}
	requests.Users, requests.Library = b.api, b.api
	if b.queue, err = seerrapi.New(ctx, requests); err != nil {
		return err
	}
	b.asked = newRequestQueue(b.queue, titles, log)
	b.queue.OnRequest(b.asked.search)
	return nil
}

// panel serves the request queue and the connection details to the desktop app.
func (b *builtin) panel(cfg config.Config, cache *blockstore.Store) *seerrapi.Panel {
	file := builtinCredentialsFile(cfg)
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	return &seerrapi.Panel{
		Service: b.queue, URLs: func() []string { return reachableAddresses(cfg.GatewayListen) },
		CredentialsFile: file, AdminUsername: b.login.User, AdminPassword: b.login.Password,
		Cache: func() (int64, int64) { return cache.Used(), cfg.CacheBytes },
	}
}

// titleLookup is where the built-in media server finds titles. It uses TMDB_API_KEY when set,
// falling back to the built-in default TMDB key, and is nil with an external Jellyfin.
func titleLookup(cfg config.Config) *tmdb.Client {
	if !cfg.Standalone() {
		return nil
	}
	key := tmdb.EffectiveKey(cfg.TMDBAPIKey)
	if key == "" {
		return nil
	}
	return tmdb.New(key)
}

// refreshMetadata keeps the title details of new files coming until ctx ends.
func (b *builtin) refreshMetadata(ctx context.Context, log *slog.Logger) {
	repeatWork(ctx, metadataEvery, func(work context.Context) {
		if err := b.api.RefreshMetadata(work); err != nil && work.Err() == nil {
			log.Warn("cannot read title details", "err", err)
		}
		if err := b.queue.Refresh(work); err != nil && work.Err() == nil {
			log.Warn("cannot refresh the requests", "err", err)
		}
	})
}

// preparer measures new files and finds their subtitles. ffprobe is used when it is installed.
func (b *builtin) preparer(ctx context.Context, cfg config.Config, envPath string, cat *catalog.Catalog, pool *tgpool.Pool, users *tguser.Manager, engine *gateway.Engine, lib *library.Library, log *slog.Logger) (preparer, error) {
	worker := &prepare.Worker{
		Catalog: cat, Store: b.subs, Window: engine, StreamURL: lib.StreamURL, Settings: envPath, Log: log,
		Titles: func(ctx context.Context, f media.File) prepare.IDs {
			id, imdb := b.api.TitleIDs(ctx, f)
			return prepare.IDs{TMDB: id, IMDb: imdb}
		},
	}
	tools, err := subtitles.FindTools(cfg.FFprobePath)
	if err != nil {
		log.Info("ffprobe was not found, so the tracks inside a video are guessed from its name", "err", err)
	} else {
		worker.Tools = &tools
	}
	if cfg.SubtitleLanguage == "" {
		log.Info("SUBTITLE_LANGUAGE is not set, so no subtitles are searched")
	} else if worker.Resolver, err = newResolver(ctx, cfg, cat, pool, users, tools, b.api.Favorites, log); err != nil {
		return nil, err
	}
	return ownFiles{worker: worker, api: b.api}, nil
}
