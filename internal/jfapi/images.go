package jfapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Aryan-mor/kino/internal/media"
)

const (
	tmdbImages    = "https://image.tmdb.org/t/p"
	imageTimeout  = 20 * time.Second
	maxImageBytes = 20 << 20
	// imageAge lets clients keep a picture. Its tag is in the address, so a new one is a new address.
	imageAge = 30 * 24 * time.Hour
)

var (
	reImageName = regexp.MustCompile(`^/[A-Za-z0-9_-]+\.(?:jpg|jpeg|png|webp)$`)
	errNoImage  = errors.New("no such image")
)

// picture is where an image comes from. At most one field is set.
type picture struct {
	tmdb  string      // image path on TMDB
	thumb *media.File // the thumbnail Telegram made
	photo *media.File // a photo kept in the library folder
	sizes []int       // widths TMDB offers for this kind of picture, smallest first
}

var (
	posterSizes   = []int{154, 185, 342, 500, 780}
	backdropSizes = []int{300, 780, 1280}
	stillSizes    = []int{185, 300}
)

// tag changes when the picture does. Empty means there is none.
func (p picture) tag() string {
	switch {
	case p.tmdb != "":
		return strings.TrimSuffix(strings.TrimPrefix(p.tmdb, "/"), filepath.Ext(p.tmdb))
	case p.thumb != nil:
		return "t" + strconv.FormatInt(p.thumb.DocID, 10)
	case p.photo != nil:
		return "p" + strconv.FormatInt(p.photo.DocID, 10)
	}
	return ""
}

func (s *Server) thumbOf(n *node) picture {
	for _, leaf := range n.leaves() {
		for _, v := range leaf.Files {
			// Bots read thumbnails from the main channel only.
			if v.File.HasThumb && v.File.ChannelID == s.opts.ChannelID && s.opts.Thumbnail != nil {
				return picture{thumb: &v.File}
			}
		}
	}
	return picture{}
}

func (s *Server) primaryImage(n *node) picture {
	f := s.facts(n)
	switch {
	case n.Kind == kindFolder || n.Kind == kindPlaylist:
		return picture{}
	case n.Kind == kindPhoto:
		return picture{photo: &n.Files[0].File}
	case n.Art.Poster != "":
		return picture{tmdb: n.Art.Poster, sizes: posterSizes}
	case n.Kind == kindBoxSet && len(n.Children) > 0:
		return s.primaryImage(n.Children[0])
	case f.poster != "":
		return picture{tmdb: f.poster, sizes: posterSizes}
	case f.still != "":
		return picture{tmdb: f.still, sizes: stillSizes}
	case n.Kind == kindSeason:
		return s.primaryImage(n.Parent)
	}
	return s.thumbOf(n)
}

func (s *Server) backdropImage(n *node) picture {
	if backdrop := firstOf(n.Art.Backdrop, s.facts(n).backdrop); backdrop != "" {
		return picture{tmdb: backdrop, sizes: backdropSizes}
	}
	if n.Kind == kindBoxSet && len(n.Children) > 0 {
		return s.backdropImage(n.Children[0])
	}
	return picture{}
}

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	if f := s.facetAt(r); f != nil {
		if r.PathValue("imagetype") != "primary" {
			http.NotFound(w, r)
			return
		}
		s.serveImage(w, r, f.portrait)
		return
	}
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	var p picture
	if index := r.PathValue("imageindex"); index == "" || index == "0" {
		switch r.PathValue("imagetype") {
		case "primary":
			p = s.primaryImage(n)
		case "backdrop":
			p = s.backdropImage(n)
		case "thumb":
			if p = s.backdropImage(n); p.tag() == "" {
				p = s.primaryImage(n)
			}
		}
	}
	s.serveImage(w, r, p)
}

func (s *Server) serveImage(w http.ResponseWriter, r *http.Request, p picture) {
	file, err := s.imageFile(r.Context(), p, wantedWidth(queryOf(r)))
	if errors.Is(err, errNoImage) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		if r.Context().Err() == nil {
			s.log.Warn("cannot read an image", "err", err)
			http.Error(w, "cannot read the image", http.StatusBadGateway)
		}
		return
	}
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(imageAge.Seconds())))
	http.ServeFile(w, r, file)
}

func wantedWidth(q query) int {
	for _, name := range []string{"fillwidth", "maxwidth", "width"} {
		if n := q.number(name, 0); n > 0 {
			return n
		}
	}
	return 0
}

// sizeFor is the smallest size at least as wide as asked. Without a wish it is the largest.
func sizeFor(sizes []int, want int) int {
	for _, size := range sizes {
		if want > 0 && size >= want {
			return size
		}
	}
	return sizes[len(sizes)-1]
}

// imageFile returns the picture as a file on disk, fetching it the first time.
func (s *Server) imageFile(ctx context.Context, p picture, width int) (string, error) {
	switch {
	case p.photo != nil:
		rel := filepath.FromSlash(p.photo.RelPath)
		if s.opts.LibraryDir == "" || !filepath.IsLocal(rel) {
			return "", errNoImage
		}
		full := filepath.Join(s.opts.LibraryDir, rel)
		if _, err := os.Stat(full); err != nil {
			return "", errNoImage
		}
		return full, nil
	case p.thumb != nil:
		name := filepath.Join("telegram", strconv.FormatInt(p.thumb.DocID, 10)+".jpg")
		return s.cached(ctx, name, func(ctx context.Context) ([]byte, error) {
			return s.opts.Thumbnail(ctx, p.thumb.MessageID)
		})
	case p.tmdb != "":
		if !reImageName.MatchString(p.tmdb) {
			return "", errNoImage
		}
		size := "w" + itoa(sizeFor(p.sizes, width))
		return s.cached(ctx, filepath.Join("tmdb", size, p.tmdb[1:]), func(ctx context.Context) ([]byte, error) {
			return s.fetchImage(ctx, s.imageBase+"/"+size+p.tmdb)
		})
	}
	return "", errNoImage
}

// cached returns a file of the image folder, writing it with fetch when it is missing. Requests for
// the same picture share one fetch, which goes on when a client leaves.
func (s *Server) cached(ctx context.Context, name string, fetch func(context.Context) ([]byte, error)) (string, error) {
	full := filepath.Join(s.opts.ImageDir, name)
	if _, err := os.Stat(full); err == nil {
		return full, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	done := s.images.DoChan(name, func() (any, error) {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), imageTimeout)
		defer cancel()
		data, err := fetch(fctx)
		if err != nil {
			return nil, err
		}
		if len(data) == 0 {
			return nil, errNoImage
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			return nil, err
		}
		tmp := full + ".tmp"
		if err := os.WriteFile(tmp, data, 0o600); err != nil {
			return nil, err
		}
		return nil, os.Rename(tmp, full)
	})
	select {
	case res := <-done:
		return full, res.Err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *Server) fetchImage(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNoImage
	}
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "image/") {
		return nil, fmt.Errorf("the image server answered %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, maxImageBytes))
}
