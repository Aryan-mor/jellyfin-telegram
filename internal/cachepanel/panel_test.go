package cachepanel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/blockstore"
	"github.com/Aryan-mor/kino/internal/media"
)

type files []media.File

func (f files) All(context.Context) ([]media.File, error) { return f, nil }

func TestClearByTitleKindAndAll(t *testing.T) {
	store, err := blockstore.Open(t.TempDir(), 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	for doc := range int64(4) {
		if err := store.Put(doc+1, 0, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	p := &Panel{Store: store, EnvPath: filepath.Join(t.TempDir(), ".env"), Catalogs: []Catalog{files{
		{DocID: 1, RelPath: "Movies/Heat (1995)/Heat.strm"},
		{DocID: 2, RelPath: "Shows/Dark/Season 01/e1.strm"},
		{DocID: 3, RelPath: "Shows/Dark/Season 01/e2.strm"},
	}}}
	mux := http.NewServeMux()
	p.Mount(mux, "/panel", func(h http.HandlerFunc) http.HandlerFunc { return h })
	post := func(path, body string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", path, body, rec.Code, rec.Body)
		}
	}

	post("/panel/cache/clear", `{}`, http.StatusBadRequest)
	post("/panel/cache/clear", `{"id":"show:Dark"}`, http.StatusOK)
	if store.Has(2, 0) || store.Has(3, 0) || !store.Has(1, 0) || !store.Has(4, 0) {
		t.Fatal("clearing a show must delete its episodes only")
	}
	post("/panel/cache/clear", `{"kind":"movie"}`, http.StatusOK)
	if store.Has(1, 0) || !store.Has(4, 0) {
		t.Fatal("clearing movies must keep the rest")
	}
	post("/panel/cache/clear", `{"all":true}`, http.StatusOK)
	if store.Total() != 0 {
		t.Fatal("clearing all left blocks")
	}
	post("/panel/cache/settings", `{"max_gb":0,"expire_days":1}`, http.StatusBadRequest)
	post("/panel/cache/settings", `{"max_gb":2,"expire_days":7}`, http.StatusOK)
	if limit, idle := store.Limits(); limit != 2<<30 || idle.Hours() != 7*24 {
		t.Fatalf("limits = %d, %v", limit, idle)
	}
}
