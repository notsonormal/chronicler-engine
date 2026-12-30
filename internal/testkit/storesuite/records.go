package storesuite

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func recordsGroup() group {
	return group{
		Name: "records",
		Scenarios: []scenario{
			{Name: "memory_and_card_changes_filtering_and_order", Covers: "S29", Run: testMemoryAndCardChanges},
			{Name: "llm_messages_and_role_health", Covers: "S30", Run: testLLMMessages},
			{Name: "prune_preserves_newest_per_role", Covers: "S31", Run: testPruneLLMMessages},
			{Name: "purge_llm_prompts_and_raw_bytes", Covers: "S35", Run: testPurgeLLMPrompts},
			{Name: "images_validation_dedup_and_gc", Covers: "S32", Run: testImagesAndGC},
		},
	}
}

func testMemoryAndCardChanges(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rec", DisplayName: "Rec", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)

		var msg1, msg2 ident.MessageID
		memstore.WantOK(t, "seed story", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			st, e := tx.Story()
			if e != nil {
				return e
			}
			msg1 = st[0].ID
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "two"}})
			if e != nil {
				return e
			}
			msg2 = ids[0]
			_, e = tx.AddSwipe(msg2, story.NewSwipe{Text: "two-alt"})
			return e
		}))

		gBefore, _ := env.Store.Game(ctx, gid)
		env.Clock.Advance(time.Minute)
		memstore.WantErr(t, "SaveMemoryEntries bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveMemoryEntries(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		memstore.WantErr(t, "SaveCardChanges bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveCardChanges(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		memstore.WantErr(t, "SaveHistoryCuts bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		memstore.WantErr(t, "SaveHistoryCuts invalid range", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msg2, 1, []story.NewHistoryCutRecord{{FirstLeftMessageID: msg2, LastLeftMessageID: msg1}})
			return e
		}), errtext.ErrInvalidInput)
		memstore.WantOK(t, "empty slices valid target", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			m, e := tx.SaveMemoryEntries(msg2, 1, nil)
			if e != nil {
				return e
			}
			if m != nil {
				return fmt.Errorf("empty memory = %v, want nil", m)
			}
			c, e := tx.SaveCardChanges(msg2, 1, nil)
			if e != nil {
				return e
			}
			if c != nil {
				return fmt.Errorf("empty card changes = %v, want nil", c)
			}
			h, e := tx.SaveHistoryCuts(msg2, 1, nil)
			if e != nil {
				return e
			}
			if h != nil {
				return fmt.Errorf("empty history cuts = %v, want nil", h)
			}
			return nil
		}))

		var ccID ident.CardChangeID
		memstore.WantOK(t, "save memories, card changes and player changes", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveMemoryEntries(msg2, 0, []story.NewMemoryEntry{{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "hidden-inactive", Position: 0}}); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(msg2, 1, []story.NewMemoryEntry{
				{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "m2-p1", Position: 1},
				{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "m2-p0", Position: 0},
			}); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(msg1, 1, []story.NewMemoryEntry{{FirstMessageID: msg1, LastMessageID: msg1, WhatHappened: "m1-p5", Position: 5}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(msg2, 0, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "inactive"}}); e != nil {
				return e
			}
			if _, e := tx.SaveHistoryCuts(msg2, 0, []story.NewHistoryCutRecord{{FirstLeftMessageID: msg1, LastLeftMessageID: msg1, DroppedLoreIDs: []ident.LoreKey{"hidden"}}}); e != nil {
				return e
			}
			if _, e := tx.SaveHistoryCuts(msg2, 1, []story.NewHistoryCutRecord{{
				FirstLeftMessageID: msg1, LastLeftMessageID: msg2,
				DroppedLoreIDs: []ident.LoreKey{"vault"}, DroppedCharacterIDs: []ident.CharacterID{"aria"},
			}}); e != nil {
				return e
			}
			if _, e := tx.SaveHistoryCuts(msg1, 1, []story.NewHistoryCutRecord{{FirstLeftMessageID: msg1, LastLeftMessageID: msg1}}); e != nil {
				return e
			}
			ids, e := tx.SaveCardChanges(msg2, 1, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "active-sw"}})
			if e != nil {
				return e
			}
			ccID = ids[0]
			if e := tx.SetCardChangeUndone(ccID, true); e != nil {
				return e
			}
			return tx.SavePlayerChanges(
				story.NewPlayerChange{TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "player-secret", WorldText: "orig-secret"},
				story.NewPlayerChange{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardPersona, NewText: "trusts hero"},
			)
		}))

		gAfter, _ := env.Store.Game(ctx, gid)
		if !gAfter.UpdatedAt.Equal(gBefore.UpdatedAt) {
			t.Fatalf("memory/card/player writes bumped UpdatedAt")
		}
		mems, err := env.Store.MemoryEntries(ctx, gid)
		memstore.WantOK(t, "MemoryEntries", err)
		if len(mems) != 3 || mems[0].WhatHappened != "m1-p5" || mems[1].WhatHappened != "m2-p0" || mems[2].WhatHappened != "m2-p1" {
			t.Fatalf("MemoryEntries order/filter = %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, gid)
		memstore.WantOK(t, "CardChanges", err)
		if len(ccs) != 1 || ccs[0].Origin != story.OriginMemoryWriter || !ccs[0].Undone {
			t.Fatalf("CardChanges = %+v", ccs)
		}
		cuts, err := env.Store.HistoryCuts(ctx, gid)
		memstore.WantOK(t, "HistoryCuts", err)
		if len(cuts) != 2 || cuts[0].OwningMessageID != msg1 || cuts[0].DroppedLoreIDs != nil ||
			cuts[1].OwningMessageID != msg2 || !slices.Equal(cuts[1].DroppedLoreIDs, []ident.LoreKey{"vault"}) ||
			!slices.Equal(cuts[1].DroppedCharacterIDs, []ident.CharacterID{"aria"}) {
			t.Fatalf("HistoryCuts order/filter = %+v", cuts)
		}
		pcs, err := env.Store.PlayerChanges(ctx, gid)
		memstore.WantOK(t, "PlayerChanges", err)
		if len(pcs) != 2 || pcs[0].TargetKind != story.CardPersona || pcs[0].NewText != "player-secret" || pcs[1].Field != story.FieldRelationship {
			t.Fatalf("PlayerChanges = %+v", pcs)
		}

		// Upsert replaces existing player change on the same slot, and UseWorld stays distinct from blank.
		env.Clock.Advance(time.Second)
		memstore.WantOK(t, "upsert player changes and toggle undone", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if e := tx.SetCardChangeUndone(ccID, false); e != nil {
				return e
			}
			if e := tx.SavePlayerChanges(
				story.NewPlayerChange{TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: ""},
				story.NewPlayerChange{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardPersona, UseWorld: true},
			); e != nil {
				return e
			}
			txCards, e := tx.CardChanges()
			if e != nil {
				return e
			}
			if len(txCards) != 1 || txCards[0].Undone {
				return fmt.Errorf("tx.CardChanges = %+v", txCards)
			}
			txPlayers, e := tx.PlayerChanges()
			if e != nil {
				return e
			}
			if len(txPlayers) != 2 {
				return fmt.Errorf("tx.PlayerChanges len = %d", len(txPlayers))
			}
			return nil
		}))

		memstore.WantErr(t, "SetCardChangeUndone missing", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetCardChangeUndone(9999, true)
		}), errtext.ErrNotFound)

		memstore.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		ccs, _ = env.Store.CardChanges(ctx, gid)
		if len(ccs) != 0 {
			t.Fatalf("owned card changes survived DeleteLast: %+v", ccs)
		}
		pcs, _ = env.Store.PlayerChanges(ctx, gid)
		if len(pcs) != 2 || pcs[0].UseWorld || pcs[0].NewText != "" || !pcs[1].UseWorld {
			t.Fatalf("player changes after DeleteLast = %+v", pcs)
		}
	})
}

