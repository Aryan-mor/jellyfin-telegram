package tgsource

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/hold"
	"github.com/Aryan-mor/kino/internal/indexqual"
	"github.com/Aryan-mor/kino/internal/naming"
	"github.com/Aryan-mor/kino/internal/pace"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const (
	settingsKey = "tgsource_settings"
	pageSize    = 100
	// historyPages is how many older pages one channel reads per pass. One page, then the next
	// channel. New posts are still taken first (peek), so a long history cannot hide a fresh file.
	// The pass returns and comes back shortly while any channel still has older pages left.
	historyPages = 1
	// maxFloodWait is the longest Telegram wait that is slept out inside a pass.
	// Shorter than this used to give up and try again within minutes, which only
	// lengthened the wait. 3281 seconds is inside this limit.
	maxFloodWait = 90 * time.Minute
)

// Telegram is what the service needs from the signed-in accounts.
type Telegram interface {
	Lookup(ctx context.Context, input string) (tguser.Channel, error)
	History(ctx context.Context, ref tguser.SourceRef, offsetID, limit int) (tguser.Page, error)
	Copy(ctx context.Context, ref tguser.SourceRef, ids []int) error
	HasFreeSession() bool
	HasAccount() bool
}

// Service walks the source channels. It never touches playback: a failure is recorded and the next
// pass tries again.
type Service struct {
	Cat *catalog.Catalog
	TG  Telegram
	// LibraryChannel is the channel Jellyfin plays from. It is refused as a source.
	LibraryChannel int64
	Log            *slog.Logger
	// Sleep waits between groups. Tests replace it.
	Sleep func(ctx context.Context, d time.Duration) error
	Now   func() time.Time
	// InReady reports that the library already has this lookup hashtag. Nil skips the check.
	InReady func(ctx context.Context, tag string) (bool, error)
	// EnvPath is the settings file. The index quality list is read from it on every pass.
	EnvPath string

	// indexes are the mirror indexes found so far, by source. Only a pass touches them.
	indexes map[int64]cachedIndex

	mu       sync.Mutex
	loaded   bool
	set      Settings
	wake     chan struct{}
	running  bool
	note     string
	lastPass time.Time
	// passFiles and passBytes count what the pass in progress has copied, for its closing log line.
	passFiles int
	passBytes int64
	// run is held for the length of a pass, so the settings page can wait for it to stop.
	run sync.Mutex
	// cancel stops the pass in progress when the switch is turned off.
	cancel context.CancelFunc
}

// New returns a stopped service.
func New() *Service {
	return &Service{wake: make(chan struct{}, 1)}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) sleep(ctx context.Context, d time.Duration) error {
	if s.Sleep != nil {
		return s.Sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (s *Service) logf(msg string, args ...any) {
	if s.Log != nil {
		s.Log.Info(msg, args...)
	}
}

// Settings returns the saved settings.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settingsLocked(ctx)
}

func (s *Service) settingsLocked(ctx context.Context) (Settings, error) {
	if s.loaded {
		return s.set, nil
	}
	raw, err := s.Cat.StateValue(ctx, settingsKey)
	if err != nil {
		return Defaults(), err
	}
	set, cleared := decodeSettings(raw)
	s.set, s.loaded = set, true
	// Keep the retired cap from being shown and saved again by the settings page.
	if cleared {
		if b, err := json.Marshal(s.set); err == nil {
			_ = s.Cat.SetStateValue(ctx, settingsKey, string(b))
		}
	}
	return s.set, nil
}

// Save stores new settings. A wider look-back than the last finished pass walks the channels again;
// documents already copied are skipped.
func (s *Service) Save(ctx context.Context, next Settings) error {
	if err := next.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	prev, err := s.settingsLocked(ctx)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	raw, _ := json.Marshal(next)
	if err := s.Cat.SetStateValue(ctx, settingsKey, string(raw)); err != nil {
		s.mu.Unlock()
		return err
	}
	s.set = next
	cancel := s.cancel
	s.mu.Unlock()
	if prev.Enabled && !next.Enabled && cancel != nil {
		cancel()
	}
	s.kick()
	return nil
}

func (s *Service) kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run checks the channels until ctx ends.
// A system pause skips the timer. Check now, and the other buttons, still run one pass.
func (s *Service) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		set, err := s.Settings(ctx)
		if err == nil && set.Enabled && !hold.Stopped() {
			work, done := hold.Begin(ctx)
			busy := s.Pass(work)
			cancelled := work.Err() != nil
			done()
			if busy && ctx.Err() == nil && !cancelled && !hold.Stopped() {
				ok, woken := hold.Sleep(ctx, 20*time.Second, s.wake)
				if !ok {
					return
				}
				if woken {
					s.Pass(ctx)
				}
				continue
			}
		}
		wait := time.Duration(max(set.EveryMinutes, 5)) * time.Minute
		ok, woken := hold.Sleep(ctx, wait, s.wake)
		if !ok {
			return
		}
		if woken {
			if set, err := s.Settings(ctx); err == nil && set.Enabled {
				s.Pass(ctx)
			}
		}
	}
}

