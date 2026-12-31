//go:build unix

package sqlite

import (
	"path/filepath"
	"syscall"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// A child process holds a copy of the lock's file description between its fork and its exec.
// The test holds such a copy itself, so it does not depend on the timing of a child.
func TestCloseReleasesTheLockWhileACopyOfItsFileDescriptorIsOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "copy.db")
	opts := ports.Options{Shipped: storetest.DefaultShipped()}
	st, err := OpenSQLite(t.Context(), path, opts)
	storetest.WantOK(t, "open", err)
	held, ok := st.(*store)
	if !ok {
		t.Fatalf("store is %T", st)
	}
	copied, err := syscall.Dup(int(held.lock.Fd()))
	storetest.WantOK(t, "copy the descriptor", err)
	defer func() { _ = syscall.Close(copied) }()
	storetest.WantOK(t, "close", st.Close())

	again, err := OpenSQLite(t.Context(), path, opts)
	storetest.WantOK(t, "open again", err)
	storetest.WantOK(t, "close again", again.Close())
}
