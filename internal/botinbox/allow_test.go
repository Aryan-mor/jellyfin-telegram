package botinbox

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSenders(t *testing.T) {
	got, err := CleanSenders([]string{" @Sam_One ", "sam_one", "12345", "", "12345"})
	if err != nil || got.Env() != "@sam_one,12345" {
		t.Fatalf("cleaned to %q, %v", got.Env(), err)
	}
	for _, bad := range []string{"a b", "-5", "0", "x,y", "line\nbreak", "@ab"} {
		if _, err := CleanSenders([]string{bad}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if !got.Allows(1, "SAM_ONE") || !got.Allows(12345, "") || got.Allows(1, "") || got.Allows(1, "other") {
		t.Error("the wrong people are allowed")
	}
	env := filepath.Join(t.TempDir(), ".env")
	if LoadSenders(env).Allows(12345, "") {
		t.Error("a missing file allows somebody")
	}
	if err := os.WriteFile(env, []byte("BOT_ALLOW=12345,not ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := LoadSenders(env); len(s) != 1 || !s.Allows(12345, "") {
		t.Errorf("loaded %v", s)
	}
}
