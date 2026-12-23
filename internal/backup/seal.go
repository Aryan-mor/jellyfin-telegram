package backup

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

const (
	// header starts every backup file. A later format gets another number.
	header  = "KINOBAK1"
	keyInfo = "kino backup"
	// maxDatabase bounds what a damaged or hostile file can unpack to.
	maxDatabase = 1 << 30
)

var (
	// ErrNotBackup means the file was not made by this package.
	ErrNotBackup = errors.New("this file is not a Kino backup")
	// ErrKey means no signed-in account holds the key, or the file was changed.
	ErrKey = errors.New("no key fits this file. Sign in with the Telegram account that made the backup, then try again")
)

// newKey makes a random key. rand.Text holds at least 128 random bits.
func newKey() string { return rand.Text() }

func cipherFor(key string) (cipher.AEAD, error) {
	// The key is random, so it needs no slow hash.
	secret, err := hkdf.Key(sha256.New, []byte(key), nil, keyInfo, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// seal packs and encrypts a database.
func seal(key string, database []byte) ([]byte, error) {
	aead, err := cipherFor(key)
	if err != nil {
		return nil, err
	}
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	if _, err := z.Write(database); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return aead.Seal([]byte(header), nil, packed.Bytes(), []byte(header)), nil
}

// unseal gives the database back.
func unseal(key string, file []byte) ([]byte, error) {
	body, ok := bytes.CutPrefix(file, []byte(header))
	if !ok {
		return nil, ErrNotBackup
	}
	aead, err := cipherFor(key)
	if err != nil {
		return nil, err
	}
	packed, err := aead.Open(nil, nil, body, []byte(header))
	if err != nil {
		return nil, ErrKey
	}
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("unpack the backup: %w", err)
	}
	database, err := io.ReadAll(io.LimitReader(z, maxDatabase+1))
	if err != nil {
		return nil, fmt.Errorf("unpack the backup: %w", err)
	}
	if len(database) > maxDatabase {
		return nil, errors.New("the backup is too large")
	}
	return database, nil
}
