package jfapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// quickConnectTTL is how long a code works. Jellyfin gives the same ten minutes.
	quickConnectTTL = 10 * time.Minute
	// maxQuickConnects bounds the waiting codes, because anybody who reaches the port can ask for one.
	maxQuickConnects = 100
	codeDigits       = 6
)

var (
	// ErrNoCode means a Quick Connect code is wrong, was used, or is too old.
	ErrNoCode = errors.New("this code is not known, it may be too old")

	errTooManyCodes = errors.New("too many devices are waiting for a code")
)

// quickRequest is a device that waits to be signed in. UserID is empty until somebody approves it.
type quickRequest struct {
	Secret string
	Code   string
	Device Device
	Added  time.Time
	UserID string
}

// quickConnect holds the waiting devices. They are gone after a restart, and the device asks again.
type quickConnect struct {
	mu       sync.Mutex
	bySecret map[string]*quickRequest
	now      func() time.Time
}

func newQuickConnect() *quickConnect {
	return &quickConnect{bySecret: map[string]*quickRequest{}, now: time.Now}
}

// expire forgets old codes. The caller holds the lock.
func (q *quickConnect) expire() {
	for secret, r := range q.bySecret {
		if q.now().Sub(r.Added) >= quickConnectTTL {
			delete(q.bySecret, secret)
		}
	}
}

// waiting returns the device with this code that nobody approved yet. The caller holds the lock.
func (q *quickConnect) waiting(code string) *quickRequest {
	code = strings.Join(strings.Fields(code), "")
	for _, r := range q.bySecret {
		if r.Code == code && r.UserID == "" {
			return r
		}
	}
	return nil
}

func (q *quickConnect) start(d Device) (quickRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expire()
	// A device that asks again has thrown its earlier code away.
	for secret, r := range q.bySecret {
		if d.ID != "" && r.Device.ID == d.ID && r.UserID == "" {
			delete(q.bySecret, secret)
		}
	}
	if len(q.bySecret) >= maxQuickConnects {
		return quickRequest{}, errTooManyCodes
	}
	code := newCode()
	for q.waiting(code) != nil {
		code = newCode()
	}
	r := &quickRequest{Secret: randomHex(32), Code: code, Device: d, Added: q.now()}
	q.bySecret[r.Secret] = r
	return *r, nil
}

func (q *quickConnect) state(secret string) (quickRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expire()
	if r := q.bySecret[secret]; r != nil {
		return *r, nil
	}
	return quickRequest{}, ErrNoCode
}

func (q *quickConnect) find(code string) (Device, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expire()
	if r := q.waiting(code); r != nil {
		return r.Device, nil
	}
	return Device{}, ErrNoCode
}

func (q *quickConnect) approve(code, userID string) (Device, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expire()
	r := q.waiting(code)
	if r == nil {
		return Device{}, ErrNoCode
	}
	r.UserID = userID
	return r.Device, nil
}

// redeem ends an approved request. It works once: a second token for the device would end the first.
func (q *quickConnect) redeem(secret string) (quickRequest, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.expire()
	r := q.bySecret[secret]
	if r == nil || r.UserID == "" {
		return quickRequest{}, ErrNoCode
	}
	delete(q.bySecret, secret)
	return *r, nil
}

func newCode() string {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(codeDigits), nil)
	// crypto/rand never returns an error.
	n, _ := rand.Int(rand.Reader, limit)
	return fmt.Sprintf("%0*d", codeDigits, n)
}

// WaitingDevice names the device that shows this code, so a person can check it before approving.
func (s *Server) WaitingDevice(code string) (Device, error) { return s.quick.find(code) }

// ApproveCode signs the device that shows this code in as a user.
func (s *Server) ApproveCode(ctx context.Context, code, userID string) (Device, error) {
	user, err := s.store.User(ctx, userID)
	if err != nil {
		return Device{}, err
	}
	device, err := s.quick.approve(code, user.ID)
	if err != nil {
		return Device{}, err
	}
	s.log.Info("a device was approved with a code", "user", user.Name, "client", device.Client, "device", device.Name)
	return device, nil
}

// StartCode begins a Quick Connect for a device. The code is approved by somebody who is signed in,
// and the secret then signs the device in.
func (s *Server) StartCode(d Device) (code, secret string, err error) {
	request, err := s.quick.start(d)
	return request.Code, request.Secret, err
}

// CodeApproved tells whether somebody approved the code of this secret.
func (s *Server) CodeApproved(secret string) (bool, error) {
	request, err := s.quick.state(secret)
	return request.UserID != "", err
}

// SignInWithCode gives an approved device its token. A secret works once.
func (s *Server) SignInWithCode(ctx context.Context, secret string) (User, string, Device, error) {
	request, err := s.quick.redeem(secret)
	if err != nil {
		return User{}, "", Device{}, err
	}
	user, err := s.store.User(ctx, request.UserID)
	if err != nil {
		return User{}, "", Device{}, err
	}
	token, err := s.signInDevice(ctx, user, request.Device)
	return user, token, request.Device, err
}

// quickConnectDTO is Jellyfin's QuickConnectResult.
type quickConnectDTO struct {
	Authenticated bool   `json:"Authenticated"`
	Secret        string `json:"Secret"`
	Code          string `json:"Code"`
	DeviceID      string `json:"DeviceId"`
	DeviceName    string `json:"DeviceName"`
	AppName       string `json:"AppName"`
	AppVersion    string `json:"AppVersion"`
	DateAdded     string `json:"DateAdded"`
}

func (r quickRequest) dto() quickConnectDTO {
	return quickConnectDTO{
		Authenticated: r.UserID != "", Secret: r.Secret, Code: r.Code, DeviceID: r.Device.ID, DeviceName: r.Device.Name,
		AppName: r.Device.Client, AppVersion: r.Device.Version, DateAdded: jsonTime(r.Added),
	}
}

func (s *Server) handleQuickStart(w http.ResponseWriter, r *http.Request) {
	device := deviceOf(r)
	if device.ID == "" || device.Name == "" || device.Client == "" {
		http.Error(w, "the app did not name its device", http.StatusBadRequest)
		return
	}
	request, err := s.quick.start(device)
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	writeJSON(w, request.dto())
}

func (s *Server) handleQuickState(w http.ResponseWriter, r *http.Request) {
	request, err := s.quick.state(queryOf(r).get("secret"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, request.dto())
}

// handleQuickApprove lets an app that is signed in approve another device.
func (s *Server) handleQuickApprove(w http.ResponseWriter, r *http.Request) {
	_, err := s.ApproveCode(r.Context(), queryOf(r).get("code"), viewer(r))
	switch {
	case errors.Is(err, ErrNoCode), errors.Is(err, ErrNoUser):
		http.Error(w, err.Error(), http.StatusNotFound)
	case err != nil:
		s.fail(w, err)
	default:
		writeJSON(w, true)
	}
}

func (s *Server) handleQuickLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Secret string `json:"Secret"`
	}
	if err := readBody(r, &body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	user, token, device, err := s.SignInWithCode(r.Context(), body.Secret)
	switch {
	case errors.Is(err, ErrNoCode), errors.Is(err, ErrNoUser):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case err != nil:
		s.fail(w, err)
	default:
		s.writeLogin(w, user, token, device)
	}
}
