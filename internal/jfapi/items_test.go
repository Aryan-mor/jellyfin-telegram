package jfapi

import (
	"net/http"
	"strings"
	"testing"
)

func TestViews(t *testing.T) {
	r := newRig(t)
	views := r.list("/Users/" + r.user.ID + "/Views").Items
	if names(views) != "Movies, Shows, Home" {
		t.Fatalf("views = %s", names(views))
	}
	for i, want := range []string{"movies", "tvshows", "homevideos"} {
		if v := views[i]; v.CollectionType != want || v.Type != "CollectionFolder" || !v.IsFolder {
			t.Errorf("view %d = %+v", i, v)
		}
	}
	r.wantNames("/UserViews?userId="+r.user.ID, "Movies, Shows, Home")
	r.wantNames("/Users/"+r.user.ID+"/Items", "Movies, Shows, Home")
	r.wantNames("/Users/"+r.user.ID+"/Items?ParentId="+views[0].ID, "Arrival, The Matrix")
	r.wantNames("/Items?parentId="+views[2].ID, "Beach, Birthday")
}

func TestItemsAreFilteredSortedAndPaged(t *testing.T) {
	r := newRig(t)
	const films = "/Items?Recursive=true&IncludeItemTypes=Movie"
	for path, want := range map[string]string{
		films: "Arrival, The Matrix",
		films + "&SortBy=SortName&SortOrder=Descending":                       "The Matrix, Arrival",
		films + "&sortBy=DateCreated,SortName&sortOrder=Ascending":            "The Matrix, Arrival",
		films + "&SortBy=ProductionYear":                                      "The Matrix, Arrival",
		films + "&Years=1999,2001":                                            "The Matrix",
		films + "&Genres=action|Comedy":                                       "The Matrix",
		films + "&NameStartsWith=m":                                           "The Matrix",
		films + "&Limit=1&StartIndex=1":                                       "The Matrix",
		"/Items?SearchTerm=matr":                                              "The Matrix",
		"/Items?SearchTerm=some&IncludeItemTypes=Series":                      "Some Show",
		"/Items?Recursive=true&IncludeItemTypes=Movie,Series":                 "Arrival, The Matrix, Some Show",
		"/Items?Recursive=true&includeItemTypes=Movie&includeItemTypes=Photo": "Arrival, The Matrix, Beach",
		"/Items?Recursive=true&MediaTypes=Photo":                              "Beach",
		"/Items?Ids=" + r.id(arrival) + "," + strings.ToUpper(r.id(matrix4K)): "Arrival, The Matrix",
		"/Items?ParentId=0123":                                                "",
	} {
		r.wantNames(path, want)
	}
	if page := r.list(films + "&Limit=1&StartIndex=1"); page.TotalRecordCount != 2 || page.StartIndex != 1 {
		t.Errorf("page = %d of %d", page.StartIndex, page.TotalRecordCount)
	}
	if page := r.list(films + "&Limit=0"); page.TotalRecordCount != 2 || len(page.Items) != 0 {
		t.Errorf("a limit of zero gave %d items of %d", len(page.Items), page.TotalRecordCount)
	}
	if page := r.list(films + "&StartIndex=99"); len(page.Items) != 0 {
		t.Errorf("a page past the end has %d items", len(page.Items))
	}
	if items := r.list(films + "&Fields=MediaSources").Items; len(items[1].MediaSources) != 2 {
		t.Errorf("the list has %d sources", len(items[1].MediaSources))
	}
}

