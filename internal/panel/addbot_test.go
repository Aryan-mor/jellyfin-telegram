package panel

import (
	"context"
	"errors"
	"fmt"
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

func TestAddingABotThatIsNotAnAdmin(t *testing.T) {
	for name, tc := range map[string]struct {
		makeAdmin  bool
		promoteErr error
		stillBad   bool
		saved      bool
		promoted   int
	}{
		"asks first":                 {},
		"promotes, then saves":       {makeAdmin: true, saved: true, promoted: 1},
		"promotion fails":            {makeAdmin: true, promoteErr: errors.New("no rights"), promoted: 1},
		"still refused after adding": {makeAdmin: true, stillBad: true, promoted: 1},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".env")
			if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
				t.Fatal(err)
			}
			var promoted []string
			var result any
			var jobErr error
			var steps []string
			h := New(Options{
				Code: "secret", EnvPath: path,
				Verify: func(context.Context, int, string, int64, []string) (setup.Report, error) {
					bot := setup.BotReport{Name: "@new", OK: len(promoted) > 0 && !tc.stillBad}
					if !bot.OK {
						bot.Error, bot.NeedsAdmin = "is not an admin of the channel", true
					}
					return setup.Report{Channel: "Films", Bots: []setup.BotReport{bot}}, nil
				},
				MakeBotAdmin: func(_ context.Context, _ int64, username string) error {
					promoted = append(promoted, username)
					return tc.promoteErr
				},
				StartJob: func(_ string, work func(context.Context, Step) (any, error)) error {
					result, jobErr = work(context.Background(), func(text, _ string) { steps = append(steps, text) })
					return nil
				},
			})
			srv := httptest.NewServer(h)
			defer srv.Close()
			body := fmt.Sprintf(`{"add":"444:secret-dddd","make_admin":%t}`, tc.makeAdmin)
			res, err := http.Post(srv.URL+"/panel/bots?code=secret", "application/json", strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()

			saved, _ := os.ReadFile(path)
			if got := strings.Contains(string(saved), "444:secret-dddd"); got != tc.saved || (jobErr == nil) != tc.saved {
				t.Fatalf("saved %v, job error %v", got, jobErr)
			}
			if len(promoted) != tc.promoted || (tc.promoted > 0 && promoted[0] != "new") {
				t.Fatalf("promoted %v", promoted)
			}
			asked, _ := result.(map[string]any)
			if want := !tc.makeAdmin; (asked["needs_admin"] == "@new") != want {
				t.Fatalf("result %v", result)
			}
			if strings.Contains(fmt.Sprint(steps, result, jobErr), "secret-dddd") {
				t.Fatalf("the token leaked: %v %v %v", steps, result, jobErr)
			}
		})
	}
}