// Pass reads every enabled channel once: new posts first, then one page of older history.
// It returns true when the account was busy or a channel still has older history, so the caller
// tries again shortly instead of waiting for the normal interval.
func (s *Service) Pass(parent context.Context) bool {
	s.run.Lock()
	defer s.run.Unlock()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	s.mu.Lock()
	s.cancel, s.running = cancel, true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.cancel, s.running = nil, false
		s.lastPass = s.now()
		s.mu.Unlock()
	}()

	set, err := s.Settings(ctx)
	if err != nil || !set.Enabled {
		return false
	}
	s.setNote("")
	if ctx.Err() != nil {
		return false
	}
	if err := s.noteQuality(ctx); err != nil {
		s.setNote(err.Error())
		return false
	}
	sources, err := s.Cat.Sources(ctx)
	if err != nil {
		s.setNote(err.Error())
		return false
	}
	s.mu.Lock()
	s.passFiles, s.passBytes = 0, 0
	s.mu.Unlock()
	started := s.now()
	defer func() {
		s.mu.Lock()
		files, size := s.passFiles, s.passBytes
		s.mu.Unlock()
		s.logf("direct file pass finished", "copied", files, "size", humanSize(size), "took", s.now().Sub(started).Round(time.Second).String())
	}()
	more := false
	for _, src := range sources {
		if ctx.Err() != nil || !src.Enabled || src.NoForwards {
			continue
		}
		err := s.walk(ctx, src, set, historyPages)
		if errors.Is(err, errWalkMore) {
			more = true
			continue
		}
		if err == nil {
			s.logf("channel is fully read", "channel", src.Title)
		}
		if err != nil {
			if stop := s.record(ctx, src, err); stop {
				return errors.Is(err, tguser.ErrNoFreeSession)
			}
		}
	}
	return more
}

// Running reports that a direct-file pass is in progress. News checks only its newest posts then.
func (s *Service) Running() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Service) setNote(text string) {
	s.mu.Lock()
	s.note = text
	s.mu.Unlock()
}

// record stores why a channel failed. It reports true when the whole pass should stop.
func (s *Service) record(ctx context.Context, src catalog.Source, err error) (stop bool) {
	if ctx.Err() != nil {
		return true
	}
	switch {
	case errors.Is(err, tguser.ErrNoFreeSession):
		s.setNote("Waiting for a signed-in account that is free.")
		return true
	case errors.Is(err, errDailyCap):
		s.setNote("The daily limit is reached. Copying continues tomorrow.")
		return true
	}
	if _, ok := tgerr.AsFloodWait(err); ok {
		s.setNote("Telegram asked for a pause. Copying continues on the next check.")
		return true
	}
	msg := friendly(err)
	if tgerr.Is(err, "CHAT_FORWARDS_RESTRICTED") {
		// Remember it, so the page can say why and the channel is not tried again.
		_ = s.Cat.SetSourceError(ctx, src.ID, msg)
		_, _ = s.Cat.AddSource(ctx, catalog.Source{ChannelID: src.ChannelID, Username: src.Username, Title: src.Title, NoForwards: true})
		if src.Origin == catalog.OriginDiscovered {
			s.dropDiscovered(ctx, src, "its owner forbids copying")
		}
		return false
	}
	if src.Origin == catalog.OriginDiscovered && sourceBanned(err) {
		s.dropDiscovered(ctx, src, "it can no longer be read")
		return false
	}
	_ = s.Cat.SetSourceError(ctx, src.ID, msg)
	if s.Log != nil {
		s.Log.Warn("copying from a channel", "channel", src.Title, "err", err)
	}
	return false
}

