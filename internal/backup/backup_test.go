package backup

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/media"
)

const channelID = 77

// fakeChannel is a channel whose message ids count up.
type fakeChannel struct {
	names   map[int]string
	files   map[int][]byte
	next    int
	down    error
	full    int // sends allowed before the next one fails, when above zero
	deleted []int
}

func newChannel() *fakeChannel {
	return &fakeChannel{names: map[int]string{}, files: map[int][]byte{}}
}

func (c *fakeChannel) SendDocument(_ context.Context, name, _ string, data []byte, _ int) (int, error) {
	if c.down != nil {
		return 0, c.down
	}
	if c.full > 0 && len(c.files) >= c.full {
		return 0, errors.New("flood")
	}
	c.next++
	c.names[c.next], c.files[c.next] = name, slices.Clone(data)
	return c.next, nil
}

func (c *fakeChannel) DeleteMessages(_ context.Context, ids []int) error {
	c.deleted = append(c.deleted, ids...)
	for _, id := range ids {
		delete(c.names, id)
		delete(c.files, id)
	}
	return nil
}

func (c *fakeChannel) Messages(_ context.Context, ids []int) ([]media.Message, error) {
	if c.down != nil {
		return nil, c.down
	}
	out := make([]media.Message, len(ids))
	for i, id := range ids {
		out[i] = media.Message{ID: id}
		if name, ok := c.names[id]; ok {
			out[i].Exists = true
			out[i].Document = &media.Document{ID: int64(id), Size: int64(len(c.files[id])), Name: name}
		}
	}
	return out, nil
}

func (c *fakeChannel) Download(_ context.Context, id int, _, _ int64) ([]byte, error) {
	return c.files[id], nil
}

// server is one computer: a folder with two plain files for databases.
type server struct {
	*testing.T
	dir     string
	channel *fakeChannel
	service *Service
	at      time.Time
}

func (s *server) databases() []Database {
	var out []Database
	for _, name := range []string{"catalog.db", "kino.db"} {
		file := filepath.Join(s.dir, name)
		out = append(out, Database{
			File: file,
			Snapshot: func(_ context.Context, to string) error {
				data, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				return os.WriteFile(to, data, 0o600)
			},
			Adopt: func(_ context.Context, staged string) error {
				data, err := os.ReadFile(staged)
				if err == nil && string(data) == "broken" {
					return errors.New("damaged")
				}
				return err
			},
		})
	}
	return out
}