func TestItemDetailMergesVersionsAndMetadata(t *testing.T) {
	r := newRig(t)
	if r.id(matrixHD) != r.id(matrix4K) {
		t.Fatal("two sizes of one film are two items")
	}
	film := r.item(r.id(matrixHD))
	if film.Name != "The Matrix" || film.Overview != "Neo wakes up." || film.ProductionYear != 1999 || film.Type != "Movie" {
		t.Errorf("film = %+v", film)
	}
	if film.ProviderIDs["Tmdb"] != "603" || film.ProviderIDs["Imdb"] != "tt0133093" || film.CommunityRating != 8.2 {
		t.Errorf("ids = %v, rating = %v", film.ProviderIDs, film.CommunityRating)
	}
	if film.RunTimeTicks != 1000*ticksPerSecond || film.ImageTags["Primary"] != "poster" || len(film.BackdropTags) != 1 {
		t.Errorf("ticks = %d, images = %v %v", film.RunTimeTicks, film.ImageTags, film.BackdropTags)
	}
	if s := film.MediaSources; len(s) != 2 || !strings.Contains(s[0].Path, "2160p") || !strings.Contains(s[1].Path, "1080p") {
		t.Errorf("sources = %+v", s)
	}
	// Apps ask by an id with dashes too.
	id := film.ID
	dashed := strings.Join([]string{id[:8], id[8:12], id[12:16], id[16:20], id[20:]}, "-")
	if got := r.item(dashed); got.ID != id {
		t.Errorf("a dashed id found %q", got.ID)
	}
	r.do(http.StatusOK, http.MethodGet, "/Items/"+id, "")
	r.do(http.StatusNotFound, http.MethodGet, "/Items/ffffffffffffffffffffffffffffffff", "")
}

func TestSeasonsAndEpisodes(t *testing.T) {
	r := newRig(t)
	show := r.node(showS1E1).series().ID
	if series := r.item(show); series.Status != "Continuing" || *series.ChildCount != 3 || *series.UserData.UnplayedItemCount != 4 {
		t.Errorf("series = %+v", series)
	}
	seasons := r.list("/Shows/" + show + "/Seasons?userId=" + r.user.ID).Items
	if names(seasons) != "Season One, Season 2, Specials" {
		t.Fatalf("seasons = %s", names(seasons))
	}
	if s := seasons[0]; *s.IndexNumber != 1 || s.SeriesID != show || s.SeriesName != "Some Show" {
		t.Errorf("season = %+v", s)
	}
	base := "/Shows/" + show + "/Episodes"
	r.wantNames(base, "Pilot, Second, Episode 1, Episode 1")
	r.wantNames(base+"?SeasonId="+seasons[0].ID, "Pilot, Second")
	r.wantNames(base+"?season=2", "Episode 1")
	r.wantNames(base+"?seasonId="+seasons[0].ID+"&startItemId="+r.id(showS1E2), "Second")
	r.wantNames("/Items?ParentId="+seasons[0].ID, "Pilot, Second")

	e := r.item(r.id(showS1E2))
	if *e.IndexNumber != 2 || *e.ParentIndexNumber != 1 || e.SeasonID != seasons[0].ID || e.SeasonName != "Season One" {
		t.Errorf("episode = %+v", e)
	}
	r.do(http.StatusNotFound, http.MethodGet, "/Shows/nope/Seasons", "")
}

func TestLatestShowsNewestFirstAndGroupsEpisodes(t *testing.T) {
	r := newRig(t)
	for path, want := range map[string]string{
		"/Users/" + r.user.ID + "/Items/Latest?Limit=3":                   "Beach, Birthday, Some Show",
		"/Items/Latest?IncludeItemTypes=Movie":                            "Arrival, The Matrix",
		"/Items/Latest?IncludeItemTypes=Episode":                          "Some Show",
		"/Items/Latest?ParentId=" + r.node(showS1E1).series().Parent.ID:   "Some Show",
		"/Items/Latest?IncludeItemTypes=Episode&GroupItems=false&Limit=2": "Episode 1, Episode 1",
	} {
		var items []itemDTO
		r.get(path, &items)
		if names(items) != want {
			t.Errorf("%s listed %q, want %q", path, names(items), want)
		}
	}
}

func TestNextUpFollowsWhatWasWatched(t *testing.T) {
	r := newRig(t)
	r.wantNames("/Shows/NextUp", "")
	r.wantNames("/Shows/NextUp?SeriesId="+r.node(showS1E1).series().ID, "Pilot")

	mark := func(message int) {
		r.Helper()
		r.do(http.StatusOK, http.MethodPost, "/Users/"+r.user.ID+"/PlayedItems/"+r.id(message), "")
	}
	mark(showS1E1)
	r.wantNames("/Shows/NextUp?userId="+r.user.ID, "Second")
	mark(showS1E2)
	if next := r.list("/Shows/NextUp").Items; len(next) != 1 || next[0].ID != r.id(showS2E1) {
		t.Errorf("after season one comes %s", names(next))
	}
	mark(showS2E1)
	r.wantNames("/Shows/NextUp", "") // the special is not suggested
}

