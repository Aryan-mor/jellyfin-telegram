package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Aryan-mor/kino/internal/idscan"
	"github.com/Aryan-mor/kino/internal/media"
)

// window is how many empty ids in a row end the channel, as for the library scan.
const window = 2000

// Source is where a restore reads from. *tgpool.Pool is one.
type Source interface {
	Messages(ctx context.Context, ids []int) ([]media.Message, error)
	Download(ctx context.Context, messageID int, docID, size int64) ([]byte, error)
}

// RestoreOptions configures Restore.
type RestoreOptions struct {
	Databases []Database
	Source    Source
	ChannelID int64
	// Pace is the wait between two lookups.
	Pace time.Duration
	Log  *slog.Logger
}

// Missing returns the databases that are not on this computer. Only those are ever restored.
func Missing(databases []Database) ([]Database, error) {
	var out []Database
	for _, db := range databases {
		_, err := os.Stat(db.File)
		if errors.Is(err, fs.ErrNotExist) {
			out = append(out, db)
		} else if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Restore puts the missing databases in place from the newest usable backup in the channel. Call it
// before they are opened. It returns nil when nothing is missing or the channel holds no backup.
// An error means the channel could not be read, so the caller must not go on as a new server.
func Restore(ctx context.Context, o RestoreOptions) (*Copy, error) {
	missing, err := Missing(o.Databases)
	if err != nil || len(missing) == 0 {
		return nil, err
	}
	finder := &finder{sets: map[string]*set{}}
	scan := &idscan.Scan{
		Lookup: o.Source.Messages, Handle: finder.add, Store: memory{},
		Name: "backup", Pace: o.Pace,
	}
	if err := scan.Up(ctx, window); err != nil {
		return nil, fmt.Errorf("look for a backup: %w", err)
	}
	covered := false
	for {
		for _, found := range finder.ready() {
			restored, err := install(ctx, o, found, missing)
			if errors.Is(err, errUnusable) {
				o.Log.Warn("a backup in the channel cannot be used, looking for an older one", "at", found.at, "err", err)
				continue
			}
			return restored, err
		}
		if covered {
			return nil, nil
		}
		// One batch at a time, so that the walk stops at the newest backup.
		if covered, err = scan.Down(ctx, 1, 0); err != nil {
			return nil, fmt.Errorf("look for a backup: %w", err)
		}
	}
}

// errUnusable marks a backup that was read but does not fit, unlike one that could not be read.
var errUnusable = errors.New("unusable backup")

// install downloads one backup and moves its databases into place once all of them are accepted.
func install(ctx context.Context, o RestoreOptions, found *set, missing []Database) (*Copy, error) {
	archive, ids, err := found.download(ctx, o.Source)
	if err != nil {
		return nil, fmt.Errorf("download the backup: %w", err)
	}
	dir, err := os.MkdirTemp(filepath.Dir(missing[0].File), "restore-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	staged := map[string]string{}
	for _, db := range missing {
		staged[filepath.Base(db.File)] = filepath.Join(dir, filepath.Base(db.File))
	}
	if err := unpack(archive, staged); err != nil {
		return nil, fmt.Errorf("%w: %w", errUnusable, err)
	}
	for _, db := range missing {
		if err := db.Adopt(ctx, staged[filepath.Base(db.File)]); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errUnusable, filepath.Base(db.File), err)
		}
	}
	// Each move stands alone. After a crash in between, the next start restores the rest.
	for _, db := range missing {
		if err := place(staged[filepath.Base(db.File)], db.File); err != nil {
			return nil, fmt.Errorf("put the restored %s in place: %w", filepath.Base(db.File), err)
		}
	}
	return &Copy{Messages: ids, Channel: o.ChannelID, At: found.at, Size: len(archive)}, nil
}

func place(staged, database string) error {
	// Journals left from a removed database must not be applied to the restored one.
	for _, journal := range []string{"-wal", "-shm"} {
		if err := os.Remove(database + journal); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return os.Rename(staged, database)
}

type part struct {
	message int
	doc     media.Document
}

// set is the parts of one backup found so far.
type set struct {
	at    time.Time
	total int
	parts map[int]part
	tried bool
}

func (s *set) newest() int {
	id := 0
	for _, p := range s.parts {
		id = max(id, p.message)
	}
	return id
}

func (s *set) download(ctx context.Context, from Source) (archive []byte, ids []int, err error) {
	for i := 1; i <= s.total; i++ {
		p := s.parts[i]
		data, err := from.Download(ctx, p.message, p.doc.ID, p.doc.Size)
		if err != nil {
			return nil, nil, err
		}
		archive, ids = append(archive, data...), append(ids, p.message)
	}
	return archive, ids, nil
}

type finder struct{ sets map[string]*set }

func (f *finder) add(_ context.Context, m media.Message) error {
	if m.Document == nil {
		return nil
	}
	at, number, total, ok := parseName(m.Document.Name)
	if !ok {
		return nil
	}
	key := fmt.Sprintf("%s/%d", at.Format(stamp), total)
	s := f.sets[key]
	if s == nil {
		s = &set{at: at, total: total, parts: map[int]part{}}
		f.sets[key] = s
	}
	s.parts[number] = part{message: m.ID, doc: *m.Document}
	return nil
}

// ready returns the whole backups not tried yet, newest first, and marks them as tried.
func (f *finder) ready() []*set {
	var out []*set
	for _, s := range f.sets {
		if !s.tried && len(s.parts) == s.total {
			s.tried = true
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b *set) int { return b.newest() - a.newest() })
	return out
}

// memory keeps the marks of a walk that is never resumed.
type memory map[string]string

func (m memory) StateValue(_ context.Context, key string) (string, error) { return m[key], nil }

func (m memory) SetStateValue(_ context.Context, key, value string) error {
	m[key] = value
	return nil
}
