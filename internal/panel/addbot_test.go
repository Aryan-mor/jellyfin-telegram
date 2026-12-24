package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/setup"
)

func TestAddingABotRunsAsAJobWithSteps(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var kind string
	var steps, added []string
	var jobErr error
	h := New(Options{
		Code: "secret", EnvPath: path,
		Verify: func(context.Context, int, string, int64, []string) (setup.Report, error) {
			return setup.Report{Channel: "Films", Bots: []setup.BotReport{{Name: "@new", OK: true}}}, nil
		},
		OnBotAdded: func(names []string) { added = names },
		StartJob: func(k string, work func(context.Context, Step) (any, error)) error {
			kind = k
			_, jobErr = work(context.Background(), func(text, _ string) { steps = append(steps, text) })
			return nil
		},
	})
	srv := httptest.NewServer(h)
	defer srv.Close()
	post := func(body string) int {
		res, err := http.Post(srv.URL+"/panel/bots?code=secret", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}

	if status := post(`{"add":"444:secret-dddd"}`); status != http.StatusOK || jobErr != nil {
		t.Fatalf("status %d, job %v", status, jobErr)
	}
	if kind != AddBotJob || len(added) != 1 || added[0] != "new" {
		t.Fatalf("kind %q, added %v", kind, added)
	}
	if all := strings.Join(steps, "\n"); !strings.Contains(all, "@new is an admin of Films") || strings.Contains(all, "secret-dddd") {
		t.Fatalf("steps = %q", all)
	}
	saved, _ := os.ReadFile(path)
	if !strings.Contains(string(saved), "444:secret-dddd") {
		t.Fatalf("file = %s", saved)
	}

	// A token that is listed already is refused before any job starts.
	kind = ""
	if status := post(`{"add":"444:secret-dddd"}`); status != http.StatusBadRequest || kind != "" {
		t.Fatalf("status %d, kind %q", status, kind)
	}
}
