package jfapi

import "testing"

func TestSimilarTitlesShareGenres(t *testing.T) {
	r := newRig(t)
	// The test library has one title with genres of each kind, so a second film gets them by hand.
	details := r.server.details
	matrix := details.get(r.node(matrixHD))
	if matrix.Title == nil {
		t.Fatal("the film has no details")
	}
	setTMDB := func(file, tmdb int) {
		t.Helper()
		title := *matrix.Title
		title.Name, title.Genres = r.node(file).Name, []string{"Science Fiction"}
		if err := details.save(t.Context(), r.node(file).Key, record{ID: tmdb, Title: &title}); err != nil {
			t.Fatal(err)
		}
	}
	r.wantNames("/Items/"+r.id(matrixHD)+"/Similar", "")
	setTMDB(arrival, matrix.ID+1)
	r.wantNames("/Items/"+r.id(matrixHD)+"/Similar", "Arrival")
	r.wantNames("/Movies/"+r.id(arrival)+"/Similar", "The Matrix")
	r.wantNames("/Items/"+r.id(matrixHD)+"/Similar?limit=1", "Arrival")
	r.wantNames("/Items/"+r.id(matrixHD)+"/Similar?startIndex=1&limit=1", "")
	// A second copy of the same title is not similar to it.
	setTMDB(arrival, matrix.ID)
	r.wantNames("/Items/"+r.id(matrixHD)+"/Similar", "")
	// An episode stands for its series, and films are not offered for one.
	r.wantNames("/Shows/"+r.id(showS1E1)+"/Similar", "")
}
