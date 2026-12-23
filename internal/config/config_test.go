package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validEnv = `TELEGRAM_API_ID=12345
TELEGRAM_API_HASH=abcdef
TELEGRAM_CHANNEL_ID=-1001234567890
TELEGRAM_BOT_TOKENS=111:aaa, 222:bbb ,111:aaa
`

func clearEnv(t *testing.T) {
	t.Helper()
	for _, e := range os.Environ() {
		key, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(key, "TELEGRAM_") || strings.HasPrefix(key, "GATEWAY_") ||
			strings.HasPrefix(key, "JELLYFIN_") || strings.HasPrefix(key, "SEERR_") || strings.HasPrefix(key, "SUBTITLE") ||
			strings.HasPrefix(key, "UPLOAD_") || strings.HasPrefix(key, "KINO_") ||
			key == "FFPROBE_PATH" || key == "LIBRARY_DIR" || key == "DATA_DIR" ||
			key == "CACHE_MAX_GB" || key == "SYNC_INTERVAL_SECONDS" ||
			key == "SIGNED_LIBRARY" || key == "INBOX_DELETE_ORIGINALS" || key == "TELEGRAM_SEARCH" || key == "UI_LANGUAGE" ||
			key == "HASHTAG_INDEX_BOT" || key == "TMDB_API_KEY" || key == "AUTO_UPDATE" {
			t.Setenv(key, "")
			os.Unsetenv(key)
		}
	}
}