func TestTitlesAreLookedUpOnce(t *testing.T) {
	r := newRig(t)
	before := r.tmdb.calls
	restarted, err := New(t.Context(), r.server.opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*Server{r.server, restarted} {
		if err := s.RefreshMetadata(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if r.tmdb.calls != before {
		t.Errorf("a second pass and a restart made %d more lookups", r.tmdb.calls-before)
	}
}

func TestPeopleAndStudios(t *testing.T) {
	r := newRig(t)
	wantPeople := func(where string, people []personDTO) {
		t.Helper()
		if len(people) != 2 || people[0].Name != "Keanu Reeves" || people[0].Role != "Neo" || people[0].Type != "Actor" ||
			people[1].Type != "Director" || people[0].ImageTag != "keanu" || people[1].ImageTag != "" || people[0].ID == "" || people[0].ID == people[1].ID {
			t.Errorf("people of the %s = %+v", where, people)
		}
	}
	film := r.item(r.id(matrixHD))
	wantPeople("film", film.People)
	if len(film.Studios) != 1 || film.Studios[0].Name != "Tiger, Inc." || film.Studios[0].ID == "" {
		t.Errorf("studios = %+v", film.Studios)
	}
	// Lists leave people out unless asked, and never say null.
	const films = "/Items?Recursive=true&IncludeItemTypes=Movie"
	wantPeople("list", r.list(films + "&Fields=People").Items[1].People)
	if people := r.list(films).Items[1].People; people == nil || len(people) != 0 {
		t.Errorf("a plain list has the people %+v", people)
	}
	if people := r.item(r.id(arrival)).People; people == nil || len(people) != 0 {
		t.Errorf("a film without details has the people %+v", people)
	}
}

func TestTitlesKeptByAnOlderVersionAreReadAgainOnce(t *testing.T) {
	r := newRig(t)
	details, film := r.server.details, r.node(matrixHD)
	old := details.get(film)
	old.Version = 0
	if err := details.save(t.Context(), film.Key, old); err != nil {
		t.Fatal(err)
	}
	before := r.tmdb.calls
	for range 2 {
		if err := r.server.RefreshMetadata(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := details.get(film); r.tmdb.calls != before+1 || got.Version != titleVersion || got.Title == nil {
		t.Errorf("%d lookups left %+v", r.tmdb.calls-before, got)
	}
}

func TestTitleIDsAndFavorites(t *testing.T) {
	r := newRig(t)
	if id, imdb := r.server.TitleIDs(t.Context(), r.node(matrixHD).Files[0].File); id != 603 || imdb != "tt0133093" {
		t.Errorf("film ids = %d %q", id, imdb)
	}
	if id, _ := r.server.TitleIDs(t.Context(), r.node(showS1E2).Files[0].File); id != 500 {
		t.Errorf("an episode has the id %d", id)
	}
	for _, message := range []int{matrixHD, showS1E2, homeClip} {
		r.do(http.StatusOK, http.MethodPost, "/Users/"+r.user.ID+"/FavoriteItems/"+r.id(message), "")
	}
	movies, series, err := r.server.Favorites(t.Context())
	if err != nil || len(movies) != 1 || !movies[603] || len(series) != 1 || !series[500] {
		t.Errorf("favorites = %v %v %v", movies, series, err)
	}
	r.wantNames("/Items?Recursive=true&Filters=IsFavorite&IncludeItemTypes=Movie", "The Matrix")
	r.do(http.StatusOK, http.MethodDelete, "/UserFavoriteItems/"+r.id(matrixHD), "")
	r.wantNames("/Items?Recursive=true&IsFavorite=true&IncludeItemTypes=Movie", "")
}
