package jfapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (r *rig) login(user, password string) reply {
	r.Helper()
	body, _ := json.Marshal(map[string]string{"Username": user, "Pw": password})
	return r.send(http.MethodPost, "/Users/AuthenticateByName", string(body), map[string]string{"Authorization": clientHeader})
}

func TestUserAccounts(t *testing.T) {
	store, ctx := openTestStore(t, t.TempDir()), t.Context()
	admin, err := store.CreateUser(ctx, testUser, testPassword, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateUser(ctx, "ADMIN", "x", false); !errors.Is(err, ErrUserExists) {
		t.Errorf("a name in another case was taken again: %v", err)
	}
	for _, login := range [][2]string{{" ", "x"}, {"ann", ""}} {
		if _, err := store.CreateUser(ctx, login[0], login[1], false); err == nil {
			t.Errorf("%q was accepted", login)
		}
	}
	if u, err := store.CheckPassword(ctx, "Admin", testPassword); err != nil || u != admin {
		t.Errorf("sign in = %+v, %v, want %+v", u, err, admin)
	}
	for _, login := range [][2]string{{testUser, "wrong"}, {"nobody", testPassword}} {
		if _, err := store.CheckPassword(ctx, login[0], login[1]); !errors.Is(err, ErrBadLogin) {
			t.Errorf("%q: %v", login, err)
		}
	}
}

func TestPasswordsAndTokensAreStoredAsHashes(t *testing.T) {
	r := newRig(t)
	var hash, token string
	if err := r.store.db.QueryRow(`SELECT password_hash, token_hash FROM users, tokens`).Scan(&hash, &token); err != nil {
		t.Fatal(err)
	}
	other, err := hashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, testPassword) || hash == other {
		t.Errorf("the hash %q is not salted", hash)
	}
	if token == r.token {
		t.Error("the token itself is stored")
	}
}

func TestSignInGivesATokenThatWorksEverywhere(t *testing.T) {
	r := newRig(t)
	res := r.login("Admin", testPassword)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("sign in answered %d: %s", res.StatusCode, res.body)
	}
	var got struct {
		AccessToken, ServerID string
		User                  struct {
			ID, Name string
			Policy   struct{ IsAdministrator, EnableVideoPlaybackTranscoding bool }
		}
		SessionInfo struct{ DeviceName, Client string }
	}
	decode(t, res.body, &got)
	if got.User.ID != r.user.ID || !got.User.Policy.IsAdministrator || got.User.Policy.EnableVideoPlaybackTranscoding {
		t.Errorf("user = %+v", got.User)
	}
	if got.SessionInfo.DeviceName != "Pixel 8" || got.SessionInfo.Client != "Findroid" || got.ServerID != r.server.id {
		t.Errorf("session = %+v", got)
	}

	token := got.AccessToken
	ways := []struct{ query, header, value string }{
		{"", "X-Emby-Token", token},
		{"", "X-MediaBrowser-Token", token},
		{"", "Authorization", clientHeader + `, Token="` + token + `"`},
		{"", "Authorization", `Emby Client="Infuse", Token="` + token + `"`},
		{"", "X-Emby-Authorization", "MediaBrowser Token=" + token},
		{"?api_key=" + token, "", ""},
		{"?ApiKey=" + token, "", ""},
	}
	for _, way := range ways {
		headers := map[string]string{}
		if way.header != "" {
			headers[way.header] = way.value
		}
		if res := r.send(http.MethodGet, "/Users/Me"+way.query, "", headers); res.StatusCode != http.StatusOK {
			t.Errorf("%+v answered %d", way, res.StatusCode)
		}
	}
}

func TestRequestsWithoutAValidTokenAreRefused(t *testing.T) {
	r := newRig(t)
	wrong := []map[string]string{
		nil, {"X-Emby-Token": "nope"}, {"Authorization": `MediaBrowser Token="nope"`}, {"Authorization": "Bearer " + r.token},
	}
	paths := []string{
		"/System/Info", "/Users", "/Users/Me", "/Users/" + r.user.ID + "/Views", "/Items", "/Items/" + r.id(arrival),
		"/Items/" + r.id(arrival) + "/PlaybackInfo", "/Shows/NextUp", "/UserViews", "/socket",
	}
	for _, path := range paths {
		for _, headers := range wrong {
			if res := r.send(http.MethodGet, path, "", headers); res.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s with %v answered %d", path, headers, res.StatusCode)
			}
		}
	}
	for _, path := range []string{"/Sessions/Playing", "/Users/" + r.user.ID + "/PlayedItems/" + r.id(arrival)} {
		if res := r.send(http.MethodPost, path, "{}", nil); res.StatusCode != http.StatusUnauthorized {
			t.Errorf("POST %s answered %d", path, res.StatusCode)
		}
	}
	// Players may leave the token out of a stream, but a wrong one is still refused.
	if res := r.send(http.MethodGet, "/Videos/"+r.id(arrival)+"/stream?api_key=nope", "", nil); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("a stream with a wrong token answered %d", res.StatusCode)
	}
}

