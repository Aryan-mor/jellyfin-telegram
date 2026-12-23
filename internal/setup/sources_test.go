package setup

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"

	"github.com/Aryan-mor/kino/internal/indexqual"
)

func TestSaveWritesIndexQualityAndOnboarding(t *testing.T) {
	w, srv, env := rig(t, nil)
	w.DataDir = filepath.Join(filepath.Dir(env), "data")
	v := good
	v.DirectEnabled = true
	v.DirectAutoAdd = true
	v.DirectChannels = []string{" @films ", "https://t.me/more"}
	v.NewsEnabled = true
	v.NewsAutoAdd = false
	v.NewsChannels = []string{"@news"}
	v.IndexQualities = []string{"1080", "4k"}
	v.IndexSkipCam = true
	res := post(t, srv.URL+"/setup/save?code="+w.Code(), v)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	got, err := godotenv.Read(env)
	if err != nil {
		t.Fatal(err)
	}
	if got[indexqual.Key] != "1080,4k" || got[indexqual.SkipCAMKey] != "true" {
		t.Fatalf("quality %q skip %q", got[indexqual.Key], got[indexqual.SkipCAMKey])
	}
	src, ok, err := ReadOnboarding(w.DataDir)
	if err != nil || !ok {
		t.Fatalf("onboarding %v %v", ok, err)
	}
	if !src.Direct.Enabled || !src.Direct.AutoAdd || len(src.Direct.Channels) != 2 || src.Direct.Channels[0] != "@films" {
		t.Fatalf("direct %+v", src.Direct)
	}
	if !src.News.Enabled || src.News.AutoAdd || len(src.News.Channels) != 1 {
		t.Fatalf("news %+v", src.News)
	}
}

func TestSaveRefusesInviteLinks(t *testing.T) {
	w, srv, env := rig(t, nil)
	v := good
	v.DirectEnabled = true
	v.DirectChannels = []string{"https://t.me/+AbCdEf"}
	res := post(t, srv.URL+"/setup/save?code="+w.Code(), v)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", res.StatusCode)
	}
	if _, err := os.Stat(env); err == nil {
		t.Fatal("settings were written")
	}
}

func TestDiscoverNeedsAutomaticSignIn(t *testing.T) {
	w, srv, _ := rig(t, nil)
	res, err := http.Post(srv.URL+"/setup/sources/discover?code="+w.Code(), "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("manual setup gave %d", res.StatusCode)
	}
}

func TestDiscoverUsesTheSharedLookup(t *testing.T) {
	fake := &fakeAuto{signed: true}
	w, srv, _ := autoRig(t, fake)
	var gotTag string
	var gotPage int
	w.Discover = func(_ context.Context, tag string, page int) (any, error) {
		gotTag, gotPage = tag, page
		return map[string]any{"page": page, "pages": 1, "items": []any{}, "tag": tag}, nil
	}
	code, body := call(t, w, srv, "POST", "/setup/sources/discover", map[string]any{"tag": "direct-file", "page": 2})
	if code != 200 || gotTag != "direct-file" || gotPage != 2 {
		t.Fatalf("%d %s tag %q page %d", code, body, gotTag, gotPage)
	}
	var page map[string]any
	if err := json.Unmarshal([]byte(body), &page); err != nil || page["tag"] != "direct-file" {
		t.Fatalf("body %s", body)
	}
}

func TestReadOnboardingMissingIsEmpty(t *testing.T) {
	src, ok, err := ReadOnboarding(t.TempDir())
	if err != nil || ok || src.Direct.Enabled {
		t.Fatalf("%+v %v %v", src, ok, err)
	}
}