func testLLMMessages(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		memstore.WantErr(t, "bad role", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: "bad", Kind: story.CallNarration})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "bad kind", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: "bad"})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "negative duration_ms", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: story.CallNarration, DurationMS: -1})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "missing gameID", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(999), Role: failure.Narrator, Kind: story.CallNarration})
			return e
		}(), errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-llm", DisplayName: "LLM", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)

		est := time.FixedZone("EST", -5*3600)
		rawAt := time.Date(2026, 5, 1, 8, 0, 0, 555666777, est)
		id1, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: nil, Role: failure.Trigger, Kind: story.CallQuantifier, At: rawAt, DurationMS: 6420,
			RawRequest: []byte("not-json{{{"), RawResponse: []byte("bad-json"), Error: "timeout",
		})
		memstore.WantOK(t, "RecordCall nil game", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: memstore.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration, ParsedText: "ok",
		})
		memstore.WantOK(t, "RecordCall game", err)

		g, _ := env.Store.Game(ctx, gid)
		if g.Failure != nil {
			t.Fatalf("RecordCall modified Game.Failure: %+v", g.Failure)
		}
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		all, err := env.Store.ListLLMMessages(ctx, nil, 0)
		memstore.WantOK(t, "ListLLMMessages nil", err)
		if len(all) != 2 || all[0].ID != id2 || all[1].ID != id1 || string(all[1].RawRequest) != "not-json{{{" ||
			!all[1].At.Equal(rawAt) || all[1].At.Location() != time.UTC || all[1].DurationMS != 6420 || all[0].DurationMS != 0 {
			t.Fatalf("ListLLMMessages nil = %+v", all)
		}
		gotOne, err := env.Store.LLMMessage(ctx, id1)
		memstore.WantOK(t, "LLMMessage id1", err)
		if gotOne.ID != id1 || string(gotOne.RawRequest) != "not-json{{{" || !gotOne.At.Equal(rawAt) || gotOne.DurationMS != 6420 {
			t.Fatalf("LLMMessage(id1) = %+v", gotOne)
		}
		_, err = env.Store.LLMMessage(ctx, id2+999)
		memstore.WantErr(t, "LLMMessage missing", err, errtext.ErrNotFound)
		asc, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(asc) != 2 || asc[0].ID != id1 || asc[1].ID != id2 {
			t.Fatalf("ListAllLLMMessages order = %+v", asc)
		}
		missing, err := env.Store.ListLLMMessages(ctx, memstore.GameIDPtr(999), 10)
		memstore.WantOK(t, "ListLLMMessages missing game", err)
		if missing == nil || len(missing) != 0 {
			t.Fatalf("missing gameFilter = %#v, want non-nil empty slice", missing)
		}
		newest, err := env.Store.NewestPerRole(ctx)
		memstore.WantOK(t, "NewestPerRole", err)
		if len(newest) != 2 || newest[failure.Trigger].ID != id1 || newest[failure.Narrator].ID != id2 {
			t.Fatalf("NewestPerRole = %+v", newest)
		}
		check, err := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.ObjectiveCheck, Kind: story.CallObjectiveCheck})
		memstore.WantOK(t, "RecordCall Objective check", err)
		newest, err = env.Store.NewestPerRole(ctx)
		memstore.WantOK(t, "NewestPerRole with the Objective check", err)
		if got := newest[failure.ObjectiveCheck]; got.ID != check || got.Kind != story.CallObjectiveCheck {
			t.Fatalf("NewestPerRole Objective check = %+v", got)
		}
	})
}

