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

func TestStoryRevisionTracksSeparatelyFromMainRevision(t *testing.T) {
	t.Parallel()
	ledger := revision.New(nil)
	srv, storyRev := ledger.StoryVersion()
	if srv == "" || storyRev != 0 {
		t.Fatalf("initial StoryVersion = (%q, %d)", srv, storyRev)
	}
	ledger.BumpData()
	if _, got := ledger.StoryVersion(); ledger.Revision() != 1 || got != 0 {
		t.Fatalf("BumpData moved StoryVersion: rev=%d story=%d", ledger.Revision(), got)
	}
	ledger.BumpStory()
	srv2, storyRev2 := ledger.StoryVersion()
	if ledger.Revision() != 1 || srv2 != srv || storyRev2 != 1 {
		t.Fatalf("BumpStory: rev=%d StoryVersion=(%q, %d), want (%q, 1)", ledger.Revision(), srv2, storyRev2, srv)
	}
}
