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
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func txGroup() group {
	return group{
		Name: "tx",
		Scenarios: []scenario{
			{Name: "on_commit_counts_and_reentrant_read", Run: testOnCommitCounts},
			{Name: "on_story_commit_contract", Run: testOnStoryCommitContract},
			{Name: "rollback_on_error_panic_and_missing_game", Run: testRollbackAndMissingGame},
		},
	}
}

func testOnCommitCounts(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.AssertCommits(t, "after open/migrations/seed", env.Commits, 0)

		_, err := env.Store.Worlds(ctx)
		storetest.WantOK(t, "Worlds", err)
		_, err = env.Store.Personas(ctx)
		storetest.WantOK(t, "Personas", err)
		_, err = env.Store.Presets(ctx)
		storetest.WantOK(t, "Presets", err)
		_, err = env.Store.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		_, _, err = env.Store.InitialGame(ctx)
		storetest.WantOK(t, "InitialGame", err)
		_, err = env.Store.ListAllGameIDs(ctx)
		storetest.WantOK(t, "ListAllGameIDs", err)
		_, err = env.Store.ListAllLLMMessages(ctx)
		storetest.WantOK(t, "ListAllLLMMessages", err)
		_, err = env.Store.NewestPerRole(ctx)
		storetest.WantOK(t, "NewestPerRole", err)
		storetest.AssertCommits(t, "reads", env.Commits, 0)

		storetest.WantOK(t, "DeleteGame missing", env.Store.DeleteGame(ctx, 999))
		storetest.AssertCommits(t, "DeleteGame missing", env.Commits, 0)

		n, err := env.Store.PruneLLMMessages(ctx, 0)
		storetest.WantOK(t, "Prune empty", err)
		if n != 0 {
			t.Fatalf("Prune empty deleted %d", n)
		}
		storetest.AssertCommits(t, "Prune 0 rows", env.Commits, 0)

		p, err := env.Store.PurgeLLMPrompts(ctx, nil)
		storetest.WantOK(t, "Purge empty", err)
		if p != 0 {
			t.Fatalf("Purge empty modified %d", p)
		}
		storetest.AssertCommits(t, "Purge 0 rows", env.Commits, 0)

		img := storetest.MakeImage(world.ImagePNG, []byte("commit-img"))
		free := world.Persona{Key: "commit-free", CardSheet: world.CardSheet{ProfileImage: world.UploadedImagePrefix + img.Hash}}
		storetest.WantOK(t, "a Persona with its image", env.Store.SavePersona(ctx, free, img))
		storetest.AssertCommits(t, "a card and its image", env.Commits, 1)

		var readErr error
		env.Commits.SetHook(func() {
			_, readErr = env.Store.Worlds(ctx)
		})
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-tx", DisplayName: "TX", Settings: storetest.SampleGameSettings(),
		})
		env.Commits.SetHook(nil)
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantOK(t, "read inside OnCommit", readErr)
		storetest.AssertCommits(t, "CreateGame", env.Commits, 1)

		storetest.WantOK(t, "read-only Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.Game()
			if e != nil {
				return e
			}
			chars, persona, e := tx.Cards()
			if e != nil {
				return e
			}
			if len(chars) == 0 || persona.Key != "hero-alpha" {
				t.Errorf("tx.Cards() = (%d chars, %q), want non-empty chars and hero-alpha", len(chars), persona.Key)
			}
			if e := tx.SavePlayerChanges(); e != nil {
				return e
			}
			_, e = tx.Story()
			return e
		}))
		storetest.AssertCommits(t, "read-only Update", env.Commits, 0)

		storetest.WantOK(t, "multi-write Update", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "hi"}}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))
		storetest.AssertCommits(t, "multi-write Update", env.Commits, 1)

		storetest.WantOK(t, "empty saves", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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
		storetest.AssertCommits(t, "empty saves", env.Commits, 0)

		for _, w := range []struct {
			name  string
			write func() error
		}{
			{"SetInitialGame", func() error { return env.Store.SetInitialGame(ctx, gid) }},
			{"ResetGame", func() (err error) { gid, err = env.Store.ResetGame(ctx, gid, "g-tx-2"); return err }},
			{"SetModeDefault", func() error { return env.Store.SetModeDefault(ctx, world.ModeNovel, "sys-default") }},
			{"UpdateWorld of a shipped World", func() error { return env.Store.UpdateWorld(ctx, "alpha", dropTriggers) }},
			{"UpdateWorld of a stored World", func() error { return env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(renameWorld)) }},
			{"DeleteCharacter", func() error { return storetest.DeleteCharacter(ctx, env.Store, "alpha", "bram") }},
			{"DeletePersona", func() error { return storetest.DeletePersona(ctx, env.Store, "traveler-free") }},
		} {
			storetest.WantOK(t, w.name, w.write())
			storetest.AssertCommits(t, w.name, env.Commits, 1)
		}
		storetest.WantOK(t, "UpdateWorld without a change", env.Store.UpdateWorld(ctx, "alpha", noEdit))
		storetest.AssertCommits(t, "UpdateWorld without a change", env.Commits, 0)

		_, err = env.Store.GameRecords(ctx, gid)
		storetest.WantOK(t, "GameRecords", err)
		storetest.AssertCommits(t, "GameRecords", env.Commits, 0)
	})
}

