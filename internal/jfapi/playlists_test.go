package jfapi

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// newPlaylist makes one the way Fladder does, with everything in the address.
func (r *rig) newPlaylist(name string, items ...string) string {
	r.Helper()
	var made struct{ ID string }
	address := "/Playlists?name=" + url.QueryEscape(name) + "&ids=" + strings.Join(items, ",")
	decode(r.T, r.do(http.StatusOK, http.MethodPost, address, "").body, &made)
	return made.ID
}

// signInAs goes on as a new user without rights over others.
func (r *rig) signInAs(name string) User {
	r.Helper()
	user, err := r.store.CreateUser(r.Context(), name, "secret", false)
	if err != nil {
		r.Fatal(err)
	}
	if r.token, err = r.store.IssueToken(r.Context(), user.ID, Device{}); err != nil {
		r.Fatal(err)
	}
	return user
}

func TestPlaylistLifecycle(t *testing.T) {
	r := newRig(t)
	matrix, film := r.id(matrixHD), r.id(arrival)
	series := r.node(showS1E1).series().ID

	id := r.newPlaylist("Friday night", film)
	items := "/Playlists/" + id + "/Items"
	r.wantNames(items, "Arrival")

	// A series stands for its episodes, a file for its film, and nothing is in the list twice.
	file := r.node(matrixHD).Files[0].ID
	r.do(http.StatusNoContent, http.MethodPost, items+"?ids="+strings.ToUpper(file)+","+series+"&ids="+film+",unknown", "")
	r.wantNames(items, "Arrival, The Matrix, Pilot, Second, Episode 1, Episode 1")
	// A photo cannot be played.
	r.do(http.StatusNoContent, http.MethodPost, items+"?ids="+r.id(homePhoto), "")
	if page := r.list(items + "?startIndex=1&limit=2"); names(page.Items) != "The Matrix, Pilot" || page.TotalRecordCount != 6 || page.StartIndex != 1 {
		t.Errorf("page = %q, %d of %d", names(page.Items), page.StartIndex, page.TotalRecordCount)
	}

	entry := r.list(items).Items[1].PlaylistItemID
	if entry == "" {
		t.Fatal("an entry has no id")
	}
	r.do(http.StatusNoContent, http.MethodPost, items+"/"+entry+"/Move/0", "")
	r.wantNames(items+"?limit=2", "The Matrix, Arrival")
	r.do(http.StatusNoContent, http.MethodPost, items+"/"+entry+"/Move/99", "")
	r.wantNames(items+"?limit=1", "Arrival")
	r.do(http.StatusBadRequest, http.MethodPost, items+"/"+entry+"/Move/-1", "")

	r.do(http.StatusNoContent, http.MethodDelete, items+"?entryIds="+entry+","+r.id(showS1E1), "")
	r.wantNames(items, "Arrival, Second, Episode 1, Episode 1")

	r.do(http.StatusNoContent, http.MethodDelete, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodGet, items, "")
	r.do(http.StatusNotFound, http.MethodDelete, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodDelete, "/Items/"+matrix, "")
	r.wantNames("/Items?ids="+matrix, "The Matrix")
}

