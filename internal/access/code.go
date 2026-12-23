// Package access lets the desktop app reach a running service. The service keeps one secret code.
// An app on the same computer asks for it; an app on another computer gets it from its user.
package access

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const codeBytes = 16

// Code returns the secret kept next to the settings file, and makes one the first time. It stays the
// same after a restart, so an app connected from another computer keeps working.
func Code(envPath string) (string, error) {
	path := filepath.Join(filepath.Dir(envPath), "panel.code")
	raw, err := os.ReadFile(path)
	if err == nil {
		if code := strings.TrimSpace(string(raw)); valid(code) {
			return code, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	fresh := make([]byte, codeBytes)
	if _, err := rand.Read(fresh); err != nil {
		return "", err
	}
	code := hex.EncodeToString(fresh)
	return code, os.WriteFile(path, []byte(code+"\n"), 0o600)
}

func valid(code string) bool {
	raw, err := hex.DecodeString(code)
	return err == nil && len(raw) == codeBytes
}
