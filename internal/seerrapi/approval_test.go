package seerrapi

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestOtherUsersWaitForApproval(t *testing.T) {
	r := newRig(t, true)
	searched := make(chan int, 10)
	r.service.OnRequest(func(_ context.Context, request Request) { searched <- request.TMDB })
	wantSearch := func(tmdb int) {
		t.Helper()
		select {
		case got := <-searched:
			if got != tmdb {
				t.Errorf("searched for %d, want %d", got, tmdb)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%d was not searched", tmdb)
		}
	}
	app, admin, guest := r.anonymous(), r.signIn(adminName), r.signIn(memberName)
	app.do(http.StatusOK, http.MethodPost, "/panel/requests/approval", `{"required":true}`, nil)
	app.do(http.StatusBadRequest, http.MethodPost, "/panel/requests/approval", `{}`, nil)

	made := guest.request(`{"mediaType":"movie","mediaId":27205}`)
	if made.Status != requestPending {
		t.Errorf("status = %d", made.Status)
	}
	if open, err := r.service.Open(t.Context()); err != nil || len(open) != 0 {
		t.Fatalf("a waiting request is searched: %+v, %v", open, err)
	}
	decide := func(s session, code int, verb string) {
		t.Helper()
		s.do(code, http.MethodPost, fmt.Sprintf("/api/v1/request/%d/%s", made.ID, verb), "", nil)
	}
	decide(guest, http.StatusForbidden, "approve")
	wantWants := func(want bool, tmdb int, series bool) {
		t.Helper()
		if got, err := r.service.Wants(t.Context(), tmdb, series); err != nil || got != want {
			t.Errorf("Wants(%d, %v) = %v, %v", tmdb, series, got, err)
		}
	}
	wantWants(true, inception, false)
	wantWants(false, inception, true)
	wantWants(false, matrix, false)

	decide(admin, http.StatusOK, "decline")
	wantWants(false, inception, false)
	var list requestPage
	guest.get("/api/v1/request?filter=declined", &list)
	if len(list.Results) != 1 || list.Results[0].Status != requestDeclined {
		t.Errorf("declined = %+v", list.Results)
	}
	// Asking again for what was declined waits again.
	if again := guest.request(`{"mediaType":"movie","mediaId":27205}`); again.Status != requestPending {
		t.Errorf("asked again = %d", again.Status)
	}
	if len(searched) != 0 {
		t.Fatal("searched before anybody approved")
	}
	decide(admin, http.StatusOK, "approve")
	wantSearch(27205)
	decide(admin, http.StatusOK, "approve")
	if open, err := r.service.Open(t.Context()); err != nil || len(open) != 1 || open[0].Status != Pending {
		t.Errorf("open = %+v, %v", open, err)
	}

	// An administrator does not wait, and nobody does once approval is off.
	admin.request(`{"mediaType":"tv","mediaId":700}`)
	wantSearch(700)
	app.do(http.StatusOK, http.MethodPost, "/panel/requests/approval", `{"required":false}`, nil)
	guest.request(`{"mediaType":"tv","mediaId":500}`)
	wantSearch(500)
}

func TestSavingAnApprovalDecision(t *testing.T) {
	r := newRig(t, false)
	st := r.service.store
	missing := func([]Season) bool { return false }
	present := func([]Season) bool { return true }
	save := func(tmdb int, ask bool, inLibrary func([]Season) bool, episodes int) (Request, bool) {
		t.Helper()
		want := Request{Type: TV, TMDB: tmdb, Seasons: []Season{{Number: 1, Episodes: episodes}}}
		saved, fresh, err := st.save(t.Context(), want, asking{approve: ask}, inLibrary)
		if err != nil {
			t.Fatal(err)
		}
		return saved, fresh
	}
	wantState := func(what string, r Request, fresh bool, status Status, search bool) {
		t.Helper()
		if r.Status != status || fresh != search {
			t.Errorf("%s: status %q, search %v; want %q, %v", what, r.Status, fresh, status, search)
		}
	}

	twice, _ := save(9, true, missing, 6)
	answers := make(chan bool, 8)
	for range cap(answers) {
		go func() {
			_, _, changed, err := st.decide(t.Context(), twice.ID, true)
			if err != nil {
				t.Error(err)
			}
			answers <- changed
		}()
	}
	changes := 0
	for range cap(answers) {
		if <-answers {
			changes++
		}
	}
	if changes != 1 {
		t.Errorf("approving at once changed the request %d times", changes)
	}

	waiting, _ := save(1, true, missing, 6)
	approved, fresh := save(1, false, missing, 6)
	wantState("an administrator asks for what waits", approved, fresh, Pending, true)

	waiting, _ = save(2, true, missing, 6)
	if _, _, _, err := st.decide(t.Context(), waiting.ID, false); err != nil {
		t.Fatal(err)
	}
	approved, fresh = save(2, false, missing, 6)
	wantState("an administrator asks for what was declined", approved, fresh, Pending, true)

	save(3, false, missing, 6)
	longer, fresh := save(3, true, missing, 7)
	if longer.Status != Pending {
		t.Errorf("a new episode put an approved request back: %q", longer.Status)
	}

	save(4, true, present, 6)
	gone, fresh := save(4, true, missing, 6)
	wantState("asking again for files that are gone", gone, fresh, Waiting, false)
}
