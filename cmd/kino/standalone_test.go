package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/backup"
	"github.com/Aryan-mor/kino/internal/blockstore"
	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/front"
	"github.com/Aryan-mor/kino/internal/gateway"
	"github.com/Aryan-mor/kino/internal/library"
	"github.com/Aryan-mor/kino/internal/media"
)

// A fresh start with nothing but the Telegram settings has to be ready for an app: the login is
// made, the app can sign in with it, and the library is there.
func TestStandaloneServesTheLibraryWithoutJellyfin(t *testing.T) {
	t.Setenv("PATH", "") // no ffprobe
	ctx, dir := t.Context(), t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		APIID: 1, APIHash: "hash", ChannelID: 5, BotTokens: []string{"111:abc"}, BotConcurrency: 1,
		DataDir: dir, LibraryDir: filepath.Join(dir, "library"), AdminUser: "admin", SubtitleLanguage: "en",
	}
	cat, err := catalog.Open(filepath.Join(dir, "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cat.Close()
	film := media.File{
		MessageID: 1, ChannelID: 5, DocID: 9, Size: 10, FileName: "Arrival.2016.mkv", Date: time.Unix(1, 0),
		RelPath: "Movies/Arrival (2016)/Arrival (2016).strm",
	}
	if err := cat.Put(ctx, film); err != nil {
		t.Fatal(err)
	}
	pool, err := newPool(cfg, cfg.BotTokens, log)
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := blockstore.Open(filepath.Join(dir, "cache"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	engine := gateway.NewEngine(blocks, pool, log)
	own, err := openBuiltin(ctx, cfg, cat, nil, pool, gateway.NewFileServer(engine, gateway.Options{}, log), log)
	if err != nil {
		t.Fatal(err)
	}
	defer own.store.Close()
	if _, err := own.preparer(ctx, cfg, "", cat, pool, nil, engine, library.New(cfg.LibraryDir, "http://x", "t", 5), log); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(builtinCredentialsFile(cfg)); err != nil {
		t.Error("the first login was not written down")
	}

	srv := httptest.NewServer(front.Handler(front.Options{Gateway: http.NotFoundHandler(), API: own.api, Requests: own.queue.Handler()}))
	defer srv.Close()
	login, err := json.Marshal(map[string]string{"Username": own.credentials().User, "Pw": own.credentials().Password})
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.Post(srv.URL+"//Users/AuthenticateByName", "application/json", strings.NewReader(string(login)))
	if err != nil {
		t.Fatal(err)
	}
	var session struct{ AccessToken string }
	readJSON(t, res, &session)
	res, err = http.Get(srv.URL + "/Items?Recursive=true&api_key=" + session.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	var page struct{ Items []struct{ Name string } }
	readJSON(t, res, &page)
	if len(page.Items) != 1 || page.Items[0].Name != "Arrival" {
		t.Errorf("the library holds %+v", page.Items)
	}

	// The same address and account serve requests, also when an app leaves a slash at its end.
	login, err = json.Marshal(map[string]string{"username": own.credentials().User, "password": own.credentials().Password})
	if err != nil {
		t.Fatal(err)
	}
	res, err = http.Post(srv.URL+"//api/v1/auth/jellyfin", "application/json", strings.NewReader(string(login)))
	if err != nil {
		t.Fatal(err)
	}
	var me struct{ JellyfinUsername string }
	readJSON(t, res, &me)
	if me.JellyfinUsername != "admin" || len(res.Cookies()) != 1 {
		t.Errorf("signed in for requests as %+v with %d cookies", me, len(res.Cookies()))
	}
}

func readJSON(t *testing.T, res *http.Response, into any) {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s answered %d", res.Request.URL.Path, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(into); err != nil {
		t.Fatal(err)
	}
}

func TestTitleLookupUsesDefaultKeyAndNeedsNoJellyfin(t *testing.T) {
	for _, c := range []struct {
		cfg  config.Config
		want bool
	}{
		{config.Config{}, true},
		{config.Config{TMDBAPIKey: "k"}, true},
		{config.Config{JellyfinManaged: true}, false},
		{config.Config{TMDBAPIKey: "k", JellyfinManaged: true}, false},
		{config.Config{TMDBAPIKey: "k", JellyfinURL: "http://jf"}, false},
	} {
		got := titleLookup(c.cfg)
		if (got != nil) != c.want {
			t.Errorf("%+v: %v", c.cfg, got != nil)
		}
		if c.cfg.TMDBAPIKey != "" && got != nil && got.Key != c.cfg.TMDBAPIKey {
			t.Errorf("expected override key %q, got %q", c.cfg.TMDBAPIKey, got.Key)
		}
	}
}

func TestAFailedRestoreKeepsTheServer(t *testing.T) {
	cfg := config.Config{DataDir: t.TempDir()}
	file := databaseFile(cfg)
	for name, text := range map[string]string{file: "present", file + ".restore": "backup"} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A folder that is not empty cannot be removed, so the present database cannot move there.
	if err := os.MkdirAll(filepath.Join(file+backup.ReplacedSuffix, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := applyRestore(cfg, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "present" {
		t.Errorf("the database holds %q, %v", got, err)
	}
	if err := os.RemoveAll(file + backup.ReplacedSuffix); err != nil {
		t.Fatal(err)
	}
	if err := applyRestore(cfg, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "backup" {
		t.Errorf("the next start left %q, %v", got, err)
	}
}
