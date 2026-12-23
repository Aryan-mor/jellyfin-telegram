package backup

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/jfapi"
)

const channelID = 77

type fakeChannel struct {
	files   map[int][]byte
	names   []string
	next    int
	down    bool
	deleted []int
}

func (c *fakeChannel) SendDocument(_ context.Context, name, _ string, data []byte, _ int) (int, error) {
	if c.down {
		return 0, errors.New("telegram is down")
	}
	c.next++
	c.files[c.next] = data
	c.names = append(c.names, name)
	return c.next, nil
}

func (c *fakeChannel) DeleteMessages(_ context.Context, ids []int) error {
	c.deleted = append(c.deleted, ids...)
	return nil
}

// fakeVault is the Saved Messages of one account.
type fakeVault struct {
	kept []HeldKey
	down error
}

func (v *fakeVault) Find(context.Context) ([]HeldKey, error) { return v.kept, v.down }

func (v *fakeVault) Keep(_ context.Context, key string) (HeldKey, error) {
	if v.down != nil {
		return HeldKey{}, v.down
	}
	held := HeldKey{Key: key, Account: 1, Message: len(v.kept) + 1}
	v.kept = append(v.kept, held)
	return held, nil
}

func (v *fakeVault) Holds(_ context.Context, held HeldKey) (bool, error) {
	return slices.Contains(v.kept, held), v.down
}

type rig struct {
	*testing.T
	dir     string
	store   *jfapi.Store
	channel *fakeChannel
	vault   *fakeVault
	options Options
	service *Service
}

