package tgsetup

import (
	"context"
	"errors"
	"strings"
)

// DefaultInlinePlaceholder is the hint Telegram shows in the input bar after @botname.
const DefaultInlinePlaceholder = "Search movie or series..."

// EnableInline turns on inline mode for a bot this account owns via @BotFather /setinline.
func EnableInline(ctx context.Context, c Chat, username, placeholder string) error {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if name == "" {
		return errors.New("bot username is empty")
	}
	placeholder = strings.TrimSpace(placeholder)
	if placeholder == "" {
		placeholder = DefaultInlinePlaceholder
	}
	_, _ = say(ctx, c, "/cancel")
	if _, err := say(ctx, c, "/setinline"); err != nil {
		return err
	}
	if _, err := say(ctx, c, "@"+name); err != nil {
		return err
	}
	if _, err := say(ctx, c, placeholder); err != nil {
		return err
	}
	return nil
}
