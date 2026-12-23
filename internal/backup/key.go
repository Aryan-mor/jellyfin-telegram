package backup

import (
	"context"
	"errors"
)

// ErrNoAccount means nobody is signed in to Telegram, so there is no place for the key.
var ErrNoAccount = errors.New("sign in to a Telegram account first, the key of the backup is kept there")

// HeldKey is a key, and the message of the account that holds it.
type HeldKey struct {
	Key     string `json:"key"`
	Account int64  `json:"account"`
	Message int    `json:"message"`
}

// Vault keeps keys where only the owner of a signed-in Telegram account can read them. The id of the
// account would not do as a key, because everyone in the channel can see it.
type Vault interface {
	// Find returns the keys of every signed-in account. It may return some of them with an error.
	Find(ctx context.Context) ([]HeldKey, error)
	// Keep stores a key in one account.
	Keep(ctx context.Context, key string) (HeldKey, error)
	// Holds reports whether the key is still there. It is false too when that account signed out.
	Holds(ctx context.Context, held HeldKey) (bool, error)
}

// secureKey returns the key for new backups, after making sure it can be found without this disk.
func (s *Service) secureKey(ctx context.Context) (string, error) {
	own := s.current().Key
	if own.Key != "" {
		if ok, err := s.o.Vault.Holds(ctx, own); err != nil || ok {
			return own.Key, err
		}
	}
	found, err := s.o.Vault.Find(ctx)
	for _, held := range found {
		if own.Key == "" || held.Key == own.Key {
			return held.Key, s.remember(held)
		}
	}
	if err != nil {
		return "", err
	}
	if own.Key == "" {
		own.Key = newKey()
	}
	return s.keep(ctx, own.Key)
}

func (s *Service) keep(ctx context.Context, key string) (string, error) {
	held, err := s.o.Vault.Keep(ctx, key)
	if err != nil {
		return "", err
	}
	return key, s.remember(held)
}

func (s *Service) remember(held HeldKey) error {
	return s.change(func(st *state) { st.Key = held })
}

// open decrypts a file with the key of this server, or else with one from the signed-in accounts.
func (s *Service) open(ctx context.Context, file []byte) ([]byte, error) {
	if own := s.current().Key.Key; own != "" {
		if database, err := unseal(own, file); !errors.Is(err, ErrKey) {
			return database, err
		}
	}
	found, findErr := s.o.Vault.Find(ctx)
	for _, held := range found {
		if database, err := unseal(held.Key, file); !errors.Is(err, ErrKey) {
			return database, err
		}
	}
	if findErr != nil {
		return nil, findErr
	}
	return nil, ErrKey
}
