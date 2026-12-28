package revision_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/revision"
)

func TestStampMovesOnEveryBumpAndKeepsTheServer(t *testing.T) {
	t.Parallel()
	ledger := revision.New(nil)
	before := ledger.Stamp()
	ledger.BumpData()
	after := ledger.Stamp()
	if before == after {
		t.Fatal("the stamp did not move")
	}
	if !strings.HasSuffix(after, ":1") || ledger.Revision() != 1 {
		t.Fatalf("stamp %q, revision %d", after, ledger.Revision())
	}
}

func TestTwoLedgersHaveTwoServers(t *testing.T) {
	t.Parallel()
	first, second := revision.New(nil), revision.New(nil)
	if first.Stamp() == second.Stamp() {
		t.Fatal("same server id")
	}
}

func TestBumpsFromManyGoroutinesAreAllCounted(t *testing.T) {
	t.Parallel()
	ledger := revision.New(nil)
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() { defer wg.Done(); ledger.BumpData() }()
	}
	wg.Wait()
	if ledger.Revision() != 50 {
		t.Fatalf("got %d", ledger.Revision())
	}
}
