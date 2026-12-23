package jfapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type panelRig struct {
	*rig
	mux   *http.ServeMux
	login *FirstLogin
	file  string
}

func newPanelRig(t *testing.T) *panelRig {
	r := newRig(t)
	file := filepath.Join(r.dir, "login.json")
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &panelRig{rig: r, mux: http.NewServeMux(), file: file, login: NewFirstLogin(file, Login{User: testUser, Password: testPassword})}
	(&Panel{Server: r.server, Login: p.login}).Mount(p.mux, "/panel", func(h http.HandlerFunc) http.HandlerFunc { return h })
	return p
}

func (p *panelRig) ask(status int, method, path, body string, into any) {
	p.Helper()
	w := httptest.NewRecorder()
	p.mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if w.Code != status {
		p.Fatalf("%s %s answered %d, want %d: %s", method, path, w.Code, status, w.Body)
	}
	if into != nil {
		decode(p.T, w.Body.Bytes(), into)
	}
}

func (p *panelRig) accounts() []accountView {
	p.Helper()
	var list struct{ Items []accountView }
	p.ask(http.StatusOK, http.MethodGet, "/panel/users", "", &list)
	return list.Items
}

func TestPanelManagesUsers(t *testing.T) {
	p := newPanelRig(t)
	var made struct{ ID string }
	p.ask(http.StatusOK, http.MethodPost, "/panel/users", `{"name":" Sara ","password":"long enough"}`, &made)
	p.ask(http.StatusConflict, http.MethodPost, "/panel/users", `{"name":"sara","password":"long enough"}`, nil)
	p.ask(http.StatusBadRequest, http.MethodPost, "/panel/users", `{"name":"Ali","password":"abc"}`, nil)
	p.ask(http.StatusBadRequest, http.MethodPost, "/panel/users", `{"name":" ","password":"long enough"}`, nil)

	token, err := p.store.IssueToken(t.Context(), made.ID, Device{ID: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	users := p.accounts()
	if len(users) != 2 || users[1].Name != "Sara" || users[1].Admin || users[1].Devices != 1 || users[1].LastSeen == "" {
		t.Fatalf("users = %+v", users)
	}

	p.ask(http.StatusOK, http.MethodPost, "/panel/users/"+made.ID, `{"password":"another one"}`, nil)
	if _, err := p.store.CheckPassword(t.Context(), "sara", "another one"); err != nil {
		t.Errorf("the new password does not work: %v", err)
	}
	if _, _, err := p.store.UserByToken(t.Context(), token); !errors.Is(err, ErrNoToken) {
		t.Errorf("an old device stayed signed in: %v", err)
	}
	p.ask(http.StatusOK, http.MethodDelete, "/panel/users/"+made.ID, "", nil)
	p.ask(http.StatusNotFound, http.MethodDelete, "/panel/users/"+made.ID, "", nil)
	if p.login.Get().Password == "" {
		t.Error("changing another user removed the first login")
	}
}

func TestTheLastAdministratorStays(t *testing.T) {
	p := newPanelRig(t)
	p.ask(http.StatusConflict, http.MethodDelete, "/panel/users/"+p.user.ID, "", nil)
	p.ask(http.StatusConflict, http.MethodPost, "/panel/users/"+p.user.ID, `{"admin":false}`, nil)
	if users := p.accounts(); len(users) != 1 || !users[0].Admin {
		t.Fatalf("users = %+v", users)
	}
	var made struct{ ID string }
	p.ask(http.StatusOK, http.MethodPost, "/panel/users", `{"name":"Sara","password":"long enough","admin":true}`, &made)
	p.ask(http.StatusOK, http.MethodPost, "/panel/users/"+p.user.ID, `{"admin":false}`, nil)
}

func writeLogin(t *testing.T, file, text string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestANewPasswordReplacesTheFirstOne(t *testing.T) {
	p := newPanelRig(t)
	p.ask(http.StatusBadRequest, http.MethodPost, "/panel/users/"+p.user.ID, `{"password":"x"}`, nil)
	if p.login.Get().Password != testPassword {
		t.Fatal("a refused change replaced the first login")
	}
	p.ask(http.StatusOK, http.MethodPost, "/panel/users/"+p.user.ID, `{"password":"another one"}`, nil)
	want := Login{User: testUser, Password: "another one"}
	if got := p.login.Get(); got != want {
		t.Errorf("the app shows %+v", got)
	}
	if again, err := EnsureAdmin(t.Context(), p.store, p.file, "admin", ""); err != nil || again != want {
		t.Errorf("the next start gave %+v, %v", again, err)
	}
	if _, err := p.store.CheckPassword(t.Context(), testUser, "another one"); err != nil {
		t.Errorf("the new password does not work: %v", err)
	}
}

func TestANewPasswordDoesNotBringTheFileBack(t *testing.T) {
	p := newPanelRig(t)
	if err := os.Remove(p.file); err != nil {
		t.Fatal(err)
	}
	p.ask(http.StatusOK, http.MethodPost, "/panel/users/"+p.user.ID, `{"password":"another one"}`, nil)
	if got := p.login.Get(); got != (Login{}) {
		t.Errorf("the app still shows %+v", got)
	}
	if _, err := os.Stat(p.file); !os.IsNotExist(err) {
		t.Errorf("the removed file is back: %v", err)
	}
}

func TestDeletingTheFirstUserRemovesTheFile(t *testing.T) {
	p := newPanelRig(t)
	p.ask(http.StatusOK, http.MethodPost, "/panel/users", `{"name":"Sara","password":"long enough","admin":true}`, nil)
	p.ask(http.StatusOK, http.MethodDelete, "/panel/users/"+p.user.ID, "", nil)
	if got := p.login.Get(); got != (Login{}) {
		t.Errorf("the app still shows %+v", got)
	}
	if _, err := os.Stat(p.file); !os.IsNotExist(err) {
		t.Errorf("the file with the password is still there: %v", err)
	}
}

func TestPanelApprovesACode(t *testing.T) {
	p := newPanelRig(t)
	started := p.startCode()
	spaced := started.Code[:3] + " " + started.Code[3:]
	var device deviceView
	p.ask(http.StatusOK, http.MethodPost, "/panel/quick-connect/find", `{"code":"`+spaced+`"}`, &device)
	if device != (deviceView{Name: "Living Room", App: "Android TV"}) {
		t.Errorf("device = %+v", device)
	}
	approve := `{"code":"` + spaced + `","user_id":"`
	p.ask(http.StatusNotFound, http.MethodPost, "/panel/quick-connect/approve", approve+`nobody"}`, nil)
	p.ask(http.StatusOK, http.MethodPost, "/panel/quick-connect/approve", approve+p.user.ID+`"}`, nil)
	p.ask(http.StatusNotFound, http.MethodPost, "/panel/quick-connect/approve", approve+p.user.ID+`"}`, nil)
	if res := p.redeem(started.Secret); res.StatusCode != http.StatusOK {
		t.Errorf("the device was not signed in: %d", res.StatusCode)
	}
}
