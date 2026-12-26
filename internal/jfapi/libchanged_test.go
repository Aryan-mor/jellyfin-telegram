package jfapi

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/Aryan-mor/kino/internal/catalog"
)

// reread drops the cached reading of the catalog.
func (r *rig) reread() {
	r.server.lib.mu.Lock()
	defer r.server.lib.mu.Unlock()
	r.server.lib.snap = nil
}

func TestSocketTellsAboutLibraryChanges(t *testing.T) {
	r := newRig(t)
	r.server.changeCheck = 10 * time.Millisecond
	cat := r.server.opts.Files[0].(*catalog.Catalog)
	arrivalID, moviesID := r.id(arrival), r.node(arrival).Parent.ID

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(r.http.URL, "http")+"/socket?api_key="+r.token, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()

	next := func() libraryUpdate {
		t.Helper()
		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var m struct {
				MessageType string
				Data        json.RawMessage
			}
			decode(t, raw, &m)
			if m.MessageType == "LibraryChanged" {
				var u libraryUpdate
				decode(t, m.Data, &u)
				if !strings.Contains(string(m.Data), `"IsEmpty":false`) {
					t.Errorf("the message lacks IsEmpty, which apps require: %s", m.Data)
				}
				return u
			}
		}
	}
	time.Sleep(100 * time.Millisecond) // the first reading
	if err := cat.Delete(ctx, arrival); err != nil {
		t.Fatal(err)
	}
	r.reread()
	gone := next()
	want := []string{moviesID}
	if !slices.Equal(gone.ItemsRemoved, []string{arrivalID}) || !slices.Equal(gone.FoldersRemovedFrom, want) ||
		!slices.Equal(gone.CollectionFolders, want) || gone.ItemsAdded == nil {
		t.Errorf("removing a film sent %+v", gone)
	}

	for _, f := range testFiles() {
		if f.MessageID == arrival {
			if err := cat.Put(ctx, f); err != nil {
				t.Fatal(err)
			}
		}
	}
	r.reread()
	back := next()
	if !slices.Equal(back.ItemsAdded, []string{arrivalID}) || !slices.Equal(back.FoldersAddedTo, want) {
		t.Errorf("adding a film sent %+v", back)
	}

	if err := cat.Delete(ctx, matrixHD); err != nil {
		t.Fatal(err)
	}
	r.reread()
	if u := next(); !slices.Equal(u.ItemsUpdated, []string{r.id(matrix4K)}) || len(u.ItemsRemoved) != 0 {
		t.Errorf("removing one size of a film sent %+v", u)
	}
}
