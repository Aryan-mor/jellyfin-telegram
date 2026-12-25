// Package blockstore keeps 1 MiB video blocks on disk.
//
// Pinned blocks hold what a media probe reads, so later probes need no Telegram call. They
// outlive other blocks, but both count against one size limit, and both expire when unused.
package blockstore

import (
	"container/list"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// maxPinnedPerFile covers the 32 MB ffprobe reads and an index at the end of the file. A probe
	// that runs while a film plays would otherwise pin the whole film.
	maxPinnedPerFile = 40
	// touchEvery limits how often a read is written back to disk as the time of last use.
	touchEvery = time.Hour
)

type key struct {
	doc   int64
	block int64
}

type entry struct {
	key    key
	size   int64
	pinned bool
	used   time.Time
	elem   *list.Element // in pins when pinned, otherwise in lru
}

// Store is safe for concurrent use. A single mutex also serialises file access, because
// Windows refuses to rename or delete a file another goroutine has open.
type Store struct {
	mu       sync.Mutex
	dir      string
	maxBytes int64
	used     int64 // bytes of blocks that are not pinned
	pinned   int64
	index    map[key]*entry
	lru      *list.List // front is most recently used
	pins     *list.List // front is most recently used
	docPins  map[int64]int
	maxIdle  time.Duration // zero keeps unused blocks
}

// Usage is what one document holds in the cache.
type Usage struct {
	Doc      int64
	Bytes    int64
	LastUsed time.Time
}

// Open loads the existing blocks below dir. SetLimits then applies the limits, so that expired
// blocks go before fresh ones make room for them.
func Open(dir string, maxBytes int64) (*Store, error) {
	s := &Store{dir: dir, maxBytes: maxBytes, index: map[key]*entry{}, lru: list.New(), pins: list.New(), docPins: map[int64]int{}}
	for _, kind := range []string{"pin", "lru"} {
		if err := os.MkdirAll(filepath.Join(dir, kind), 0o700); err != nil {
			return nil, err
		}
	}
	var found []*entry
	for _, kind := range []string{"pin", "lru"} {
		entries, err := s.load(kind, kind == "pin")
		if err != nil {
			return nil, err
		}
		found = append(found, entries...)
	}
	s.restore(found)
	return s, nil
}

// Has reports whether a block is stored, without reading it.
func (s *Store) Has(doc, block int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.index[key{doc, block}]
	return ok
}

// IsPinned reports whether a block is stored and protected from eviction.
func (s *Store) IsPinned(doc, block int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.index[key{doc, block}]
	return ok && e.pinned
}

// Get returns a stored block.
func (s *Store) Get(doc, block int64) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.index[key{doc, block}]
	if !ok {
		return nil, false
	}
	data, err := os.ReadFile(s.path(e.key, e.pinned))
	if err != nil {
		s.forget(e)
		return nil, false
	}
	s.listOf(e).MoveToFront(e.elem)
	if now := time.Now(); now.Sub(e.used) >= touchEvery {
		e.used = now
		_ = os.Chtimes(s.path(e.key, e.pinned), now, now)
	}
	return data, true
}

// Put stores a block in the evictable area, unless it is already stored.
func (s *Store) Put(doc, block int64, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key{doc, block}
	if _, ok := s.index[k]; ok {
		return nil
	}
	final := s.path(k, false)
	if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(final), "*.tmp")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	e := &entry{key: k, size: int64(len(data)), used: time.Now()}
	e.elem = s.lru.PushFront(e)
	s.index[k] = e
	s.used += e.size
	s.evict()
	return nil
}

// Pin keeps a stored block longer than others. A missing block is ignored, and so is one past
// the limit of its document.
func (s *Store) Pin(doc, block int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.index[key{doc, block}]
	if !ok || e.pinned || s.docPins[doc] >= maxPinnedPerFile {
		return nil
	}
	final := s.path(e.key, true)
	if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
		return err
	}
	if err := os.Rename(s.path(e.key, false), final); err != nil {
		return err
	}
	s.lru.Remove(e.elem)
	s.used -= e.size
	e.pinned = true
	s.addPin(e)
	s.evict()
	return nil
}

// RemoveDoc deletes every block of a document.
func (s *Store) RemoveDoc(doc int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, e := range s.index {
		if k.doc == doc {
			s.forget(e)
		}
	}
	name := strconv.FormatInt(doc, 10)
	return errors.Join(
		os.RemoveAll(filepath.Join(s.dir, "pin", name)),
		os.RemoveAll(filepath.Join(s.dir, "lru", name)),
	)
}

// Clear deletes the blocks of the documents that match, and reports the bytes freed.
func (s *Store) Clear(match func(doc int64) bool) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dropWhere(func(e *entry) bool { return match(e.key.doc) })
}