func newServer(t *testing.T, channel *fakeChannel) *server {
	t.Helper()
	s := &server{T: t, dir: t.TempDir(), channel: channel, at: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	s.service = s.open()
	return s
}

func (s *server) open() *Service {
	s.Helper()
	service, err := New(Options{
		Databases: s.databases(), Channel: s.channel, ChannelID: channelID,
		StateFile: filepath.Join(s.dir, "backup.json"), Log: slog.New(slog.DiscardHandler),
	})
	s.must(err)
	service.now = func() time.Time { return s.at }
	return service
}

func (s *server) must(err error) {
	s.Helper()
	if err != nil {
		s.Fatal(err)
	}
}

func (s *server) write(name, text string) {
	s.Helper()
	s.must(os.WriteFile(filepath.Join(s.dir, name), []byte(text), 0o600))
}

func (s *server) read(name string) string {
	s.Helper()
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	s.must(err)
	return string(data)
}

func (s *server) backup(users string) {
	s.Helper()
	s.write("catalog.db", "films")
	s.write("kino.db", users)
	s.must(s.service.Run(context.Background()))
	s.at = s.at.Add(time.Hour)
}

func (s *server) restore() (*Copy, error) {
	return Restore(context.Background(), RestoreOptions{
		Databases: s.databases(), Source: s.channel, ChannelID: channelID, Log: slog.New(slog.DiscardHandler),
	})
}

func TestAnEmptyServerBacksUpAtOnceAndThenOnceADay(t *testing.T) {
	s := newServer(t, newChannel())
	s.write("catalog.db", "films")
	s.write("kino.db", "users")

	s.service.RunDue(context.Background())
	s.at = s.at.Add(Every - time.Minute)
	s.service.RunDue(context.Background())
	if got := len(s.channel.files); got != 1 {
		t.Fatalf("%d backups before a day passed", got)
	}

	s.at = s.at.Add(time.Minute)
	s.service = s.open()
	s.service.RunDue(context.Background())
	if got := len(s.channel.files); got != 2 {
		t.Errorf("%d backups after a restart a day later", got)
	}
}

func TestANewServerGetsTheNewestBackup(t *testing.T) {
	channel := newChannel()
	old := newServer(t, channel)
	old.backup("first")
	old.backup("second")

	fresh := newServer(t, channel)
	restored, err := fresh.restore()
	fresh.must(err)

	if restored == nil || fresh.read("kino.db") != "second" || fresh.read("catalog.db") != "films" {
		t.Errorf("restored %+v", restored)
	}
}

func TestABackupInPartsIsJoinedAgain(t *testing.T) {
	channel := newChannel()
	old := newServer(t, channel)
	old.service.partSize = 16
	old.backup("users")
	if len(channel.files) < 2 {
		t.Fatal("the backup was not split")
	}
	for id, data := range channel.files {
		if len(data) > 16 {
			t.Errorf("message %d holds %d bytes", id, len(data))
		}
	}

	fresh := newServer(t, channel)
	restored, err := fresh.restore()
	fresh.must(err)

	if len(restored.Messages) != len(channel.files) || fresh.read("kino.db") != "users" {
		t.Errorf("restored %+v", restored)
	}
}

func TestAnIncompleteOrDamagedBackupGivesWayToAnOlderOne(t *testing.T) {
	channel := newChannel()
	old := newServer(t, channel)
	old.backup("good")
	old.backup("broken")
	old.service.partSize = 16
	old.backup("half")
	delete(channel.names, channel.next)

	fresh := newServer(t, channel)
	_, err := fresh.restore()
	fresh.must(err)

	if got := fresh.read("kino.db"); got != "good" {
		t.Errorf("restored %q", got)
	}
}

func TestOnlyMissingDatabasesAreRestored(t *testing.T) {
	channel := newChannel()
	newServer(t, channel).backup("old users")

	s := newServer(t, channel)
	s.write("catalog.db", "present")
	_, err := s.restore()
	s.must(err)

	if s.read("catalog.db") != "present" || s.read("kino.db") != "old users" {
		t.Errorf("got %q and %q", s.read("catalog.db"), s.read("kino.db"))
	}
}

func TestAnUnreadableChannelIsNotAnEmptyOne(t *testing.T) {
	channel := newChannel()
	channel.down = errors.New("telegram is down")
	s := newServer(t, channel)

	restored, err := s.restore()

	if restored != nil || !errors.Is(err, channel.down) {
		t.Errorf("got %+v, %v", restored, err)
	}
}

func TestAChannelWithoutABackupRestoresNothing(t *testing.T) {
	s := newServer(t, newChannel())

	restored, err := s.restore()

	if restored != nil || err != nil {
		t.Errorf("got %+v, %v", restored, err)
	}
}

func TestOnlyTheLastThreeStay(t *testing.T) {
	s := newServer(t, newChannel())
	for range 5 {
		s.backup("users")
	}
	if len(s.channel.files) != keep || !slices.Equal(s.channel.deleted, []int{1, 2}) {
		t.Errorf("%d left, deleted %v", len(s.channel.files), s.channel.deleted)
	}
}

func TestCopiesOfAnEarlierVersionAreStillDropped(t *testing.T) {
	s := newServer(t, newChannel())
	s.write("backup.json", `{"on":true,"copies":[{"message":40,"channel":77,"at":"2025-01-01T00:00:00Z"}]}`)
	s.service = s.open()

	for range 3 {
		s.backup("users")
	}

	if !slices.Equal(s.channel.deleted, []int{40}) {
		t.Errorf("deleted %v", s.channel.deleted)
	}
}

func TestASwitchedOffBackupStaysOffAfterARestart(t *testing.T) {
	s := newServer(t, newChannel())
	s.write("catalog.db", "films")
	s.write("kino.db", "users")
	s.must(s.service.Turn(false))
	s.service = s.open()

	s.service.RunDue(context.Background())

	if len(s.channel.files) != 0 {
		t.Errorf("%d backups while off", len(s.channel.files))
	}
}

func TestAFailedPartLeavesNoHalfBackup(t *testing.T) {
	s := newServer(t, newChannel())
	s.service.partSize = 16
	s.channel.full = 2
	s.write("catalog.db", "films")
	s.write("kino.db", "users")

	err := s.service.Run(context.Background())

	if err == nil || len(s.channel.files) != 0 || s.service.HasCopy() {
		t.Errorf("err %v, %d parts left", err, len(s.channel.files))
	}
}
