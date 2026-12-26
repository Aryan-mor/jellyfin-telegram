package jfapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// maxLoginFailures in a row lock one name and address out for lockout.
	maxLoginFailures = 5
	lockout          = time.Minute
)

type sessionKey struct{}

// session is who sent a request.
type session struct {
	User   User
	Device Device
	Token  string
}

func sessionOf(r *http.Request) session {
	s, _ := r.Context().Value(sessionKey{}).(session)
	return s
}

// authParams reads a header such as: MediaBrowser Client="App", Token="abc". Values may be quoted
// and may be percent-encoded.
func authParams(header string) map[string]string {
	scheme, rest, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || (!strings.EqualFold(scheme, "MediaBrowser") && !strings.EqualFold(scheme, "Emby")) {
		return nil
	}
	out := map[string]string{}
	quoted := false
	fields := strings.FieldsFunc(rest, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ',' && !quoted
	})
	for _, field := range fields {
		name, value, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"`)
		if plain, err := url.PathUnescape(value); err == nil {
			value = plain
		}
		out[strings.ToLower(strings.TrimSpace(name))] = value
	}
	return out
}

func clientParams(r *http.Request) map[string]string {
	for _, name := range []string{"Authorization", "X-Emby-Authorization"} {
		if p := authParams(r.Header.Get(name)); p != nil {
			return p
		}
	}
	return nil
}

// deviceOf is the device and the app a request says it comes from.
func deviceOf(r *http.Request) Device {
	p := clientParams(r)
	return Device{ID: p["deviceid"], Name: p["device"], Client: p["client"], Version: p["version"]}
}

// RequestToken finds the token in any place a Jellyfin client may put it.
func RequestToken(r *http.Request) string {
	for _, name := range []string{"X-Emby-Token", "X-MediaBrowser-Token"} {
		if t := strings.TrimSpace(r.Header.Get(name)); t != "" {
			return t
		}
	}
	if t := clientParams(r)["token"]; t != "" {
		return t
	}
	q := queryOf(r)
	return firstOf(q.get("api_key"), q.get("apikey"))
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// SignIn checks a name and a password and gives the device a token. It returns ErrBadLogin for a
// wrong login, and ErrLocked after too many of them. Every way to sign in goes through here, so they
// share one count of wrong passwords.
func (s *Server) SignIn(r *http.Request, name, password string, device Device) (User, string, error) {
	key := loginKey(r, name)
	if s.logins.blocked(key) {
		return User{}, "", ErrLocked
	}
	user, err := s.store.CheckPassword(r.Context(), name, password)
	if errors.Is(err, ErrBadLogin) {
		s.logins.failed(key)
	}
	if err != nil {
		return User{}, "", err
	}
	s.logins.passed(key)
	token, err := s.signInDevice(r.Context(), user, device)
	return user, token, err
}

func (s *Server) signInDevice(ctx context.Context, user User, device Device) (string, error) {
	token, err := s.store.IssueToken(ctx, user.ID, device)
	if err != nil {
		return "", err
	}
	s.log.Info("user signed in", "user", user.Name, "client", device.Client, "device", device.Name)
	return token, nil
}

// identify puts the session into the request. It returns ErrNoToken for a missing or unknown token.
func (s *Server) identify(r *http.Request) (*http.Request, error) {
	token := RequestToken(r)
	if token == "" {
		return r, ErrNoToken
	}
	user, device, err := s.store.UserByToken(r.Context(), token)
	if err != nil {
		return r, err
	}
	return r.WithContext(context.WithValue(r.Context(), sessionKey{}, session{User: user, Device: device, Token: token})), nil
}

// signedIn lets only a valid token through. A user id in the address must be the caller's own,
// unless the caller is an administrator.
func (s *Server) signedIn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r, err := s.identify(r)
		if err != nil {
			s.refuse(w, err)
			return
		}
		me := sessionOf(r).User
		if id := requestedUser(r); id != "" && !me.mayActFor(id) {
			http.Error(w, "this is another user", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// byItemID guards what players load without a token: pictures, streams and subtitles. Stock
// Jellyfin asks for none there, and several apps send none. The item id in the address is a keyed
// hash that only signed-in users are ever shown, so it is the permission. A token that is sent
// must still be valid.
func (s *Server) byItemID(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if RequestToken(r) != "" {
			var err error
			if r, err = s.identify(r); err != nil {
				s.refuse(w, err)
				return
			}
		}
		next(w, r)
	}
}

func (s *Server) refuse(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNoToken) {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	s.fail(w, err)
}

// mayActFor reports whether a request of u may be about this user.
func (u User) mayActFor(userID string) bool { return userID == u.ID || u.Admin }

func requestedUser(r *http.Request) string {
	return normalID(firstOf(r.PathValue("userid"), queryOf(r).get("userid")))
}

// viewer is the user a request is about.
func viewer(r *http.Request) string {
	return firstOf(requestedUser(r), sessionOf(r).User.ID)
}

// limiter slows password guessing down.
type limiter struct {
	mu   sync.Mutex
	seen map[string]failures
	now  func() time.Time
}

type failures struct {
	count int
	until time.Time
}

func loginKey(r *http.Request, name string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return host + "\x00" + strings.ToLower(strings.TrimSpace(name))
}

func (l *limiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.seen[key]
	return f.count >= maxLoginFailures && l.now().Before(f.until)
}

func (l *limiter) failed(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, f := range l.seen {
		if now.After(f.until) {
			delete(l.seen, k)
		}
	}
	l.seen[key] = failures{count: l.seen[key].count + 1, until: now.Add(lockout)}
}

func (l *limiter) passed(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, key)
}
