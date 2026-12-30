package storesuite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func txGroup() group {
	return group{
		Name: "tx",
		Scenarios: []scenario{
			{Name: "on_commit_counts_and_reentrant_read", Covers: "S5", Run: testOnCommitCounts},
			{Name: "on_story_commit_contract", Covers: "S5", Run: testOnStoryCommitContract},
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
			if e := tx.SavePlayerChanges(); e != nil {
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
			cuts, e := tx.SaveHistoryCuts(first, 0, nil)
			if e != nil || cuts != nil {
				t.Errorf("empty SaveHistoryCuts = (%v, %v), want (nil, nil)", cuts, e)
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

func testOnStoryCommitContract(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		memstore.AssertCommits(t, "initial story commits", env.StoryCommits, 0)

		assertBoth := func(label string, wantCommit, wantStory int) {
			t.Helper()
			memstore.AssertCommits(t, label+" (OnCommit)", env.Commits, wantCommit)
			memstore.AssertCommits(t, label+" (OnStoryCommit)", env.StoryCommits, wantStory)
		}

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-sc", DisplayName: "SC", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)
		assertBoth("CreateGame", 1, 1)

		memstore.WantOK(t, "SetActiveGame", env.Store.SetActiveGame(ctx, gid))
		assertBoth("SetActiveGame", 1, 0)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: &gid, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok", At: time.Unix(1, 0).UTC(),
		})
		memstore.WantOK(t, "RecordCall", err)
		assertBoth("RecordCall", 1, 0)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: &gid, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok2", At: time.Unix(2, 0).UTC(),
		})
		memstore.WantOK(t, "RecordCall 2", err)
		assertBoth("RecordCall 2", 1, 0)

		n, err := env.Store.PruneLLMMessages(ctx, 1)
		memstore.WantOK(t, "PruneLLMMessages", err)
		if n != 1 {
			t.Fatalf("pruned = %d, want 1", n)
		}
		assertBoth("PruneLLMMessages", 1, 0)

		cfg, err := env.Store.Settings(ctx)
		memstore.WantOK(t, "Settings", err)
		cfg.TextCheck.Mode = "spell"
		memstore.WantOK(t, "SaveSettings", env.Store.SaveSettings(ctx, cfg))
		assertBoth("SaveSettings", 1, 0)

		var msgID ident.MessageID
		var reqID ident.RequestID
		var draftID ident.DraftID
		memstore.WantOK(t, "SaveText", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "n1", State: memstore.SampleSwipeState("yard")}})
			if e != nil {
				return e
			}
			msgID = ids[0]
			return nil
		}))
		assertBoth("SaveText", 1, 1)

		memstore.WantOK(t, "SetDock", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))
		assertBoth("SetDock", 1, 0)

		memstore.WantOK(t, "SetFailure", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetFailure(&failure.Failure{Line: "err"})
		}))
		assertBoth("SetFailure", 1, 0)

		memstore.WantOK(t, "SaveMemoryEntries", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveMemoryEntries(msgID, 0, []story.NewMemoryEntry{{FirstMessageID: msgID, LastMessageID: msgID, WhatHappened: "m"}})
			return e
		}))
		assertBoth("SaveMemoryEntries", 1, 0)

		var cardID ident.CardChangeID
		memstore.WantOK(t, "SaveCardChanges", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveCardChanges(msgID, 0, []story.NewCardChange{{SourceMessageID: msgID, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "r"}})
			if e != nil {
				return e
			}
			cardID = ids[0]
			return nil
		}))
		assertBoth("SaveCardChanges", 1, 0)

		memstore.WantOK(t, "SaveHistoryCuts", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msgID, 0, []story.NewHistoryCutRecord{{
				FirstLeftMessageID:  msgID,
				LastLeftMessageID:   msgID,
				DroppedLoreIDs:      []ident.LoreKey{"vault"},
				DroppedCharacterIDs: []ident.CharacterID{"aria"},
			}})
			return e
		}))
		assertBoth("SaveHistoryCuts", 1, 0)

		memstore.WantOK(t, "SetCardChangeUndone", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetCardChangeUndone(cardID, true)
		}))
		assertBoth("SetCardChangeUndone", 1, 0)

		memstore.WantOK(t, "SavePlayerChanges", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SavePlayerChanges(story.NewPlayerChange{
				TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets, NewText: "r2",
			})
		}))
		assertBoth("SavePlayerChanges", 1, 0)

		memstore.WantOK(t, "AddChatRequest", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			reqID, e = tx.AddChatRequest(msgID, "shorter")
			return e
		}))
		assertBoth("AddChatRequest", 1, 0)

		memstore.WantOK(t, "StoreDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			draftID, e = tx.StoreDraft(msgID, reqID, "draft1", nil)
			return e
		}))
		assertBoth("StoreDraft", 1, 0)

		memstore.WantOK(t, "ShowDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msgID, reqID, 0)
		}))
		assertBoth("ShowDraft", 1, 0)

		memstore.WantOK(t, "RemoveChatRequest", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqID)
		}))
		assertBoth("RemoveChatRequest", 1, 0)

		memstore.WantOK(t, "Re-add draft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			reqID, e = tx.AddChatRequest(msgID, "shorter")
			if e != nil {
				return e
			}
			draftID, e = tx.StoreDraft(msgID, reqID, "draft2", nil)
			return e
		}))
		assertBoth("Re-add draft", 1, 0)

		memstore.WantOK(t, "UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msgID, draftID)
			return e
		}))
		assertBoth("UseDraft", 1, 1)

		memstore.WantOK(t, "AddSwipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(msgID, story.NewSwipe{Text: "sw2", State: memstore.SampleSwipeState("yard")})
			return e
		}))
		assertBoth("AddSwipe", 1, 1)

		memstore.WantOK(t, "SwitchSwipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, 0)
		}))
		assertBoth("SwitchSwipe", 1, 1)

		memstore.WantOK(t, "EditMessage", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.EditMessage(msgID, "edited")
		}))
		assertBoth("EditMessage", 1, 1)

		memstore.WantOK(t, "SaveSwipeState", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SaveSwipeState(msgID, memstore.SampleSwipeState("yard"))
		}))
		assertBoth("SaveSwipeState", 1, 1)

		memstore.WantOK(t, "UpdateGameSettings", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			s := memstore.SampleGameSettings()
			s.AllowRoomChange = true
			return tx.UpdateGameSettings("Renamed", s)
		}))
		assertBoth("UpdateGameSettings", 1, 1)

		memstore.WantOK(t, "AddEvent", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddEvent(story.NewMessage{Swipe: story.NewSwipe{Text: "ev", State: memstore.SampleSwipeState("yard")}})
			return e
		}))
		assertBoth("AddEvent", 1, 1)

		memstore.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		assertBoth("DeleteLast", 1, 1)

		w, err := env.Store.World(ctx, "alpha")
		memstore.WantOK(t, "World", err)
		w.Description = "Updated desc."
		memstore.WantOK(t, "SaveWorld", env.Store.SaveWorld(ctx, w.WorldMeta))
		assertBoth("SaveWorld", 1, 1)

		memstore.WantOK(t, "SaveTriggers", env.Store.SaveTriggers(ctx, "alpha", nil))
		assertBoth("SaveTriggers", 1, 0)

		memstore.WantOK(t, "CreateWorld", env.Store.CreateWorld(ctx, world.WorldMeta{
			Key: "beta-created", Name: "Beta Created",
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast,
		}))
		assertBoth("CreateWorld", 1, 0)

		p, err := env.Store.Persona(ctx, "hero-alpha")
		memstore.WantOK(t, "Persona", err)
		p.Name = "Heroine"
		memstore.WantOK(t, "SavePersona", env.Store.SavePersona(ctx, p))
		assertBoth("SavePersona", 1, 1)

		sentinel := errors.New("rollback")
		_ = env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "ghost"}}); e != nil {
				return e
			}
			return sentinel
		})
		assertBoth("Rollback", 0, 0)

		gid2, err := env.Store.ResetGame(ctx, gid, "g-sc-reset")
		memstore.WantOK(t, "ResetGame", err)
		assertBoth("ResetGame", 1, 1)

		memstore.WantOK(t, "DeleteGame", env.Store.DeleteGame(ctx, gid2))
		assertBoth("DeleteGame", 1, 1)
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
