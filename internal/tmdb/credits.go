package tmdb

import (
	"cmp"
	"slices"
)

// maxCast is how many actors of a title are kept. The rest are extras nobody looks for.
const maxCast = 20

// Jobs of a Credit.
const (
	JobActor    = "Actor"
	JobDirector = "Director"
	JobWriter   = "Writer"
)

// Credit is one person's part in a title.
type Credit struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Job  string `json:"job"`
	// Role is the character an actor plays, or what a writer did, such as Screenplay.
	Role    string `json:"role,omitempty"`
	Profile string `json:"profile,omitempty"` // image path of a portrait
}

// Collection is the series of films a film belongs to.
type Collection struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Poster   string `json:"poster_path,omitempty"`
	Backdrop string `json:"backdrop_path,omitempty"`
}

// Credits is everybody who worked on a title.
type Credits struct {
	Cast []Person `json:"cast"`
	Crew []Person `json:"crew"`
}

// leading picks the leading actors, then the directors and writers. Someone listed twice for the same
// job, such as for story and screenplay, is kept once.
func (c Credits) leading() []Credit {
	var out []Credit
	add := func(p Person, job, role string) {
		known := slices.ContainsFunc(out, func(have Credit) bool { return have.ID == p.ID && have.Job == job })
		if p.ID > 0 && p.Name != "" && !known {
			out = append(out, Credit{ID: p.ID, Name: p.Name, Job: job, Role: role, Profile: p.Profile})
		}
	}
	cast := slices.SortedStableFunc(slices.Values(c.Cast), func(a, b Person) int { return cmp.Compare(a.Order, b.Order) })
	for _, p := range cast[:min(maxCast, len(cast))] {
		add(p, JobActor, p.Character)
	}
	for _, p := range c.Crew {
		if p.Job == "Director" {
			add(p, JobDirector, p.Job)
		}
	}
	for _, p := range c.Crew {
		if p.Department == "Writing" {
			add(p, JobWriter, p.Job)
		}
	}
	return out
}
