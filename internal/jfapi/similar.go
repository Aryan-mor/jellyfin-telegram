package jfapi

import (
	"cmp"
	"net/http"
	"slices"
)

const defaultSimilar = 12

// handleSimilar lists the films or series of the library that share genres with this one, for the
// "More Like This" row. Titles without details yet have no genres and are left out.
func (s *Server) handleSimilar(w http.ResponseWriter, r *http.Request) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	if series := n.series(); series != nil {
		n = series
	}
	nodes := s.similar(n)
	// writePage applies the client's own page, so only a request without a limit is cut here.
	if queryOf(r).get("limit") == "" {
		nodes = nodes[:min(defaultSimilar, len(nodes))]
	}
	s.writePage(w, r, nodes)
}

// similar puts the title with the most shared genres first, and the better rated of equals. The
// library can hold a title twice, so a TMDB id is listed once and never for itself.
func (s *Server) similar(n *node) []*node {
	own := s.facts(n)
	mine := map[string]bool{}
	for _, g := range own.genres {
		mine[g] = true
	}
	type match struct {
		node   *node
		shared int
		rating float64
	}
	var found []match
	listed := map[int]bool{own.tmdb: true}
	for _, other := range n.view().Children {
		if other == n || other.Kind != n.Kind {
			continue
		}
		f := s.facts(other)
		if f.tmdb != 0 && listed[f.tmdb] {
			continue
		}
		m := match{node: other, rating: f.rating}
		for _, g := range f.genres {
			if mine[g] {
				m.shared++
			}
		}
		if m.shared > 0 {
			found = append(found, m)
			listed[f.tmdb] = true
		}
	}
	slices.SortStableFunc(found, func(a, b match) int {
		return cmp.Or(cmp.Compare(b.shared, a.shared), cmp.Compare(b.rating, a.rating))
	})
	out := make([]*node, len(found))
	for i, m := range found {
		out[i] = m.node
	}
	return out
}