func TestPlaylistsAreBrowsed(t *testing.T) {
	r := newRig(t)
	views := "/Users/" + r.user.ID + "/Views"
	r.wantNames(views, "Movies, Shows, Home")
	id := r.newPlaylist("Weekend", r.id(matrixHD), r.id(arrival))
	r.newPlaylist("empty")
	r.wantNames(views, "Movies, Shows, Home, Playlists")
	r.wantNames("/Users/"+r.user.ID+"/Items", "Movies, Shows, Home, Playlists")

	shown := r.list(views).Items
	view := shown[len(shown)-1]
	if view.CollectionType != "playlists" || r.item(view.ID).Name != "Playlists" {
		t.Errorf("view = %+v", view)
	}
	const all = "/Items?Recursive=true"
	r.do(http.StatusOK, http.MethodPost, "/UserFavoriteItems/"+id, "")
	for path, want := range map[string]string{
		"/Items?ParentId=" + view.ID:                                      "empty, Weekend",
		all + "&ParentId=" + view.ID:                                      "empty, Weekend",
		all + "&IncludeItemTypes=Playlist":                                "empty, Weekend",
		all + "&IncludeItemTypes=Playlist&SearchTerm=week":                "Weekend",
		"/Items?SearchTerm=week":                                          "Weekend",
		all + "&IsFavorite=true":                                          "Weekend",
		all + "&IsFavorite=true&ExcludeItemTypes=Playlist":                "",
		all + "&IncludeItemTypes=Movie":                                   "Arrival, The Matrix",
		"/Items?Ids=" + id:                                                "Weekend",
		"/Items?ParentId=" + id:                                           "The Matrix, Arrival",
		"/Items?ParentId=" + id + "&SortBy=SortName&SortOrder=Descending": "The Matrix, Arrival",
	} {
		r.wantNames(path, want)
	}

	list := r.item(id)
	if list.Type != "Playlist" || !list.IsFolder || !list.CanDelete || list.MediaType != "Video" || *list.ChildCount != 2 {
		t.Errorf("playlist = %+v", list)
	}
	if r.item(r.id(arrival)).CanDelete {
		t.Error("a film can be deleted")
	}
	r.do(http.StatusOK, http.MethodPost, "/UserPlayedItems/"+id, "")
	if !r.item(r.id(arrival)).UserData.Played || !r.item(id).UserData.Played {
		t.Error("marking a playlist as watched did not mark its films")
	}
}

func TestPlaylistsBelongToOneUser(t *testing.T) {
	r := newRig(t)
	id := r.newPlaylist("Private", r.id(arrival))
	items := "/Playlists/" + id + "/Items"
	ann := r.signInAs("ann")

	r.do(http.StatusNotFound, http.MethodGet, items, "")
	r.do(http.StatusNotFound, http.MethodPost, items+"?ids="+r.id(matrixHD), "")
	r.do(http.StatusNotFound, http.MethodDelete, items+"?entryIds="+r.id(arrival), "")
	r.do(http.StatusNotFound, http.MethodPost, items+"/"+r.id(arrival)+"/Move/0", "")
	r.do(http.StatusNotFound, http.MethodDelete, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodGet, "/Items/"+id, "")
	r.do(http.StatusForbidden, http.MethodGet, items+"?userId="+r.user.ID, "")
	r.wantNames("/Items?Recursive=true&IncludeItemTypes=Playlist", "")

	// Streamyfin puts the playlist into the body.
	body := func(user string) string {
		return `{"Name":" Mine ","Ids":["` + r.id(matrixHD) + `"],"UserId":"` + user + `","MediaType":"Audio"}`
	}
	r.do(http.StatusForbidden, http.MethodPost, "/Playlists", body(r.user.ID))
	r.do(http.StatusBadRequest, http.MethodPost, "/Playlists", `{"Name":" "}`)
	r.do(http.StatusOK, http.MethodPost, "/Playlists", body(ann.ID))
	r.wantNames("/Items?Recursive=true&IncludeItemTypes=Playlist", "Mine")

	if err := r.store.DeleteUser(t.Context(), ann.ID); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := r.store.db.QueryRow(`SELECT (SELECT COUNT(*) FROM playlists) * 10 + (SELECT COUNT(*) FROM playlist_items)`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 11 {
		t.Errorf("a deleted user left playlists behind: %d", left)
	}
}

func TestMissingItemsKeepTheirPlace(t *testing.T) {
	r := newRig(t)
	matrix, film, clip := r.id(matrixHD), r.id(arrival), r.id(homeClip)
	id, err := r.store.CreatePlaylist(t.Context(), r.user.ID, "Old", []string{"gone", matrix, film, clip})
	if err != nil {
		t.Fatal(err)
	}
	items := "/Playlists/" + id + "/Items"
	r.wantNames(items, "The Matrix, Arrival, Birthday")
	r.do(http.StatusNoContent, http.MethodPost, items+"/"+clip+"/Move/1", "")
	r.wantNames(items, "The Matrix, Birthday, Arrival")
	lists, err := r.store.Playlists(t.Context(), r.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"gone", matrix, clip, film}; !slices.Equal(lists[0].Items, want) {
		t.Errorf("items = %v, want %v", lists[0].Items, want)
	}
}
