package panel

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBotModeRoute(t *testing.T) {
	var asked []string
	h := New(Options{Code: "secret", BotMode: func(_ *http.Request, id int64, mode string) error {
		if id == 2 {
			return errors.New("not yours")
		}
		asked = append(asked, mode)
		return nil
	}})
	cases := []struct {
		body string
		want int
	}{
		{`{"id":1,"mode":"bot_talk"}`, http.StatusOK},
		{`{"id":1,"mode":"inline"}`, http.StatusOK},
		{`{"id":2,"mode":"inline"}`, http.StatusBadRequest},
		{`{"id":1,"mode":"privacy"}`, http.StatusNotFound},
		{`{"mode":"inline"}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/panel/bots/mode?code=secret", strings.NewReader(c.body)))
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.body, rec.Code, c.want)
		}
	}
	if len(asked) != 2 {
		t.Errorf("asked for %v", asked)
	}
}
