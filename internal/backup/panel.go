package backup

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// maxUpload bounds a restore. The file travels as base64 inside JSON.
const maxUpload = 128 << 20

type view struct {
	On     bool   `json:"on"`
	LastAt string `json:"last_at,omitempty"`
	Size   int    `json:"size"`
	Copies int    `json:"copies"`
	Error  string `json:"error,omitempty"`
}

// Mount adds the routes under prefix, behind guard.
func (s *Service) Mount(mux *http.ServeMux, prefix string, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET "+prefix+"/backup", guard(s.handleView))
	mux.HandleFunc("POST "+prefix+"/backup", guard(s.handleTurn))
	mux.HandleFunc("POST "+prefix+"/backup/now", guard(s.handleNow))
	mux.HandleFunc("POST "+prefix+"/backup/restore", guard(s.handleRestore))
}

func (s *Service) handleView(w http.ResponseWriter, _ *http.Request) {
	st := s.current()
	out := view{On: st.On, Copies: len(st.Copies), Error: st.Error}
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
		refuse(w, http.StatusBadRequest, "bad request")
		return
	}
	s.finish(w, s.Turn(r.Context(), *body.On), false)
}

func (s *Service) handleNow(w http.ResponseWriter, r *http.Request) {
	s.finish(w, s.Run(r.Context()), false)
}

func (s *Service) handleRestore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		File []byte `json:"file"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxUpload)).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "the file cannot be read")
		return
	}
	s.finish(w, s.Restore(r.Context(), body.File), true)
}

// finish answers a change. restart tells the app that it counts after the next start.
func (s *Service) finish(w http.ResponseWriter, err error, restart bool) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "restart": restart})
	case errors.Is(err, ErrOff), errors.Is(err, ErrNoAccount), errors.Is(err, ErrKey), errors.Is(err, ErrNotBackup):
		refuse(w, http.StatusBadRequest, err.Error())
	default:
		s.o.Log.Error("backup request failed", "err", err)
		refuse(w, http.StatusInternalServerError, err.Error())
	}
}

func refuse(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