func sourceBanned(err error) bool {
	return tgerr.Is(err, "CHANNEL_PRIVATE", "CHANNEL_INVALID", "USER_BANNED_IN_CHANNEL", "CHANNEL_PUBLIC_GROUP_NA")
}

func (s *Service) dropDiscovered(ctx context.Context, src catalog.Source, why string) {
	if err := s.Cat.DeleteSource(ctx, src.ID); err != nil {
		s.logf("could not remove a discovered channel", "channel", src.ChannelID, "err", err)
		return
	}
	s.logf("removed a discovered channel", "channel", src.ChannelID, "why", why)
}

func friendly(err error) string {
	switch {
	case tgerr.Is(err, "CHAT_FORWARDS_RESTRICTED"):
		return "The owner of this channel forbids copying its files. Nothing can be taken from it."
	case tgerr.Is(err, "CHANNEL_PRIVATE", "CHANNEL_INVALID"):
		return "This account cannot read the channel any more. Join it again, or remove it from the list."
	case tgerr.Is(err, "CHAT_ADMIN_REQUIRED", "CHAT_WRITE_FORBIDDEN"):
		return "This account may not post in the library channel."
	}
	return err.Error()
}

var errDailyCap = errors.New("daily limit reached")

// errWalkMore means this channel still has history left, and the pass should visit the other channels first.
var errWalkMore = errors.New("more history")

// walk goes through one channel from its newest message downwards, until it meets what an earlier
// walk handled, the channel's look-back, or budget pages. New posts above the walk are copied
// before any older page. Progress is saved after every page, so a restart resumes. A negative
// budget means no page limit.
func (s *Service) walk(ctx context.Context, src catalog.Source, set Settings, budget int) error {
	days := src.DaysBack(set.LookBackDays)
	ref := tguser.SourceRef{ChannelID: src.ChannelID, Username: src.Username}
	w := catalog.SourceWalk{Cursor: src.Cursor, ScanTop: src.ScanTop, Watermark: src.Watermark, CoveredDays: src.CoveredDays}
	var edge edgeMsg
	// A finished week stores the newest id and stops. That left the older files uncopied.
	// All-history (zero days) resumes under that id instead of treating the channel as done.
	if w.Cursor == 0 && days == 0 && w.Watermark > 1 && w.CoveredDays != 0 {
		w.Cursor = w.Watermark
		w.ScanTop = w.Watermark
	}
	if w.Cursor == 0 {
		if !covers(w.CoveredDays, days) {
			w.Watermark = 0
		}
		w.ScanTop = 0
	} else {
		var err error
		if edge, err = s.edgeAt(ctx, ref, w.Cursor); err != nil {
			return err
		}
		// Posts that arrived after this walk started sit above its top. Take them before going on.
		if err := s.peek(ctx, src, set, &w); err != nil {
			return err
		}
	}
	var cutoff time.Time
	if days > 0 {
		cutoff = s.now().AddDate(0, 0, -days)
	}
	// A history page is already older than the live top. The top stays the watermark so a new
	// post is still seen first; it must not hide the files under it.
	floor := w.Watermark
	if w.Cursor > 0 {
		floor = 0
	}
	pages := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if budget > 0 && pages >= budget {
			return errWalkMore
		}
		pages++
		page, err := s.page(ctx, src.ID, ref, w.Cursor)
		if err != nil {
			return err
		}
		if w.ScanTop == 0 {
			// The first page starts at the newest message, so its highest id is the top of this walk.
			w.ScanTop = page.Highest
		}
		done := !page.More || page.Lowest == 0 || page.Lowest <= floor
		if !cutoff.IsZero() && !page.Oldest.IsZero() && page.Oldest.Before(cutoff) {
			done = true
		}
		var take []tguser.Post
		for _, p := range page.Posts {
			if p.ID > floor && (cutoff.IsZero() || !p.Date.Before(cutoff)) {
				take = append(take, p)
			}
		}
		s.logf("read a page of history", "channel", src.Title, "page", pages, "messages", len(page.Posts), "in range", len(take), "oldest", dateOf(page.Oldest), "more", !done)
		// edge is the message directly under the newest post of this page: the oldest message of
		// the page already read. The subtitle archive is posted under its video, so it is seen first.
		if err := s.copyPosts(ctx, src, take, set, subsBelow(page, edge)); err != nil {
			return err
		}
		edge = oldestEdge(page)
		if done {
			if w.ScanTop > w.Watermark {
				w.Watermark = w.ScanTop
			}
			w.Cursor, w.ScanTop, w.CoveredDays = 0, 0, days
			return s.Cat.SaveSourceWalk(ctx, src.ID, w, "")
		}
		w.Cursor = page.Lowest
		if err := s.Cat.SaveSourceWalk(ctx, src.ID, w, ""); err != nil {
			return err
		}
	}
}