func testPruneLLMMessages(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		_, err := env.Store.PruneLLMMessages(ctx, -1)
		memstore.WantErr(t, "negative keepPerGame", err, errtext.ErrInvalidInput)

		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr1", DisplayName: "P1", Settings: memstore.SampleGameSettings()})
		memstore.WantOK(t, "g1", err)
		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr2", DisplayName: "P2", Settings: memstore.SampleGameSettings()})
		memstore.WantOK(t, "g2", err)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g1), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "id1", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: nil, Role: failure.Options, Kind: story.CallOptions})
		memstore.WantOK(t, "id2", err)
		id3, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g2), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "id3", err)

		deleted, err := env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "PruneLLMMessages(0)", err)
		if deleted != 1 {
			t.Fatalf("deleted = %d, want 1", deleted)
		}
		env.Commits.Reset()
		deleted, err = env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "PruneLLMMessages noop", err)
		if deleted != 0 {
			t.Fatalf("noop deleted = %d, want 0", deleted)
		}
		memstore.AssertCommits(t, "prune 0 rows", env.Commits, 0)

		rem, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(rem) != 2 || rem[0].ID != id2 || rem[1].ID != id3 {
			t.Fatalf("remaining after prune(0) = %+v, want [%d, %d]", rem, id2, id3)
		}
	})

	t.Run("swipe_llm_message_id_survives_prune_and_edit_sets_edited", func(t *testing.T) {
		forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
			ctx := t.Context()
			gid, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-link-prune", DisplayName: "LP", Settings: memstore.SampleGameSettings()})
			memstore.WantOK(t, "CreateGame", err)
			callID, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration})
			memstore.WantOK(t, "RecordCall narrator", err)
			draftCallID, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallRewrite})
			memstore.WantOK(t, "RecordCall rewrite", err)
			var msgID ident.MessageID
			var draftID ident.DraftID
			memstore.WantOK(t, "SaveText + Edit + StoreDraft + UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
				ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "first", LLMMessageID: &callID}})
				if e != nil {
					return e
				}
				msgID = ids[0]
				if e := tx.EditMessage(msgID, "edited"); e != nil {
					return e
				}
				reqID, e := tx.AddChatRequest(msgID, "revise")
				if e != nil {
					return e
				}
				draftID, e = tx.StoreDraft(msgID, reqID, "draft", &draftCallID)
				if e != nil {
					return e
				}
				_, e = tx.UseDraft(msgID, draftID)
				return e
			}))
			// Record a newer narrator call on another game so callID can be pruned.
			gOther, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-link-other", DisplayName: "LO", Settings: memstore.SampleGameSettings()})
			memstore.WantOK(t, "CreateGame other", err)
			_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(gOther), Role: failure.Narrator, Kind: story.CallNarration})
			memstore.WantOK(t, "RecordCall newer narrator", err)
			_, err = env.Store.PruneLLMMessages(ctx, 0)
			memstore.WantOK(t, "PruneLLMMessages(0)", err)
			if b.SQLite {
				env.Reopen(ctx, t)
			}
			msgs, err := env.Store.Story(ctx, gid)
			memstore.WantOK(t, "Story", err)
			if sw0 := msgs[1].Swipes[0]; sw0.LLMMessageID == nil || *sw0.LLMMessageID != callID || !sw0.Edited {
				t.Fatalf("swipe 0 = %+v, want LLMMessageID=%d Edited=true", sw0, callID)
			}
			if sw1 := msgs[1].Swipes[1]; sw1.LLMMessageID == nil || *sw1.LLMMessageID != draftCallID || sw1.Edited {
				t.Fatalf("swipe 1 = %+v, want LLMMessageID=%d Edited=false", sw1, draftCallID)
			}
		})
	})
}

