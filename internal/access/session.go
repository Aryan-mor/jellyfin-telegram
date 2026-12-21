package access

import (
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"

	"github.com/Aryan-mor/jellyfin-telegram/internal/version"
)

// Header must be on every session request. A web page cannot add it to a request for another
// address, so a site open in a browser on this computer cannot read the code.
const Header = "X-Jellyfin-Telegram"

// SessionPath is where the desktop app asks for the code.
const SessionPath = "/panel/session"

type session struct {
	Code    string `json:"code"`
	Setup   bool   `json:"setup"`
	Version string `json:"version"`
}

// Session gives the code to the desktop app on this computer, and tells an app that already has it
// what to show. settingUp says that the first setup is not finished.
func Session(code string, settingUp func() bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		known := subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("code")), []byte(code)) == 1
		local := r.Header.Get(Header) != "" && sameComputer(r)
		if r.Method != http.MethodGet || (!known && !local) {
			http.Error(w, "Open the app on the computer where the service runs, or connect with its code.", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(session{Code: code, Setup: settingUp(), Version: version.Version})
	}
}

// sameComputer needs both ends to be loopback. A tunnel on this computer also connects from
// loopback, but it asks for its public host name or says who it speaks for.
func sameComputer(r *http.Request) bool {
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "Forwarded", "X-Real-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	return loopback(r.RemoteAddr) && loopback(r.Host)
}

func loopback(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
