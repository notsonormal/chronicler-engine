package memstore

import (
	"context"
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestOpenFromSnapshotExactByteLimit(t *testing.T) {
	t.Parallel()

	cache, err := PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)

	base, err := OpenSnapshotStore(Config{Shipped: cache})
	storetest.WantOK(t, "OpenSnapshotStore", err)

	img := storetest.MakeImage(world.ImagePNG, []byte("exact-byte-limit-payload"))
	storetest.WantOK(t, "PutImage", storetest.PutImage(context.Background(), base, img))

	snap, _ := base.Snapshot()
	unbounded, err := OpenFromSnapshot(Config{Shipped: cache}, snap)
	storetest.WantOK(t, "OpenFromSnapshot unbounded", err)
	exact := unbounded.usedBytesLocked()
	if exact <= 0 {
		t.Fatalf("usedBytesLocked() = %d, want > 0", exact)
	}

	if _, err := OpenFromSnapshot(Config{Shipped: cache, MaxBytes: exact}, snap); err != nil {
		t.Fatalf("OpenFromSnapshot at exact MaxBytes (%d) failed: %v", exact, err)
	}
	if _, err := OpenFromSnapshot(Config{Shipped: cache, MaxBytes: exact - 1}, snap); !errors.Is(err, ports.ErrStorageLimit) {
		t.Fatalf("OpenFromSnapshot at MaxBytes-1 (%d) got %v, want ErrStorageLimit", exact-1, err)
	}
}
