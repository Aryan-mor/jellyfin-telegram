package tmdb

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestTitleKeepsPeopleStudiosAndCollection(t *testing.T) {
	routes := map[string]string{
		"/movie/1": `{"id":1,"title":"Film",
			"production_companies":[{"id":1,"name":"Tiger, Inc."},{"id":2,"name":"Lion"}],"networks":[{"name":"not for films"}],
			"belongs_to_collection":{"id":9,"name":"Film Collection","poster_path":"/c.jpg","backdrop_path":"/b.jpg"},
			"credits":{"cast":[{"id":12,"name":"Second","character":"Aide","order":1},{"id":11,"name":"First","character":"Hero","order":0,"profile_path":"/p.jpg"}],
				"crew":[{"id":21,"name":"Pen","job":"Story","department":"Writing"},{"id":21,"name":"Pen","job":"Screenplay","department":"Writing"},
					{"id":11,"name":"First","job":"Director","department":"Directing"},{"id":31,"name":"Boom","job":"Sound Mixer","department":"Sound"}]}}`,
		"/tv/2": `{"id":2,"name":"Show","production_companies":[{"name":"not for series"}],"networks":[{"id":3,"name":"HBO"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TMDB leaves the credits out unless they are asked for.
		if parts := strings.Split(r.URL.Query().Get("append_to_response"), ","); !slices.Contains(parts, "credits") || !slices.Contains(parts, "external_ids") {
			t.Errorf("asked for %v", parts)
		}
		_, _ = w.Write([]byte(routes[r.URL.Path]))
	}))
	defer srv.Close()
	c := &Client{Key: "key", Base: srv.URL}

	film, err := c.Title(context.Background(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []Credit{
		{ID: 11, Name: "First", Job: JobActor, Role: "Hero", Profile: "/p.jpg"},
		{ID: 12, Name: "Second", Job: JobActor, Role: "Aide"},
		{ID: 11, Name: "First", Job: JobDirector, Role: "Director"},
		{ID: 21, Name: "Pen", Job: JobWriter, Role: "Story"},
	}
	if !slices.Equal(film.People, want) {
		t.Errorf("people = %+v", film.People)
	}
	if !slices.Equal(film.Studios, []string{"Tiger, Inc.", "Lion"}) {
		t.Errorf("studios = %q", film.Studios)
	}
	if film.Collection == nil || *film.Collection != (Collection{ID: 9, Name: "Film Collection", Poster: "/c.jpg", Backdrop: "/b.jpg"}) {
		t.Errorf("collection = %+v", film.Collection)
	}

	show, err := c.Title(context.Background(), 2, true)
	if err != nil || !slices.Equal(show.Studios, []string{"HBO"}) || show.Collection != nil || len(show.People) != 0 {
		t.Errorf("series = %+v, %v", show, err)
	}
}

func TestOnlyTheLeadingCastIsKept(t *testing.T) {
	var c Credits
	for i := range maxCast + 5 {
		c.Cast = append(c.Cast, Person{ID: i + 1, Name: fmt.Sprint("Actor ", i), Order: i})
	}
	if got := c.leading(); len(got) != maxCast || got[maxCast-1].ID != maxCast {
		t.Errorf("kept %d people", len(got))
	}
}
