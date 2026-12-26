package jfapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	// keepAliveSeconds is how long a client may stay silent. It answers at half that time.
	keepAliveSeconds = 60
	socketWrite      = 10 * time.Second
	maxSocketMessage = 64 << 10
)

type socketMessage struct {
	// ID is new for every message. The Android TV app closes itself when it is missing.
	ID   string `json:"MessageId"`
	Type string `json:"MessageType"`
	Data any    `json:"Data,omitempty"`
}

// handleSocket keeps the connection apps open for live updates and tells them when the library
// changed. An app that cannot connect reports the server as unreachable or keeps trying.
func (s *Server) handleSocket(w http.ResponseWriter, r *http.Request) {
	// The token is the permission here and a browser never adds one by itself, so another origin
	// gains nothing.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return // Accept has answered
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxSocketMessage)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	if send(ctx, conn, socketMessage{Type: "ForceKeepAlive", Data: keepAliveSeconds}) != nil {
		return
	}
	go pingUntilGone(ctx, cancel, conn)
	go s.pushChanges(ctx, cancel, conn)
	for {
		_, raw, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var m socketMessage
		if json.Unmarshal(raw, &m) == nil && m.Type == "KeepAlive" {
			if send(ctx, conn, socketMessage{Type: "KeepAlive"}) != nil {
				return
			}
		}
	}
}

// pingUntilGone ends the connection of a client that went away without saying so.
func pingUntilGone(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	defer cancel()
	tick := time.NewTicker(keepAliveSeconds * time.Second / 2)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			pctx, stop := context.WithTimeout(ctx, socketWrite)
			err := conn.Ping(pctx)
			stop()
			if err != nil {
				return
			}
		}
	}
}

func send(ctx context.Context, conn *websocket.Conn, m socketMessage) error {
	m.ID = randomHex(16)
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, socketWrite)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, raw)
}
