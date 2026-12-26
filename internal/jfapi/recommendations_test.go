package jfapi

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

// Message ids of the films added to the test library.
const (
	heat = iota + 20
	solaris
	amelie
	clue
	clueCopy
)

func (r *rig) addFilm(message, id int, name string, rating float64, genres ...string) {
	r.Helper()
	cat := r.server.opts.Files[0].(*catalog.Catalog)
	folder := fmt.Sprintf("Film %d", message)
	err := cat.Put(r.Context(), media.File{
		MessageID: message, ChannelID: testChannel, DocID: int64(1000 + message), Size: 1, DurationSeconds: 1000,
		FileName: folder + ".mkv", RelPath: "Movies/" + folder + "/" + folder + ".strm",
	})
	if err != nil {
		r.Fatal(err)
	}
	r.reread()
	title := tmdb.Title{ID: id, Name: name, Rating: rating, Genres: genres}
	if err := r.server.details.save(r.Context(), r.node(message).Key, record{ID: id, Title: &title}); err != nil {
		r.Fatal(err)
	}
}

func (r *rig) setPlay(message int, p PlayState) {
	r.Helper()
	err := r.store.UpdatePlayState(r.Context(), r.user.ID, []string{r.id(message)}, func(old *PlayState) { *old = p })
	if err != nil {
		r.Fatal(err)
	}
}

// wantRows compares the rows, written as "reason/film: items" and joined with "; ".
func (r *rig) wantRows(query, want string) {
	r.Helper()
	var rows []recommendation
	r.get("/Movies/Recommendations"+query, &rows)
	var got []string
	for _, row := range rows {
		got = append(got, row.Type+"/"+row.BaselineName+": "+names(row.Items))
	}
	if all := strings.Join(got, "; "); all != want {
		r.Errorf("%q gave %q, want %q", query, all, want)
	}
}

func TestRecommendations(t *testing.T) {
	r := newRig(t)
	r.addFilm(heat, 1, "Heat", 9, "Action")
	r.addFilm(solaris, 2, "Solaris", 7, "Science Fiction")
	r.addFilm(amelie, 3, "Amelie", 8, "Comedy")
	r.addFilm(clue, 4, "Clue", 7, "Comedy")
	now := time.Now()

	// Apps read a list, so nothing to say must not be null.
	if body := string(r.do(http.StatusOK, http.MethodGet, "/Movies/Recommendations", "").body); body != "[]" {
		t.Errorf("without history the answer is %s", body)
	}

	r.setPlay(matrixHD, PlayState{Played: true, LastPlayed: now})
	r.setPlay(amelie, PlayState{Favorite: true})
	const matrixRow, amelieRow = "SimilarToRecentlyPlayed/The Matrix: Heat, Solaris", "SimilarToLikedItem/Amelie: Clue"
	r.wantRows("", matrixRow+"; "+amelieRow)
	// A film that was only opened starts no row.
	r.setPlay(clue, PlayState{PositionTicks: 1, LastPlayed: now.Add(time.Minute)})
	r.wantRows("", matrixRow+"; "+amelieRow)
	r.wantRows("?itemLimit=1", "SimilarToRecentlyPlayed/The Matrix: Heat; "+amelieRow)
	r.wantRows("?categoryLimit=1", matrixRow)
	r.wantRows("?categoryLimit=0", "")
	r.wantRows("?itemLimit=0", "")
	r.wantRows("?parentId="+r.node(matrixHD).Parent.ID, matrixRow+"; "+amelieRow)
	r.wantRows("?parentId="+r.node(showS1E1).series().Parent.ID, "")

	var rows []recommendation
	r.get("/Movies/Recommendations?fields=MediaSources", &rows)
	if rows[0].CategoryID != r.id(matrixHD) || len(rows[0].Items[0].MediaSources) != 1 {
		t.Errorf("row = %+v", rows[0])
	}

	// The copy of a watched film counts as watched, and a film both played and marked starts one row.
	r.addFilm(clueCopy, 4, "Clue", 7, "Comedy")
	r.setPlay(clueCopy, PlayState{Played: true, LastPlayed: now.Add(-time.Hour)})
	r.setPlay(matrixHD, PlayState{Played: true, LastPlayed: now, Favorite: true})
	r.wantRows("", matrixRow+"; SimilarToRecentlyPlayed/Clue: Amelie")

	// Heat would lead to nothing but watched and shown films, so it gets no row.
	r.setPlay(heat, PlayState{Played: true, LastPlayed: now.Add(-time.Minute)})
	r.wantRows("", "SimilarToRecentlyPlayed/The Matrix: Solaris; SimilarToRecentlyPlayed/Clue: Amelie")

	ann, err := r.store.CreateUser(t.Context(), "ann", "secret", false)
	if err != nil {
		t.Fatal(err)
	}
	if r.token, err = r.store.IssueToken(t.Context(), ann.ID, Device{}); err != nil {
		t.Fatal(err)
	}
	r.wantRows("", "")
}
