package indexer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAFileSentByHandPassesEveryFilter(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	env := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(env, []byte("INDEX_QUALITIES=1080\nAUTO_FILTER_EXCLUDE_COUNTRIES=IN\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.idx.SetSettings(env)
	r.idx.SetCountryFilter(func(context.Context, int, bool) ([]string, error) { return []string{"IN"}, nil }, env)
	r.src.video(1, "Heat.1995.480p.mkv", "tmdb 949")
	r.src.video(2, "Heat.1995.480p.mkv", "tmdb 949")
	if _, err := r.idx.Add(ctx, *r.src.msgs[2].File); err == nil {
		t.Error("an unwanted file was taken")
	}
	if err := r.cat.KeepDoc(ctx, 100); err != nil {
		t.Fatal(err)
	}
	got, err := r.idx.Add(ctx, *r.src.msgs[1].File)
	if err != nil {
		t.Fatal(err)
	}
	// A whole sync applies both filters to what is already there.
	for range 2 {
		if _, err := r.idx.Sync(ctx, FullWindow); err != nil {
			t.Fatal(err)
		}
	}
	all, err := r.cat.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].MessageID != 1 || !all[0].Kept || !r.exists(got.RelPath) {
		t.Fatalf("library holds %+v", all)
	}
}

func TestAddMovesAFileToItsNewTitle(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.src.video(1, "a.mkv", "Heat (1995)\nhttps://www.themoviedb.org/movie/949")
	old, err := r.idx.Add(ctx, *r.src.msgs[1].File)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.cat.MarkProbed(ctx, 1, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := r.cat.SetSubtitleOutcome(ctx, 1, "found"); err != nil {
		t.Fatal(err)
	}
	r.src.video(1, "a.mkv", "The Matrix (1999)\nhttps://www.themoviedb.org/movie/603")
	next, err := r.idx.Add(ctx, *r.src.msgs[1].File)
	if err != nil {
		t.Fatal(err)
	}
	if r.exists(old.RelPath) || !r.exists(next.RelPath) {
		t.Errorf("old %q still there or new %q missing", old.RelPath, next.RelPath)
	}
	f, err := r.cat.Get(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !f.ProbedAt.IsZero() || f.SubtitleOutcome != "" {
		t.Errorf("what was learned about the old title stayed: %+v", f)
	}
}
