// Package mirror copies files from the main channel into other channels.
//
// Each mirror names the parts it wants (films, series, music, general video). Every bot is an
// admin of the mirror, and the bots take the copies in turn.
package mirror

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/tgerr"
	"golang.org/x/sync/errgroup"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/hold"
	"github.com/Aryan-mor/kino/internal/indexqual"
	"github.com/Aryan-mor/kino/internal/naming"
	"github.com/Aryan-mor/kino/internal/sign"
)

const (
	// copyGap is the short pause between two posts of one burst.
	copyGap = time.Second
	// mirrorBurst is how many posts one pass sends. Bots share the copies and already rest
	// between channel calls, so this is larger than a user-account forward.
	mirrorBurst = 30
	// mirrorRest is the pause after a pass. The bot pool's own gap is what avoids a flood.
	mirrorRest = 5 * time.Second
)

// Service walks the mirrors until ctx ends.
type Service struct {
	Cat  *catalog.Catalog
	Copy func(ctx context.Context, messageID int, channelID int64, replyTo int) (int, error)
	Log  *slog.Logger
	// ReadyOnly is asked at each pass. When it is true, only posts that are finished are copied:
	// their status line says ready and so does their signed line. A post that is still being
	// reviewed, or still waits for its subtitles, is left for a later pass. Nil copies everything.
	ReadyOnly func() bool
	// Replace builds a new channel when the current mirror is banned, and points this mirror at it.
	// Nil leaves the failure recorded and tries again on a later pass.
	Replace func(ctx context.Context, m catalog.Mirror) error
	// Width is how many copies run at once. Nil, or a number below 2, keeps one copy at a time.
	// Each copy still takes the next free bot, so the width is the bot count.
	Width func() int
	// Settings is the settings file. When a picture-size list is set, other sizes are left
	// uncopied, so widening the list later still sends them. Empty means every size.
	Settings string
	// Indexes posts the list of files of a mirror that is up to date. Nil posts none.
	Indexes *Indexes
	// held caches, by mirror channel, the files the channel already has.
	held map[int64]map[int64]int
	// replaced remembers a mirror that was just replaced or that failed to be replaced, so a banned
	// channel does not create a new one on every pass.
	replaced map[int64]time.Time
}

// Run copies until ctx ends. A full library is spread over many passes.
func (s *Service) Run(ctx context.Context) {
	if s.Log == nil {
		s.Log = slog.Default()
	}
	for {
		if !hold.Stopped() {
			work, done := hold.Begin(ctx)
			err := s.Pass(work)
			cancelled := work.Err() != nil
			done()
			if err != nil && ctx.Err() == nil && !cancelled {
				s.Log.Warn("mirror", "err", err)
			}
		}
		// Each pass sends up to mirrorBurst posts. Bots take those copies; the user account is not used.
		// A pause or a resume ends the rest early.
		if ok, _ := hold.Sleep(ctx, mirrorRest, nil); !ok {
			return
		}
	}
}

