// Package backup keeps a copy of the databases in the library channel and brings it back on a new
// computer. The copy is not encrypted: whoever can see the channel can open it.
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
)

// errOff means a backup was asked for while the daily backup is switched off.
var errOff = errors.New("turn the backup on first")

// Database is one file that is backed up and restored.
type Database struct {
	// File is where it lives. Its base name is its name in the archive.
	File string
	// Snapshot writes a copy of the open database to a new file. Only a backup needs it.
	Snapshot func(ctx context.Context, file string) error
	// Adopt refuses a restored file that does not fit this server, and readies one that does.
	// Only a restore needs it.
	Adopt func(ctx context.Context, file string) error
}

// Channel is where the copies are kept. *tgpool.Pool is one.
type Channel interface {
	SendDocument(ctx context.Context, name, caption string, data []byte, replyTo int) (int, error)
	DeleteMessages(ctx context.Context, ids []int) error
}

// Options configures the service.
type Options struct {
	Databases []Database
	Channel   Channel
	// ChannelID is the channel behind Channel.
	ChannelID int64
	// StateFile keeps what was sent.
	StateFile string
	Log       *slog.Logger
}

// Copy is one backup in the channel, in one message or in several parts.
type Copy struct {
	Messages []int     `json:"messages,omitempty"`
	Channel  int64     `json:"channel"`
	At       time.Time `json:"at"`
	Size     int       `json:"size"`
	// Message is where an earlier version wrote the one message of a copy.
	Message int `json:"message,omitempty"`
}

func (c Copy) messages() []int {
	if c.Message != 0 {
		return []int{c.Message}
	}
	return c.Messages
}

type state struct {
	// On is nil until somebody touches the switch, and the backup is on then.
	On     *bool  `json:"on,omitempty"`
	Copies []Copy `json:"copies"` // oldest first
	Error  string `json:"error,omitempty"`
}

func (s state) on() bool { return s.On == nil || *s.On }

// Service makes the backups.
type Service struct {
	o        Options
	now      func() time.Time
	partSize int

	// work lets one backup run at a time.
	work sync.Mutex

	mu    sync.Mutex
	state state
}

// New reads what was kept from the last run.
func New(o Options) (*Service, error) {
	s := &Service{o: o, now: time.Now, partSize: partSize}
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

// HasCopy reports whether a backup of this server is in the channel.
func (s *Service) HasCopy() bool { return len(s.copies()) > 0 }

// Remember records a copy that a restore came from, so the next one is made when it is due.
func (s *Service) Remember(c Copy) error {
	return s.change(func(st *state) { st.Copies = append(st.Copies, c) })
}

// Turn switches the daily backup.
func (s *Service) Turn(on bool) error {
	return s.change(func(st *state) {
		st.On = &on
		st.Error = ""
	})
}

func (s *Service) current() state {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

func (s *Service) copies() []Copy { return s.current().Copies }

// change saves the state before it counts.
func (s *Service) change(edit func(*state)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.state
	next.Copies = append([]Copy(nil), s.state.Copies...)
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

// RunDue makes a backup when the last one is old enough, or there is none.
func (s *Service) RunDue(ctx context.Context) {
	st := s.current()
	if !st.on() {
		return
	}
	copies := st.Copies
	if n := len(copies); n > 0 && s.now().Sub(copies[n-1].At) < Every {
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
	if !s.current().on() {
		return errOff
	}
	err := s.make(ctx)
	if ctx.Err() != nil {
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

func (s *Service) make(ctx context.Context) error {
	archive, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	return s.send(ctx, archive)
}

// snapshot copies the open databases and packs the copies into one archive.
func (s *Service) snapshot(ctx context.Context) ([]byte, error) {
	dir, err := os.MkdirTemp(filepath.Dir(s.o.StateFile), "backup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	var files []string
	for _, db := range s.o.Databases {
		file := filepath.Join(dir, filepath.Base(db.File))
		if err := db.Snapshot(ctx, file); err != nil {
			return nil, fmt.Errorf("copy %s: %w", filepath.Base(db.File), err)
		}
		files = append(files, file)
	}
	return pack(files)
}

func (s *Service) send(ctx context.Context, archive []byte) error {
	at := s.now().UTC()
	parts := split(archive, s.partSize)
	sent := make([]int, 0, len(parts))
	for i, part := range parts {
		name := partName(at, i+1, len(parts))
		id, err := s.o.Channel.SendDocument(ctx, name, caption(at, i+1, len(parts)), part, 0)
		if err != nil {
			s.remove(ctx, sent)
			return fmt.Errorf("send the backup: %w", err)
		}
		sent = append(sent, id)
	}
	s.o.Log.Info("backup sent", "parts", len(sent), "bytes", len(archive))
	return s.change(func(st *state) {
		st.Copies = append(st.Copies, Copy{Messages: sent, Channel: s.o.ChannelID, At: at, Size: len(archive)})
	})
}

// remove deletes messages and reports whether all of them are gone.
func (s *Service) remove(ctx context.Context, ids []int) bool {
	if len(ids) == 0 {
		return true
	}
	if err := s.o.Channel.DeleteMessages(ctx, ids); err != nil {
		s.o.Log.Warn("cannot delete an old backup", "messages", ids, "err", err)
		return false
	}
	return true
}

// dropOld deletes the copies beyond the last few. Only messages this server posted or restored from
// this very channel are touched, because an id means another message in another channel.
func (s *Service) dropOld(ctx context.Context) {
	copies := s.copies()
	var left []Copy
	for i, c := range copies {
		old := i < len(copies)-keep
		if old && (c.Channel != s.o.ChannelID || s.remove(ctx, c.messages())) {
			continue
		}
		left = append(left, c)
	}
	if len(left) == len(copies) {
		return
	}
	if err := s.change(func(st *state) { st.Copies = left }); err != nil {
		s.o.Log.Warn("cannot save the list of backups", "err", err)
	}
}
