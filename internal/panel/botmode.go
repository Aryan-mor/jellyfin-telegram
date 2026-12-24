package panel

import (
	"encoding/json"
	"net/http"
)

// The @BotFather switches of a bot, and what is known about each.
const (
	BotModeTalk   = "bot_talk"
	BotModeInline = "inline"

	BotModeOn       = "on"
	BotModeNotOwner = "not_owner"
	BotModeUnknown  = "unknown"
)

func (p *panel) handleBotMode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID   int64  `json:"id"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == 0 {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if p.o.BotMode == nil || (body.Mode != BotModeTalk && body.Mode != BotModeInline) {
		writeError(w, http.StatusNotFound, "unknown setting")
		return
	}
	if err := p.o.BotMode(r, body.ID, body.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