// Pass copies the next batch into every mirror. A file whose part the mirror does not want is
// left uncopied, so turning that part on later still sends it.
func (s *Service) Pass(ctx context.Context) error {
	if s.Copy == nil {
		return errors.New("mirror copy is not available")
	}
	mirrors, err := s.Cat.Mirrors(ctx)
	if err != nil {
		return err
	}
	for _, m := range mirrors {
		if err := s.one(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) one(ctx context.Context, m catalog.Mirror) error {
	// Before the copies of this pass: none is on its way, and a banned channel is not replaced yet.
	if s.Indexes != nil {
		if err := s.Indexes.publish(ctx, s.Cat, m); err != nil && ctx.Err() == nil {
			s.log().Warn("cannot post the index of a mirror", "channel", m.Title, "err", err)
		}
	}
	held, err := s.holdings(ctx, m)
	if err != nil {
		// A channel that is gone is left to the copy, which replaces it.
		if !channelGone(err) {
			return s.Cat.SetMirrorError(ctx, m.ID, err.Error())
		}
		held = map[int64]int{}
	}
	items, err := s.Cat.Unmirrored(ctx, m.ID)
	if err != nil {
		return err
	}
	var units []copyUnit
	room := mirrorBurst
	sel := indexqual.Set{}
	if s.Settings != "" {
		sel = indexqual.Load(s.Settings)
	}
	// planned keeps one file from going twice in a pass, when the library has it twice.
	planned := map[int64]bool{}
	push := func(reply int, docs []int64, ids ...int) {
		if room <= 0 || len(ids) == 0 {
			return
		}
		if len(ids) > room {
			ids = append([]int(nil), ids[:room]...)
		} else {
			ids = append([]int(nil), ids...)
		}
		units = append(units, copyUnit{ids: ids, docs: docs, reply: reply})
		for _, doc := range docs {
			planned[doc] = doc != 0
		}
		room -= len(ids)
	}
	for _, it := range items {
		if room <= 0 {
			break
		}
		if done, err := s.adopt(ctx, m.ID, held, it.MessageID, it.DocID); err != nil {
			return err
		} else if done || planned[it.DocID] {
			continue
		}
		kind := naming.Section(it.FileName, it.Caption, it.MIME)
		if !m.Wants(kind) {
			continue
		}
		if !sel.KeepsSize(it.FileName, it.Caption, it.MIME, it.Width, it.Height) {
			continue
		}
		if s.ReadyOnly != nil && s.ReadyOnly() && kind != naming.SectionMusic && !sign.IsReady(it.Caption) {
			continue
		}
		// A video that names a subtitle archive waits until that archive is stored, then both go
		// in one unit. The archive is forwarded as a reply to the video, so an index of the mirror
		// can find it on the video.
		ids, docs := []int{it.MessageID}, []int64{it.DocID}
		if meta, ok := sign.ParseCaption(it.Caption); ok && meta.Subs == "yes" {
			archive, hasArchive, err := s.Cat.ArchiveOf(ctx, it.MessageID)
			if err != nil {
				return err
			}
			if !hasArchive {
				continue
			}
			ids, docs = append(ids, archive.MessageID), append(docs, archive.DocID)
		}
		push(0, docs, ids...)
	}
	if room > 0 {
		late, err := s.Cat.UnmirroredArchives(ctx, m.ID)
		if err != nil {
			return err
		}
		for _, a := range late {
			if room <= 0 {
				break
			}
			if done, err := s.adopt(ctx, m.ID, held, a.MessageID, a.DocID); err != nil {
				return err
			} else if done || planned[a.DocID] {
				continue
			}
			push(a.ReplyTo, []int64{a.DocID}, a.MessageID)
		}
	}
	var failed string
	if err := s.dispatch(ctx, m, units, held, &failed); err != nil {
		return err
	}

	return s.Cat.SetMirrorError(ctx, m.ID, failed)
}

// copyUnit is one video, or a video and the subtitle archive that must follow it.
// reply is a message already in the mirror. The archive of a video copied earlier uses it.
// Inside a unit, each message after the first replies to the message just copied.
type copyUnit struct {
	ids []int
	// docs are the files of ids, in the same order.
	docs  []int64
	reply int
}

// dispatch runs each unit on its own. A unit is one video and, when it is already stored, its
// subtitle archive. The archive is a reply to that video. Units run together up to Width.
func (s *Service) dispatch(ctx context.Context, m catalog.Mirror, units []copyUnit, held map[int64]int, failed *string) error {
	if len(units) == 0 {
		return nil
	}
	width := 1
	if s.Width != nil {
		if n := s.Width(); n > 1 {
			width = n
		}
	}
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(width)
	var mu sync.Mutex
	var gone error
	for _, unit := range units {
		g.Go(func() error {
			reply := unit.reply
			for i, id := range unit.ids {
				if i > 0 {
					if err := wait(gctx, copyGap); err != nil {
						return err
					}
				}
				dest, err := s.Copy(gctx, id, m.ChannelID, reply)
				if err != nil {
					if channelGone(err) {
						mu.Lock()
						if gone == nil {
							gone = err
						}
						mu.Unlock()
						return err
					}
					if gctx.Err() != nil {
						return gctx.Err()
					}
					mu.Lock()
					if *failed == "" {
						*failed = err.Error()
					}
					mu.Unlock()
					s.log().Warn("mirror copy failed", "channel", m.Title, "message", id, "err", err)
					return err
				}
				if err := s.Cat.MarkSent(gctx, m.ID, id, dest); err != nil {
					return err
				}
				mu.Lock()
				held[unit.docs[i]] = dest
				mu.Unlock()
				s.log().Info("mirrored", "channel", m.Title, "message", id, "dest", dest, "reply", reply)
				reply = dest
			}
			return nil
		})
	}
	err := g.Wait()
	if gone != nil {
		return s.replaceBanned(ctx, m, gone)
	}
	if err != nil && *failed == "" && ctx.Err() == nil {
		return err
	}
	return nil
}

// channelGone reports that Telegram will not let this account use the channel any more.
func channelGone(err error) bool {
	return tgerr.Is(err, "CHANNEL_PRIVATE", "CHANNEL_INVALID", "USER_BANNED_IN_CHANNEL", "CHANNEL_PUBLIC_GROUP_NA")
}

// replaceBanned creates one new mirror channel and stops this pass. A second ban within six hours
// is only recorded, so a failure cannot keep creating channels.
func (s *Service) replaceBanned(ctx context.Context, m catalog.Mirror, cause error) error {
	if s.replaced != nil {
		if t, ok := s.replaced[m.ID]; ok && time.Since(t) < 6*time.Hour {
			return s.Cat.SetMirrorError(ctx, m.ID, cause.Error())
		}
	}
	if s.replaced == nil {
		s.replaced = map[int64]time.Time{}
	}
	s.replaced[m.ID] = time.Now()
	if s.Replace == nil {
		return s.Cat.SetMirrorError(ctx, m.ID, cause.Error())
	}
	s.log().Warn("mirror channel is banned; creating a new one", "channel", m.Title, "err", cause)
	if err := s.Replace(ctx, m); err != nil {
		s.log().Warn("could not create a replacement mirror", "channel", m.Title, "err", err)
		return s.Cat.SetMirrorError(ctx, m.ID, "could not create a replacement channel: "+err.Error())
	}
	s.log().Info("replaced a banned mirror channel", "channel", m.Title)
	return nil
}

func (s *Service) log() *slog.Logger {
	if s.Log == nil {
		return slog.Default()
	}
	return s.Log
}

func wait(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// ParseTarget reads a channel id, a t.me/c link, or an @username.
func ParseTarget(s string) (id int64, username string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", errors.New("enter a channel id, @username or message link")
	}
	if id, err := config.ParseChannelID(s); err == nil {
		return id, "", nil
	}
	name := s
	name = strings.TrimPrefix(name, "https://")
	name = strings.TrimPrefix(name, "http://")
	name = strings.TrimPrefix(name, "t.me/")
	name = strings.TrimPrefix(name, "@")
	if i := strings.IndexAny(name, "/?"); i >= 0 {
		name = name[:i]
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.EqualFold(name, "c") {
		return 0, "", errors.New("the channel must be a link to one of its messages, its id, or its @username")
	}
	return 0, name, nil
}
