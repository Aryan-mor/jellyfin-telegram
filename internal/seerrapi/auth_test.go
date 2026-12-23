package seerrapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/jfapi"
)

func TestSignInKeepsASessionUntilSignOut(t *testing.T) {
	r := newRig(t, true)
	res := r.anonymous().send(http.MethodPost, "/api/v1/auth/jellyfin", `{"username":"admin","password":"correct horse","hostname":"ignored"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%d: %s", res.StatusCode, res.body)
	}
	cookie := res.Header.Get("Set-Cookie")
	for _, want := range []string{"connect.sid=", "Path=/", "HttpOnly", "SameSite=Lax"} {
		if !strings.Contains(cookie, want) {
			t.Errorf("the cookie %q lacks %s", cookie, want)
		}
	}

	app := r.signIn(adminName)
	var me map[string]any
	app.get("/api/v1/auth/me", &me)
	for key, want := range map[string]any{
		"displayName": "admin", "username": "admin", "jellyfinUsername": "admin", "userType": 3.0, "permissions": 2.0, "requestCount": 0.0, "id": 1.0,
	} {
		if me[key] != want {
			t.Errorf("%s = %v, want %v", key, me[key], want)
		}
	}
	for _, key := range []string{"avatar", "createdAt", "updatedAt"} {
		if _, ok := me[key].(string); !ok {
			t.Errorf("%s = %v", key, me[key])
		}
	}

	var out map[string]string
	app.do(http.StatusOK, http.MethodPost, "/api/v1/auth/logout", "", &out)
	if out["status"] != "ok" {
		t.Errorf("sign out answered %v", out)
	}
	app.do(http.StatusUnauthorized, http.MethodGet, "/api/v1/auth/me", "", nil)
}

func TestMembersMayRequestButAreNotAdministrators(t *testing.T) {
	r := newRig(t, true)
	var admin, member userDTO
	r.signIn(adminName).get("/api/v1/auth/me", &admin)
	r.signIn(memberName).get("/api/v1/auth/me", &member)
	if member.Permissions&rightAdmin != 0 || member.Permissions&rightRequest == 0 {
		t.Errorf("permissions = %d", member.Permissions)
	}
	if member.ID == admin.ID || member.ID == 0 {
		t.Errorf("the ids are %d and %d", admin.ID, member.ID)
	}
}

func TestWrongLoginsAreRefusedAndThenLocked(t *testing.T) {
	r := newRig(t, true)
	app := r.anonymous()
	wrong := `{"username":"admin","password":"nope"}`
	for range 5 {
		if res := app.send(http.MethodPost, "/api/v1/auth/jellyfin", wrong); res.StatusCode != http.StatusUnauthorized || res.Header.Get("Set-Cookie") != "" {
			t.Fatalf("a wrong password answered %d", res.StatusCode)
		}
	}
	app.do(http.StatusTooManyRequests, http.MethodPost, "/api/v1/auth/jellyfin", `{"username":"admin","password":"correct horse"}`, nil)
	app.do(http.StatusBadRequest, http.MethodPost, "/api/v1/auth/jellyfin", `{`, nil)
}

func TestTokensOfTheMediaServerWork(t *testing.T) {
	r := newRig(t, true)
	users, err := r.accounts.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	token, err := r.accounts.IssueToken(t.Context(), users[0].ID, jfapi.Device{ID: "tv"})
	if err != nil {
		t.Fatal(err)
	}
	for name, headers := range map[string]map[string]string{
		"X-Api-Key":     {"X-Api-Key": token},
		"X-Emby-Token":  {"X-Emby-Token": token},
		"Authorization": {"Authorization": `MediaBrowser Token="` + token + `"`},
		"stale cookie":  {"Cookie": sessionCookie + "=old", "X-Api-Key": token},
	} {
		if res := (session{r, headers}).send(http.MethodGet, "/api/v1/auth/me", ""); res.StatusCode != http.StatusOK {
			t.Errorf("%s answered %d", name, res.StatusCode)
		}
	}
	(session{r, map[string]string{"X-Api-Key": "wrong"}}).do(http.StatusUnauthorized, http.MethodGet, "/api/v1/auth/me", "", nil)
}

func TestOnlyStatusAndPublicSettingsAreOpen(t *testing.T) {
	r := newRig(t, true)
	app := r.anonymous()
	var status, settings map[string]any
	app.get("/api/v1/status", &status)
	if status["version"] == "" || status["commitTag"] == "" || status["updateAvailable"] != false || status["commitsBehind"] != 0.0 || status["restartRequired"] != false {
		t.Errorf("status = %v", status)
	}
	app.get("/api/v1/settings/public", &settings)
	for key, want := range map[string]any{
		"initialized": true, "applicationTitle": "Kino", "mediaServerType": 2.0, "localLogin": false, "mediaServerLogin": true,
		"discoverRegion": "US", "originalLanguage": "en", "partialRequestsEnabled": true, "enableSpecialEpisodes": false,
	} {
		if settings[key] != want {
			t.Errorf("%s = %v, want %v", key, settings[key], want)
		}
	}
	for _, path := range []string{"discover/movies", "discover/tv", "discover/trending", "search?query=x", "movie/603", "tv/500", "request", "request/count", "auth/me"} {
		app.do(http.StatusUnauthorized, http.MethodGet, "/api/v1/"+path, "", nil)
	}
	app.do(http.StatusUnauthorized, http.MethodPost, "/api/v1/request", `{"mediaType":"movie","mediaId":603}`, nil)
	app.do(http.StatusNotFound, http.MethodGet, "/api/v1/plex/none", "", nil)
}
