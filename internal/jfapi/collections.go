package jfapi

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
)

// collectionsKey is what the id of the Collections view is made from.
const collectionsKey = "view:collections"

// minFilms is how many films of a TMDB collection the library needs before the collection is shown.
const minFilms = 2

const (
	addToCollection      = `INSERT OR IGNORE INTO collection_items(collection_id, item_id) VALUES(?,?)`
	removeFromCollection = `DELETE FROM collection_items WHERE collection_id=? AND item_id=?`
)

// Collections lists what the administrators made. Every user sees the same ones.
func (s *Store) Collections(ctx context.Context) ([]itemList, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.created_at, i.item_id
		FROM collections c LEFT JOIN collection_items i ON i.collection_id=c.id
		ORDER BY c.id, i.item_id`)
	if err != nil {
		return nil, err
	}
	return scanLists(rows)
}

// CreateCollection adds a collection and returns its id.
func (s *Store) CreateCollection(ctx context.Context, name string, items []string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	id := randomHex(16)
	if _, err := tx.ExecContext(ctx, `INSERT INTO collections(id, name, created_at) VALUES(?,?,?)`,
		id, name, time.Now().Unix()); err != nil {
		return "", err
	}
	if err := changeCollection(ctx, tx, addToCollection, id, items); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

// EditCollection runs addToCollection or removeFromCollection for each item. It returns errNoList
// when there is no such collection.
func (s *Store) EditCollection(ctx context.Context, change, id string, items []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var found int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM collections WHERE id=?`, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return errNoList
	}
	if err != nil {
		return err
	}
	if err := changeCollection(ctx, tx, change, id, items); err != nil {
		return err
	}
	return tx.Commit()
}

func changeCollection(ctx context.Context, tx *sql.Tx, change, id string, items []string) error {
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, change, id, item); err != nil {
			return err
		}
	}
	return nil
}

// DeleteCollection removes a collection, or returns errNoList.
func (s *Store) DeleteCollection(ctx context.Context, id string) error {
	return deletedOne(s.db.ExecContext(ctx, `DELETE FROM collections WHERE id=?`, id))
}

// collections draws the collections as the children of a view: those made by hand, which only an
// administrator may delete, and those TMDB knows. A title that left the library is not shown, but
// stays in its collection in case it comes back.
func (s *Server) collections(ctx context.Context, snap *snapshot, admin bool) (*node, error) {
	lists, err := s.store.Collections(ctx)
	if err != nil {
		return nil, err
	}
	view := &node{ID: s.lib.id(collectionsKey), Kind: kindFolder, Key: collectionsKey, Name: "Collections"}
	for _, l := range lists {
		n := &node{ID: l.ID, Kind: kindBoxSet, Key: "collection:" + l.ID, Name: l.Name, Added: l.Created, Parent: view, Deletable: admin}
		n.Children = snap.present(l.Items)
		view.Children = append(view.Children, n)
	}
	view.Children = append(view.Children, s.filmCollections(snap, view)...)
	for _, n := range view.Children {
		slices.SortStableFunc(n.Children, func(a, b *node) int { return cmp.Compare(s.released(a), s.released(b)) })
	}
	slices.SortStableFunc(view.Children, func(a, b *node) int { return cmp.Compare(a.sortName(), b.sortName()) })
	return view, nil
}

// filmCollections groups the films of the library by their TMDB collection. A film that is there
// twice counts once.
func (s *Server) filmCollections(snap *snapshot, view *node) []*node {
	var found []*node
	byID, counted := map[int]*node{}, map[int]bool{}
	for _, v := range snap.views {
		for _, film := range v.Children {
			title, id := s.details.get(film).Title, s.details.tmdbID(film)
			if film.Kind != kindMovie || title == nil || title.Collection == nil || counted[id] {
				continue
			}
			counted[id] = true
			c := title.Collection
			n := byID[c.ID]
			if n == nil {
				key := "boxset:" + itoa(c.ID)
				n = &node{ID: s.lib.id(key), Kind: kindBoxSet, Key: key, Name: c.Name, Parent: view, Art: *c}
				byID[c.ID] = n
				found = append(found, n)
			}
			n.Children = append(n.Children, film)
			n.Added = later(n.Added, film.Added)
		}
	}
	return slices.DeleteFunc(found, func(n *node) bool { return len(n.Children) < minFilms })
}

// released is when a title came out, as text that sorts by time.
func (s *Server) released(n *node) string { return cmp.Or(s.facts(n).date, itoa(n.Year)) }

// collectionItems resolves ids to what a collection can hold: anything but a whole view.
func collectionItems(snap *snapshot, ids []string) []string {
	var out []string
	for _, id := range ids {
		if n := snap.byID[normalID(id)]; n != nil && n.Kind != kindFolder {
			out = append(out, n.ID)
		}
	}
	return out
}

func (s *Server) handleCreateCollection(w http.ResponseWriter, r *http.Request) {
	q := queryOf(r)
	name := strings.TrimSpace(q.get("name"))
	if name == "" {
		http.Error(w, "a collection needs a name", http.StatusBadRequest)
		return
	}
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	id, err := s.store.CreateCollection(r.Context(), name, collectionItems(snap, q.list("ids")))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, map[string]string{"Id": id})
}

func (s *Server) handleEditCollection(change string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap, ok := s.snapshot(w, r)
		if !ok {
			return
		}
		items := collectionItems(snap, queryOf(r).list("ids"))
		s.listChanged(w, r, s.store.EditCollection(r.Context(), change, normalID(r.PathValue("collectionid")), items))
	}
}

func (s *Server) handleDeleteCollection(w http.ResponseWriter, r *http.Request) {
	s.listChanged(w, r, s.store.DeleteCollection(r.Context(), normalID(r.PathValue("itemid"))))
}
