package jfapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// playlistsKey is what the id of the Playlists view is made from.
const playlistsKey = "view:playlists"

// errNoList means there is no such playlist of the user, or no such collection.
var errNoList = errors.New("no such list")

// itemList is a playlist or a collection. An item is in it at most once, as in Jellyfin, so the id
// of an entry in a playlist is the id of its item.
type itemList struct {
	ID, Name string
	Created  time.Time
	Items    []string
}

// Playlists lists what a user made, by name.
func (s *Store) Playlists(ctx context.Context, userID string) ([]itemList, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id, p.name, p.created_at, i.item_id
		FROM playlists p LEFT JOIN playlist_items i ON i.playlist_id=p.id
		WHERE p.user_id=? ORDER BY p.name COLLATE NOCASE, p.id, i.position`, userID)
	if err != nil {
		return nil, err
	}
	return scanLists(rows)
}

// scanLists reads rows of id, name, time and item, with the rows of one list together.
func scanLists(rows *sql.Rows) ([]itemList, error) {
	defer rows.Close()
	var out []itemList
	for rows.Next() {
		var p itemList
		var created int64
		var item sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &created, &item); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != p.ID {
			p.Created = time.Unix(created, 0).UTC()
			out = append(out, p)
		}
		if last := &out[len(out)-1]; item.Valid {
			last.Items = append(last.Items, item.String)
		}
	}
	return out, rows.Err()
}

// CreatePlaylist adds a playlist and returns its id.
func (s *Store) CreatePlaylist(ctx context.Context, userID, name string, items []string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	id := randomHex(16)
	if _, err := tx.ExecContext(ctx, `INSERT INTO playlists(id, user_id, name, created_at) VALUES(?,?,?,?)`,
		id, userID, name, time.Now().Unix()); err != nil {
		return "", err
	}
	if err := writePlaylistItems(ctx, tx, id, items); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

// EditPlaylist replaces the items of a user's playlist with what change makes of them. It returns
// errNoList when the user has no such playlist.
func (s *Store) EditPlaylist(ctx context.Context, userID, id string, change func(items []string) []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var found int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM playlists WHERE id=? AND user_id=?`, id, userID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return errNoList
	}
	if err != nil {
		return err
	}
	items, err := readPlaylistItems(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := writePlaylistItems(ctx, tx, id, change(items)); err != nil {
		return err
	}
	return tx.Commit()
}

