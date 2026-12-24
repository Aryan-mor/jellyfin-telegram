package panel

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/hold"
	"github.com/Aryan-mor/kino/internal/setup"
)

const envFile = `TELEGRAM_API_ID=12345
TELEGRAM_API_HASH=abcdef
TELEGRAM_CHANNEL_ID=1234567890
TELEGRAM_BOT_TOKENS=111:secret-aaaa,222:secret-bbbb
SUBTITLE_LANGUAGE=en
`

func serve(t *testing.T, verify setup.Verifier, same func(int64) error) (*httptest.Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	h := New(Options{
		Code: "secret", EnvPath: path, Verify: verify, SameChannel: same,
		Bots: func() []LiveBot {
			return []LiveBot{{ID: 111, Name: "reader", OK: true, Admin: true, ChannelTitle: "Films"}}
		},
		URLs: func() []string { return []string{"http://192.168.1.4:8097", "http://100.122.54.9:8097"} },
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv, path
}

func TestEveryAnswerNeedsTheCode(t *testing.T) {
	srv, _ := serve(t, nil, nil)
	for _, c := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/panel", http.StatusOK},
		{http.MethodGet, "/panel/state", http.StatusForbidden},
		{http.MethodGet, "/panel/state?code=wrong", http.StatusForbidden},
		{http.MethodPost, "/panel/bots", http.StatusForbidden},
		{http.MethodGet, "/panel/no-such-thing?code=secret", http.StatusNotFound},
	} {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(`{"add":"1:x"}`))
		req.RemoteAddr = "127.0.0.1:9"
		rec := httptest.NewRecorder()
		srv.Config.Handler.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("%s %s: status %d, want %d", c.method, c.path, rec.Code, c.status)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s %s gave out the code", c.method, c.path)
		}
	}
}

func TestStateHidesTokensAndMarksTailscale(t *testing.T) {
	srv, _ := serve(t, nil, nil)
	res, err := http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "secret-aaaa") || strings.Contains(string(raw), "abcdef") {
		t.Fatalf("state leaked a secret: %s", raw)
	}
	if !strings.Contains(string(raw), "aaaa") || !strings.Contains(string(raw), "@reader") {
		t.Fatalf("state = %s", raw)
	}
	if body["channel_title"] != "Films" {
		t.Fatalf("channel_title = %v", body["channel_title"])
	}
}

func TestStateOmitsTheBuiltInAPI(t *testing.T) {
	config.DefaultAPIID, config.DefaultAPIHash = "12345", "abcdef"
	t.Cleanup(func() { config.DefaultAPIID, config.DefaultAPIHash = "", "" })
	srv, _ := serve(t, nil, nil)
	res, err := http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["api_id"]; ok {
		t.Fatalf("the built-in api_id was sent to the browser: %v", body["api_id"])
	}
	if body["default_api"] != true {
		t.Fatalf("default_api = %v", body["default_api"])
	}
}