// newRig opens a server's database, without a user yet.
func newRig(t *testing.T) *rig {
	t.Helper()
	dir := t.TempDir()
	store, err := jfapi.OpenStore(filepath.Join(dir, "kino.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	r := &rig{T: t, dir: dir, store: store, channel: &fakeChannel{files: map[int][]byte{}}, vault: &fakeVault{}}
	r.options = Options{
		Database: filepath.Join(dir, "kino.db"), Snapshot: store.Snapshot, Check: jfapi.CheckSnapshot, Channel: r.channel, Vault: r.vault,
		ChannelID: channelID, StateFile: filepath.Join(dir, "backup.json"), Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	r.service, err = New(r.options)
	r.must(err)
	return r
}

func (r *rig) must(err error) {
	r.Helper()
	if err != nil {
		r.Fatal(err)
	}
}

func (r *rig) secret(store *jfapi.Store) string {
	r.Helper()
	var key string
	r.must(store.DB().QueryRowContext(r.Context(), `SELECT value FROM settings WHERE key='item_key'`).Scan(&key))
	return key
}

func TestABackupBringsEverythingBack(t *testing.T) {
	old := newRig(t)
	ctx := t.Context()
	user, err := old.store.CreateUser(ctx, "sara", "correct horse", true)
	old.must(err)
	_, err = jfapi.New(ctx, jfapi.Options{Store: old.store, Log: old.options.Log}) // makes the key of the item ids
	old.must(err)
	old.must(old.store.UpdatePlayState(ctx, user.ID, []string{"film"}, func(p *jfapi.PlayState) { p.PositionTicks = 42 }))
	old.must(old.service.Turn(t.Context(), true))
	old.must(old.service.Run(ctx))
	sent := old.channel.files[1]
	if strings.Contains(string(sent), "sara") || filepath.Ext(old.channel.names[0]) != extension {
		t.Fatalf("the file %q is not sealed", old.channel.names[0])
	}

	fresh := newRig(t)
	_, err = fresh.store.CreateUser(ctx, "admin", "another horse", true)
	fresh.must(err)
	login := filepath.Join(fresh.dir, "login.json")
	fresh.must(os.WriteFile(login, []byte("{}"), 0o600))
	if err := fresh.service.Restore(ctx, sent); !errors.Is(err, ErrKey) {
		t.Fatalf("another account opened the backup: %v", err)
	}
	fresh.vault.kept = old.vault.kept // the same account is signed in now
	fresh.must(fresh.service.Restore(ctx, sent))
	fresh.must(fresh.service.Turn(ctx, true))
	if len(fresh.vault.kept) != 1 {
		t.Error("the new installation made another key")
	}
	if users, err := fresh.store.Users(ctx); err != nil || users[0].Name != "admin" {
		t.Errorf("the running database changed: %+v, %v", users, err)
	}
	fresh.must(fresh.store.Close())

	applied, err := Apply(fresh.options.Database, login)
	if err != nil || !applied {
		t.Fatalf("applied = %t, %v", applied, err)
	}
	store, err := jfapi.OpenStore(fresh.options.Database)
	fresh.must(err)
	defer store.Close()
	if got, err := store.CheckPassword(ctx, "sara", "correct horse"); err != nil || got.ID != user.ID {
		t.Errorf("the user came back as %+v, %v", got, err)
	}
	if plays, err := store.PlayStates(ctx, user.ID); err != nil || plays["film"].PositionTicks != 42 {
		t.Errorf("the watch state came back as %+v, %v", plays, err)
	}
	if fresh.secret(store) != old.secret(old.store) {
		t.Error("the items have other ids now")
	}
	if _, err := os.Stat(login); !os.IsNotExist(err) {
		t.Error("the first login of the replaced database is still shown")
	}
	if err := jfapi.CheckSnapshot(ctx, fresh.options.Database+ReplacedSuffix); err != nil {
		t.Errorf("the replaced database was lost: %v", err)
	}
	if again, err := Apply(fresh.options.Database, login); again || err != nil {
		t.Errorf("a second start restored again: %t, %v", again, err)
	}
}

func TestRestoreRefusesWrongFiles(t *testing.T) {
	r := newRig(t)
	key := newKey()
	r.vault.kept = []HeldKey{{Key: newKey()}, {Key: key}}
	sealed, err := seal(key, []byte("not a database"))
	r.must(err)
	changed := slices.Clone(sealed)
	changed[len(changed)-1] ^= 1
	foreign, err := seal(newKey(), []byte("anything"))
	r.must(err)
	for name, c := range map[string]struct {
		file []byte
		want error
	}{
		"another key":    {foreign, ErrKey},
		"a changed file": {changed, ErrKey},
		"another file":   {[]byte("holiday.jpg"), ErrNotBackup},
		"no database":    {sealed, ErrNotBackup},
	} {
		if err := r.service.Restore(t.Context(), c.file); !errors.Is(err, c.want) {
			t.Errorf("%s gave %v", name, err)
		}
	}
	r.vault.kept, r.vault.down = nil, ErrNoAccount
	if err := r.service.Restore(t.Context(), sealed); !errors.Is(err, ErrNoAccount) {
		t.Errorf("without an account it gave %v", err)
	}
	if applied, err := Apply(r.options.Database, ""); applied || err != nil {
		t.Errorf("a refused file waits for the next start: %t, %v", applied, err)
	}
}

func TestNothingIsSentBeforeTheKeyIsSafe(t *testing.T) {
	r := newRig(t)
	r.vault.down = errors.New("offline")
	if err := r.service.Turn(t.Context(), true); err == nil || r.service.current().On {
		t.Fatalf("the backup is on without a key, %v", err)
	}
	r.vault.down = nil
	r.must(r.service.Turn(t.Context(), true))
	key := r.service.current().Key.Key
	r.vault.down = errors.New("offline")
	if err := r.service.Run(t.Context()); err == nil || r.channel.next != 0 {
		t.Errorf("sent %d backups, %v", r.channel.next, err)
	}
	r.vault.down, r.vault.kept = nil, nil // the person deleted the message
	r.must(r.service.Run(t.Context()))
	if len(r.vault.kept) != 1 || r.vault.kept[0].Key != key || r.channel.next != 1 {
		t.Errorf("kept %d keys and sent %d backups", len(r.vault.kept), r.channel.next)
	}
}

func TestBackupsAreDailyAndOnlyTheLastStay(t *testing.T) {
	r := newRig(t)
	ctx, clock := t.Context(), time.Now()
	r.service.now = func() time.Time { return clock }
	r.service.RunDue(ctx)
	if r.channel.next != 0 {
		t.Fatal("a backup was sent before anybody turned it on")
	}
	r.must(r.service.Turn(t.Context(), true))
	for range 5 {
		r.service.RunDue(ctx)
		r.service.RunDue(ctx)
		clock = clock.Add(Every)
	}
	if r.channel.next != 5 || !slices.Equal(r.channel.deleted, []int{1, 2}) {
		t.Errorf("sent %d and deleted %v", r.channel.next, r.channel.deleted)
	}
	again, err := New(r.options)
	r.must(err)
	again.now = func() time.Time { return clock.Add(-time.Hour) }
	again.RunDue(ctx)
	if r.channel.next != 5 {
		t.Error("a restart sent another backup")
	}
}

func TestMessagesOfAnotherChannelAreNeverDeleted(t *testing.T) {
	r := newRig(t)
	r.must(r.service.Turn(t.Context(), true))
	r.must(r.service.change(func(st *state) {
		for id := range 4 {
			st.Copies = append(st.Copies, copyRecord{Message: 100 + id, Channel: 5})
		}
	}))
	r.must(r.service.Run(t.Context()))
	if len(r.channel.deleted) != 0 || len(r.service.current().Copies) != keep {
		t.Errorf("deleted %v, left %+v", r.channel.deleted, r.service.current().Copies)
	}
}

func TestPanel(t *testing.T) {
	r := newRig(t)
	mux := http.NewServeMux()
	r.service.Mount(mux, "/panel", func(h http.HandlerFunc) http.HandlerFunc { return h })
	ask := func(status int, method, path, body string) string {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s answered %d: %s", method, path, w.Code, w.Body)
		}
		return w.Body.String()
	}
	ask(http.StatusBadRequest, http.MethodPost, "/panel/backup/now", "")
	ask(http.StatusBadRequest, http.MethodPost, "/panel/backup", "{}")
	ask(http.StatusOK, http.MethodPost, "/panel/backup", `{"on":true}`)
	r.channel.down = true
	ask(http.StatusInternalServerError, http.MethodPost, "/panel/backup/now", "")
	if got := ask(http.StatusOK, http.MethodGet, "/panel/backup", ""); !strings.Contains(got, "telegram is down") {
		t.Errorf("the failure is not shown: %s", got)
	}
	r.channel.down = false
	ask(http.StatusOK, http.MethodPost, "/panel/backup/now", "")
	if got := ask(http.StatusOK, http.MethodGet, "/panel/backup", ""); strings.Contains(got, "error") || !strings.Contains(got, `"copies":1`) || strings.Contains(got, r.service.current().Key.Key) {
		t.Errorf("view = %s", got)
	}
	ask(http.StatusBadRequest, http.MethodPost, "/panel/backup/restore", `{"file":"AAAA"}`)
}

func TestARestoreThatWasCutShortIsFinished(t *testing.T) {
	database := filepath.Join(t.TempDir(), "kino.db")
	write := func(suffix, text string) {
		t.Helper()
		if err := os.WriteFile(database+suffix, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(ReplacedSuffix, "old") // moved already, its journal and the new file not yet
	write("-wal", "old journal")
	write(stagedSuffix, "new")
	if applied, err := Apply(database, database+".login"); !applied || err != nil {
		t.Fatalf("applied = %t, %v", applied, err)
	}
	for suffix, want := range map[string]string{"": "new", ReplacedSuffix: "old", ReplacedSuffix + "-wal": "old journal"} {
		if got, err := os.ReadFile(database + suffix); err != nil || string(got) != want {
			t.Errorf("%q holds %q, %v", suffix, got, err)
		}
	}
	if _, err := os.Stat(database + "-wal"); !os.IsNotExist(err) {
		t.Error("the new database has the journal of the old one")
	}
}