// DeletePlaylist removes a user's playlist, or returns errNoList.
func (s *Store) DeletePlaylist(ctx context.Context, userID, id string) error {
	return deletedOne(s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id=? AND user_id=?`, id, userID))
}

func deletedOne(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errNoList
	}
	return nil
}

func readPlaylistItems(ctx context.Context, tx *sql.Tx, id string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT item_id FROM playlist_items WHERE playlist_id=? ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var item string
		if err := rows.Scan(&item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writePlaylistItems(ctx context.Context, tx *sql.Tx, id string, items []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_items WHERE playlist_id=?`, id); err != nil {
		return err
	}
	for position, item := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO playlist_items(playlist_id, item_id, position) VALUES(?,?,?)`,
			id, item, position); err != nil {
			return err
		}
	}
	return nil
}

// playlists draws a user's playlists as the children of a view. They stay out of the snapshot,
// which every user shares. An item that left the library is not shown, but keeps its place in case
// it comes back.
func (s *Server) playlists(ctx context.Context, snap *snapshot, userID string) (*node, error) {
	lists, err := s.store.Playlists(ctx, userID)
	if err != nil {
		return nil, err
	}
	view := &node{ID: s.lib.id(playlistsKey), Kind: kindFolder, Key: playlistsKey, Name: "Playlists"}
	for _, p := range lists {
		n := &node{ID: p.ID, Kind: kindPlaylist, Key: "playlist:" + p.ID, Name: p.Name, Added: p.Created, Parent: view, Deletable: true}
		n.Children = snap.present(p.Items)
		view.Children = append(view.Children, n)
	}
	return view, nil
}

// ownViews are the views drawn for each request: the collections and the viewer's playlists.
func (s *Server) ownViews(r *http.Request, snap *snapshot) ([]*node, error) {
	collections, err := s.collections(r.Context(), snap, sessionOf(r).User.Admin)
	if err != nil {
		return nil, err
	}
	playlists, err := s.playlists(r.Context(), snap, viewer(r))
	if err != nil {
		return nil, err
	}
	return []*node{collections, playlists}, nil
}

// ownItem finds one of the views or something in them. It returns nil for any other id.
func ownItem(views []*node, id string) *node {
	for _, view := range views {
		if view.ID == id {
			return view
		}
		if i := slices.IndexFunc(view.Children, func(n *node) bool { return n.ID == id }); i >= 0 {
			return view.Children[i]
		}
	}
	return nil
}

// playlistItems resolves ids to what a playlist can hold. A series or season stands for its episodes.
func playlistItems(snap *snapshot, ids []string) []string {
	var out []string
	for _, id := range ids {
		n := snap.byID[normalID(id)]
		if n == nil {
			continue
		}
		for _, leaf := range n.leaves() {
			if mediaType(leaf) == "Video" {
				out = append(out, leaf.ID)
			}
		}
	}
	return out
}

// withItems appends what the list does not hold yet.
func withItems(items, added []string) []string {
	have := map[string]bool{}
	for _, id := range items {
		have[id] = true
	}
	for _, id := range added {
		if !have[id] {
			have[id] = true
			items = append(items, id)
		}
	}
	return items
}

// moveItem puts id at a place among the shown items. The user does not see the others, so those
// are not counted.
func moveItem(items []string, id string, to int, shown func(id string) bool) []string {
	if !slices.Contains(items, id) {
		return items
	}
	rest := slices.DeleteFunc(slices.Clone(items), func(other string) bool { return other == id })
	at := len(rest)
	for i, other := range rest {
		if !shown(other) {
			continue
		}
		if to == 0 {
			at = i
			break
		}
		to--
	}
	return slices.Insert(rest, at, id)
}

// handleCreatePlaylist reads the address and the body, because some apps use one and some the other.
func (s *Server) handleCreatePlaylist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string   `json:"Name"`
		IDs    []string `json:"Ids"`
		UserID string   `json:"UserId"`
	}
	if err := readBody(r, &body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	owner := firstOf(normalID(body.UserID), viewer(r))
	if !sessionOf(r).User.mayActFor(owner) {
		http.Error(w, "this is another user", http.StatusForbidden)
		return
	}
	q := queryOf(r)
	name := strings.TrimSpace(firstOf(body.Name, q.get("name")))
	if name == "" {
		http.Error(w, "a playlist needs a name", http.StatusBadRequest)
		return
	}
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	items := withItems(nil, playlistItems(snap, append(q.list("ids"), body.IDs...)))
	id, err := s.store.CreatePlaylist(r.Context(), owner, name, items)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, map[string]string{"Id": id})
}

func (s *Server) handlePlaylistItems(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	view, err := s.playlists(r.Context(), snap, viewer(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	list := ownItem([]*node{view}, normalID(r.PathValue("playlistid")))
	if list == nil || list == view {
		http.NotFound(w, r)
		return
	}
	part, start := page(queryOf(r), list.Children)
	items, err := s.listed(r, part)
	if err != nil {
		s.fail(w, err)
		return
	}
	for i := range items {
		items[i].PlaylistItemID = items[i].ID
	}
	writeJSON(w, queryResult[itemDTO]{Items: items, TotalRecordCount: len(list.Children), StartIndex: start})
}

func (s *Server) handleAddToPlaylist(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	added := playlistItems(snap, queryOf(r).list("ids"))
	s.editPlaylist(w, r, func(items []string) []string { return withItems(items, added) })
}

func (s *Server) handleRemoveFromPlaylist(w http.ResponseWriter, r *http.Request) {
	removed := map[string]bool{}
	for _, id := range queryOf(r).list("entryids") {
		removed[normalID(id)] = true
	}
	s.editPlaylist(w, r, func(items []string) []string {
		return slices.DeleteFunc(items, func(id string) bool { return removed[id] })
	})
}

func (s *Server) handleMoveInPlaylist(w http.ResponseWriter, r *http.Request) {
	to, err := strconv.Atoi(r.PathValue("newindex"))
	if err != nil || to < 0 {
		http.Error(w, "bad index", http.StatusBadRequest)
		return
	}
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	s.editPlaylist(w, r, func(items []string) []string {
		return moveItem(items, normalID(r.PathValue("itemid")), to, func(id string) bool { return snap.byID[id] != nil })
	})
}

func (s *Server) editPlaylist(w http.ResponseWriter, r *http.Request, change func([]string) []string) {
	s.listChanged(w, r, s.store.EditPlaylist(r.Context(), viewer(r), normalID(r.PathValue("playlistid")), change))
}

// handleDeleteItem removes a playlist, or a collection made by hand. Nothing else can be deleted
// over this API.
func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	switch n.Kind {
	case kindPlaylist:
		s.listChanged(w, r, s.store.DeletePlaylist(r.Context(), viewer(r), n.ID))
	case kindBoxSet:
		s.adminOnly(s.handleDeleteCollection)(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) listChanged(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errNoList):
		http.NotFound(w, r)
	case err != nil:
		s.fail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
