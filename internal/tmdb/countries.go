package tmdb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Origin is the part of TMDB's answer about a film or series that names its countries.
type Origin struct {
	OriginCountry       []string `json:"origin_country"`
	ProductionCountries []struct {
		Code string `json:"iso_3166_1"`
	} `json:"production_countries"`
}

// Codes returns the ISO 3166-1 codes of the origin countries, then of the production countries. It is
// nil when TMDB names none.
func (o Origin) Codes() []string {
	named := slices.Clone(o.OriginCountry)
	for _, c := range o.ProductionCountries {
		named = append(named, c.Code)
	}
	var out []string
	for _, code := range named {
		if code = strings.ToUpper(strings.TrimSpace(code)); code != "" && !slices.Contains(out, code) {
			out = append(out, code)
		}
	}
	return out
}

// Places tells which countries titles come from. It asks TMDB once for each title.
type Places struct {
	Client *Client

	mu    sync.Mutex
	known map[string][]string
}

// Codes returns the countries of a film or series. An empty list means TMDB names none. A failed
// lookup is an error and is not remembered.
func (p *Places) Codes(ctx context.Context, id int, series bool) ([]string, error) {
	path := fmt.Sprintf("/%s/%d", kind(series), id)
	p.mu.Lock()
	codes, ok := p.known[path]
	p.mu.Unlock()
	if ok {
		return codes, nil
	}
	var origin Origin
	if err := p.Client.get(ctx, path, nil, &origin); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	codes = origin.Codes()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.known == nil {
		p.known = map[string][]string{}
	}
	p.known[path] = codes
	return codes, nil
}
