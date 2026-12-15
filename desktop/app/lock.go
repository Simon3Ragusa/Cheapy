package app

import (
	"os"
	"path/filepath"
	"time"

	"Cheapy/i18n"
)

// lockWait: how long a new copy waits for the old one to release the data (restart after an update).
var lockWait = 8 * time.Second

// ErrAlreadyOpen: another copy of Cheapy (window or browser version) already uses the same data.
var ErrAlreadyOpen = i18n.Err("app.already_open")

// lockData takes an exclusive lock on the data folder for the whole life of the process.
// The system releases it by itself if the program closes or crashes, so it is never left behind.
func lockData(home string) (*os.File, error) {
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, err
	}
	// personal data: readable only by the user (also the folders created by previous versions)
	os.Chmod(home, 0o700)
	f, err := os.OpenFile(filepath.Join(home, ".in_uso"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	// after an update the old copy may take a moment to close: retry for a few seconds
	err = lockFile(f)
	for until := time.Now().Add(lockWait); err != nil && time.Now().Before(until); {
		time.Sleep(500 * time.Millisecond)
		err = lockFile(f)
	}
	if err != nil {
		f.Close()
		return nil, ErrAlreadyOpen
	}
	return f, nil
}
