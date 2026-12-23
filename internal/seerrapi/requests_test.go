package seerrapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"
)

type requestPage struct {
	PageInfo struct{ Pages, PageSize, Results, Page int }
	Results  []requestDTO
}

func (p requestPage) ids() []int {
	out := []int{}
	for _, r := range p.Results {
		out = append(out, r.Media.TMDB)
	}
	return out
}

func (s session) request(body string) requestDTO {
	s.Helper()
	var out requestDTO
	s.do(http.StatusCreated, http.MethodPost, "/api/v1/request", body, &out)
	return out
}

func seasonNumbers(r requestDTO) []int {
	out := []int{}
	for _, s := range r.Seasons {
		out = append(out, s.SeasonNumber)
	}
	return out
}

func TestRequestLifeCycle(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(memberName)
	made := app.request(`{"mediaType":"movie","mediaId":27205}`)
	if made.Type != Movie || made.Status != requestPending || made.Media.Status != statusPending || made.RequestedBy.DisplayName != memberName {
		t.Fatalf("request = %+v", made)
	}

	status := func(want requestStatus, badge mediaStatus) {
		t.Helper()
		var page requestPage
		app.get("/api/v1/request", &page)
		if len(page.Results) != 1 || page.Results[0].Status != want || page.Results[0].Media.Status != badge {
			t.Fatalf("requests = %+v", page.Results)
		}
	}
	set := func(s Status, message string) {
		t.Helper()
		if err := r.service.SetStatus(t.Context(), Movie, inception, s, message); err != nil {
			t.Fatal(err)
		}
	}
	set(Searching, "looking")
	status(requestApproved, statusProcessing)
	set(Failed, "not found")
	status(requestFailed, statusUnknown)

	// The file arrives by any way, and a late report does not take it back.
	r.add("Movies/Inception (2010) [tmdbid-27205]/Inception (2010).strm")
	status(requestCompleted, statusAvailable)
	set(Failed, "not found")
	status(requestCompleted, statusAvailable)

	var me userDTO
	app.get("/api/v1/auth/me", &me)
	if me.RequestCount != 1 {
		t.Errorf("requestCount = %d", me.RequestCount)
	}
}

func TestOneRequestPerTitle(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	first := app.request(`{"mediaType":"tv","mediaId":500,"seasons":[3]}`)
	again := app.request(`{"mediaType":"tv","mediaId":500,"seasons":[3]}`)
	more := app.request(`{"mediaType":"tv","mediaId":500,"seasons":[2]}`)
	if first.ID != again.ID || first.ID != more.ID {
		t.Errorf("ids %d, %d, %d", first.ID, again.ID, more.ID)
	}
	if got := seasonNumbers(more); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("seasons = %v", got)
	}
	// Season 1 is in the library, and that does not finish the seasons that are not.
	if got := app.request(`{"mediaType":"tv","mediaId":500,"seasons":[1]}`); got.Status != requestPending {
		t.Errorf("status = %d", got.Status)
	}
}

func TestSeasonsOfARequest(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	for _, body := range []string{`{"mediaType":"tv","mediaId":700,"seasons":"all"}`, `{"mediaType":"tv","mediaId":700}`} {
		// Specials and a season without episodes are not part of "all".
		if got := seasonNumbers(app.request(body)); !slices.Equal(got, []int{1}) {
			t.Errorf("%s asked for %v", body, got)
		}
	}
	if got := app.request(`{"mediaType":"tv","mediaId":500,"seasons":[1]}`); got.Status != requestCompleted {
		t.Errorf("a season of the library has request status %d", got.Status)
	}
}

func TestBadRequests(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	for body, want := range map[string]int{
		`{`:                                 http.StatusBadRequest,
		`{"mediaType":"music","mediaId":1}`: http.StatusBadRequest,
		`{"mediaType":"movie"}`:             http.StatusBadRequest,
		`{"mediaType":"tv","mediaId":500,"seasons":[]}`:    http.StatusBadRequest,
		`{"mediaType":"tv","mediaId":500,"seasons":[-1]}`:  http.StatusBadRequest,
		`{"mediaType":"tv","mediaId":500,"seasons":[99]}`:  http.StatusBadRequest,
		`{"mediaType":"tv","mediaId":500,"seasons":"few"}`: http.StatusBadRequest,
		`{"mediaType":"movie","mediaId":1}`:                http.StatusNotFound,
	} {
		app.do(want, http.MethodPost, "/api/v1/request", body, nil)
	}
	var count map[string]int
	app.get("/api/v1/request/count", &count)
	if count["total"] != 0 {
		t.Errorf("a bad request was kept: %v", count)
	}
}