// Sweep deletes blocks nobody has read for longer than the idle limit, and reports the bytes freed.
func (s *Store) Sweep() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sweep()
}

func (s *Store) sweep() int64 {
	if s.maxIdle <= 0 {
		return 0
	}
	cutoff := time.Now().Add(-s.maxIdle)
	return s.dropWhere(func(e *entry) bool { return e.used.Before(cutoff) })
}

// SetLimits changes the size limit and how long an unused block is kept, and applies both at once.
func (s *Store) SetLimits(maxBytes int64, maxIdle time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.maxBytes, s.maxIdle = maxBytes, maxIdle
	s.sweep()
	s.evict()
}

// Limits returns what SetLimits last set.
func (s *Store) Limits() (maxBytes int64, maxIdle time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.maxBytes, s.maxIdle
}

// Used returns the bytes held by evictable blocks.
func (s *Store) Used() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used
}

// Total returns every byte the cache holds.
func (s *Store) Total() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used + s.pinned
}

// Usage lists what each document holds.
func (s *Store) Usage() []Usage {
	s.mu.Lock()
	defer s.mu.Unlock()
	docs := map[int64]*Usage{}
	for k, e := range s.index {
		u := docs[k.doc]
		if u == nil {
			u = &Usage{Doc: k.doc}
			docs[k.doc] = u
		}
		u.Bytes += e.size
		if e.used.After(u.LastUsed) {
			u.LastUsed = e.used
		}
	}
	out := make([]Usage, 0, len(docs))
	for _, u := range docs {
		out = append(out, *u)
	}
	return out
}

// evict gives pinned blocks at most half of the limit, so playback always has room.
func (s *Store) evict() {
	for s.pinned > s.maxBytes/2 && s.pins.Len() > 0 {
		s.drop(s.pins.Back().Value.(*entry))
	}
	for s.used+s.pinned > s.maxBytes && s.lru.Len() > 0 {
		s.drop(s.lru.Back().Value.(*entry))
	}
}

func (s *Store) dropWhere(match func(*entry) bool) (freed int64) {
	for _, e := range s.index {
		if match(e) {
			freed += e.size
			s.drop(e)
		}
	}
	return freed
}

// drop deletes a block, and its folder once that is empty.
func (s *Store) drop(e *entry) {
	p := s.path(e.key, e.pinned)
	_ = os.Remove(p)
	_ = os.Remove(filepath.Dir(p)) // fails while other blocks are in it
	s.forget(e)
}

func (s *Store) forget(e *entry) {
	s.listOf(e).Remove(e.elem)
	if e.pinned {
		s.pinned -= e.size
		if s.docPins[e.key.doc]--; s.docPins[e.key.doc] <= 0 {
			delete(s.docPins, e.key.doc)
		}
	} else {
		s.used -= e.size
	}
	delete(s.index, e.key)
}

func (s *Store) listOf(e *entry) *list.List {
	if e.pinned {
		return s.pins
	}
	return s.lru
}

func (s *Store) addPin(e *entry) {
	e.elem = s.pins.PushFront(e)
	s.pinned += e.size
	s.docPins[e.key.doc]++
}

// restore rebuilds both lists from disk, oldest first. Pins past the limit of their document,
// left by an older version, are deleted.
func (s *Store) restore(found []*entry) {
	slices.SortFunc(found, func(a, b *entry) int { return a.used.Compare(b.used) })
	for _, e := range found {
		if _, dup := s.index[e.key]; dup || (e.pinned && s.docPins[e.key.doc] >= maxPinnedPerFile) {
			_ = os.Remove(s.path(e.key, e.pinned))
			continue
		}
		s.index[e.key] = e
		if e.pinned {
			s.addPin(e)
			continue
		}
		e.elem = s.lru.PushFront(e)
		s.used += e.size
	}
}

func (s *Store) path(k key, pinned bool) string {
	kind := "lru"
	if pinned {
		kind = "pin"
	}
	return filepath.Join(s.dir, kind, strconv.FormatInt(k.doc, 10), strconv.FormatInt(k.block, 10))
}

func (s *Store) load(kind string, pinned bool) (found []*entry, err error) {
	root := filepath.Join(s.dir, kind)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, ".tmp") {
			return os.Remove(p)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) != 2 {
			return fmt.Errorf("unexpected cache file %s", p)
		}
		doc, err1 := strconv.ParseInt(parts[0], 10, 64)
		block, err2 := strconv.ParseInt(parts[1], 10, 64)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("unexpected cache file %s", p)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		found = append(found, &entry{key: key{doc, block}, size: info.Size(), pinned: pinned, used: info.ModTime()})
		return nil
	})
	return found, err
}
