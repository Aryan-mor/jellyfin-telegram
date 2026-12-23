package backup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const (
	stagedSuffix = ".restore"
	// ReplacedSuffix marks the database that a restore put aside.
	ReplacedSuffix = ".before-restore"
)

// journals are the files SQLite keeps beside a database. They belong to it and move with it.
var journals = []string{"", "-wal", "-shm"}

// Apply puts a restored database in place. Call it before the database is opened. The earlier one
// stays beside it. outdated is a file that described the earlier database and is removed. applied
// is false when no restore is waiting. After an error the restore still waits for the next start.
func Apply(database, outdated string) (applied bool, err error) {
	staged := database + stagedSuffix
	if _, err := os.Stat(staged); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err := putAside(database); err != nil {
		return false, fmt.Errorf("put the old database aside: %w", err)
	}
	if err := removeOld(outdated); err != nil {
		return false, err
	}
	if err := os.Rename(staged, database); err != nil {
		return false, fmt.Errorf("put the restored database in place: %w", err)
	}
	return true, nil
}

// putAside moves a database away. A start that was cut short may have moved only a part of it, and
// that part is not removed then.
func putAside(database string) error {
	aside := database + ReplacedSuffix
	if _, err := os.Stat(database); err == nil {
		for _, part := range journals {
			if err := removeOld(aside + part); err != nil {
				return err
			}
		}
	}
	for _, part := range journals {
		if err := os.Rename(database+part, aside+part); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func removeOld(file string) error {
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
