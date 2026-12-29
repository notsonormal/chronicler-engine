package storesuite

import (
	"context"
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func txGroup() group {
	return group{
		Name: "tx",
		Scenarios: []scenario{
			{Name: "on_commit_counts_and_reentrant_read", Covers: "S5", Run: testOnCommitCounts},
			{Name: "rollback_on_error_panic_and_missing_game", Covers: "S6", Run: testRollbackAndMissingGame},
		},
	}
}

func testOnCommitCounts(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		// Open, migrations, and boot Settings seeding must fire 0 commits.
		memstore.AssertCommits(t, "after open/migrations/seed", env.Commits, 0)

		// Reads fire 0 commits.
		_, _ = env.Store.Worlds(ctx)
		_, _ = env.Store.Personas(ctx)
		_, _ = env.Store.Presets(ctx)
		_, _ = env.Store.Settings(ctx)
		_, _, _ = env.Store.ActiveGame(ctx)
		_, _ = env.Store.ListAllGameIDs(ctx)
		_, _ = env.Store.ListAllLLMMessages(ctx)
		_, _ = env.Store.NewestPerRole(ctx)
		memstore.AssertCommits(t, "reads", env.Commits, 0)

		// DeleteGame on missing ID: 0 commits.
		memstore.WantOK(t, "DeleteGame missing", env.Store.DeleteGame(ctx, 999))
		memstore.AssertCommits(t, "DeleteGame missing", env.Commits, 0)

		// PruneLLMMessages deleting 0 rows: 0 commits.
		n, err := env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "Prune empty", err)
		if n != 0 {
			t.Fatalf("Prune empty deleted %d", n)
		}
		memstore.AssertCommits(t, "Prune 0 rows", env.Commits, 0)

		// PurgeLLMPrompts modifying 0 rows: 0 commits.
		p, err := env.Store.PurgeLLMPrompts(ctx, nil)
		memstore.WantOK(t, "Purge empty", err)
		if p != 0 {
			t.Fatalf("Purge empty modified %d", p)
		}
		memstore.AssertCommits(t, "Purge 0 rows", env.Commits, 0)

		// PutImage new = 1 commit, duplicate = 0 commits.
		img := memstore.MakeImage(world.ImagePNG, []byte("commit-img"))
		memstore.WantOK(t, "PutImage new", env.Store.PutImage(ctx, img))
		memstore.AssertCommits(t, "PutImage new", env.Commits, 1)
		memstore.WantOK(t, "PutImage dup", env.Store.PutImage(ctx, img))
		memstore.AssertCommits(t, "PutImage dup", env.Commits, 0)

		// CreateGame = 1 commit, and reading inside OnCommit must not deadlock.
		var readErr error
		env.Commits.SetHook(func() {
			_, readErr = env.Store.Worlds(ctx)
		})
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-tx", DisplayName: "TX", Settings: memstore.SampleGameSettings(),
		})
		env.Commits.SetHook(nil)
		memstore.WantOK(t, "CreateGame", err)
		memstore.WantOK(t, "read inside OnCommit", readErr)
		memstore.AssertCommits(t, "CreateGame", env.Commits, 1)

		// Read-only Update fires 0 commits.
		memstore.WantOK(t, "read-only Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.Game()
			if e != nil {
				return e
			}
			_, e = tx.Story()
			return e
		}))
		memstore.AssertCommits(t, "read-only Update", env.Commits, 0)

		// Multi-write Update fires exactly 1 commit.
		memstore.WantOK(t, "multi-write Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi"}}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))
		memstore.AssertCommits(t, "multi-write Update", env.Commits, 1)

		// GameRecords read fires 0 commits.
		_, err = env.Store.GameRecords(ctx, gid)
		memstore.WantOK(t, "GameRecords", err)
		memstore.AssertCommits(t, "GameRecords", env.Commits, 0)
	})
}

func testRollbackAndMissingGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		// Missing Game returns *ReadError{Record: RecordGame, Err: ErrNotFound} without invoking fn.
		called := false
		err := env.Store.Update(ctx, 9999, func(ports.GameTx) error {
			called = true
			return nil
		})
		memstore.WantReadErr(t, "Update missing game", err, failure.RecordGame, errtext.ErrNotFound)
		if called {
			t.Fatal("Update invoked fn for missing game")
		}

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rb", DisplayName: "RB", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)
		env.Commits.Reset()

		// Returned error rolls back every write in the transaction and fires 0 commits.
		sentinel := errors.New("abort tx")
		err = env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "ghost"}}); e != nil {
				return e
			}
			if e := tx.SetFailure(&failure.Failure{Line: "ghost"}); e != nil {
				return e
			}
			return sentinel
		})
		memstore.WantErr(t, "Update error rollback", err, sentinel)
		memstore.AssertCommits(t, "Update error rollback", env.Commits, 0)

		msgs, err := env.Store.Story(ctx, gid)
		memstore.WantOK(t, "Story after error", err)
		g, err := env.Store.Game(ctx, gid)
		memstore.WantOK(t, "Game after error", err)
		if len(msgs) != 1 || g.Failure != nil {
			t.Fatalf("error rollback leaked state: story=%d failure=%+v", len(msgs), g.Failure)
		}

		// Panic rolls back every write, fires 0 commits, and re-panics the exact value.
		const boom = "boom-panic"
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
				if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "panic-ghost"}}); e != nil {
					return e
				}
				panic(boom)
			})
		}()
		if recovered != boom {
			t.Fatalf("Update panic recovered %v, want %q", recovered, boom)
		}
		memstore.AssertCommits(t, "Update panic rollback", env.Commits, 0)
		msgs, err = env.Store.Story(ctx, gid)
		memstore.WantOK(t, "Story after panic", err)
		if len(msgs) != 1 {
			t.Fatalf("panic rollback leaked message: len=%d", len(msgs))
		}
	})
}
