package backup

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type view struct {
	On     bool   `json:"on"`
	LastAt string `json:"last_at,omitempty"`
	Size   int    `json:"size"`
	Error  string `json:"error,omitempty"`
}

// Mount adds the routes under prefix, behind guard.
func (s *Service) Mount(mux *http.ServeMux, prefix string, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET "+prefix+"/backup", guard(s.handleView))
	mux.HandleFunc("POST "+prefix+"/backup", guard(s.handleTurn))
	mux.HandleFunc("POST "+prefix+"/backup/now", guard(s.handleNow))
}

func (s *Service) handleView(w http.ResponseWriter, _ *http.Request) {
	st := s.current()
	out := view{On: st.on(), Error: st.Error}
	if n := len(st.Copies); n > 0 {
		out.LastAt, out.Size = st.Copies[n-1].At.Format(time.RFC3339), st.Copies[n-1].Size
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Service) handleTurn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On *bool `json:"on"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.On == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return
	}
	s.finish(w, s.Turn(*body.On))
}

func (s *Service) handleNow(w http.ResponseWriter, r *http.Request) {
	s.finish(w, s.Run(r.Context()))
}

func (s *Service) finish(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case errors.Is(err, errOff):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		s.o.Log.Error("backup request failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
