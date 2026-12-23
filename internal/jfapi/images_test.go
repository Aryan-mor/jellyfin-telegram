package jfapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// imageSource stands in for TMDB's image server and remembers what was asked.
type imageSource struct {
	mu    sync.Mutex
	asked []string
}

func (s *imageSource) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.asked = append(s.asked, r.URL.Path)
	s.mu.Unlock()
	if r.URL.Path == "/w1280/back.jpg" {
		http.Error(w, "broken", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write([]byte("\xff\xd8\xff" + r.URL.Path))
}

func TestImagesAreProxiedOnceAndThenReadFromDisk(t *testing.T) {
	r := newRig(t)
	source := &imageSource{}
	web := httptest.NewServer(source)
	defer web.Close()
	r.server.imageBase = web.URL

	base := "/Items/" + r.id(matrixHD) + "/Images/"
	for range 2 {
		// Pictures are loaded without a token.
		res := r.send(http.MethodGet, base+"Primary?fillWidth=300&tag=poster", "", nil)
		if res.StatusCode != http.StatusOK || !strings.HasSuffix(string(res.body), "/w342/poster.jpg") {
			t.Fatalf("answered %d %q", res.StatusCode, res.body)
		}
		if res.Header.Get("Content-Type") != "image/jpeg" || !strings.Contains(res.Header.Get("Cache-Control"), "max-age") {
			t.Errorf("headers = %v", res.Header)
		}
	}
	r.do(http.StatusOK, http.MethodGet, base+"Backdrop/0?maxWidth=700", "")
	r.do(http.StatusBadGateway, http.MethodGet, base+"Backdrop", "")
	r.do(http.StatusNotFound, http.MethodGet, base+"Backdrop/1", "")
	r.do(http.StatusNotFound, http.MethodGet, base+"Logo", "")
	r.do(http.StatusOK, http.MethodGet, "/Items/"+r.id(showS1E1)+"/Images/Primary", "")
	// A season TMDB has no poster for shows the poster of the series.
	r.do(http.StatusOK, http.MethodGet, "/Items/"+r.node(showS2E1).Parent.ID+"/Images/Primary", "")

	want := []string{"/w342/poster.jpg", "/w780/back.jpg", "/w1280/back.jpg", "/w300/still.jpg", "/w780/show.jpg"}
	if !slices.Equal(source.asked, want) {
		t.Errorf("TMDB was asked for %v, want %v", source.asked, want)
	}
}

func TestLocalPictures(t *testing.T) {
	r := newRig(t)
	res := r.do(http.StatusOK, http.MethodGet, "/Items/"+r.id(arrival)+"/Images/Primary", "")
	if !strings.HasSuffix(string(res.body), "thumbnail") {
		t.Errorf("a film without a poster shows %q", res.body)
	}
	photo := "/Items/" + r.id(homePhoto) + "/Images/Primary"
	r.do(http.StatusNotFound, http.MethodGet, photo, "")
	home := filepath.Join(r.dir, "library", "Home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Beach tg9.jpg"), []byte("\xff\xd8\xffbeach"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := r.do(http.StatusOK, http.MethodGet, photo, ""); !strings.HasSuffix(string(res.body), "beach") {
		t.Errorf("photo = %q", res.body)
	}
}

func TestImageNamesCannotLeaveTheFolder(t *testing.T) {
	s := newRig(t).server
	for _, name := range []string{"/../kino.db", "/a/b.jpg", "http://x/y.jpg", "/x.svg", `/..\x.jpg`} {
		if _, err := s.imageFile(t.Context(), picture{tmdb: name, sizes: posterSizes}, 0); !errors.Is(err, errNoImage) {
			t.Errorf("%q gave %v", name, err)
		}
	}
}
