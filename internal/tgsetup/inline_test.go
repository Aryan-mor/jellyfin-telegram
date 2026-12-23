package tgsetup

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type scriptChat struct {
	replies []string
	sent    []string
}

func (s *scriptChat) Send(_ context.Context, text string) (int, error) {
	s.sent = append(s.sent, text)
	return len(s.sent), nil
}

func (s *scriptChat) Reply(_ context.Context, after int) (string, error) {
	if after <= 0 || after > len(s.replies) {
		return "", ErrBotFatherSilent
	}
	return s.replies[after-1], nil
}

func TestEnableInlineSendsSetInlineAndPlaceholder(t *testing.T) {
	c := &scriptChat{
		replies: []string{
			"No active command to cancel.",
			"Choose a bot to change inline mode.",
			"Inline mode is now enabled. Send me a new placeholder.",
			"Success! Inline settings updated.",
		},
	}
	if err := EnableInline(context.Background(), c, "@kino_test_bot", ""); err != nil {
		t.Fatal(err)
	}
	want := []string{"/cancel", "/setinline", "@kino_test_bot", DefaultInlinePlaceholder}
	if !slices.Equal(c.sent, want) {
		t.Fatalf("sent %v, want %v", c.sent, want)
	}
}

func TestEnableInlineRefusesAStranger(t *testing.T) {
	c := &scriptChat{
		replies: []string{
			"No active command to cancel.",
			"Choose a bot to change inline mode.",
			"Invalid bot selected.",
		},
	}
	if err := EnableInline(context.Background(), c, "stranger_bot", "Search..."); !errors.Is(err, ErrNotOwner) {
		t.Fatalf("err = %v, want ErrNotOwner", err)
	}
}
