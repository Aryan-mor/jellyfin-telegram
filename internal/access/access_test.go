package access

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aryan-mor/jellyfin-telegram/internal/version"
)

func TestCodeStaysTheSame(t *testing.T) {
	env := filepath.Join(t.TempDir(), ".env")
	first, err := Code(env)
	if err != nil || len(first) != 2*codeBytes {
		t.Fatalf("first code %q, %v", first, err)
	}
	if again, err := Code(env); err != nil || again != first {
		t.Fatalf("second code %q, %v, want %q", again, err, first)
	}
}

func TestDamagedCodeIsReplaced(t *testing.T) {
	env := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(filepath.Join(filepath.Dir(env), "panel.code"), []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, err := Code(env); err != nil || !valid(code) {
		t.Fatalf("code %q, %v", code, err)
	}
}

func TestSessionOnlyAnswersTheAppOnThisComputer(t *testing.T) {
	h := Session("secret", func() bool { return true })
	local := func() *http.Request {
		r := httptest.NewRequest(http.MethodGet, SessionPath, nil)
		r.RemoteAddr, r.Host = "127.0.0.1:5000", "127.0.0.1:8097"
		r.Header.Set(Header, "desktop")
		return r
	}
	cases := []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"the app here", func(*http.Request) {}, http.StatusOK},
		{"IPv6 loopback", func(r *http.Request) { r.RemoteAddr, r.Host = "[::1]:5000", "[::1]:8097" }, http.StatusOK},
		{"localhost by name", func(r *http.Request) { r.Host = "localhost:8097" }, http.StatusOK},
		{"no header", func(r *http.Request) { r.Header.Del(Header) }, http.StatusForbidden},
		{"another computer", func(r *http.Request) { r.RemoteAddr = "192.168.1.9:5000" }, http.StatusForbidden},
		{"Tailscale", func(r *http.Request) { r.RemoteAddr = "100.100.1.2:5000" }, http.StatusForbidden},
		{"a tunnel host", func(r *http.Request) { r.Host = "films.example.com" }, http.StatusForbidden},
		{"a proxy", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "8.8.8.8") }, http.StatusForbidden},
		{"another computer with the code", func(r *http.Request) {
			r.RemoteAddr, r.URL.RawQuery = "192.168.1.9:5000", "code=secret"
		}, http.StatusOK},
		{"another computer with a wrong code", func(r *http.Request) {
			r.RemoteAddr, r.URL.RawQuery = "192.168.1.9:5000", "code=other"
		}, http.StatusForbidden},
		{"a write", func(r *http.Request) { r.Method = http.MethodPost }, http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := local()
			c.change(r)
			rec := httptest.NewRecorder()
			h(rec, r)
			if rec.Code != c.status {
				t.Fatalf("status %d, want %d", rec.Code, c.status)
			}
			if shown := strings.Contains(rec.Body.String(), "secret"); shown != (c.status == http.StatusOK) {
				t.Fatalf("the code is in the answer: %v", shown)
			}
		})
	}
}

func TestPageOffersTheAppOfTheSameVersion(t *testing.T) {
	before := version.Version
	t.Cleanup(func() { version.Version = before })
	for running, link := range map[string]string{
		"dev":               `href="https://github.com/Aryan-mor/jellyfin-telegram/releases"`,
		"1.0.46-nightly.03": `/releases/download/v1.0.46-nightly.03/jellyfin-telegram-desktop-windows-x64.exe"`,
	} {
		version.Version = running
		rec := httptest.NewRecorder()
		Page(rec, httptest.NewRequest(http.MethodGet, "/panel", nil))
		if !strings.Contains(rec.Body.String(), link) {
			t.Errorf("%s: no %s in\n%s", running, link, rec.Body)
		}
	}
}