func TestListFilterSortAndCount(t *testing.T) {
	r := newRig(t, true)
	at := time.Unix(1_700_000_000, 0)
	r.service.store.now = func() time.Time { at = at.Add(time.Minute); return at }
	app := r.signIn(adminName)
	app.request(`{"mediaType":"movie","mediaId":603}`)
	app.request(`{"mediaType":"movie","mediaId":27205}`)
	app.request(`{"mediaType":"tv","mediaId":700}`)
	if err := r.service.SetStatus(t.Context(), Movie, inception, Searching, ""); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string][]int{
		"":                              {newShow, inception, matrix},
		"?filter=all&sort=added":        {newShow, inception, matrix},
		"?sort=modified":                {inception, newShow, matrix},
		"?sort=added&sortDirection=asc": {matrix, inception, newShow},
		"?filter=pending":               {newShow},
		"?filter=approved":              {inception},
		"?filter=processing":            {inception},
		"?filter=available":             {matrix},
		"?filter=unavailable":           {newShow, inception},
		"?filter=declined":              {},
		"?take=1&skip=1":                {inception},
		"?take=2&skip=9":                {},
	} {
		var page requestPage
		app.get("/api/v1/request"+query, &page)
		if !slices.Equal(page.ids(), want) {
			t.Errorf("%q listed %v, want %v", query, page.ids(), want)
		}
	}
	var page requestPage
	app.get("/api/v1/request?take=2&skip=2", &page)
	if i := page.PageInfo; i.Pages != 2 || i.PageSize != 2 || i.Results != 3 || i.Page != 2 {
		t.Errorf("pageInfo = %+v", i)
	}
	var count map[string]int
	app.get("/api/v1/request/count", &count)
	want := map[string]int{"total": 3, "movie": 2, "tv": 1, "pending": 1, "approved": 1, "declined": 0, "processing": 1, "available": 1}
	if fmt.Sprint(count) != fmt.Sprint(want) {
		t.Errorf("count = %v, want %v", count, want)
	}
}

func TestDeleteBelongsToTheRequesterOrAnAdministrator(t *testing.T) {
	r := newRig(t, true)
	admin, member := r.signIn(adminName), r.signIn(memberName)
	mine := admin.request(`{"mediaType":"movie","mediaId":27205}`)
	theirs := member.request(`{"mediaType":"tv","mediaId":700}`)
	member.do(http.StatusForbidden, http.MethodDelete, fmt.Sprintf("/api/v1/request/%d", mine.ID), "", nil)
	member.do(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/v1/request/%d", theirs.ID), "", nil)
	admin.do(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/v1/request/%d", mine.ID), "", nil)
	admin.do(http.StatusNotFound, http.MethodDelete, fmt.Sprintf("/api/v1/request/%d", mine.ID), "", nil)
}

func TestFulfilmentRunsForWhatIsMissing(t *testing.T) {
	r := newRig(t, true)
	got := make(chan Request, 9)
	r.service.OnRequest(func(ctx context.Context, request Request) {
		if err := r.service.SetStatus(ctx, request.Type, request.TMDB, Searching, "looking"); err != nil {
			t.Error(err)
		}
		got <- request
	})
	next := func() int {
		select {
		case request := <-got:
			return request.TMDB
		case <-time.After(5 * time.Second):
			t.Fatal("nothing looked for the title")
			return 0
		}
	}
	app := r.signIn(adminName)
	app.request(`{"mediaType":"movie","mediaId":603}`) // in the library, so nobody looks for it
	app.request(`{"mediaType":"movie","mediaId":27205}`)
	if id := next(); id != inception {
		t.Fatalf("looked for %d", id)
	}
	open, err := r.service.Open(t.Context())
	if err != nil || len(open) != 1 || open[0].Status != Searching || open[0].Message != "looking" || open[0].Title != "Inception" {
		t.Fatalf("open = %+v, %v", open, err)
	}
	app.request(`{"mediaType":"movie","mediaId":27205}`) // still running

	if err := r.service.SetStatus(t.Context(), Movie, inception, Failed, "not found"); err != nil {
		t.Fatal(err)
	}
	app.request(`{"mediaType":"movie","mediaId":27205}`) // failed, so it starts again
	if id := next(); id != inception {
		t.Fatalf("looked for %d", id)
	}
	if len(got) != 0 {
		t.Errorf("%d more searches started", len(got))
	}
}

func TestARequestSurvivesATMDBFailure(t *testing.T) {
	r := newRig(t, true)
	app := r.signIn(adminName)
	r.tmdb.setDown(true)
	if made := app.request(`{"mediaType":"tv","mediaId":700}`); made.Status != requestPending {
		t.Fatalf("status = %d", made.Status)
	}
	r.tmdb.setDown(false)
	if err := r.service.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	open, err := r.service.Open(t.Context())
	if err != nil || len(open) != 1 || open[0].Title != "New Show" || open[0].Year != 2024 || !slices.Equal(open[0].Seasons, []Season{{1, 6}}) {
		t.Errorf("open = %+v, %v", open, err)
	}
}

func TestRequestsOutliveARestart(t *testing.T) {
	r := newRig(t, false)
	r.signIn(adminName).request(`{"mediaType":"movie","mediaId":27205}`)
	reopened, err := New(t.Context(), r.service.o)
	if err != nil {
		t.Fatal(err)
	}
	if all, err := reopened.Requests(t.Context()); err != nil || len(all) != 1 || all[0].Status != Pending {
		t.Errorf("%+v, %v", all, err)
	}
}