// edgeAt is the message saved as the cursor: the one directly under the next older page.
func (s *Service) edgeAt(ctx context.Context, ref tguser.SourceRef, cursor int) (edgeMsg, error) {
	if cursor <= 0 {
		return edgeMsg{}, nil
	}
	page, err := s.TG.History(ctx, ref, cursor+1, 1)
	if err != nil {
		return edgeMsg{}, err
	}
	edge := edgeMsg{id: page.Lowest}
	for _, p := range page.Posts {
		if p.ID == page.Lowest {
			edge.post = p
			edge.doc = true
			break
		}
	}
	return edge, nil
}

// peek copies posts newer than the walk's top and raises that top. The backfill cursor stays.
func (s *Service) peek(ctx context.Context, src catalog.Source, set Settings, w *catalog.SourceWalk) error {
	if w.ScanTop == 0 {
		return nil
	}
	ref := tguser.SourceRef{ChannelID: src.ChannelID, Username: src.Username}
	cursor := 0
	for {
		page, err := s.TG.History(ctx, ref, cursor, pageSize)
		if err != nil {
			return err
		}
		var take []tguser.Post
		for _, p := range page.Posts {
			if p.ID > w.ScanTop {
				take = append(take, p)
			}
		}
		if err := s.copyPosts(ctx, src, take, set, subsBelow(page, edgeMsg{})); err != nil {
			return err
		}
		if page.Highest > w.ScanTop {
			w.ScanTop = page.Highest
		}
		if !page.More || page.Lowest == 0 || page.Lowest <= w.ScanTop {
			return s.Cat.SaveSourceWalk(ctx, src.ID, *w, "")
		}
		cursor = page.Lowest
	}
}

// covers says whether a walk made with have days of look-back already handled want days.
// Zero days means all of the history, and -1 means no walk has finished yet.
func covers(have, want int) bool {
	switch {
	case have < 0:
		return false
	case have == 0:
		return true
	case want == 0:
		return false
	default:
		return have >= want
	}
}

// keepsQuality reports that this post matches the picture sizes in the settings file.
// With no file, or no list, every video may be copied.
func (s *Service) keepsQuality(p tguser.Post) bool {
	if s.EnvPath == "" {
		return true
	}
	return indexqual.Load(s.EnvPath).Forwards(p.Name, p.Caption, p.Width, p.Height)
}