func TestSubtitleSaveDoesNotScanTelegram(t *testing.T) {
	called := false
	srv, path := serve(t, func(context.Context, int, string, int64, []string) (setup.Report, error) {
		called = true
		return setup.Report{}, nil
	}, nil)
	res, err := http.Post(srv.URL+"/panel/settings?code=secret", "application/json", strings.NewReader(`{"language":"fa","subdl":"","gemini":""}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d %s", res.StatusCode, body)
	}
	if called {
		t.Fatal("saving subtitles scanned Telegram")
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(saved)
	if !strings.Contains(text, "SUBTITLE_LANGUAGE=fa") || !strings.Contains(text, "SUBDL_API_KEYS=") || !strings.Contains(text, "GEMINI_API_KEY=") {
		t.Fatalf("file = %s", text)
	}
}

func TestReplacingTheDefaultAPINeedsBoth(t *testing.T) {
	config.DefaultAPIID, config.DefaultAPIHash = "12345", "abcdef"
	t.Cleanup(func() { config.DefaultAPIID, config.DefaultAPIHash = "", "" })
	srv, path := serve(t, func(context.Context, int, string, int64, []string) (setup.Report, error) {
		return setup.Report{Bots: []setup.BotReport{{Name: "@reader", OK: true}}}, nil
	}, nil)
	res, err := http.Post(srv.URL+"/panel/settings?code=secret", "application/json", strings.NewReader(`{"api_id":"99999"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "TELEGRAM_API_ID=12345") || !strings.Contains(string(saved), "TELEGRAM_API_HASH=abcdef") {
		t.Fatalf("file = %s", saved)
	}
	res, err = http.Post(srv.URL+"/panel/settings?code=secret", "application/json", strings.NewReader(`{"api_id":"99999","api_hash":"newhash"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, _ = os.ReadFile(path)
	if strings.Contains(string(saved), "abcdef") || !strings.Contains(string(saved), "TELEGRAM_API_ID=99999") || !strings.Contains(string(saved), "TELEGRAM_API_HASH=newhash") {
		t.Fatalf("file = %s", saved)
	}
}

func TestAddBotIsCheckedBeforeItIsSaved(t *testing.T) {
	var seen int
	srv, path := serve(t, func(_ context.Context, id int, hash string, channel int64, tokens []string) (setup.Report, error) {
		seen = len(tokens)
		if id != 12345 || hash != "abcdef" || channel != 1234567890 {
			t.Errorf("verify got %d %q %d", id, hash, channel)
		}
		for _, token := range tokens {
			if strings.HasPrefix(token, "333:") {
				return setup.Report{Bots: []setup.BotReport{{Name: "@new", Error: "is not an admin of the channel"}}}, nil
			}
		}
		return setup.Report{Bots: []setup.BotReport{{Name: "@new", OK: true}}}, nil
	}, func(int64) error { return nil })

	res, err := http.Post(srv.URL+"/panel/bots?code=secret", "application/json", strings.NewReader(`{"add":"333:secret-cccc"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || seen != 1 {
		t.Fatalf("status %d, bots checked %d", res.StatusCode, seen)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), "333:secret-cccc") {
		t.Fatal("a rejected bot was written")
	}

	res, err = http.Post(srv.URL+"/panel/bots?code=secret", "application/json", strings.NewReader(`{"add":"444:secret-dddd"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, _ = os.ReadFile(path)
	if !strings.Contains(string(saved), "444:secret-dddd") || strings.Contains(string(saved), "333:secret-cccc") {
		t.Fatalf("file = %s", saved)
	}
}

func TestRemovingABotDoesNotNeedTheOthersToBeAdmin(t *testing.T) {
	srv, path := serve(t, func(context.Context, int, string, int64, []string) (setup.Report, error) {
		t.Fatal("verify should not run when a bot is removed")
		return setup.Report{}, nil
	}, nil)
	res, err := http.Post(srv.URL+"/panel/bots?code=secret", "application/json", strings.NewReader(`{"remove":222}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), "222:secret-bbbb") || !strings.Contains(string(saved), "111:secret-aaaa") {
		t.Fatalf("file = %s", saved)
	}
}

func TestSavingTheAPIKeepsTheLanguage(t *testing.T) {
	srv, path := serve(t, func(context.Context, int, string, int64, []string) (setup.Report, error) {
		return setup.Report{Bots: []setup.BotReport{{Name: "@reader", OK: true}}}, nil
	}, nil)
	res, err := http.Post(srv.URL+"/panel/settings?code=secret", "application/json", strings.NewReader(`{"api_id":"12345"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "SUBTITLE_LANGUAGE=en") || !strings.Contains(string(saved), "111:secret-aaaa") {
		t.Fatalf("file = %s", saved)
	}
}

func TestADifferentChannelIsRefused(t *testing.T) {
	srv, path := serve(t, func(context.Context, int, string, int64, []string) (setup.Report, error) {
		t.Fatal("verify should not run")
		return setup.Report{}, nil
	}, func(int64) error { return os.ErrInvalid })
	res, err := http.Post(srv.URL+"/panel/settings?code=secret", "application/json", strings.NewReader(`{"channel":"https://t.me/c/999/1"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", res.StatusCode)
	}
	saved, _ := os.ReadFile(path)
	if strings.Contains(string(saved), "999") {
		t.Fatal("channel was changed")
	}
}

func TestLoginIsLocalOrTailscaleOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	h := New(Options{
		Code: "secret", EnvPath: path,
		AccountDo: func(*http.Request, string, map[string]any) (any, error) {
			t.Fatal("login should not run")
			return nil, nil
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/panel/accounts/login?code=secret", strings.NewReader(`{"phone":"+1"}`))
	req.RemoteAddr = "192.168.1.9:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestATunnelOnThisMachineIsNotTrusted(t *testing.T) {
	local := httptest.NewRequest(http.MethodPost, "/panel/accounts/login", nil)
	local.RemoteAddr = "127.0.0.1:5000"
	if !setup.TrustedClient(local) {
		t.Fatal("this computer was refused")
	}
	for _, header := range []string{"X-Forwarded-For", "Forwarded", "X-Real-Ip"} {
		tunnel := httptest.NewRequest(http.MethodPost, "/panel/accounts/login", nil)
		tunnel.RemoteAddr = "127.0.0.1:5000"
		tunnel.Header.Set(header, "203.0.113.9")
		if setup.TrustedClient(tunnel) {
			t.Errorf("a request relayed with %s passed the login check", header)
		}
	}
}

func TestStateListsHowToSignInToEachApp(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	h := New(Options{Code: "secret", EnvPath: path, Accounts: func() []Account {
		return []Account{{App: "Jellyfin", Path: "/", User: "admin", Password: "pw"}}
	}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/state?code=secret", nil))
	var got struct {
		Accounts []Account `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Accounts) != 1 || got.Accounts[0].User != "admin" || got.Accounts[0].Password != "pw" {
		t.Fatalf("accounts %+v", got.Accounts)
	}
}

func TestLocalFilesTab(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var did []string
	h := New(Options{
		Code: "secret", EnvPath: path,
		Local: func(context.Context) (any, error) { return map[string]any{"categories": []any{}}, nil },
		LocalDo: func(_ *http.Request, action string, body map[string]any) (any, error) {
			did = append(did, action)
			return map[string]any{"done": 1}, nil
		},
	})
	call := func(method, target, remote, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.RemoteAddr = remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// The tab is advertised in the state, and its list needs the code like everything else.
	var st struct {
		Local bool `json:"local"`
	}
	if err := json.Unmarshal(call(http.MethodGet, "/panel/state?code=secret", "127.0.0.1:1", "").Body.Bytes(), &st); err != nil || !st.Local {
		t.Fatalf("state does not offer the tab: %v %+v", err, st)
	}
	if rec := call(http.MethodGet, "/panel/local", "127.0.0.1:1", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("list without the code: %d", rec.Code)
	}
	if rec := call(http.MethodGet, "/panel/local?code=secret", "192.168.1.9:1", ""); rec.Code != http.StatusOK {
		t.Fatalf("list: %d", rec.Code)
	}

	// Uploading and deleting work from any machine that has the code.
	for _, action := range []string{"upload", "cancel", "delete", "delete_synced", "scan"} {
		if rec := call(http.MethodPost, "/panel/local/"+action+"?code=secret", "192.168.1.9:1", `{"ids":[1]}`); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", action, rec.Code, rec.Body.String())
		}
	}
	if len(did) != 5 {
		t.Fatalf("actions run: %v", did)
	}
	// Which folders of this computer may be read is for this computer or Tailscale only.
	if rec := call(http.MethodPost, "/panel/local/folder?code=secret", "192.168.1.9:1", `{"add":"D:\x"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("folder from the LAN: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/local/folder?code=secret", "127.0.0.1:9", `{"add":"D:\x"}`); rec.Code != http.StatusOK {
		t.Fatalf("folder from this computer: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/local/format?code=secret", "127.0.0.1:9", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown action: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/local/upload", "127.0.0.1:9", `{}`); rec.Code != http.StatusForbidden {
		t.Fatalf("post without the code: %d", rec.Code)
	}
}

func TestChannelsTab(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var did []string
	h := New(Options{
		Code: "secret", EnvPath: path,
		Sources: func(context.Context) (any, error) { return map[string]any{"sources": []any{}}, nil },
		SourceDo: func(_ *http.Request, action string, _ map[string]any) (any, error) {
			did = append(did, action)
			return nil, nil
		},
	})
	call := func(method, target, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.RemoteAddr = "192.168.1.9:1"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	var st struct {
		Sources bool `json:"sources"`
	}
	if err := json.Unmarshal(call(http.MethodGet, "/panel/state?code=secret", "").Body.Bytes(), &st); err != nil || !st.Sources {
		t.Fatalf("state does not offer the tab: %v %+v", err, st)
	}
	if rec := call(http.MethodGet, "/panel/sources", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("list without the code: %d", rec.Code)
	}
	if rec := call(http.MethodGet, "/panel/sources?code=secret", ""); rec.Code != http.StatusOK {
		t.Fatalf("list: %d", rec.Code)
	}
	for _, action := range []string{"add", "remove", "pause", "settings", "check", "rescan"} {
		if rec := call(http.MethodPost, "/panel/sources/"+action+"?code=secret", `{}`); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", action, rec.Code, rec.Body.String())
		}
	}
	if len(did) != 6 {
		t.Fatalf("actions run: %v", did)
	}
	if rec := call(http.MethodPost, "/panel/sources/wipe?code=secret", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown action: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/sources/news_phone?code=secret", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("dead news login: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/sources/add", `{}`); rec.Code != http.StatusForbidden {
		t.Fatalf("post without the code: %d", rec.Code)
	}
}

func TestCreateJobsNeedThisComputer(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var title string
	h := New(Options{
		Code: "secret", EnvPath: path,
		MirrorCreate: func(r *http.Request, body map[string]any) (any, error) {
			title, _ = body["title"].(string)
			return map[string]any{"ok": true}, nil
		},
		BotCreate: func(_ *http.Request, action string, body map[string]any) (any, error) {
			if action == "reuse" {
				return nil, ErrBusy
			}
			if int(body["count"].(float64)) != 2 {
				t.Fatalf("count = %v", body["count"])
			}
			return map[string]any{"ok": true, "restart": true}, nil
		},
		Job: func() JobView {
			return JobView{Running: true, Progress: []JobLine{{Text: "Starting", State: "wait"}}}
		},
	})
	call := func(method, target, addr, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call(http.MethodPost, "/panel/mirrors/create?code=secret", "192.168.1.9:1", `{"title":"Films"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("create from the LAN: %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/panel/mirrors/create?code=secret", "127.0.0.1:9", `{"title":"Films"}`); rec.Code != http.StatusOK {
		t.Fatalf("create here: %d %s", rec.Code, rec.Body.String())
	}
	if title != "Films" {
		t.Fatalf("title = %q", title)
	}
	if rec := call(http.MethodPost, "/panel/bots/create?code=secret", "127.0.0.1:9", `{"count":2}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"restart":true`) {
		t.Fatalf("bot create: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(http.MethodPost, "/panel/bots/reuse?code=secret", "127.0.0.1:9", `{"usernames":["a_bot"]}`); rec.Code != http.StatusConflict {
		t.Fatalf("reuse while busy: %d", rec.Code)
	}
	if rec := call(http.MethodGet, "/panel/jobs?code=secret", "192.168.1.9:1", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"running":true`) {
		t.Fatalf("job: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRestartNeedsThisComputer(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls int
	h := New(Options{
		Code: "secret", EnvPath: path,
		Restart: func() error {
			calls++
			return nil
		},
	})
	call := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/panel/restart?code=secret", strings.NewReader(`{}`))
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call("192.168.1.9:1"); rec.Code != http.StatusForbidden {
		t.Fatalf("restart from the LAN: %d", rec.Code)
	}
	if rec := call("127.0.0.1:9"); rec.Code != http.StatusOK || calls != 1 {
		t.Fatalf("restart here: %d calls=%d %s", rec.Code, calls, rec.Body.String())
	}
	gone := New(Options{Code: "secret", EnvPath: path})
	req := httptest.NewRequest(http.MethodPost, "/panel/restart?code=secret", strings.NewReader(`{}`))
	req.RemoteAddr = "127.0.0.1:9"
	rec := httptest.NewRecorder()
	gone.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("restart without a hook: %d", rec.Code)
	}
}

func TestUpdateInstallNeedsThisComputer(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls int
	h := New(Options{
		Code: "secret", EnvPath: path,
		ApplyUpdate: func(context.Context) error {
			calls++
			return nil
		},
	})
	call := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/panel/update?code=secret", strings.NewReader(`{}`))
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call("192.168.1.9:1"); rec.Code != http.StatusForbidden {
		t.Fatalf("install from the LAN: %d", rec.Code)
	}
	if rec := call("127.0.0.1:9"); rec.Code != http.StatusOK || calls != 1 {
		t.Fatalf("install here: %d calls=%d %s", rec.Code, calls, rec.Body.String())
	}
	gone := New(Options{Code: "secret", EnvPath: path})
	req := httptest.NewRequest(http.MethodPost, "/panel/update?code=secret", strings.NewReader(`{}`))
	req.RemoteAddr = "127.0.0.1:9"
	rec := httptest.NewRecorder()
	gone.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("install without a hook: %d", rec.Code)
	}
}

func TestAutomationPause(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	g, err := hold.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := New(Options{Code: "secret", EnvPath: path, Paused: g.Paused, SetPaused: g.Set})
	post := httptest.NewRequest(http.MethodPost, "/panel/automation?code=secret", strings.NewReader(`{"paused":true}`))
	post.RemoteAddr = "203.0.113.8:9"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, post)
	if rec.Code != http.StatusOK || !g.Paused() {
		t.Fatalf("pause: %d %s paused=%v", rec.Code, rec.Body.String(), g.Paused())
	}
	st := httptest.NewRequest(http.MethodGet, "/panel/state?code=secret", nil)
	st.RemoteAddr = "203.0.113.8:9"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, st)
	if !strings.Contains(rec.Body.String(), `"paused":true`) {
		t.Fatalf("state: %s", rec.Body.String())
	}
	post = httptest.NewRequest(http.MethodPost, "/panel/automation?code=secret", strings.NewReader(`{"paused":false}`))
	post.RemoteAddr = "203.0.113.8:9"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, post)
	if rec.Code != http.StatusOK || g.Paused() {
		t.Fatalf("resume: %d paused=%v", rec.Code, g.Paused())
	}
}

func TestIndexQualitySetting(t *testing.T) {
	srv, path := serve(t, nil, nil)
	post := func(body string) *http.Response {
		t.Helper()
		res, err := http.Post(srv.URL+"/panel/index-quality?code=secret", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := post(`{"qualities":["4K","1080","nope"]}`)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad quality: %d", res.StatusCode)
	}
	res = post(`{"qualities":["4K","1080"]}`)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("save: %d", res.StatusCode)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "INDEX_QUALITIES=1080,4k") {
		t.Fatalf("file: %v %s", err, raw)
	}
	res, err = http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `"index_qualities":["1080","4k"]`) {
		t.Fatalf("state: %s", body)
	}
	res = post(`{"qualities":["1080"],"skip_cam":true}`)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("save skip_cam: %d", res.StatusCode)
	}
	raw, err = os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "INDEX_SKIP_CAM=true") {
		t.Fatalf("skip_cam file: %v %s", err, raw)
	}
	res, err = http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `"index_skip_cam":true`) {
		t.Fatalf("skip_cam state: %s", body)
	}
	res = post(`{"qualities":[],"skip_cam":false}`)
	res.Body.Close()
	raw, err = os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "INDEX_QUALITIES=") || strings.Contains(string(raw), "INDEX_QUALITIES=1080") || !strings.Contains(string(raw), "INDEX_SKIP_CAM=false") {
		t.Fatalf("cleared: %v %s", err, raw)
	}
}

func TestSendersSetting(t *testing.T) {
	srv, path := serve(t, nil, nil)
	save := func(body string) int {
		t.Helper()
		res, err := http.Post(srv.URL+"/panel/senders?code=secret", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := save(`{"senders":["not a name"]}`); got != http.StatusBadRequest {
		t.Fatalf("bad name: %d", got)
	}
	if got := save(`{"senders":["@Sam_One","12345"]}`); got != http.StatusOK {
		t.Fatalf("save: %d", got)
	}
	if raw, err := os.ReadFile(path); err != nil || !strings.Contains(string(raw), "BOT_ALLOW=@sam_one,12345") {
		t.Fatalf("file: %v %s", err, raw)
	}
	res, err := http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `"senders":["@sam_one","12345"]`) {
		t.Fatalf("state: %s", body)
	}
}

func TestKinoInfoWithAnExternalMediaServer(t *testing.T) {
	srv, _ := serve(t, nil, nil)
	for path, want := range map[string]int{
		"/panel/kino-info": http.StatusForbidden, "/panel/kino-info?code=secret": http.StatusOK, "/panel/requests?code=secret": http.StatusNotFound,
	} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != want {
			t.Errorf("%s answered %d, %v", path, res.StatusCode, err)
		}
		if want == http.StatusOK && !strings.Contains(string(raw), `"standalone":false`) {
			t.Errorf("info = %s", raw)
		}
	}
}

type mounted struct{}

func (mounted) Mount(mux *http.ServeMux, prefix string, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET "+prefix+"/requests", guard(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
}

func TestAutoUpdateSetting(t *testing.T) {
	srv, path := serve(t, nil, nil)
	res, err := http.Get(srv.URL + "/panel/state?code=secret")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var st struct {
		AutoUpdate bool `json:"auto_update"`
	}
	if err := json.NewDecoder(res.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if st.AutoUpdate {
		t.Fatal("auto update should be off until it is turned on")
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/panel/auto-update?code=secret", strings.NewReader(`{"on":true}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	saved, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	saved.Body.Close()
	if saved.StatusCode != http.StatusOK {
		t.Fatalf("save: %d", saved.StatusCode)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "AUTO_UPDATE=true") {
		t.Fatalf("settings = %s", body)
	}
}

func TestTheRequestQueueIsBehindTheCode(t *testing.T) {
	h := New(Options{Code: "secret", Requests: mounted{}})
	for path, want := range map[string]int{"/panel/requests": http.StatusForbidden, "/panel/requests?code=secret": http.StatusNoContent} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s answered %d, want %d", path, rec.Code, want)
		}
	}
}

func TestSharingNeedsThisComputer(t *testing.T) {
	var got string
	h := New(Options{Code: "secret", ShareDo: func(_ *http.Request, action string, _ map[string]any) (any, error) {
		got = action
		return nil, nil
	}})
	call := func(addr string) int {
		req := httptest.NewRequest(http.MethodPost, "/panel/share/invite?code=secret", strings.NewReader(`{}`))
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := call("192.168.1.9:1"); code != http.StatusForbidden || got != "" {
		t.Fatalf("from the LAN: %d, action %q", code, got)
	}
	if code := call("127.0.0.1:9"); code != http.StatusOK || got != "invite" {
		t.Fatalf("from here: %d, action %q", code, got)
	}
}
