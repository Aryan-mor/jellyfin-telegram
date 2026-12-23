package seerrapi

import (
	"context"
	"slices"

	"github.com/Aryan-mor/kino/internal/jfapi"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

// known is what Kino knows about titles: the library and the requests, read once for an answer.
type known struct {
	shelf    shelf
	requests map[mediaKey]*Request
	people   map[string]*userDTO
}

func (s *Service) known(ctx context.Context) (*known, error) {
	requests, err := s.Requests(ctx)
	if err != nil {
		return nil, err
	}
	titles, err := s.shelf(ctx)
	if err != nil {
		return nil, err
	}
	users, err := s.o.Accounts.Users(ctx)
	if err != nil {
		return nil, err
	}
	k := &known{shelf: titles, requests: map[mediaKey]*Request{}, people: map[string]*userDTO{}}
	for i, r := range requests {
		k.requests[r.key()] = &requests[i]
	}
	for _, u := range users {
		dto, err := s.userDTO(ctx, u, requests)
		if err != nil {
			return nil, err
		}
		k.people[u.ID] = &dto
	}
	return k, nil
}

// resize sets how long the seasons of a series are.
func (k *known) resize(id int, sizes []tmdb.SeasonInfo) {
	key := mediaKey{TV, id}
	have := k.shelf[key]
	if have == nil {
		return
	}
	t := *have
	t.Seasons = slices.Clone(have.Seasons)
	for _, size := range sizes {
		i := slices.IndexFunc(t.Seasons, func(c jfapi.SeasonCount) bool { return c.Number == size.Number })
		if i < 0 {
			t.Seasons = append(t.Seasons, jfapi.SeasonCount{Number: size.Number, Total: size.Episodes})
			continue
		}
		t.Seasons[i].Total = size.Episodes
	}
	k.shelf[key] = &t
}

type mediaSeasonDTO struct {
	ID           int         `json:"id"`
	SeasonNumber int         `json:"seasonNumber"`
	Status       mediaStatus `json:"status"`
	Status4K     mediaStatus `json:"status4k"`
}

// mediaDTO is Seerr's Media.
type mediaDTO struct {
	ID              int              `json:"id"`
	MediaType       MediaType        `json:"mediaType"`
	TMDB            int              `json:"tmdbId"`
	Status          mediaStatus      `json:"status"`
	Status4K        mediaStatus      `json:"status4k"`
	JellyfinMediaID string           `json:"jellyfinMediaId,omitempty"`
	CreatedAt       string           `json:"createdAt"`
	UpdatedAt       string           `json:"updatedAt"`
	MediaAddedAt    string           `json:"mediaAddedAt,omitempty"`
	Seasons         []mediaSeasonDTO `json:"seasons"`
	Requests        []requestDTO     `json:"requests,omitempty"`
	DownloadStatus  []struct{}       `json:"downloadStatus"`
}

// media is the badge of a title with its request. It is nil when nobody asked for the title and the
// library does not have it.
func (k *known) media(key mediaKey) *mediaDTO {
	m := k.plainMedia(key)
	if r := k.requests[key]; r != nil {
		m.Requests = []requestDTO{k.request(r)}
	}
	return m
}

// plainMedia leaves the request out, for use inside of it.
func (k *known) plainMedia(key mediaKey) *mediaDTO {
	title, request := k.shelf[key], k.requests[key]
	if title == nil && request == nil {
		return nil
	}
	m := &mediaDTO{
		// Seerr numbers its media. The TMDB id serves as well, because apps only hand it back.
		ID: key.tmdb, MediaType: key.kind, TMDB: key.tmdb, Status: badge(title, request), Status4K: statusUnknown,
		Seasons: []mediaSeasonDTO{}, DownloadStatus: []struct{}{},
	}
	if title != nil {
		m.JellyfinMediaID, m.MediaAddedAt = title.ID, stamp(title.Added)
		m.CreatedAt, m.UpdatedAt = m.MediaAddedAt, m.MediaAddedAt
	}
	if request != nil {
		m.CreatedAt, m.UpdatedAt = stamp(request.Created), stamp(request.Updated)
	}
	if key.kind == TV {
		m.Seasons = seasonBadges(title, request)
	}
	return m
}

// seasonBadges lists the seasons that are there or were asked for.
func seasonBadges(title *jfapi.Title, request *Request) []mediaSeasonDTO {
	status := seasonsHeld(title)
	for _, number := range askedSeasons(title, request) {
		status[number] = max(status[number], request.Status.media())
	}
	out := []mediaSeasonDTO{}
	for number, badge := range status {
		if badge > statusUnknown {
			out = append(out, mediaSeasonDTO{ID: number, SeasonNumber: number, Status: badge, Status4K: statusUnknown})
		}
	}
	slices.SortFunc(out, func(a, b mediaSeasonDTO) int { return a.SeasonNumber - b.SeasonNumber })
	return out
}

// askedSeasons are the numbers a request covers. One for the whole series covers those known.
func askedSeasons(title *jfapi.Title, request *Request) []int {
	if request == nil {
		return nil
	}
	var out []int
	for _, s := range request.Seasons {
		out = append(out, s.Number)
	}
	if len(out) > 0 || title == nil {
		return out
	}
	for _, s := range title.Seasons {
		if s.Number > 0 {
			out = append(out, s.Number)
		}
	}
	return out
}
