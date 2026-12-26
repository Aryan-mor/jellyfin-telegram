package tmdb

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestPlacesAskOnceAndReportFailures(t *testing.T) {
	calls, down := 0, true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch {
		case down:
			w.WriteHeader(http.StatusBadGateway)
		case r.URL.Path == "/tv/7":
			_, _ = w.Write([]byte(`{"origin_country":["kr"],"production_countries":[{"iso_3166_1":"KR"},{"iso_3166_1":"US"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	p := &Places{Client: &Client{Key: "k", Base: srv.URL}}
	if codes, err := p.Codes(t.Context(), 7, true); err == nil {
		t.Fatalf("a failed lookup gave %v", codes)
	}
	down = false
	for range 2 {
		if codes, err := p.Codes(t.Context(), 7, true); err != nil || !slices.Equal(codes, []string{"KR", "US"}) {
			t.Errorf("series = %v, %v", codes, err)
		}
		if codes, err := p.Codes(t.Context(), 7, false); err != nil || codes != nil {
			t.Errorf("unknown film = %v, %v", codes, err)
		}
	}
	if calls != 3 {
		t.Errorf("TMDB was asked %d times", calls)
	}
}
