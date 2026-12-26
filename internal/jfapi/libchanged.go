package jfapi

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/coder/websocket"
)

// changeCheck is how often a connected app is told what changed in the library. A sync that adds
// hundreds of files makes one message, not hundreds.
const changeCheck = 30 * time.Second

// libraryUpdate is the data of Jellyfin's LibraryChanged message. Apps reload what it names.
type libraryUpdate struct {
	FoldersAddedTo     []string
	FoldersRemovedFrom []string
	ItemsAdded         []string
	ItemsRemoved       []string
	ItemsUpdated       []string
	CollectionFolders  []string
	IsEmpty            bool // always false when sent, but the Android TV app crashes without it
}

func (u libraryUpdate) empty() bool {
	return len(u.ItemsAdded)+len(u.ItemsRemoved)+len(u.ItemsUpdated) == 0
}

// changes compares two readings of the catalog.
func changes(old, next *snapshot) libraryUpdate {
	u := libraryUpdate{ItemsAdded: []string{}, ItemsRemoved: []string{}, ItemsUpdated: []string{}}
	addedTo, removedFrom, views := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, n := range next.all() {
		was := old.byID[n.ID]
		switch {
		case was == nil:
			u.ItemsAdded = append(u.ItemsAdded, n.ID)
			addedTo[n.Parent.ID] = true
			views[n.view().ID] = true
		case !slices.EqualFunc(was.Files, n.Files, func(a, b version) bool { return a.ID == b.ID }):
			u.ItemsUpdated = append(u.ItemsUpdated, n.ID)
			views[n.view().ID] = true
		}
	}
	for _, n := range old.all() {
		if next.byID[n.ID] == nil {
			u.ItemsRemoved = append(u.ItemsRemoved, n.ID)
			removedFrom[n.Parent.ID] = true
			views[n.view().ID] = true
		}
	}
	u.FoldersAddedTo = sorted(addedTo)
	u.FoldersRemovedFrom = sorted(removedFrom)
	u.CollectionFolders = sorted(views)
	return u
}

// sorted never returns nil, because apps expect a list.
func sorted(set map[string]bool) []string {
	out := slices.AppendSeq([]string{}, maps.Keys(set))
	slices.Sort(out)
	return out
}

// view is the top folder that holds the item.
func (n *node) view() *node {
	for n.Parent != nil {
		n = n.Parent
	}
	return n
}

// pushChanges tells one app what was added to or removed from the library since it last heard.
func (s *Server) pushChanges(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	seen, _ := s.lib.snapshot(ctx)
	tick := time.NewTicker(s.changeCheck)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		next, err := s.lib.snapshot(ctx)
		if err != nil {
			s.log.Debug("cannot read the library for a connected app", "err", err)
			continue
		}
		if seen != nil && seen != next {
			u := changes(seen, next)
			s.readDetails(ctx, next, u.ItemsAdded)
			if !u.empty() && send(ctx, conn, socketMessage{Type: "LibraryChanged", Data: u}) != nil {
				cancel() // the app is gone
				return
			}
		}
		seen = next
	}
}

// readDetails looks up new titles before an app hears of them, so it does not list them bare.
func (s *Server) readDetails(ctx context.Context, snap *snapshot, added []string) {
	for _, id := range added {
		if err := s.details.ensure(ctx, detailsOwner(snap.byID[id])); err != nil {
			s.log.Debug("cannot read title details", "err", err)
			return // the next one would most likely fail as well
		}
	}
}