func testPurgeLLMPrompts(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	const (
		reqSentinel   = "RAW_DISK_PROMPT_SENTINEL_94817"
		respSentinel  = "RAW_DISK_REPLY_SENTINEL_58392"
		parseSentinel = "RAW_DISK_PARSED_SENTINEL_71625"
		errSentinel   = "RAW_DISK_ERR_ECHO_SENTINEL_30491"
	)
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-purge", DisplayName: "Purge", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)

		ts := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
		id1, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID:            memstore.GameIDPtr(gid),
			Role:              failure.Narrator,
			Kind:              story.CallNarration,
			ConnectionName:    "Main",
			Provider:          "OpenRouter",
			Model:             "deepseek",
			At:                ts,
			DurationMS:        420,
			RawRequest:        []byte(`{"messages":[{"role":"user","content":"` + reqSentinel + `"}]}`),
			RawResponse:       []byte(`{"choices":[{"message":{"content":"` + respSentinel + `"}}]}`),
			ParsedText:        parseSentinel,
			UnpromptedEntries: []string{`{"kind":"lore","key":"k1","name":"K1"}`},
			PromptParts: []story.PromptPartSpan{
				{Kind: "player_input", Item: "", Name: "Player Input", MessageIndex: 0, Length: 12, Tokens: 3},
			},
			SingleUserMessage: true,
		})
		memstore.WantOK(t, "RecordCall ok", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID:         nil,
			Role:           failure.Quantifier,
			Kind:           story.CallQuantifier,
			ConnectionName: "Aux",
			Provider:       "Ollama",
			Model:          "llama",
			At:             ts.Add(time.Second),
			DurationMS:     115,
			RawRequest:     []byte(reqSentinel + "_two"),
			Error:          "LLM Error: LLM API returned HTTP 400: provider echoed " + errSentinel,
		})
		memstore.WantOK(t, "RecordCall fail", err)

		sentinels := [][]byte{
			[]byte(reqSentinel),
			[]byte(respSentinel),
			[]byte(parseSentinel),
			[]byte(errSentinel),
		}
		if b.SQLite {
			// Positive baseline: confirm sentinels actually exist on disk (.db or -wal) before purge.
			var beforeBytes []byte
			for _, suffix := range []string{"", "-wal"} {
				data, readErr := os.ReadFile(env.Path + suffix)
				if readErr != nil && !os.IsNotExist(readErr) {
					t.Fatalf("read before purge %s: %v", env.Path+suffix, readErr)
				}
				beforeBytes = append(beforeBytes, data...)
			}
			for _, needle := range sentinels {
				if !bytes.Contains(beforeBytes, needle) {
					t.Fatalf("pre-purge baseline missing sentinel %q in .db/-wal", needle)
				}
			}
		}

		env.Commits.Reset()
		purged, err := env.Store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
		memstore.WantOK(t, "PurgeLLMPrompts", err)
		if purged != 2 {
			t.Fatalf("purged = %d, want 2", purged)
		}
		memstore.AssertCommits(t, "PurgeLLMPrompts dirty", env.Commits, 1)

		purged2, err := env.Store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
		memstore.WantOK(t, "PurgeLLMPrompts noop", err)
		if purged2 != 0 {
			t.Fatalf("second purge = %d, want 0", purged2)
		}
		memstore.AssertCommits(t, "PurgeLLMPrompts clean", env.Commits, 0)

		all, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(all) != 2 {
			t.Fatalf("len = %d, want 2", len(all))
		}
		if all[0].ID != id1 || all[0].RawRequest != nil || all[0].RawResponse != nil || all[0].ParsedText != "" ||
			all[0].ConnectionName != "Main" || all[0].Provider != "OpenRouter" || all[0].Model != "deepseek" ||
			all[0].DurationMS != 420 || len(all[0].UnpromptedEntries) != 1 ||
			len(all[0].PromptParts) != 1 || all[0].PromptParts[0].Name != "Player Input" || !all[0].SingleUserMessage {
			t.Fatalf("purged row 0 = %+v", all[0])
		}
		if all[1].ID != id2 || all[1].RawRequest != nil || all[1].RawResponse != nil || all[1].ParsedText != "" ||
			all[1].Error != "LLM API returned HTTP 400" {
			t.Fatalf("purged row 1 = %+v", all[1])
		}
		newest, err := env.Store.NewestPerRole(ctx)
		memstore.WantOK(t, "NewestPerRole", err)
		if newest[failure.Quantifier].Error != "LLM API returned HTTP 400" {
			t.Fatalf("NewestPerRole Quantifier = %+v", newest[failure.Quantifier])
		}

		if b.SQLite {
			// Scan raw bytes of the .db file and its -wal/-shm sidecars BEFORE closing (and after).
			for _, suffix := range []string{"", "-wal", "-shm"} {
				data, readErr := os.ReadFile(env.Path + suffix)
				if readErr != nil {
					if os.IsNotExist(readErr) {
						continue
					}
					t.Fatalf("read %s: %v", env.Path+suffix, readErr)
				}
				if suffix == "-wal" && len(data) != 0 {
					t.Fatalf("expected %s to be truncated to 0 bytes, got %d", env.Path+suffix, len(data))
				}
				for _, needle := range sentinels {
					if bytes.Contains(data, needle) {
						t.Fatalf("%s still contains raw sentinel bytes %q after purge", env.Path+suffix, needle)
					}
				}
			}
			env.Reopen(ctx, t)
			afterReopen, err := env.Store.ListAllLLMMessages(ctx)
			memstore.WantOK(t, "ListAllLLMMessages after reopen", err)
			if len(afterReopen) != 2 || afterReopen[1].Error != "LLM API returned HTTP 400" {
				t.Fatalf("after reopen = %+v", afterReopen)
			}
		}
	})
}

