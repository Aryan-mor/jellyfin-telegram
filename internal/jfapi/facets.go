package jfapi

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/Aryan-mor/kino/internal/tmdb"
)

// Kinds of facets, as Jellyfin names them.
const (
	facetGenre  = "Genre"
	facetPerson = "Person"
	facetStudio = "Studio"
)

// facet is a genre, a person or a studio, with the films and series it belongs to.
type facet struct {
	ID, Kind, Name string
	portrait       picture
	titles         []*node
}

// facetIndex is what one reading of the library and of its title details holds.
type facetIndex struct {
	snap     *snapshot
	revision int
	byID     map[string]*facet
	kinds    map[string][]*facet // by kind, in the order of their names
}

// facetCache keeps the last index, because reading every title again takes a while.
type facetCache struct {
	mu   sync.Mutex
	last *facetIndex
}

// facetID is made from the name of a genre or studio in any case, or from the TMDB id of a person.
func (s *Server) facetID(kind, key string) string { return s.lib.id(strings.ToLower(kind + ":" + key)) }

// facets returns the index of snap. A title whose details changed since makes a new one.
func (s *Server) facets(snap *snapshot) *facetIndex {
	s.index.mu.Lock()
	defer s.index.mu.Unlock()
	revision := s.details.revision()
	if last := s.index.last; last != nil && last.snap == snap && last.revision == revision {
		return last
	}
	index := &facetIndex{snap: snap, revision: revision, byID: map[string]*facet{}, kinds: map[string][]*facet{}}
	type source struct{ kind, key string }
	known := map[source]*facet{}
	add := func(n *node, kind, key, name string, portrait picture) {
		from := source{kind, strings.ToLower(key)}
		f := known[from]
		if f == nil {
			f = &facet{ID: s.facetID(kind, key), Kind: kind, Name: name}
			known[from], index.byID[f.ID] = f, f
			index.kinds[kind] = append(index.kinds[kind], f)
		}
		if f.portrait.tag() == "" {
			f.portrait = portrait
		}
		f.titles = append(f.titles, n)
	}
	for _, n := range snap.all() {
		title := s.details.get(n).Title
		if title == nil {
			continue
		}
		for _, name := range title.Genres {
			add(n, facetGenre, name, name, picture{})
		}
		for _, name := range title.Studios {
			add(n, facetStudio, name, name, picture{})
		}
		for _, p := range title.People {
			add(n, facetPerson, itoa(p.ID), p.Name, portraitOf(p))
		}
	}
	for _, all := range index.kinds {
		slices.SortStableFunc(all, func(a, b *facet) int {
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	}
	s.index.last = index
	return index
}

// facetAt finds the facet an address names by its id. It is nil for an item of the library.
func (s *Server) facetAt(r *http.Request) *facet {
	snap, err := s.lib.snapshot(r.Context())
	id := normalID(r.PathValue("itemid"))
	if err != nil || snap.byID[id] != nil {
		return nil
	}
	return s.facets(snap).byID[id]
}

// withFacets keeps the films and series that have one of the genres, one of the people and one of the
// studios the query names.
func (s *Server) withFacets(q query, snap *snapshot, nodes []*node) []*node {
	studios := q.list("studioids")
	// Names are split at pipes only, because "Tiger, Inc." is one studio.
	for _, v := range q["studios"] {
		for name := range strings.SplitSeq(v, "|") {
			if name = strings.TrimSpace(name); name != "" {
				studios = append(studios, s.facetID(facetStudio, name))
			}
		}
	}
	for _, ids := range [][]string{q.list("genreids"), q.list("personids"), studios} {
		if len(ids) == 0 {
			continue
		}
		wanted := map[*node]bool{}
		for _, id := range ids {
			if f := s.facets(snap).byID[normalID(id)]; f != nil {
				for _, n := range f.titles {
					wanted[n] = true
				}
			}
		}
		nodes = slices.DeleteFunc(nodes, func(n *node) bool { return !wanted[n] })
	}
	return nodes
}

// handleFacets lists the genres, people or studios of the library, or of the part the query names.
func (s *Server) handleFacets(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap, ok := s.snapshot(w, r)
		if !ok {
			return
		}
		q := queryOf(r)
		found := s.facetsFor(q, snap, kind)
		part, start := page(q, found)
		items := make([]itemDTO, 0, len(part))
		for _, f := range part {
			items = append(items, s.facetItem(f))
		}
		writeJSON(w, queryResult[itemDTO]{Items: items, TotalRecordCount: len(found), StartIndex: start})
	}
}

func (s *Server) facetsFor(q query, snap *snapshot, kind string) []*facet {
	// Nobody can mark a genre, a person or a studio yet.
	if favorite, _ := q.flag("isfavorite"); favorite || q.set("filters")["isfavorite"] {
		return nil
	}
	include, exclude := q.set("includeitemtypes"), q.set("excludeitemtypes")
	search := strings.ToLower(strings.TrimSpace(q.get("searchterm")))
	prefix := strings.ToLower(q.get("namestartswith"))
	parent := normalID(q.get("parentid"))
	fits := func(n *node) bool {
		title := strings.ToLower(n.Kind)
		return (len(include) == 0 || include[title]) && !exclude[title] &&
			(parent == "" || n.ID == parent || n.Parent.ID == parent)
	}
	var out []*facet
	for _, f := range s.facets(snap).kinds[kind] {
		name := strings.ToLower(f.Name)
		if strings.Contains(name, search) && strings.HasPrefix(name, prefix) && slices.ContainsFunc(f.titles, fits) {
			out = append(out, f)
		}
	}
	return out
}

// handleFacet answers a genre, a person or a studio by its name, which ServeHTTP made lower case.
func (s *Server) handleFacet(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap, ok := s.snapshot(w, r)
		if !ok {
			return
		}
		for _, f := range s.facets(snap).kinds[kind] {
			if strings.ToLower(f.Name) == r.PathValue("name") {
				writeJSON(w, s.facetItem(f))
				return
			}
		}
		http.NotFound(w, r)
	}
}

func portraitOf(c tmdb.Credit) picture {
	if c.Profile == "" {
		return picture{}
	}
	return picture{tmdb: c.Profile, sizes: posterSizes}
}

func (s *Server) facetItem(f *facet) itemDTO {
	d := itemDTO{
		Name: f.Name, ServerID: s.id, ID: f.ID, Etag: f.ID, SortName: strings.ToLower(f.Name), Type: f.Kind,
		PlayAccess: "Full", Taglines: []string{}, Genres: []string{}, GenreItems: []nameID{}, ProviderIDs: map[string]string{},
		People: []personDTO{}, Studios: []nameID{}, Tags: []string{}, UserData: userData{Key: f.ID, ItemID: f.ID},
		ImageTags: map[string]string{}, BackdropTags: []string{}, LocationType: "FileSystem", MediaType: "Unknown", DisplayPrefsID: f.ID,
	}
	if tag := f.portrait.tag(); tag != "" {
		d.ImageTags["Primary"], d.AspectRatio = tag, posterRatio
	}
	return d
}
