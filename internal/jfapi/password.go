package jfapi

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	hashScheme = "pbkdf2-sha256"
	saltBytes  = 16
	keyBytes   = 32
	// maxHashing bounds how many passwords are checked at once. Each check is slow on purpose, so
	// a flood of sign-ins could otherwise take every processor from playback.
	maxHashing = 2
)

// hashRounds is stored with each hash, so raising it later keeps old passwords working. Tests
// lower it.
var hashRounds = 600_000

var hashing = make(chan struct{}, maxHashing)

func derive(password string, salt []byte, rounds int) ([]byte, error) {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return pbkdf2.Key(sha256.New, password, salt, rounds, keyBytes)
}

// hashPassword returns scheme$rounds$salt$key.
func hashPassword(password string) (string, error) {
	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt)
	key, err := derive(password, salt, hashRounds)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return fmt.Sprintf("%s$%d$%s$%s", hashScheme, hashRounds, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

func verifyPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != hashScheme {
		return false
	}
	rounds, err1 := strconv.Atoi(parts[1])
	salt, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err3 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil || err3 != nil {
		return false
	}
	got, err := derive(password, salt, rounds)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// unknownUserHash is a hash no password fits.
var unknownUserHash = sync.OnceValue(func() string {
	hash, _ := hashPassword(randomHex(16))
	return hash
})
