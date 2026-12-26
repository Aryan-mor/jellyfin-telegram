package jfapi

import (
	"math/rand/v2"
	"net/http"
	"slices"
)

const (
	defaultCategories    = 5
	defaultCategoryItems = 8
	// How many films rows can start from. Each one is compared with the whole library.
	maxPlayedBaselines = 7
	maxLikedBaselines  = 10
)

// Reasons for a row, as Jellyfin names them.
const (
	similarToPlayed = "SimilarToRecentlyPlayed"
	similarToLiked  = "SimilarToLikedItem"
)

// recommendation is Jellyfin's RecommendationDto: films for one reason.
type recommendation struct {
	Items        []itemDTO `json:"Items"`
	Type         string    `json:"RecommendationType"`
	BaselineName string    `json:"BaselineItemName"`
	CategoryID   string    `json:"CategoryId"`
}

// baseline is a film a row starts from.
type baseline struct {
	film   *node
	reason string
}

// handleRecommendations lists films like the ones the viewer watched last or marked. It leaves out
// watched films, and shows no film twice.
func (s *Server) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.snapshot(w, r)
	if !ok {
		return
	}
	plays, err := s.store.PlayStates(r.Context(), viewer(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	q := queryOf(r)
	q["recursive"], q["includeitemtypes"] = []string{"true"}, []string{kindMovie}
	films := s.filter(q, candidates(q, snap, nil), plays)

	hidden, used := map[string]bool{}, map[string]bool{}
	for _, n := range films {
		if plays[n.ID].Played {
			hidden[s.titleKey(n)] = true
		}
	}
	categories, perRow := q.number("categorylimit", defaultCategories), q.number("itemlimit", defaultCategoryItems)
	rows := []recommendation{}
	for _, b := range baselines(films, plays) {
		if len(rows) >= categories {
			break
		}
		if used[s.titleKey(b.film)] {
			continue
		}
		used[s.titleKey(b.film)] = true
		nodes := slices.DeleteFunc(s.similar(b.film), func(n *node) bool { return hidden[s.titleKey(n)] })
		nodes = nodes[:min(perRow, len(nodes))]
		if len(nodes) == 0 {
			continue
		}
		for _, n := range nodes {
			hidden[s.titleKey(n)] = true
		}
		items, err := s.listed(r, nodes)
		if err != nil {
			s.fail(w, err)
			return
		}
		rows = append(rows, recommendation{Items: items, Type: b.reason, BaselineName: s.facts(b.film).name, CategoryID: b.film.ID})
	}
	writeJSON(w, rows)
}

// titleKey is the same for two copies of one film.
func (s *Server) titleKey(n *node) string {
	if id := s.details.tmdbID(n); id > 0 {
		return itoa(id)
	}
	return n.ID
}

// baselines takes the films watched last and the marked ones in turn. Marked films have no date, so
// they come in random order, or the same few would always be used.
func baselines(films []*node, plays map[string]PlayState) []baseline {
	var played, liked []*node
	for _, n := range films {
		if plays[n.ID].Played {
			played = append(played, n)
		}
		if plays[n.ID].Favorite {
			liked = append(liked, n)
		}
	}
	slices.SortStableFunc(played, func(a, b *node) int { return plays[b.ID].LastPlayed.Compare(plays[a.ID].LastPlayed) })
	rand.Shuffle(len(liked), func(i, j int) { liked[i], liked[j] = liked[j], liked[i] })
	played, liked = played[:min(maxPlayedBaselines, len(played))], liked[:min(maxLikedBaselines, len(liked))]

	var out []baseline
	for i := range max(len(played), len(liked)) {
		if i < len(played) {
			out = append(out, baseline{played[i], similarToPlayed})
		}
		if i < len(liked) {
			out = append(out, baseline{liked[i], similarToLiked})
		}
	}
	return out
}