func testOnStoryCommitContract(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.AssertCommits(t, "initial story commits", env.StoryCommits, 0)

		assertBoth := func(label string, wantCommit, wantStory int) {
			t.Helper()
			storetest.AssertCommits(t, label+" (OnCommit)", env.Commits, wantCommit)
			storetest.AssertCommits(t, label+" (OnStoryCommit)", env.StoryCommits, wantStory)
		}

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-sc", DisplayName: "SC", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		assertBoth("CreateGame", 1, 1)

		storetest.WantOK(t, "SetInitialGame", env.Store.SetInitialGame(ctx, gid))
		assertBoth("SetInitialGame", 1, 0)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: &gid, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok", At: time.Unix(1, 0).UTC(),
		})
		storetest.WantOK(t, "RecordCall", err)
		assertBoth("RecordCall", 1, 0)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: &gid, Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", ParsedText: "ok2", At: time.Unix(2, 0).UTC(),
		})
		storetest.WantOK(t, "RecordCall 2", err)
		assertBoth("RecordCall 2", 1, 0)

		n, err := env.Store.PruneLLMMessages(ctx, 1)
		storetest.WantOK(t, "PruneLLMMessages", err)
		if n != 1 {
			t.Fatalf("pruned = %d, want 1", n)
		}
		assertBoth("PruneLLMMessages", 1, 0)

		cfg, err := env.Store.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		cfg.TextCheck.Mode = "spell"
		storetest.WantOK(t, "SaveSettings", env.Store.SaveSettings(ctx, cfg))
		assertBoth("SaveSettings", 1, 0)

		var msgID ident.MessageID
		var reqID ident.RequestID
		var draftID ident.DraftID
		storetest.WantOK(t, "SaveText", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "n1", State: storetest.SampleSwipeState("yard")}})
			if e != nil {
				return e
			}
			msgID = ids[0]
			return nil
		}))
		assertBoth("SaveText", 1, 1)

		storetest.WantOK(t, "SetDock", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))
		assertBoth("SetDock", 1, 0)

		storetest.WantOK(t, "SetFailure", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetFailure(&failure.Failure{Line: "err"})
		}))
		assertBoth("SetFailure", 1, 0)

		storetest.WantOK(t, "SaveMemoryEntries", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveMemoryEntries(msgID, 0, []story.NewMemoryEntry{{FirstMessageID: msgID, LastMessageID: msgID, WhatHappened: "m"}})
			return e
		}))
		assertBoth("SaveMemoryEntries", 1, 0)

		var cardID ident.CardChangeID
		storetest.WantOK(t, "SaveCardChanges", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveCardChanges(msgID, 0, []story.NewCardChange{{SourceMessageID: msgID, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "r"}})
			if e != nil {
				return e
			}
			cardID = ids[0]
			return nil
		}))
		assertBoth("SaveCardChanges", 1, 0)

		storetest.WantOK(t, "SaveHistoryCuts", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msgID, 0, []story.NewHistoryCutRecord{{
				FirstLeftMessageID:  msgID,
				LastLeftMessageID:   msgID,
				DroppedLoreIDs:      []ident.LoreKey{"vault"},
				DroppedCharacterIDs: []ident.CharacterID{"aria"},
			}})
			return e
		}))
		assertBoth("SaveHistoryCuts", 1, 0)

		storetest.WantOK(t, "SetCardChangeUndone", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetCardChangeUndone(cardID, true)
		}))
		assertBoth("SetCardChangeUndone", 1, 0)

		storetest.WantOK(t, "SavePlayerChanges", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SavePlayerChanges(story.NewPlayerChange{
				TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets, NewText: "r2",
			})
		}))
		assertBoth("SavePlayerChanges", 1, 0)

		storetest.WantOK(t, "AddChatRequest", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			reqID, e = tx.AddChatRequest(msgID, "shorter")
			return e
		}))
		assertBoth("AddChatRequest", 1, 0)

		storetest.WantOK(t, "StoreDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			draftID, e = tx.StoreDraft(msgID, reqID, "draft1", nil)
			return e
		}))
		assertBoth("StoreDraft", 1, 0)

		storetest.WantOK(t, "ShowDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msgID, reqID, 0)
		}))
		assertBoth("ShowDraft", 1, 0)

		storetest.WantOK(t, "RemoveChatRequest", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqID)
		}))
		assertBoth("RemoveChatRequest", 1, 0)

		storetest.WantOK(t, "Re-add draft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			reqID, e = tx.AddChatRequest(msgID, "shorter")
			if e != nil {
				return e
			}
			draftID, e = tx.StoreDraft(msgID, reqID, "draft2", nil)
			return e
		}))
		assertBoth("Re-add draft", 1, 0)

		storetest.WantOK(t, "UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msgID, draftID)
			return e
		}))
		assertBoth("UseDraft", 1, 1)

		storetest.WantOK(t, "AddSwipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(msgID, story.NewSwipe{Text: "sw2", State: storetest.SampleSwipeState("yard")})
			return e
		}))
		assertBoth("AddSwipe", 1, 1)

		storetest.WantOK(t, "SwitchSwipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, 0)
		}))
		assertBoth("SwitchSwipe", 1, 1)

		storetest.WantOK(t, "EditMessage", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.EditMessage(msgID, "edited")
		}))
		assertBoth("EditMessage", 1, 1)

		storetest.WantOK(t, "SaveSwipeState", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SaveSwipeState(msgID, storetest.SampleSwipeState("yard"))
		}))
		assertBoth("SaveSwipeState", 1, 1)

		storetest.WantOK(t, "UpdateGameSettings", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			s := storetest.SampleGameSettings()
			s.AllowRoomChange = true
			return tx.UpdateGameSettings("Renamed", s)
		}))
		assertBoth("UpdateGameSettings", 1, 1)

		storetest.WantOK(t, "AddEvent", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddEvent(story.NewMessage{Swipe: story.NewSwipe{Text: "ev", State: storetest.SampleSwipeState("yard")}})
			return e
		}))
		assertBoth("AddEvent", 1, 1)

		storetest.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		assertBoth("DeleteLast", 1, 1)

		storetest.WantOK(t, "UpdateWorld", env.Store.UpdateWorld(ctx, "alpha", dropTriggers))
		assertBoth("UpdateWorld", 1, 1)

		storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, env.Store, world.WorldMeta{
			Key: "beta-created", Name: "Beta Created",
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast,
		}))
		assertBoth("CreateWorld", 1, 0)

		p, err := env.Store.Persona(ctx, "hero-alpha")
		storetest.WantOK(t, "Persona", err)
		p.Name = "Heroine"
		storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, env.Store, p))
		assertBoth("SavePersona", 1, 1)

		sentinel := errors.New("rollback")
		err = env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "ghost"}}); e != nil {
				return e
			}
			return sentinel
		})
		storetest.WantErr(t, "Rollback", err, sentinel)
		assertBoth("Rollback", 0, 0)

		gid2, err := env.Store.ResetGame(ctx, gid, "g-sc-reset")
		storetest.WantOK(t, "ResetGame", err)
		assertBoth("ResetGame", 1, 1)

		storetest.WantOK(t, "DeleteGame", env.Store.DeleteGame(ctx, gid2))
		assertBoth("DeleteGame", 1, 1)
	})
}

func testRollbackAndMissingGame(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		called := false
		err := env.Store.Update(ctx, 9999, func(ports.GameTx) error {
			called = true
			return nil
		})
		storetest.WantReadErr(t, "Update missing game", err, failure.RecordGame, errtext.ErrNotFound)
		if called {
			t.Fatal("Update invoked fn for missing game")
		}

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rb", DisplayName: "RB", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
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
		storetest.WantErr(t, "Update error rollback", err, sentinel)
		storetest.AssertCommits(t, "Update error rollback", env.Commits, 0)

		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after error", err)
		g, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after error", err)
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
		storetest.AssertCommits(t, "Update panic rollback", env.Commits, 0)
		msgs, err = env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after panic", err)
		if len(msgs) != 1 {
			t.Fatalf("panic rollback leaked message: len=%d", len(msgs))
		}
	})
}

func dropTriggers(c *world.Contents) error {
	w := &c.World
	w.Triggers = nil
	return nil
}

func renameWorld(w *world.World) error {
	w.Name = "Renamed"
	return nil
}
