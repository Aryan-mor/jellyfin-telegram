package jfapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestPublicInfoAndBranding(t *testing.T) {
	r := newRig(t)
	want := map[string]any{
		"Id": r.server.id, "ServerName": "Kino", "ProductName": "Jellyfin Server", "Version": "10.11.11",
		"StartupWizardCompleted": true, "LocalAddress": r.http.URL,
	}
	for _, path := range []string{
		"/System/Info/Public", "/system/info/public", "/SYSTEM/INFO/PUBLIC", "/emby/System/Info/Public", "//System/Info/Public",
	} {
		var got map[string]any
		decode(t, r.send(http.MethodGet, path, "", nil).body, &got)
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: %s = %v, want %v", path, k, got[k], v)
			}
		}
	}
	var branding map[string]any
	decode(t, r.send(http.MethodGet, "/Branding/Configuration", "", nil).body, &branding)
	if branding["SplashscreenEnabled"] != false {
		t.Errorf("branding = %v", branding)
	}
	var info systemInfo
	r.get("/System/Info", &info)
	if info.ID != r.server.id || info.Version != serverVersion {
		t.Errorf("info = %+v", info)
	}
}

func TestIDsSurviveARestart(t *testing.T) {
	r := newRig(t)
	again, err := New(t.Context(), r.server.opts)
	if err != nil {
		t.Fatal(err)
	}
	if again.id != r.server.id || again.lib.id("x") != r.server.lib.id("x") {
		t.Error("ids changed after a restart")
	}
}

func TestLandingPageAndPreflight(t *testing.T) {
	r := newRig(t)
	if res := r.send(http.MethodGet, "/", "", nil); res.StatusCode != http.StatusOK || !strings.Contains(string(res.body), "Kino") {
		t.Errorf("the landing page answered %d", res.StatusCode)
	}
	res := r.send(http.MethodOptions, "/Items", "", nil)
	if res.StatusCode != http.StatusNoContent || res.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("a preflight answered %d %v", res.StatusCode, res.Header)
	}
	r.do(http.StatusNotFound, http.MethodGet, "/No/Such/Route", "")
}

func TestSocketUpgradesAndKeepsAlive(t *testing.T) {
	r := newRig(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	address := strings.Replace(r.http.URL, "http", "ws", 1) + "/socket?deviceId=d&api_key="
	conn, res, err := websocket.Dial(ctx, address+r.token, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()
	if res.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("the upgrade answered %d", res.StatusCode)
	}
	seen := map[string]bool{}
	next := func() (m socketMessage) {
		t.Helper()
		_, raw, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		if len(m.ID) != 32 || seen[m.ID] {
			t.Errorf("%s has the message id %q", m.Type, m.ID)
		}
		seen[m.ID] = true
		return m
	}
	if m := next(); m.Type != "ForceKeepAlive" || m.Data != float64(keepAliveSeconds) {
		t.Errorf("the first message is %+v", m)
	}
	for _, text := range []string{"not json", `{"MessageType":"KeepAlive"}`} {
		if err := conn.Write(ctx, websocket.MessageText, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if m := next(); m.Type != "KeepAlive" {
		t.Errorf("the answer is %+v", m)
	}
	if _, res, err := websocket.Dial(ctx, address+"nope", nil); err == nil || res == nil || res.StatusCode != http.StatusUnauthorized {
		t.Errorf("a wrong token connected: %v", err)
	}
}
