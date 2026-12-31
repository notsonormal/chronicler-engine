package storesuite

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func lockGroup() group {
	return group{
		Name: "lock",
		Scenarios: []scenario{
			{Name: "flock_exclusive_and_idempotent_close", Run: testFlockAndClose},
			{Name: "concurrent_reads_and_writes", Run: testConcurrentReadsWrites},
		},
	}
}

func testFlockAndClose(t *testing.T, design storetest.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "locked.db")
	opts := ports.Options{Shipped: storetest.DefaultShipped()}
	s1, err := design.OpenSQLite(ctx, path, opts)
	storetest.WantOK(t, "first OpenSQLite", err)
	t.Cleanup(func() { _ = s1.Close() })

	start := time.Now()
	s2, err := design.OpenSQLite(ctx, path, opts)
	elapsed := time.Since(start)
	if s2 != nil {
		_ = s2.Close()
		_ = s1.Close()
		t.Fatal("second concurrent OpenSQLite succeeded")
	}
	storetest.WantErr(t, "second OpenSQLite locked", err, ports.ErrDatabaseLocked)
	if elapsed >= 2*time.Second {
		t.Fatalf("second OpenSQLite took %v (expected immediate failure without busy_timeout)", elapsed)
	}

	storetest.WantOK(t, "first Close", s1.Close())
	storetest.WantOK(t, "second Close", s1.Close())
	if _, err := os.Stat(path + ".lock"); err != nil {
		t.Fatalf("expected lock file %s.lock to remain after Close: %v", path, err)
	}
	s3, err := design.OpenSQLite(ctx, path, opts)
	storetest.WantOK(t, "reopen after Close", err)
	storetest.WantOK(t, "close s3", s3.Close())
}

func testConcurrentReadsWrites(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-race", DisplayName: "Race", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		const workers = 6
		const iters = 10
		errs := make(chan error, workers*iters*2)
		var wg sync.WaitGroup
		for w := range workers {
			wg.Add(2)
			go func(worker int) {
				defer wg.Done()
				for i := range iters {
					err := env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
						_, e := tx.SaveText(story.NewMessage{
							Kind:  story.MessageTypedInput,
							Swipe: story.NewSwipe{Text: fmt.Sprintf("w%d-i%d", worker, i)},
						})
						return e
					})
					if err != nil {
						errs <- fmt.Errorf("update w%d i%d: %w", worker, i, err)
						return
					}
					if _, err := env.Store.RecordCall(ctx, story.LLMMessage{
						GameID: storetest.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration,
						ParsedText: fmt.Sprintf("r-%d-%d", worker, i),
					}); err != nil {
						errs <- fmt.Errorf("record w%d i%d: %w", worker, i, err)
						return
					}
				}
			}(w)
			go func() {
				defer wg.Done()
				for range iters {
					if _, err := env.Store.Story(ctx, gid); err != nil {
						errs <- fmt.Errorf("story read: %w", err)
						return
					}
					if _, err := env.Store.GameRecords(ctx, gid); err != nil {
						errs <- fmt.Errorf("export read: %w", err)
						return
					}
					if _, err := env.Store.NewestPerRole(ctx); err != nil {
						errs <- fmt.Errorf("newest read: %w", err)
						return
					}
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Error(err)
		}
		story, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "final Story", err)
		wantMsgs := 1 + workers*iters
		if len(story) != wantMsgs {
			t.Fatalf("final Story len = %d, want %d", len(story), wantMsgs)
		}
	})
}
