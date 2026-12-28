//go:build unix

package sqlite

import (
	"errors"
	"os"
	"syscall"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// acquireLock takes an exclusive non-blocking flock on path. flock is per open file description,
// so contention inside one process is detected as well.
func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ports.ErrDatabaseLocked
		}
		return nil, err
	}
	return f, nil
}

// releaseLock unlocks before it closes. A child process holds a copy of the file description
// between its fork and its exec, and closing alone leaves the flock held as long as a copy is open.
func releaseLock(f *os.File) error {
	unlockErr := syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return errors.Join(unlockErr, f.Close())
}