// noteQuality rewinds the source walks once when the size list changes, so a wider list
// can copy posts that were left behind. A library that has never stored a choice is treated
// as "all", and is not walked again for that.
func (s *Service) noteQuality(ctx context.Context) error {
	if s.EnvPath == "" || s.Cat == nil {
		return nil
	}
	key := indexqual.Load(s.EnvPath).Key()
	const stateKey = "index.qualities.copy"
	stored, err := s.Cat.StateValue(ctx, stateKey)
	if err != nil {
		return err
	}
	prev := stored
	if prev == "" {
		prev = "all"
	}
	if prev == key {
		if stored == key {
			return nil
		}
		return s.Cat.SetStateValue(ctx, stateKey, key)
	}
	if err := s.Cat.RestartSourceWalk(ctx); err != nil {
		return err
	}
	s.logf("index quality changed, reading source channels again", "from", prev, "to", key)
	return s.Cat.SetStateValue(ctx, stateKey, key)
}

// copyPosts forwards the posts that pass the rules, oldest first, a few at a time.
// subs maps a video message to the subtitle document posted directly under it.
func (s *Service) copyPosts(ctx context.Context, src catalog.Source, posts []tguser.Post, set Settings, subs map[int]tguser.Post) error {
	if src.Strict {
		set.NeedTitle = true
	}
	var want []tguser.Post
	inPage := map[string]bool{}
	notWanted, copiedBefore, skippedQuality := 0, 0, 0
	for _, p := range posts {
		if ok, _ := set.Wanted(p); !ok {
			notWanted++
			continue
		}
		if !s.keepsQuality(p) {
			skippedQuality++
			s.logf("skipped quality", "channel", src.Title, "file", p.Name)
			continue
		}
		key := fmt.Sprintf("%s|%d", p.Name, p.Size)
		if inPage[key] {
			copiedBefore++
			continue
		}
		if same, err := s.Cat.CopiedFile(ctx, p.Name, p.Size); err != nil {
			return err
		} else if same {
			copiedBefore++
			continue
		}
		inPage[key] = true
		if done, err := s.Cat.CopiedDoc(ctx, p.DocID); err != nil {
			return err
		} else if done {
			copiedBefore++
			continue
		}
		want = append(want, p)
	}
	if len(posts) > 0 {
		var total int64
		for _, p := range want {
			total += p.Size
		}
		s.logf("checked posts", "channel", src.Title, "posts", len(posts), "to copy", len(want), "size", humanSize(total), "skipped, not a wanted file", notWanted, "skipped, already copied", copiedBefore, "skipped, quality", skippedQuality)
	}
	sort.Slice(want, func(i, j int) bool { return want[i].ID < want[j].ID })
	ref := tguser.SourceRef{ChannelID: src.ChannelID, Username: src.Username}
	for len(want) > 0 {
		// A short random burst goes out, then a random rest, so the beat is never the same twice.
		// The account clock in tguser spaces the request itself; this rest is on top of that.
		// A subtitle under a video shares that video's place in the burst, so the pair is one forward.
		budget := pace.Burst()
		var batch []tguser.Post
		used := 0
		for len(want) > 0 {
			need := 1
			if sub, ok := subs[want[0].ID]; ok && !sub.NoForward && sub.ID != want[0].ID {
				need = 2
			}
			if used > 0 && used+need > budget {
				break
			}
			batch = append(batch, want[0])
			used += need
			want = want[1:]
			if used >= budget {
				break
			}
		}
		if set.MaxPerDay > 0 {
			day := s.now()
			start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
			have, err := s.Cat.CopyCount(ctx, start)
			if err != nil {
				return err
			}
			if have >= set.MaxPerDay {
				s.logf("daily limit reached, copying stops until tomorrow", "limit", set.MaxPerDay, "copied today", have)
				return errDailyCap
			}
			// A burst never goes past the cap: send what is left of today's allowance.
			if room := set.MaxPerDay - have; len(batch) > room {
				want = append(batch[room:len(batch):len(batch)], want...)
				batch = batch[:room]
			}
		}
		if err := s.copyBatch(ctx, src, ref, batch, subs); err != nil {
			return err
		}
		if len(want) > 0 && set.PauseSeconds > 0 {
			rest := pace.Pause(time.Duration(set.PauseSeconds) * time.Second)
			s.logf("resting between groups", "channel", src.Title, "for", rest.Round(time.Second).String(), "left on this page", len(want))
			if err := s.sleep(ctx, rest); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) copyBatch(ctx context.Context, src catalog.Source, ref tguser.SourceRef, batch []tguser.Post, subs map[int]tguser.Post) error {
	var ids []int
	var send []tguser.Post
	for _, p := range batch {
		if p.NoForward {
			s.logf("skipped a protected file", "channel", src.Title, "file", p.Name, "size", humanSize(p.Size))
			if err := s.mark(ctx, src, p, catalog.CopyFailed, "this post is protected from copying"); err != nil {
				return err
			}
			continue
		}
		if tag := naming.BaseTag(naming.LookupTag(naming.Parse(p.Name, p.Caption))); tag != "" && s.InReady != nil {
			yes, err := s.InReady(ctx, tag)
			if err != nil {
				return err
			}
			if yes {
				if err := s.Cat.MarkCopied(ctx, s.now(), p.DocID, src.ID, p.ID, p.Name, p.Size, catalog.CopyPresent, "already in Ready"); err != nil {
					return err
				}
				continue
			}
		}
		ids = append(ids, p.ID)
		send = append(send, p)
		if sub, ok := subs[p.ID]; ok && !sub.NoForward && sub.ID != p.ID {
			ids = append(ids, sub.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var total int64
	for _, p := range send {
		total += p.Size
	}
	s.logf("copying to the library", "channel", src.Title, "files", len(send), "messages", len(ids), "size", humanSize(total))
	began := s.now()
	err := s.forward(ctx, ref, ids)
	if err == nil {
		for _, p := range send {
			if err := s.mark(ctx, src, p, catalog.CopyDone, ""); err != nil {
				return err
			}
			s.logf("copied", "channel", src.Title, "file", p.Name, "size", humanSize(p.Size))
		}
		s.addPass(len(send), total)
		s.logf("copied a group", "channel", src.Title, "files", len(send), "size", humanSize(total), "took", s.now().Sub(began).Round(time.Millisecond).String())
		return nil
	}
	s.logf("copy failed", "channel", src.Title, "files", len(send), "err", err)
	// A message deleted since it was listed fails the whole group. Try them one by one so the rest go through.
	if len(send) > 1 && tgerr.Is(err, "MESSAGE_ID_INVALID", "MESSAGE_ID_EMPTY") {
		for _, p := range send {
			one := s.forward(ctx, ref, []int{p.ID})
			switch {
			case one == nil:
				if err := s.mark(ctx, src, p, catalog.CopyDone, ""); err != nil {
					return err
				}
				s.addPass(1, p.Size)
				s.logf("copied", "channel", src.Title, "file", p.Name, "size", humanSize(p.Size))
			case tgerr.Is(one, "MESSAGE_ID_INVALID", "MESSAGE_ID_EMPTY"):
				s.logf("skipped a deleted post", "channel", src.Title, "file", p.Name)
				if err := s.mark(ctx, src, p, catalog.CopyFailed, "the post was deleted"); err != nil {
					return err
				}
			default:
				return one
			}
		}
		return nil
	}
	return err
}

// forward sends once and sleeps out a short Telegram wait before trying a second time.
func (s *Service) forward(ctx context.Context, ref tguser.SourceRef, ids []int) error {
	err := s.TG.Copy(ctx, ref, ids)
	if wait, ok := tgerr.AsFloodWait(err); ok && wait > 0 && wait <= maxFloodWait {
		s.setNote(fmt.Sprintf("Telegram asked for a pause of %d seconds.", int(wait.Seconds())))
		s.logf("Telegram asked for a pause, waiting", "seconds", int(wait.Seconds()))
		if serr := s.sleep(ctx, wait+time.Second); serr != nil {
			return serr
		}
		return s.TG.Copy(ctx, ref, ids)
	}
	return err
}

func (s *Service) addPass(files int, size int64) {
	s.mu.Lock()
	s.passFiles += files
	s.passBytes += size
	s.mu.Unlock()
}

// humanSize writes a byte count the way a person reads it.
func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// dateOf writes a day, or a dash when the time is unknown.
func dateOf(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func (s *Service) mark(ctx context.Context, src catalog.Source, p tguser.Post, state, errText string) error {
	if err := s.Cat.MarkCopied(ctx, s.now(), p.DocID, src.ID, p.ID, p.Name, p.Size, state, errText); err != nil {
		return err
	}
	ok := 0
	if state == catalog.CopyDone {
		ok = 1
	}
	return s.Cat.AddSourceCounts(ctx, src.ID, 1, ok)
}

// Add looks a channel up with the signed-in account and stores it.
func (s *Service) Add(ctx context.Context, input string) (catalog.Source, error) {
	ch, err := s.TG.Lookup(ctx, input)
	if err != nil {
		if errors.Is(err, tguser.ErrNoFreeSession) {
			return catalog.Source{}, errors.New("sign in a Telegram account that is an admin of the library channel first, and wait until it is not uploading")
		}
		return catalog.Source{}, err
	}
	if ch.ID == s.LibraryChannel {
		return catalog.Source{}, errors.New("that is the library channel itself. Give the channel to copy from")
	}
	src, err := s.Cat.AddSource(ctx, catalog.Source{ChannelID: ch.ID, Username: ch.Username, Title: ch.Title, NoForwards: ch.NoForwards})
	if err != nil {
		return catalog.Source{}, err
	}
	if src.NoForwards {
		_ = s.Cat.SetSourceError(ctx, src.ID, friendly(tgerr.New(400, "CHAT_FORWARDS_RESTRICTED")))
		src.Error = friendly(tgerr.New(400, "CHAT_FORWARDS_RESTRICTED"))
	}
	s.kick()
	return src, nil
}

// AddDiscovered adds a channel the Telegram search found trustworthy. It reports false when the
// channel is already a source, cannot be copied from, or is the library channel. The channel is
// marked as discovered, so the panel can tell it from one a person added.
func (s *Service) AddDiscovered(ctx context.Context, channelID int64, note string) (bool, error) {
	if channelID == s.LibraryChannel {
		return false, nil
	}
	if _, found, err := s.Cat.SourceByChannel(ctx, channelID); err != nil || found {
		return false, err
	}
	ch, err := s.TG.Lookup(ctx, fmt.Sprintf("-100%d", channelID))
	if err != nil {
		return false, err
	}
	if ch.NoForwards {
		return false, nil
	}
	src, added, err := s.Cat.AddDiscoveredSource(ctx, catalog.Source{ChannelID: ch.ID, Username: ch.Username, Title: ch.Title}, note)
	if err != nil {
		return false, err
	}
	if added {
		s.logf("a discovered channel was added to the direct file channels", "channel", src.ChannelID, "note", note)
		s.kick()
	}
	return added, nil
}

// Remove forgets a channel. What it already gave the library stays.
func (s *Service) Remove(ctx context.Context, id int64) error { return s.Cat.DeleteSource(ctx, id) }

// idleSourceAfter is how long a discovered channel may go without giving a file before a new find
// can take its place. A banned channel is removed at once.
const idleSourceAfter = 21 * 24 * time.Hour

// FreeSlot removes one discovered channel that is banned, forbids copying, or has not given a
// file for a long time. It reports false when every discovered channel is still usable. A channel
// a person added is left alone.
func (s *Service) FreeSlot(ctx context.Context) (bool, error) {
	sources, err := s.Cat.Sources(ctx)
	if err != nil {
		return false, err
	}
	var drop catalog.Source
	var dropAt int64
	found := false
	now := s.now()
	for _, src := range sources {
		if src.Origin != catalog.OriginDiscovered {
			continue
		}
		last, err := s.Cat.SourceLastCopy(ctx, src.ID)
		if err != nil {
			return false, err
		}
		if !sourceDroppable(src, last, now) {
			continue
		}
		activity := src.Added
		if last > activity {
			activity = last
		}
		if sourceBannedText(src.Error) || src.NoForwards {
			activity = 0
		}
		if !found || activity < dropAt {
			drop, dropAt, found = src, activity, true
		}
	}
	if !found {
		return false, nil
	}
	why := "it has not given a file for a long time"
	if sourceBannedText(drop.Error) || drop.NoForwards {
		why = "it can no longer be read"
	}
	s.dropDiscovered(ctx, drop, why)
	return true, nil
}

// sourceDroppable reports that a discovered channel should give up its place.
func sourceDroppable(src catalog.Source, lastCopy int64, now time.Time) bool {
	if src.Origin != catalog.OriginDiscovered {
		return false
	}
	if src.NoForwards || sourceBannedText(src.Error) {
		return true
	}
	activity := src.Added
	if lastCopy > activity {
		activity = lastCopy
	}
	if activity <= 0 {
		return false
	}
	return now.Sub(time.Unix(activity, 0)) > idleSourceAfter
}

func sourceBannedText(msg string) bool {
	msg = strings.ToLower(msg)
	for _, part := range []string{"cannot read", "channel_private", "channel_invalid", "user_banned", "forbids copying"} {
		if strings.Contains(msg, part) {
			return true
		}
	}
	return false
}

// Strict makes one channel keep only files whose name shows a year or an episode number.
func (s *Service) Strict(ctx context.Context, id int64, on bool) error {
	return s.Cat.SetSourceStrict(ctx, id, on)
}

// SetLookBack sets how far back this channel is read. Negative uses the shared rule. Zero means
// all of its history. A wider window than the last finished walk starts that walk again.
func (s *Service) SetLookBack(ctx context.Context, id int64, days int) error {
	if days < 0 {
		days = catalog.InheritLookBack
	}
	src, ok, err := s.Cat.Source(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("no such channel")
	}
	if err := s.Cat.SetSourceLookBack(ctx, id, days); err != nil {
		return err
	}
	set, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	src.LookBack = days
	if !covers(src.CoveredDays, src.DaysBack(set.LookBackDays)) {
		if err := s.Cat.SaveSourceWalk(ctx, id, catalog.SourceWalk{CoveredDays: catalog.InheritLookBack}, ""); err != nil {
			return err
		}
	}
	s.kick()
	return nil
}

// Pause stops or resumes one channel.
func (s *Service) Pause(ctx context.Context, id int64, enabled bool) error {
	if err := s.Cat.SetSourceEnabled(ctx, id, enabled); err != nil {
		return err
	}
	s.kick()
	return nil
}

// CheckNow asks for a pass right away.
func (s *Service) CheckNow() { s.kick() }

// Rescan makes every channel be walked again from the top, within the look-back limit.
func (s *Service) Rescan(ctx context.Context) error {
	if err := s.Cat.RestartSourceWalk(ctx); err != nil {
		return err
	}
	s.kick()
	return nil
}

// Status is the JSON the panel shows.
func (s *Service) Status(ctx context.Context) (map[string]any, error) {
	set, err := s.Settings(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.Cat.Sources(ctx)
	if err != nil {
		return nil, err
	}
	if sources == nil {
		sources = []catalog.Source{}
	}
	recent, err := s.Cat.RecentCopies(ctx, 15)
	if err != nil {
		return nil, err
	}
	if recent == nil {
		recent = []catalog.CopyRow{}
	}
	day := s.now()
	today, _ := s.Cat.CopyCount(ctx, time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location()))
	s.mu.Lock()
	defer s.mu.Unlock()
	last := int64(0)
	if !s.lastPass.IsZero() {
		last = s.lastPass.Unix()
	}
	return map[string]any{
		"settings": set, "sources": sources, "recent": recent, "today": today,
		"running": s.running, "note": s.note, "last_pass": last,
		"account_free": s.TG.HasFreeSession(),
	}, nil
}

// DescribeWindow turns days into words for logs.
func DescribeWindow(days int) string {
	if days == 0 {
		return "all history"
	}
	return strings.TrimSpace(fmt.Sprintf("%d days", days))
}
