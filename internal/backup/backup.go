// Package backup keeps an encrypted copy of the users, the watch state and the requests in the
// library channel, so a lost disk does not lose them. The videos are in Telegram anyway.
package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// Every is the time between two backups.
	Every = 24 * time.Hour
	// CheckEvery is how often a backup that is due is looked for. A failed one is tried again then.
	CheckEvery = 15 * time.Minute

	keep = 3
	// The channel index takes .zip for subtitles, so the name must not end in that.
	extension = ".kinobak"
)

// ErrOff means the backup is not turned on.
var ErrOff = errors.New("turn the backup on first")

// Channel is where the copies are kept. *tgpool.Pool is one.
type Channel interface {
	SendDocument(ctx context.Context, name, caption string, data []byte, replyTo int) (int, error)
	DeleteMessages(ctx context.Context, ids []int) error
}

// Options configures the service.
type Options struct {
	// Database is the file that is backed up and restored.
	Database string
	// Snapshot writes a copy of the open database to a new file.
	Snapshot func(ctx context.Context, file string) error
	// Check refuses a restored file that is not such a database.
	Check   func(ctx context.Context, file string) error
	Channel Channel
	Vault   Vault
	// ChannelID is the channel behind Channel.
	ChannelID int64
	// StateFile keeps the switch, the key and what was sent.
	StateFile string
	Log       *slog.Logger
}

// copyRecord is one backup in the channel.
type copyRecord struct {
	Message int       `json:"message"`
	Channel int64     `json:"channel"`
	At      time.Time `json:"at"`
	Size    int       `json:"size"`
}

type state struct {
	On     bool         `json:"on"`
	Key    HeldKey      `json:"key"`
	Copies []copyRecord `json:"copies"` // oldest first
	Error  string       `json:"error,omitempty"`
}

// Service makes the backups.
type Service struct {
	o   Options
	now func() time.Time

	// work lets one backup or restore run at a time.
	work sync.Mutex

	mu    sync.Mutex
	state state
}

// New reads what was kept from the last run.
func New(o Options) (*Service, error) {
	s := &Service{o: o, now: time.Now}
	raw, err := os.ReadFile(o.StateFile)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.state); err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(o.StateFile), err)
	}
	return s, nil
}

func (s *Service) current() state {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// change saves the state before it counts.
func (s *Service) change(edit func(*state)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.state
	next.Copies = append([]copyRecord(nil), s.state.Copies...)
	edit(&next)
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := replaceFile(s.o.StateFile, raw); err != nil {
		return err
	}
	s.state = next
	return nil
}

// replaceFile never leaves a half written file under the final name.
func replaceFile(file string, data []byte) error {
	draft := file + ".tmp"
	if err := os.WriteFile(draft, data, 0o600); err != nil {
		return err
	}
	return os.Rename(draft, file)
}

// Turn switches the daily backup. It goes on only once the key is safe in Telegram.
func (s *Service) Turn(ctx context.Context, on bool) error {
	s.work.Lock()
	defer s.work.Unlock()
	if on {
		if _, err := s.secureKey(ctx); err != nil {
			return err
		}
	}
	return s.change(func(st *state) {
		st.On = on
		st.Error = ""
	})
}

// RunDue makes a backup when it is on and the last one is old enough.
func (s *Service) RunDue(ctx context.Context) {
	st := s.current()
	if !st.On {
		return
	}
	if n := len(st.Copies); n > 0 && s.now().Sub(st.Copies[n-1].At) < Every {
		return
	}
	if err := s.Run(ctx); err != nil && ctx.Err() == nil {
		s.o.Log.Warn("the backup failed", "err", err)
	}
}

// Run makes a backup now.
func (s *Service) Run(ctx context.Context) error {
	s.work.Lock()
	defer s.work.Unlock()
	err := s.send(ctx)
	if ctx.Err() != nil || errors.Is(err, ErrOff) {
		return err
	}
	message := ""
	if err != nil {
		message = err.Error()
	}
	if serr := s.change(func(st *state) { st.Error = message }); serr != nil {
		return errors.Join(err, serr)
	}
	if err == nil {
		s.dropOld(ctx)
	}
	return err
}

func (s *Service) send(ctx context.Context) error {
	if !s.current().On {
		return ErrOff
	}
	key, err := s.secureKey(ctx)
	if err != nil {
		return err
	}
	database, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	sealed, err := seal(key, database)
	if err != nil {
		return err
	}
	at := s.now().UTC()
	name := "kino-" + at.Format("2006-01-02-1504") + extension
	caption := "Kino backup, " + at.Format("2006-01-02") + ". It is encrypted, and its key is in the Saved Messages of the account that made it. To restore it, open the Kino app, Settings, Backup."
	id, err := s.o.Channel.SendDocument(ctx, name, caption, sealed, 0)
	if err != nil {
		return fmt.Errorf("send the backup: %w", err)
	}
	s.o.Log.Info("backup sent", "message", id, "bytes", len(sealed))
	return s.change(func(st *state) {
		st.Copies = append(st.Copies, copyRecord{Message: id, Channel: s.o.ChannelID, At: at, Size: len(sealed)})
	})
}

func (s *Service) snapshot(ctx context.Context) ([]byte, error) {
	dir, err := os.MkdirTemp(filepath.Dir(s.o.Database), "backup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "copy.db")
	if err := s.o.Snapshot(ctx, file); err != nil {
		return nil, err
	}
	return os.ReadFile(file)
}

// dropOld deletes the copies beyond the last few. Only messages this service posted to this very
// channel are touched, because an id means another message in another channel.
func (s *Service) dropOld(ctx context.Context) {
	copies := s.current().Copies
	gone := map[int]bool{}
	for _, c := range copies[:max(0, len(copies)-keep)] {
		if c.Channel != s.o.ChannelID {
			gone[c.Message] = true
			continue
		}
		if err := s.o.Channel.DeleteMessages(ctx, []int{c.Message}); err != nil {
			s.o.Log.Warn("cannot delete an old backup", "message", c.Message, "err", err)
			continue
		}
		gone[c.Message] = true
	}
	if len(gone) == 0 {
		return
	}
	err := s.change(func(st *state) {
		last := len(st.Copies) - keep
		var left []copyRecord
		for i, c := range st.Copies {
			if i >= last || !gone[c.Message] {
				left = append(left, c)
			}
		}
		st.Copies = left
	})
	if err != nil {
		s.o.Log.Warn("cannot save the list of backups", "err", err)
	}
}

// Restore checks a backup and keeps it ready for the next start, where Apply puts it in place.
func (s *Service) Restore(ctx context.Context, file []byte) error {
	s.work.Lock()
	defer s.work.Unlock()
	database, err := s.open(ctx, file)
	if err != nil {
		return err
	}
	draft := s.o.Database + stagedSuffix + ".tmp"
	defer os.Remove(draft)
	if err := os.WriteFile(draft, database, 0o600); err != nil {
		return err
	}
	if err := s.o.Check(ctx, draft); err != nil {
		return fmt.Errorf("%w: %w", ErrNotBackup, err)
	}
	return os.Rename(draft, s.o.Database+stagedSuffix)
}
