// Package seerrapi is Kino's own request queue. It speaks the part of the Seerr API that media apps
// need to discover and to request titles, so Fladder and Streamyfin use the address of Kino as
// their Seerr address, with no Seerr behind it. The desktop app manages the same queue.
package seerrapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/Aryan-mor/kino/internal/jfapi"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

var (
	// ErrNoTMDB means there is no key, so titles cannot be looked up.
	ErrNoTMDB = errors.New("set TMDB_API_KEY to discover titles")

	errBadMedia   = errors.New("a request needs a media type, movie or tv, and a TMDB id")
	errBadSeasons = errors.New("the series has none of these seasons")
)

// Users signs people in. *jfapi.Server does, so the accounts are those of the media server.
type Users interface {
	SignIn(r *http.Request, name, password string, d jfapi.Device) (jfapi.User, string, error)
	StartCode(d jfapi.Device) (code, secret string, err error)
	CodeApproved(secret string) (bool, error)
	SignInWithCode(ctx context.Context, secret string) (jfapi.User, string, jfapi.Device, error)
}

// Library lists what is already there. *jfapi.Server does.
type Library interface {
	Titles(ctx context.Context) ([]jfapi.Title, error)
}

// Titles looks films and series up. *tmdb.Client does.
type Titles interface {
	Title(ctx context.Context, id int, series bool) (tmdb.Title, error)
	Season(ctx context.Context, series, number int) (tmdb.Season, error)
	Details(ctx context.Context, id int, series bool, language string) (tmdb.Details, error)
	DiscoverMovies(ctx context.Context, v tmdb.View) (tmdb.Page, error)
	DiscoverTV(ctx context.Context, v tmdb.View) (tmdb.Page, error)
	Trending(ctx context.Context, v tmdb.View) (tmdb.Page, error)
	Search(ctx context.Context, text string, v tmdb.View) (tmdb.Page, error)
}

// Options configures the service.
type Options struct {
	// Accounts is the user database of the media server. The requests live in the same file.
	Accounts *jfapi.Store
	Users    Users
	Library  Library
	// Titles is nil without a TMDB key. Requests then still work, by id.
	Titles Titles
	Log    *slog.Logger
}

// Service is the request queue.
type Service struct {
	o      Options
	store  *store
	fulfil func(context.Context, Request)
}

// New opens the queue in the database of the media server.
func New(ctx context.Context, o Options) (*Service, error) {
	st, err := openStore(ctx, o.Accounts.DB())
	if err != nil {
		return nil, err
	}
	return &Service{o: o, store: st}, nil
}

// OnRequest sets what looks for a title once somebody asks for it. It runs in the background and
// reports back with SetStatus. Without it a request waits as pending. Call it before serving.
func (s *Service) OnRequest(fulfil func(context.Context, Request)) { s.fulfil = fulfil }

// NewRequest is what a person asks for. Without Seasons and with AllSeasons a series is requested
// as a whole. Title, Year and PosterPath are only used when TMDB does not answer.
type NewRequest struct {
	Type       MediaType
	TMDB       int
	Title      string
	Year       int
	PosterPath string
	Seasons    []int
	AllSeasons bool
	// UserID is who asks. An administrator never waits for approval.
	UserID string
	Admin  bool
}

// Create adds a request, or adds to the one there is for the title, and starts looking for it.
func (s *Service) Create(ctx context.Context, n NewRequest) (Request, error) {
	if (n.Type != Movie && n.Type != TV) || n.TMDB <= 0 {
		return Request{}, errBadMedia
	}
	want := Request{
		Type: n.Type, TMDB: n.TMDB, Title: n.Title, Year: n.Year, PosterPath: n.PosterPath, RequestedBy: n.UserID,
	}
	if n.Type == TV && !n.AllSeasons {
		for _, number := range n.Seasons {
			if number < 0 {
				return Request{}, errBadSeasons
			}
			want.Seasons = append(want.Seasons, Season{Number: number})
		}
		if len(want.Seasons) == 0 {
			return Request{}, errBadSeasons
		}
		want.Seasons = mergeSeasons(want.Seasons, want.Seasons)
	}
	if err := s.lookUp(ctx, &want); err != nil {
		if errors.Is(err, tmdb.ErrNotFound) || errors.Is(err, errBadSeasons) {
			return Request{}, err
		}
		s.o.Log.Warn("a request is kept without its title", "tmdb", want.TMDB, "err", err)
	}
	titles, err := s.shelf(ctx)
	if err != nil {
		return Request{}, err
	}
	have := titles[want.key()]
	required, err := s.store.approvalRequired(ctx)
	if err != nil {
		return Request{}, err
	}
	saved, fresh, err := s.store.save(ctx, want, required && !n.Admin, func(seasons []Season) bool { return holds(have, seasons) })
	if err != nil {
		return Request{}, fmt.Errorf("keep the request: %w", err)
	}
	if fresh {
		s.start(ctx, saved)
	}
	return saved, nil
}