func TestWrongPasswordsLockTheLoginForAWhile(t *testing.T) {
	r := newRig(t)
	now := time.Now()
	r.server.logins.now = func() time.Time { return now }
	for i := range maxLoginFailures {
		if res := r.login(testUser, "wrong"); res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("try %d answered %d", i, res.StatusCode)
		}
	}
	if res := r.login(testUser, testPassword); res.StatusCode != http.StatusTooManyRequests || res.Header.Get("Retry-After") == "" {
		t.Errorf("a locked login answered %d", res.StatusCode)
	}
	now = now.Add(lockout + time.Second)
	if res := r.login(testUser, testPassword); res.StatusCode != http.StatusOK {
		t.Errorf("after the wait it answered %d", res.StatusCode)
	}
}

func TestUsersSeeOnlyThemselves(t *testing.T) {
	r := newRig(t)
	ann, err := r.store.CreateUser(t.Context(), "ann", "secret", false)
	if err != nil {
		t.Fatal(err)
	}
	r.do(http.StatusOK, http.MethodGet, "/Users/"+ann.ID, "") // an administrator may
	if r.token, err = r.store.IssueToken(t.Context(), ann.ID, Device{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	r.do(http.StatusOK, http.MethodGet, "/Users/"+ann.ID, "")
	admin := r.user.ID
	for _, path := range []string{"/Users/" + admin, "/Users/" + admin + "/Items", "/Items?userId=" + admin, "/Users"} {
		r.do(http.StatusForbidden, http.MethodGet, path, "")
	}
}

func TestSigningOutAndInAgainEndsTheOldToken(t *testing.T) {
	r := newRig(t)
	old := r.token
	token, err := r.store.IssueToken(t.Context(), r.user.ID, Device{ID: "rig"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.store.UserByToken(t.Context(), old); !errors.Is(err, ErrNoToken) {
		t.Errorf("the old token of the device still works: %v", err)
	}
	r.token = token
	r.do(http.StatusNoContent, http.MethodPost, "/Sessions/Logout", "")
	r.do(http.StatusUnauthorized, http.MethodGet, "/Users/Me", "")
}

func TestPublicUsersTellOnlyNames(t *testing.T) {
	r := newRig(t)
	var users []map[string]any
	decode(t, r.send(http.MethodGet, "/Users/Public", "", nil).body, &users)
	if len(users) != 1 || users[0]["Name"] != testUser || users[0]["Policy"] != nil {
		t.Errorf("public users = %v", users)
	}
}

func TestFirstStartMakesAnAdministrator(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	store, file := openTestStore(t, dir), filepath.Join(dir, "login.json")
	first, err := EnsureAdmin(ctx, store, file, "admin", "")
	if err != nil || len(first.Password) < 12 {
		t.Fatalf("login = %+v, %v", first, err)
	}
	if u, err := store.CheckPassword(ctx, "admin", first.Password); err != nil || !u.Admin {
		t.Errorf("the first user cannot sign in as administrator: %+v, %v", u, err)
	}
	if again, err := EnsureAdmin(ctx, store, file, "other", "new"); err != nil || again != first {
		t.Errorf("the second start gave %+v, %v", again, err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if gone, err := EnsureAdmin(ctx, store, file, "admin", ""); err != nil || gone != (Login{}) {
		t.Errorf("without the file = %+v, %v", gone, err)
	}
	if users, err := store.Users(ctx); err != nil || len(users) != 1 {
		t.Errorf("users = %v, %v", users, err)
	}
}

func TestAStartTakesOverAnEditedPassword(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	store, file := openTestStore(t, dir), filepath.Join(dir, "login.json")
	if _, err := EnsureAdmin(ctx, store, file, "admin", "first one"); err != nil {
		t.Fatal(err)
	}
	writeLogin(t, file, "\xef\xbb\xbf"+`{"user":"ADMIN","password":"second one"}`)
	if login, err := EnsureAdmin(ctx, store, file, "admin", ""); err != nil || login != (Login{User: "admin", Password: "second one"}) {
		t.Fatalf("login = %+v, %v", login, err)
	}
	for _, text := range []string{`{"user":`, `{"user":"admin","password":"x"}`, `{"user":"nobody","password":"third one"}`} {
		writeLogin(t, file, text)
		if login, err := EnsureAdmin(ctx, store, file, "admin", ""); !errors.Is(err, ErrLoginFile) || login != (Login{}) {
			t.Errorf("%s gave %+v, %v", text, login, err)
		}
	}
	if _, err := store.CheckPassword(ctx, "admin", "second one"); err != nil {
		t.Errorf("the edited password does not work: %v", err)
	}
}

func TestFirstLoginCanBeChosen(t *testing.T) {
	dir := t.TempDir()
	store := openTestStore(t, dir)
	if _, err := EnsureAdmin(t.Context(), store, filepath.Join(dir, "login.json"), "sam", "chosen"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckPassword(t.Context(), "sam", "chosen"); err != nil {
		t.Error(err)
	}
}
