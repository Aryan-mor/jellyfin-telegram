package seerrapi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Aryan-mor/kino/internal/jfapi"
)

const (
	sessionCookie = "connect.sid"
	sessionAge    = 30 * 24 * time.Hour
	// userTypeJellyfin is Seerr's number for an account of the media server.
	userTypeJellyfin = 3
)

// Rights, as Seerr numbers them. Everybody may ask for titles without an approval, and see what
// others asked for.
const (
	rightAdmin       = 2
	rightRequest     = 32
	rightAutoApprove = 128
	rightViewAll     = 16384
)

// seerrDevice names the sessions made here. It has no id, so signing in on one app ends no other.
var seerrDevice = jfapi.Device{Name: "Requests", Client: "Seerr"}

type userHandler func(w http.ResponseWriter, r *http.Request, me jfapi.User)

// session finds who sent a request. A session is a token of the media server, so a token made there
// works here too. An old cookie does not hide a good token.
func (s *Service) session(r *http.Request) (jfapi.User, error) {
	var tokens []string
	if c, err := r.Cookie(sessionCookie); err == nil {
		tokens = append(tokens, c.Value)
	}
	tokens = append(tokens, strings.TrimSpace(r.Header.Get("X-Api-Key")), jfapi.RequestToken(r))
	for _, token := range tokens {
		if token == "" {
			continue
		}
		user, _, err := s.o.Accounts.UserByToken(r.Context(), token)
		if !errors.Is(err, jfapi.ErrNoToken) {
			return user, err
		}
	}
	return jfapi.User{}, jfapi.ErrNoToken
}

func (s *Service) signedIn(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, err := s.session(r)
		if errors.Is(err, jfapi.ErrNoToken) {
			writeMessage(w, http.StatusUnauthorized, "sign in first")
			return
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		next(w, r, me)
	}
}

func setSession(w http.ResponseWriter, token string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: age, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeMessage(w, http.StatusBadRequest, "bad request")
		return
	}
	user, token, err := s.o.Users.SignIn(r, cmp.Or(body.Username, body.Email), body.Password, seerrDevice)
	switch {
	case errors.Is(err, jfapi.ErrLocked):
		writeMessage(w, http.StatusTooManyRequests, err.Error())
		return
	case errors.Is(err, jfapi.ErrBadLogin):
		writeMessage(w, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	setSession(w, token, int(sessionAge.Seconds()))
	s.handleMe(w, r, user)
}

// handleQuickStart begins Seerr's Quick Connect: the app approves the code on the media server with
// the token it already has, so nobody types a password.
func (s *Service) handleQuickStart(w http.ResponseWriter, _ *http.Request) {
	code, secret, err := s.o.Users.StartCode(seerrDevice)
	if err != nil {
		writeMessage(w, http.StatusTooManyRequests, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"code": code, "secret": secret})
}

func (s *Service) handleQuickCheck(w http.ResponseWriter, r *http.Request) {
	approved, err := s.o.Users.CodeApproved(r.URL.Query().Get("secret"))
	if err != nil {
		writeMessage(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": approved})
}

func (s *Service) handleQuickLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeMessage(w, http.StatusBadRequest, "bad request")
		return
	}
	user, token, _, err := s.o.Users.SignInWithCode(r.Context(), body.Secret)
	switch {
	case errors.Is(err, jfapi.ErrNoCode), errors.Is(err, jfapi.ErrNoUser):
		writeMessage(w, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	setSession(w, token, int(sessionAge.Seconds()))
	s.handleMe(w, r, user)
}

// handleLogout ends the session of the cookie. An app that has none is signed out already.
func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.o.Accounts.RevokeToken(r.Context(), c.Value); err != nil {
			s.fail(w, err)
			return
		}
	}
	setSession(w, "", -1)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request, me jfapi.User) {
	requests, err := s.store.list(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	dto, err := s.userDTO(r.Context(), me, requests)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

// userDTO is Seerr's User.
type userDTO struct {
	ID               int64  `json:"id"`
	Email            string `json:"email"`
	DisplayName      string `json:"displayName"`
	Username         string `json:"username"`
	JellyfinUsername string `json:"jellyfinUsername"`
	JellyfinUserID   string `json:"jellyfinUserId"`
	UserType         int    `json:"userType"`
	Permissions      int    `json:"permissions"`
	Avatar           string `json:"avatar"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	RequestCount     int    `json:"requestCount"`
}

func (s *Service) userDTO(ctx context.Context, u jfapi.User, requests []Request) (userDTO, error) {
	number, err := s.store.userNumber(ctx, u.ID)
	if err != nil {
		return userDTO{}, err
	}
	required, err := s.store.approvalRequired(ctx)
	if err != nil {
		return userDTO{}, err
	}
	rights := rightRequest | rightViewAll
	if !required {
		rights |= rightAutoApprove
	}
	if u.Admin {
		rights = rightAdmin
	}
	count := 0
	for _, r := range requests {
		if r.RequestedBy == u.ID {
			count++
		}
	}
	return userDTO{
		ID: number, Email: u.Name, DisplayName: u.Name, Username: u.Name, JellyfinUsername: u.Name, JellyfinUserID: u.ID,
		UserType: userTypeJellyfin, Permissions: rights, CreatedAt: stamp(u.Created), UpdatedAt: stamp(u.Created), RequestCount: count,
	}, nil
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
