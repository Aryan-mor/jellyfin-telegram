package seerrapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestQuickConnectSignsInOnce(t *testing.T) {
	r := newRig(t, true)
	app := r.anonymous()
	const path = "/api/v1/auth/jellyfin/quickconnect/"
	start := func() (code, secret string) {
		var started struct{ Code, Secret string }
		res := app.send(http.MethodPost, path+"initiate", "")
		if err := json.Unmarshal([]byte(res.body), &started); err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("initiate answered %d %s", res.StatusCode, res.body)
		}
		return started.Code, started.Secret
	}
	users, err := r.accounts.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	firstCode, first := start()
	secondCode, second := start() // the second must not cancel the first
	redeem := func(secret string) reply {
		return app.send(http.MethodPost, path+"authenticate", `{"secret":"`+secret+`"}`)
	}
	if res := redeem(first); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("an unapproved code answered %d", res.StatusCode)
	}
	approved := func(secret string) bool {
		var state struct{ Authenticated bool }
		app.get(path+"check?secret="+secret, &state)
		return state.Authenticated
	}
	if approved(first) {
		t.Error("an unapproved code is authenticated")
	}
	var cookies []string
	for _, pair := range [][2]string{{firstCode, first}, {secondCode, second}} {
		if _, err := r.api.ApproveCode(t.Context(), pair[0], users[0].ID); err != nil {
			t.Fatal(err)
		}
		if !approved(pair[1]) {
			t.Error("an approved code is not authenticated")
		}
		res := redeem(pair[1])
		if res.StatusCode != http.StatusOK || len(res.Cookies()) == 0 {
			t.Fatalf("authenticate answered %d %s", res.StatusCode, res.body)
		}
		cookies = append(cookies, res.Cookies()[0].String())
		if again := redeem(pair[1]); again.StatusCode != http.StatusUnauthorized {
			t.Errorf("a used secret answered %d", again.StatusCode)
		}
	}
	for _, cookie := range cookies {
		(session{r, map[string]string{"Cookie": cookie}}).do(http.StatusOK, http.MethodGet, "/api/v1/auth/me", "", nil)
	}
}
