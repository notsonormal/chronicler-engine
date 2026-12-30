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
		memstore.AssertCommits(t, "after open/migrations/seed", env.Commits, 0)

		_, _ = env.Store.Worlds(ctx)
		_, _ = env.Store.Personas(ctx)
		_, _ = env.Store.Presets(ctx)
		_, _ = env.Store.Settings(ctx)
		_, _, _ = env.Store.ActiveGame(ctx)
		_, _ = env.Store.ListAllGameIDs(ctx)
		_, _ = env.Store.ListAllLLMMessages(ctx)
		_, _ = env.Store.NewestPerRole(ctx)
		memstore.AssertCommits(t, "reads", env.Commits, 0)

		memstore.WantOK(t, "DeleteGame missing", env.Store.DeleteGame(ctx, 999))
		memstore.AssertCommits(t, "DeleteGame missing", env.Commits, 0)

		n, err := env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "Prune empty", err)
		if n != 0 {
			t.Fatalf("Prune empty deleted %d", n)
		}
		memstore.AssertCommits(t, "Prune 0 rows", env.Commits, 0)

		p, err := env.Store.PurgeLLMPrompts(ctx, nil)
		memstore.WantOK(t, "Purge empty", err)
		if p != 0 {
			t.Fatalf("Purge empty modified %d", p)
		}
		memstore.AssertCommits(t, "Purge 0 rows", env.Commits, 0)

		img := memstore.MakeImage(world.ImagePNG, []byte("commit-img"))
		memstore.WantOK(t, "PutImage new", env.Store.PutImage(ctx, img))
		memstore.AssertCommits(t, "PutImage new", env.Commits, 1)
		memstore.WantOK(t, "PutImage dup", env.Store.PutImage(ctx, img))
		memstore.AssertCommits(t, "PutImage dup", env.Commits, 0)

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

		memstore.WantOK(t, "read-only Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.Game()
			if e != nil {
				return e
			}
			_, e = tx.Story()
			return e
		}))
		memstore.AssertCommits(t, "read-only Update", env.Commits, 0)

		memstore.WantOK(t, "multi-write Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi"}}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))
		memstore.AssertCommits(t, "multi-write Update", env.Commits, 1)

		memstore.WantOK(t, "empty saves", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			msgs, e := tx.Story()
			if e != nil {
				return e
			}
			first := msgs[0].ID
			entries, e := tx.SaveMemoryEntries(first, 0, nil)
			if e != nil || entries != nil {
				t.Errorf("empty SaveMemoryEntries = (%v, %v), want (nil, nil)", entries, e)
			}
			changes, e := tx.SaveCardChanges(first, 0, []story.NewCardChange{})
			if e != nil || changes != nil {
				t.Errorf("empty SaveCardChanges = (%v, %v), want (nil, nil)", changes, e)
			}
			return nil
		}))
		memstore.AssertCommits(t, "empty saves", env.Commits, 0)

		for _, w := range []struct {
			name  string
			write func() error
		}{
			{"SetActiveGame", func() error { return env.Store.SetActiveGame(ctx, gid) }},
			{"ResetGame", func() (err error) { gid, err = env.Store.ResetGame(ctx, gid, "g-tx-2"); return err }},
			{"SetModeDefault", func() error { return env.Store.SetModeDefault(ctx, world.ModeNovel, "sys-default") }},
			{"SaveTriggers of a shipped World", func() error { return env.Store.SaveTriggers(ctx, "alpha", nil) }},
			{"SaveTriggers of a stored World", func() error { return env.Store.SaveTriggers(ctx, "alpha", nil) }},
			{"DeleteCharacter", func() error { return env.Store.DeleteCharacter(ctx, "alpha", "bram") }},
			{"DeletePersona", func() error { return env.Store.DeletePersona(ctx, "traveler-free") }},
		} {
			memstore.WantOK(t, w.name, w.write())
			memstore.AssertCommits(t, w.name, env.Commits, 1)
		}

		_, err = env.Store.GameRecords(ctx, gid)
		memstore.WantOK(t, "GameRecords", err)
		memstore.AssertCommits(t, "GameRecords", env.Commits, 0)
	})
}

func testRollbackAndMissingGame(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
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