func testImagesAndGC(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		memstore.WantErr(t, "empty data", env.Store.PutImage(ctx, world.Image{Hash: memstore.HashBytes(nil), MIMEType: world.ImagePNG}), errtext.ErrInvalidInput)
		memstore.WantErr(t, "bad mime", env.Store.PutImage(ctx, memstore.MakeImage("image/gif", []byte("gif"))), errtext.ErrInvalidInput)
		badHash := memstore.MakeImage(world.ImagePNG, []byte("abc"))
		badHash.Hash = strings.ToUpper(badHash.Hash)
		memstore.WantErr(t, "uppercase hash", env.Store.PutImage(ctx, badHash), errtext.ErrInvalidInput)
		wrongHash := memstore.MakeImage(world.ImagePNG, []byte("abc"))
		wrongHash.Hash = memstore.HashBytes([]byte("xyz"))
		memstore.WantErr(t, "wrong hash", env.Store.PutImage(ctx, wrongHash), errtext.ErrInvalidInput)

		img1 := memstore.MakeImage(world.ImagePNG, []byte("portrait-one"))
		img2 := memstore.MakeImage(world.ImageJPEG, []byte("portrait-two"))
		imgUnref := memstore.MakeImage(world.ImageWebP, []byte("uploaded-concurrently"))

		env.Commits.Reset()
		memstore.WantOK(t, "PutImage img1", env.Store.PutImage(ctx, img1))
		memstore.AssertCommits(t, "PutImage new", env.Commits, 1)
		img1.Data[0] = 'X'
		got, err := env.Store.Image(ctx, img1.Hash)
		memstore.WantOK(t, "Image img1", err)
		if !bytes.Equal(got.Data, []byte("portrait-one")) {
			t.Fatalf("PutImage did not copy data")
		}
		got.Data[0] = 'Y'
		got2, _ := env.Store.Image(ctx, img1.Hash)
		if !bytes.Equal(got2.Data, []byte("portrait-one")) {
			t.Fatalf("Image did not copy data")
		}
		dup := memstore.MakeImage(world.ImagePNG, []byte("portrait-one"))
		env.Commits.Reset()
		memstore.WantOK(t, "PutImage dup", env.Store.PutImage(ctx, dup))
		memstore.AssertCommits(t, "PutImage dup", env.Commits, 0)

		memstore.WantOK(t, "PutImage img2", env.Store.PutImage(ctx, img2))
		memstore.WantOK(t, "PutImage unref", env.Store.PutImage(ctx, imgUnref))
		hashes, err := env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes initial", err)
		if !slices.Equal(hashes, []string{img1.Hash, img2.Hash, imgUnref.Hash}) {
			t.Fatalf("ListImageHashes initial = %v, want [%s %s %s]", hashes, img1.Hash, img2.Hash, imgUnref.Hash)
		}

		memstore.WantErr(t, "Char unknown image", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + memstore.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)
		memstore.WantErr(t, "Persona unknown image", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", HeadshotImage: world.UploadedImagePrefix + memstore.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)

		memstore.WantOK(t, "SaveCharacter aria imgs", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash, HeadshotImage: world.UploadedImagePrefix + img2.Hash},
		}))
		memstore.WantOK(t, "SavePersona hero-alpha img1", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		memstore.WantOK(t, "Update aria drop img2", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		_, err = env.Store.Image(ctx, img2.Hash)
		memstore.WantErr(t, "img2 GC'd", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, img1.Hash)
		memstore.WantOK(t, "img1 kept", err)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref not swept", err)

		memstore.WantOK(t, "DeleteWorld alpha", env.Store.DeleteWorld(ctx, "alpha"))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		_, err = env.Store.Image(ctx, img1.Hash)
		memstore.WantErr(t, "img1 GC'd after world delete", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref still kept", err)

		imgChar := memstore.MakeImage(world.ImagePNG, []byte("beta-char-portrait"))
		imgPers := memstore.MakeImage(world.ImagePNG, []byte("free-persona-portrait"))
		memstore.WantOK(t, "PutImage char", env.Store.PutImage(ctx, imgChar))
		memstore.WantOK(t, "PutImage pers", env.Store.PutImage(ctx, imgPers))
		memstore.WantOK(t, "SaveCharacter beta/aria img", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "beta", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + imgChar.Hash},
		}))
		memstore.WantOK(t, "SavePersona free img", env.Store.SavePersona(ctx, world.Persona{
			Key: "traveler-free", CardSheet: world.CardSheet{Name: "Morgan", HeadshotImage: world.UploadedImagePrefix + imgPers.Hash},
		}))
		memstore.WantOK(t, "DeleteCharacter beta/aria", env.Store.DeleteCharacter(ctx, "beta", "aria"))
		memstore.WantOK(t, "DeletePersona traveler-free", env.Store.DeletePersona(ctx, "traveler-free"))
		_, err = env.Store.Image(ctx, imgChar.Hash)
		memstore.WantErr(t, "imgChar GC'd after DeleteCharacter", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgPers.Hash)
		memstore.WantErr(t, "imgPers GC'd after DeletePersona", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref survived card deletes", err)
		hashes, err = env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes final", err)
		if !slices.Equal(hashes, []string{imgUnref.Hash}) {
			t.Fatalf("ListImageHashes final = %v, want [%s]", hashes, imgUnref.Hash)
		}

		env.Commits.Reset()
		memstore.WantOK(t, "DeleteImage missing", env.Store.DeleteImage(ctx, memstore.HashBytes([]byte("absent"))))
		memstore.AssertCommits(t, "DeleteImage missing", env.Commits, 0)
		memstore.WantOK(t, "DeleteImage unref", env.Store.DeleteImage(ctx, imgUnref.Hash))
		memstore.AssertCommits(t, "DeleteImage unref", env.Commits, 1)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantErr(t, "imgUnref deleted", err, errtext.ErrNotFound)
		hashes, err = env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes empty", err)
		if len(hashes) != 0 {
			t.Fatalf("ListImageHashes empty = %v, want []", hashes)
		}
	})
}
