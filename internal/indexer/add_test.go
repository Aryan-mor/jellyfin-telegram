package indexer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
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

func TestTheCountryRuleSparesWhatWasAskedForAndWhatIsThere(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	env := filepath.Join(t.TempDir(), ".env")
	filter := func(line string) {
		t.Helper()
		if err := os.WriteFile(env, []byte(line+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	filter("")
	r.idx.KeepListed = true
	r.idx.SetCountryFilter(func(_ context.Context, id int, _ bool) ([]string, error) {
		if id == 4 {
			return nil, errors.New("TMDB could not be reached")
		}
		return []string{"IN"}, nil
	}, env)
	r.idx.SetRequested(func(_ context.Context, id int, _ bool) (bool, error) { return id == 3, nil })
	r.src.video(1, "One.2001.mkv", "tmdb 1")
	if _, err := r.idx.Sync(ctx, FullWindow); err != nil {
		t.Fatal(err)
	}
	filter("AUTO_FILTER_EXCLUDE_COUNTRIES=IN")
	r.src.video(2, "Two.2002.mkv", "tmdb 2")
	r.src.video(3, "Three.2003.mkv", "tmdb 3")
	r.src.video(4, "Four.2004.mkv", "tmdb 4")
	if _, err := r.idx.Sync(ctx, FullWindow); err != nil {
		t.Fatal(err)
	}
	all, err := r.cat.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, f := range all {
		ids = append(ids, f.MessageID)
	}
	if !slices.Equal(ids, []int{1, 3, 4}) {
		t.Errorf("library holds %v", ids)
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

// Without an external Jellyfin nothing reads .strm files. The folder of a film still holds what
// Identify wrote about it, so it has to stay as long as one version of the film does.
func TestALibraryWithoutStrmFilesKeepsTheFoldersInUse(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.idx.lib.WithoutStrm(func(dir, except string) (bool, error) { return r.cat.FolderUsed(ctx, dir, except) })
	r.idx.SetIdentifier(fakeIdent{"Family Trip": 77})
	r.src.video(1, "Family.Trip.720p.mkv", "")
	r.src.video(2, "Family.Trip.1080p.mkv", "")
	r.src.video(3, "Lost.S01E02.mkv", "")
	if _, err := r.idx.Sync(ctx, FullWindow); err != nil {
		t.Fatal(err)
	}
	if err := r.idx.Rewrite(ctx); err != nil {
		t.Fatal(err)
	}
	all, err := r.cat.All(ctx)
	if err != nil || len(all) != 3 {
		t.Fatalf("library holds %+v, %v", all, err)
	}
	for _, f := range all {
		if r.exists(f.RelPath) {
			t.Errorf("%s was written", f.RelPath)
		}
	}
	const nfo = "Movies/Family Trip/movie.nfo"
	if err := r.idx.remove(ctx, all[0]); err != nil {
		t.Fatal(err)
	}
	if !r.exists(nfo) {
		t.Fatal("the other version lost its TMDB id")
	}
	// The film gets a year, which moves it to another folder.
	r.src.video(2, "Family.Trip.1999.1080p.mkv", "")
	if _, err := r.idx.Add(ctx, *r.src.msgs[2].File); err != nil {
		t.Fatal(err)
	}
	if r.exists(nfo) {
		t.Error("the folder of a title without files stayed")
	}
}
