//go:build !windows

package main

import (
	"context"
	"errors"
	"log/slog"
)

// ensureAutostart leaves this to the installer, which makes a systemd service.
func ensureAutostart(context.Context, string, *slog.Logger) {}

func runAutostart(context.Context, string, []string) error {
	return errors.New("this command is for Windows. On Linux the installer makes a systemd service")
}