// start looks for a title. The search goes on after the answer is sent.
func (s *Service) start(ctx context.Context, r Request) {
	if s.fulfil != nil {
		go s.fulfil(context.WithoutCancel(ctx), r)
	}
}

// Decide approves or declines a request that waits for an administrator.
func (s *Service) Decide(ctx context.Context, id int64, approve bool) (Request, error) {
	r, changed, err := s.store.decide(ctx, id, approve)
	if err == nil && changed && r.Status == Pending {
		s.start(ctx, r)
	}
	return r, err
}

// lookUp names a request with what TMDB knows, and says how long its seasons are. Specials and
// seasons that have not been made yet are not part of a whole series.
func (s *Service) lookUp(ctx context.Context, r *Request) error {
	if s.o.Titles == nil {
		return nil
	}
	t, err := s.o.Titles.Title(ctx, r.TMDB, r.Type == TV)
	if err != nil {
		return err
	}
	r.Title, r.Year, r.PosterPath = t.Name, tmdb.Year(t.Date), t.Poster
	if r.Type != TV || len(t.Seasons) == 0 {
		return nil
	}
	whole := len(r.Seasons) == 0
	var seasons []Season
	for _, size := range t.Seasons {
		picked := slices.ContainsFunc(r.Seasons, func(p Season) bool { return p.Number == size.Number })
		if picked || (whole && size.Number > 0 && size.Episodes > 0) {
			seasons = append(seasons, Season{Number: size.Number, Episodes: size.Episodes})
		}
	}
	if len(seasons) == 0 && !whole {
		return errBadSeasons
	}
	r.Seasons = seasons
	return nil
}

// Requests lists every request, newest first.
func (s *Service) Requests(ctx context.Context) ([]Request, error) {
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	return s.store.list(ctx)
}

// Open lists the requests to search for, those that are not in the library yet, oldest first.
func (s *Service) Open(ctx context.Context) ([]Request, error) {
	all, err := s.Requests(ctx)
	if err != nil {
		return nil, err
	}
	open := slices.DeleteFunc(all, func(r Request) bool { return r.Status == Available || r.Approval != "" })
	slices.Reverse(open)
	return open, nil
}

// SetStatus records how far the search for a title is. A title that is in the library stays available.
func (s *Service) SetStatus(ctx context.Context, kind MediaType, id int, status Status, message string) error {
	return s.store.setStatus(ctx, mediaKey{kind, id}, status, message)
}

// Refresh names the requests TMDB could not name before, and marks those that reached the library.
func (s *Service) Refresh(ctx context.Context) error {
	open, err := s.Open(ctx)
	if err != nil || s.o.Titles == nil {
		return err
	}
	for _, r := range open {
		if r.Title != "" {
			continue
		}
		if err := s.lookUp(ctx, &r); errors.Is(err, tmdb.ErrNotFound) || errors.Is(err, errBadSeasons) {
			continue
		} else if err != nil {
			return err
		}
		if err := s.store.describe(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// sync marks the requests whose files are in the library now, however they got there.
func (s *Service) sync(ctx context.Context) error {
	requests, err := s.store.list(ctx)
	if err != nil {
		return err
	}
	titles, err := s.shelf(ctx)
	if err != nil {
		return err
	}
	for _, r := range requests {
		if r.Status == Available || !holds(titles[r.key()], r.Seasons) {
			continue
		}
		if err := s.store.setStatus(ctx, r.key(), Available, ""); err != nil {
			return err
		}
	}
	return nil
}