func writeEnv(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// load registers the variables with t, so whatever the .env file sets is undone at the
// end of the test.
func load(t *testing.T, body string) (Config, error) {
	t.Helper()
	clearEnv(t)
	for _, line := range strings.Split(body, "\n") {
		if key, _, ok := strings.Cut(line, "="); ok {
			t.Setenv(key, "")
			os.Unsetenv(key)
		}
	}
	return Load(writeEnv(t, body))
}

func TestReloadReplacesTokensLeftInTheEnvironment(t *testing.T) {
	clearEnv(t)
	t.Setenv("TELEGRAM_API_ID", "12345")
	t.Setenv("TELEGRAM_API_HASH", "abcdef")
	t.Setenv("TELEGRAM_CHANNEL_ID", "-1001234567890")
	t.Setenv("TELEGRAM_BOT_TOKENS", "111:old")
	body := `TELEGRAM_API_ID=12345
TELEGRAM_API_HASH=abcdef
TELEGRAM_CHANNEL_ID=-1001234567890
TELEGRAM_BOT_TOKENS=111:old,333:new
`
	stale, err := Load(writeEnv(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if len(stale.BotTokens) != 1 || stale.BotTokens[0] != "111:old" {
		t.Fatalf("environment should still win on a normal start: %v", stale.BotTokens)
	}
	fresh, err := Reload(writeEnv(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if len(fresh.BotTokens) != 2 || fresh.BotTokens[1] != "333:new" {
		t.Fatalf("restart should read the file: %v", fresh.BotTokens)
	}
}

func TestLoadValid(t *testing.T) {
	c, err := load(t, validEnv)
	if err != nil {
		t.Fatal(err)
	}
	if c.APIID != 12345 || c.ChannelID != 1234567890 {
		t.Errorf("parsed %+v", c)
	}
	if len(c.BotTokens) != 2 || c.BotTokens[1] != "222:bbb" {
		t.Errorf("tokens = %v", c.BotTokens)
	}
	if c.BotConcurrency != 1 || c.ReadaheadBlocks != 8 || c.CacheBytes != 4<<30 {
		t.Errorf("defaults = %+v", c)
	}
	if c.JellyfinEnabled() {
		t.Error("jellyfin should be off")
	}
	if !c.Standalone() || c.JellyfinManaged || c.SeerrManaged {
		t.Error("the built-in media server is the default, Jellyfin and Seerr are opt-in")
	}
	if c.AdminUser != "admin" || c.AdminPassword != "" {
		t.Errorf("admin defaults = %q %q", c.AdminUser, c.AdminPassword)
	}
	if err := c.ValidateServe(); err != nil {
		t.Errorf("standalone needs no public address: %v", err)
	}
	if c.UploadMBPerSec != 8 || c.UploadDailyGB != 50 {
		t.Errorf("upload defaults = %+v", c)
	}
	if !c.TelegramSearch {
		t.Error("telegram search is on unless turned off")
	}
	if c.AutoUpdate {
		t.Error("auto update is off unless turned on")
	}
	if c.SearchMaxDiscovered != 50 || c.SearchPromoteAt != 10 || c.HashtagIndexBot != DefaultHashtagIndexBot || c.ChannelIndexBot != DefaultChannelIndexBot {
		t.Errorf("search defaults discovered=%d promote=%d index=%q channel=%q", c.SearchMaxDiscovered, c.SearchPromoteAt, c.HashtagIndexBot, c.ChannelIndexBot)
	}
	c, err = load(t, validEnv+"HASHTAG_INDEX_BOT=off\n")
	if err != nil || c.HashtagIndexBot != "" {
		t.Fatalf("index off: %q %v", c.HashtagIndexBot, err)
	}
	c, err = load(t, validEnv+"TELEGRAM_SEARCH=false\n")
	if err != nil || c.TelegramSearch {
		t.Fatalf("search off: %+v %v", c.TelegramSearch, err)
	}
	c, err = load(t, validEnv+"AUTO_UPDATE=true\n")
	if err != nil || !c.AutoUpdate {
		t.Fatalf("auto update on: %+v %v", c.AutoUpdate, err)
	}
}

func TestParseHours(t *testing.T) {
	start, end, err := ParseHours("01-08")
	if err != nil || start != 1 || end != 8 {
		t.Fatalf("%d %d %v", start, end, err)
	}
	if !WithinHours(1, 8, 1) || WithinHours(1, 8, 8) || !WithinHours(22, 6, 23) || !WithinHours(22, 6, 2) {
		t.Fatal("window")
	}
	if _, _, err := ParseHours("nope"); err == nil {
		t.Fatal("expected an error")
	}
	if s, e, err := ParseHours(""); err != nil || s != 0 || e != 0 || !WithinHours(0, 0, 15) {
		t.Fatal(err)
	}
}

func TestEmptyFileNamesEveryRequiredVariable(t *testing.T) {
	_, err := load(t, "")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"TELEGRAM_API_ID", "TELEGRAM_API_HASH", "TELEGRAM_CHANNEL_ID", "TELEGRAM_BOT_TOKENS"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}

func TestErrorsNeverContainSecrets(t *testing.T) {
	_, err := load(t, `TELEGRAM_API_ID=12345
TELEGRAM_API_HASH=abcdef
TELEGRAM_CHANNEL_ID=1
TELEGRAM_BOT_TOKENS=not-a-token-SECRET
JELLYFIN_API_KEY=KEY-SECRET
`)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Errorf("secret leaked: %v", err)
	}
}

func TestParseChannelID(t *testing.T) {
	for in, want := range map[string]int64{
		"-1001234": 1234, "1234": 1234, " 55 ": 55,
		"https://t.me/c/4325588340/5": 4325588340, "t.me/c/99/1?single": 99,
	} {
		if got, err := ParseChannelID(in); err != nil || got != want {
			t.Errorf("ParseChannelID(%q) = %d, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "abc", "-5", "@name"} {
		if _, err := ParseChannelID(in); err == nil {
			t.Errorf("ParseChannelID(%q) should fail", in)
		}
	}
}

func TestEnsureGatewayTokenPersists(t *testing.T) {
	c := Config{DataDir: filepath.Join(t.TempDir(), "nested")}
	first, err := c.EnsureGatewayToken()
	if err != nil || len(first) < 32 {
		t.Fatalf("token %q, %v", first, err)
	}
	second, err := c.EnsureGatewayToken()
	if err != nil || second != first {
		t.Fatalf("token changed: %q, %v", second, err)
	}
	c.GatewayToken = "fixed"
	if got, _ := c.EnsureGatewayToken(); got != "fixed" {
		t.Errorf("explicit token ignored: %q", got)
	}
}

func TestSeerrIsOptIn(t *testing.T) {
	c, err := load(t, validEnv+"SEERR_MANAGED=true\n")
	if err != nil || c.JellyfinManaged || c.SeerrManaged {
		t.Fatalf("seerr must not start without a Jellyfin: %+v, %v", c, err)
	}
	c, err = load(t, validEnv+"JELLYFIN_MANAGED=true\nSEERR_MANAGED=true\n")
	if err != nil || !c.JellyfinManaged || !c.SeerrManaged {
		t.Fatalf("seerr only: %+v, %v", c, err)
	}
	c, err = load(t, validEnv+"JELLYFIN_MANAGED=false\nSEERR_MANAGED=true\nFLADDER_MANAGED=true\nGATEWAY_PUBLIC_URL=http://127.0.0.1:8097\n")
	if err != nil || c.JellyfinManaged || c.SeerrManaged {
		t.Fatalf("no server: %+v, %v", c, err)
	}
	c, err = load(t, validEnv+`JELLYFIN_URL=http://127.0.0.1:8096
JELLYFIN_API_KEY=abc
GATEWAY_PUBLIC_URL=http://127.0.0.1:8097
SEERR_MANAGED=true
`)
	if err != nil || c.JellyfinManaged || !c.SeerrManaged {
		t.Fatalf("existing Jellyfin can still get Seerr: %+v, %v", c, err)
	}
	if err := c.ValidateServe(); err != nil {
		t.Fatal(err)
	}
}

func TestSubtitleLanguage(t *testing.T) {
	c, err := load(t, validEnv+"SUBTITLE_LANGUAGE=ger\n")
	if err != nil || c.SubtitleLanguage != "de" {
		t.Errorf("got %q, %v", c.SubtitleLanguage, err)
	}
	c, err = load(t, validEnv+"SUBTITLE_LANGUAGE=fa, en, fa\n")
	if err != nil || c.SubtitleLanguage != "fa" || strings.Join(c.SubtitleLanguages, ",") != "fa,en" {
		t.Errorf("list: %q %v %v", c.SubtitleLanguage, c.SubtitleLanguages, err)
	}
	c, err = load(t, validEnv)
	if err != nil || c.SubtitleLanguage != "" {
		t.Errorf("unset should stay empty: %q, %v", c.SubtitleLanguage, err)
	}
	if _, err = load(t, validEnv+"SUBTITLE_LANGUAGE=klingon language\n"); err == nil || !strings.Contains(err.Error(), "SUBTITLE_LANGUAGE") {
		t.Errorf("bad code gave %v", err)
	}
}

func TestUILanguage(t *testing.T) {
	c, err := load(t, validEnv+"UI_LANGUAGE=FA\n")
	if err != nil || c.UILanguage != "fa" {
		t.Errorf("got %q, %v", c.UILanguage, err)
	}
	c, err = load(t, validEnv+"UI_LANGUAGE=klingon\n")
	if err != nil || c.UILanguage != "" {
		t.Errorf("unknown language should be ignored: %q, %v", c.UILanguage, err)
	}
}
