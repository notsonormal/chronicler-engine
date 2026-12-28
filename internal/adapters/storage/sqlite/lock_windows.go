//go:build windows

package sqlite

import (
	"errors"
	"os"
	"syscall"
	"unsafe"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

var (
	modkernel32      = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = modkernel32.NewProc("LockFileEx")
	procUnlockFileEx = modkernel32.NewProc("UnlockFileEx")
)

const (
	lockfileFailImmediately = 0x00000001
	lockfileExclusiveLock   = 0x00000002
	errLockViolation        = syscall.Errno(33) // ERROR_LOCK_VIOLATION
)

// acquireLock takes an exclusive non-blocking byte-range lock on path. Windows file locks
// are per-handle, so contention inside one process is detected as well.
func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	var overlapped syscall.Overlapped
	r1, _, callErr := procLockFileEx.Call(
		f.Fd(),
		lockfileExclusiveLock|lockfileFailImmediately,
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if r1 == 0 {
		_ = f.Close()
		if errors.Is(callErr, errLockViolation) {
			return nil, ports.ErrDatabaseLocked
		}
		return nil, callErr
	}
	return f, nil
}

// releaseLock unlocks the byte range before closing the handle so Windows
// releases the lock synchronously.
func releaseLock(f *os.File) error {
	var overlapped syscall.Overlapped
	r1, _, callErr := procUnlockFileEx.Call(
		f.Fd(),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	closeErr := f.Close()
	if r1 == 0 {
		return errors.Join(callErr, closeErr)
	}
	return closeErr
}
