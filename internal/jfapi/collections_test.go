package jfapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Aryan-mor/kino/internal/tmdb"
)

const allBoxSets = "/Items?Recursive=true&IncludeItemTypes=BoxSet"

func (r *rig) newCollection(query string) string {
	r.Helper()
	var made struct{ ID string }
	decode(r.T, r.do(http.StatusOK, http.MethodPost, "/Collections?"+query, "").body, &made)
	return made.ID
}

// inCollection gives a film the details TMDB would.
func (r *rig) inCollection(message, tmdbID int, name, date string, c tmdb.Collection) {
	r.Helper()
	title := tmdb.Title{ID: tmdbID, Name: name, Date: date, Poster: "/film.jpg", Collection: &c}
	n := r.node(message)
	if err := r.server.details.save(r.Context(), n.Key, record{ID: tmdbID, Asked: n.TMDB, Title: &title}); err != nil {
		r.Fatal(err)
	}
}

func TestCollectionLifecycle(t *testing.T) {
	r := newRig(t)
	views := "/Users/" + r.user.ID + "/Views"
	matrix, film, series := r.id(matrixHD), r.id(arrival), r.node(showS1E1).series().ID
	r.wantNames(views, "Movies, Shows, Home")
	r.do(http.StatusBadRequest, http.MethodPost, "/Collections?name=%20", "")

	id := r.newCollection("name=Mind%20benders&ids=" + film + ",unknown," + r.node(matrixHD).Parent.ID)
	children, items := "/Items?ParentId="+id, "/Collections/"+id+"/Items"
	r.wantNames(children, "Arrival")
	r.wantNames(views, "Movies, Shows, Home, Collections")
	// By release date. A file stands for its film, and nothing is in a collection twice.
	r.do(http.StatusNoContent, http.MethodPost, items+"?ids="+r.node(matrixHD).Files[0].ID+","+series+","+film, "")
	r.wantNames(children, "The Matrix, Arrival, Some Show")
	r.do(http.StatusNoContent, http.MethodDelete, items+"?ids="+series, "")
	r.wantNames(children, "The Matrix, Arrival")

	shown := r.list(views).Items
	view := shown[len(shown)-1]
	if view.CollectionType != "boxsets" {
		t.Errorf("view = %+v", view)
	}
	for path, want := range map[string]string{
		allBoxSets:                                     "Mind benders",
		allBoxSets + "&SearchTerm=bend":                "Mind benders",
		"/Items?ParentId=" + view.ID:                   "Mind benders",
		"/Items?Ids=" + id:                             "Mind benders",
		"/Items?Recursive=true&IncludeItemTypes=Movie": "Arrival, The Matrix",
	} {
		r.wantNames(path, want)
	}
	set := r.item(id)
	if set.Type != "BoxSet" || !set.IsFolder || !set.CanDelete || *set.ChildCount != 2 || set.ImageTags["Primary"] != "poster" {
		t.Errorf("collection = %+v", set)
	}
	if parent := r.item(matrix).ParentID; parent == id {
		t.Error("a film moved out of its library")
	}

	r.do(http.StatusNotFound, http.MethodDelete, "/Items/"+matrix, "")
	r.do(http.StatusNoContent, http.MethodDelete, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodGet, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodPost, items+"?ids="+film, "")
	r.wantNames(views, "Movies, Shows, Home")
}

func TestOnlyAdministratorsChangeCollections(t *testing.T) {
	r := newRig(t)
	id := r.newCollection("name=Shared&ids=" + r.id(arrival))
	admin := r.token
	r.user = r.signInAs("ann")

	r.do(http.StatusForbidden, http.MethodPost, "/Collections?name=Mine", "")
	r.do(http.StatusForbidden, http.MethodPost, "/Collections/"+id+"/Items?ids="+r.id(matrixHD), "")
	r.do(http.StatusForbidden, http.MethodDelete, "/Collections/"+id+"/Items?ids="+r.id(arrival), "")
	r.do(http.StatusForbidden, http.MethodDelete, "/Items/"+id, "")
	r.wantNames(allBoxSets, "Shared")
	if r.item(id).CanDelete {
		t.Error("ann is offered to delete a collection")
	}

	// Each user sees their own watch state in it.
	r.do(http.StatusOK, http.MethodPost, "/UserPlayedItems/"+r.id(arrival), "")
	if !r.list("/Items?ParentId=" + id).Items[0].UserData.Played {
		t.Error("ann watched the film")
	}
	r.token = admin
	if r.list("/Items?ParentId=" + id).Items[0].UserData.Played {
		t.Error("the administrator did not watch the film")
	}
}

func TestATitleThatLeftStaysInItsCollection(t *testing.T) {
	r := newRig(t)
	film := r.id(arrival)
	id, err := r.store.CreateCollection(t.Context(), "Old", []string{"gone", film})
	if err != nil {
		t.Fatal(err)
	}
	r.wantNames("/Items?ParentId="+id, "Arrival")
	r.do(http.StatusNoContent, http.MethodPost, "/Collections/"+id+"/Items?ids="+r.id(matrixHD), "")
	lists, err := r.store.Collections(t.Context())
	if err != nil || len(lists[0].Items) != 3 || !slices.Contains(lists[0].Items, "gone") {
		t.Errorf("lists = %+v, %v", lists, err)
	}
}

func TestTMDBCollections(t *testing.T) {
	r := newRig(t)
	trilogy := tmdb.Collection{ID: 2344, Name: "The Matrix Collection", Poster: "/set.jpg"}
	r.inCollection(matrixHD, 603, "The Matrix", "1999-03-31", trilogy)
	r.wantNames(allBoxSets, "")
	// The same film under another name is not a second one.
	r.inCollection(arrival, 603, "The Matrix", "1999-03-31", trilogy)
	r.wantNames(allBoxSets, "")

	r.inCollection(arrival, 604, "The Matrix Reloaded", "2003-05-15", trilogy)
	r.wantNames(allBoxSets, "The Matrix Collection")
	id := r.list(allBoxSets).Items[0].ID
	r.wantNames("/Items?ParentId="+id, "The Matrix, The Matrix Reloaded")
	if set := r.item(id); set.CanDelete || set.ImageTags["Primary"] != "set" {
		t.Errorf("collection = %+v", set)
	}
	r.do(http.StatusNotFound, http.MethodDelete, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodPost, "/Collections/"+id+"/Items?ids="+r.id(homeClip), "")
}
