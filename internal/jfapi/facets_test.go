package jfapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/tmdb"
)

func TestFacetLists(t *testing.T) {
	r := newRig(t)
	movies, shows := r.node(matrixHD).Parent.ID, r.node(showS1E1).series().Parent.ID
	for path, want := range map[string]string{
		"/Genres":                                                "Action, Drama, Science Fiction",
		"/Genres?includeItemTypes=Series":                        "Drama",
		"/Genres?excludeItemTypes=Series":                        "Action, Science Fiction",
		"/Genres?parentId=" + movies:                             "Action, Science Fiction",
		"/Genres?parentId=" + shows:                              "Drama",
		"/Genres?parentId=" + r.id(matrixHD) + "&searchTerm=ACT": "Action",
		"/Genres?parentId=0123":                                  "",
		"/Genres?nameStartsWith=s":                               "Science Fiction",
		"/Persons":                                               "Keanu Reeves, Lana Wachowski",
		"/Persons?searchTerm=wach":                               "Lana Wachowski",
		"/Persons?isFavorite=true":                               "",
		"/Persons?filters=IsFavorite":                            "",
		"/Studios":                                               "NB/GG Pictures, Tiger, Inc.",
		"/Studios?limit=1&startIndex=1":                          "Tiger, Inc.",
		"/Studios?includeItemTypes=Movie":                        "Tiger, Inc.",
	} {
		r.wantNames(path, want)
	}
	if got := r.list("/Studios?limit=1").TotalRecordCount; got != 2 {
		t.Errorf("a page of the studios counts %d", got)
	}
}

func TestFacetPages(t *testing.T) {
	r := newRig(t)
	film := r.item(r.id(matrixHD))
	for path, want := range map[string]nameID{
		"/Genres/science%20fiction":   film.GenreItems[1],
		"/Persons/KEANU%20Reeves":     film.People[0].nameID,
		"/Studios/Tiger,%20Inc.":      film.Studios[0],
		"/Studios/NB%2FGG%20Pictures": r.item(r.node(showS1E1).series().ID).Studios[0],
	} {
		var byName itemDTO
		r.get(path, &byName)
		kind := strings.TrimSuffix(strings.Split(path, "/")[1], "s")
		if byName.Name != want.Name || byName.ID != want.ID || byName.Type != kind {
			t.Errorf("%s = %q %q %q, want %+v", path, byName.Type, byName.Name, byName.ID, want)
		}
		if byID := r.item(want.ID); byID.Name != want.Name || byID.Type != kind {
			t.Errorf("the item %s = %q %q", want.ID, byID.Type, byID.Name)
		}
	}
	r.do(http.StatusNotFound, http.MethodGet, "/Persons/Nobody", "")
	r.do(http.StatusNotFound, http.MethodGet, "/Items/0123", "")
}

func TestPortraits(t *testing.T) {
	r := newRig(t)
	web := httptest.NewServer(&imageSource{})
	defer web.Close()
	r.server.imageBase = web.URL
	people := r.item(r.id(matrixHD)).People
	if tag := r.item(people[0].ID).ImageTags["Primary"]; tag != "keanu" {
		t.Errorf("tag = %q", tag)
	}
	// Pictures are loaded without a token.
	res := r.send(http.MethodGet, "/Items/"+people[0].ID+"/Images/Primary?fillWidth=300", "", nil)
	if res.StatusCode != http.StatusOK || !strings.HasSuffix(string(res.body), "/w342/keanu.jpg") {
		t.Errorf("answered %d %q", res.StatusCode, res.body)
	}
	r.do(http.StatusNotFound, http.MethodGet, "/Items/"+people[0].ID+"/Images/Backdrop", "")
	r.do(http.StatusNotFound, http.MethodGet, "/Items/"+people[1].ID+"/Images/Primary", "")
}

func TestItemsAreFilteredByFacet(t *testing.T) {
	r := newRig(t)
	film, show := r.item(r.id(matrixHD)), r.item(r.node(showS1E1).series().ID)
	keanu, lana := film.People[0].ID, film.People[1].ID
	action, drama := film.GenreItems[0].ID, show.GenreItems[0].ID
	dashed := fmt.Sprintf("%s-%s-%s-%s-%s", lana[:8], lana[8:12], lana[12:16], lana[16:20], lana[20:])
	const all = "/Items?Recursive=true"
	for query, want := range map[string]string{
		"&PersonIds=" + keanu:                             "The Matrix, Some Show",
		"&PersonIds=" + keanu + "&IncludeItemTypes=Movie": "The Matrix",
		"&PersonIds=" + dashed:                            "The Matrix",
		"&PersonIds=" + keanu + "&GenreIds=" + drama:      "Some Show",
		"&GenreIds=" + action + "," + drama:               "The Matrix, Some Show",
		"&StudioIds=" + film.Studios[0].ID:                "The Matrix",
		"&Studios=tiger,%20inc.":                          "The Matrix",
		"&Studios=Nobody%7CNB/GG%20Pictures":              "Some Show",
		"&GenreIds=0123":                                  "",
		"&GenreIds=&IncludeItemTypes=Movie":               "Arrival, The Matrix",
	} {
		r.wantNames(all+query, want)
	}
}

func TestNewDetailsShowUpInTheLists(t *testing.T) {
	r := newRig(t)
	r.wantNames("/Genres", "Action, Drama, Science Fiction")
	title := tmdb.Title{ID: 9, Name: "Arrival", Genres: []string{"Mystery", "action"}}
	if err := r.server.details.save(t.Context(), r.node(arrival).Key, record{ID: 9, Title: &title}); err != nil {
		t.Fatal(err)
	}
	r.wantNames("/Genres?includeItemTypes=Movie", "action, Mystery, Science Fiction")
}
