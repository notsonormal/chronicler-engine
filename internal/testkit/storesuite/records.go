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
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func recordsGroup() group {
	return group{
		Name: "records",
		Scenarios: []scenario{
			{Name: "memory_and_card_changes_filtering_and_order", Run: testMemoryAndCardChanges},
			{Name: "llm_messages_and_role_health", Run: testLLMMessages},
			{Name: "prune_preserves_newest_per_role", Run: testPruneLLMMessages},
			{Name: "purge_llm_prompts_and_raw_bytes", Run: testPurgeLLMPrompts},
			{Name: "images_validation_dedup_and_gc", Run: testImagesAndGC},
		},
	}
}

func testMemoryAndCardChanges(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rec", DisplayName: "Rec", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		var msg1, msg2 ident.MessageID
		storetest.WantOK(t, "seed story", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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

		gBefore, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game before", err)
		env.Clock.Advance(time.Minute)
		storetest.WantErr(t, "SaveMemoryEntries bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveMemoryEntries(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "SaveCardChanges bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveCardChanges(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "SaveHistoryCuts bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "SaveHistoryCuts invalid range", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveHistoryCuts(msg2, 1, []story.NewHistoryCutRecord{{FirstLeftMessageID: msg2, LastLeftMessageID: msg1}})
			return e
		}), errtext.ErrInvalidInput)
		storetest.WantOK(t, "empty slices valid target", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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
		storetest.WantOK(t, "save memories, card changes and player changes", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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

		gAfter, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after", err)
		if !gAfter.UpdatedAt.Equal(gBefore.UpdatedAt) {
			t.Fatalf("memory/card/player writes bumped UpdatedAt")
		}
		mems, err := env.Store.MemoryEntries(ctx, gid)
		storetest.WantOK(t, "MemoryEntries", err)
		if len(mems) != 3 || mems[0].WhatHappened != "m1-p5" || mems[1].WhatHappened != "m2-p0" || mems[2].WhatHappened != "m2-p1" {
			t.Fatalf("MemoryEntries order/filter = %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, gid)
		storetest.WantOK(t, "CardChanges", err)
		if len(ccs) != 1 || ccs[0].Origin != story.OriginMemoryWriter || !ccs[0].Undone {
			t.Fatalf("CardChanges = %+v", ccs)
		}
		cuts, err := env.Store.HistoryCuts(ctx, gid)
		storetest.WantOK(t, "HistoryCuts", err)
		if len(cuts) != 2 || cuts[0].OwningMessageID != msg1 || cuts[0].DroppedLoreIDs != nil ||
			cuts[1].OwningMessageID != msg2 || !slices.Equal(cuts[1].DroppedLoreIDs, []ident.LoreKey{"vault"}) ||
			!slices.Equal(cuts[1].DroppedCharacterIDs, []ident.CharacterID{"aria"}) {
			t.Fatalf("HistoryCuts order/filter = %+v", cuts)
		}
		pcs, err := env.Store.PlayerChanges(ctx, gid)
		storetest.WantOK(t, "PlayerChanges", err)
		if len(pcs) != 2 || pcs[0].TargetKind != story.CardPersona || pcs[0].NewText != "player-secret" || pcs[1].Field != story.FieldRelationship {
			t.Fatalf("PlayerChanges = %+v", pcs)
		}

		env.Clock.Advance(time.Second)
		storetest.WantOK(t, "upsert player changes and toggle undone", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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

		storetest.WantErr(t, "SetCardChangeUndone missing", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetCardChangeUndone(9999, true)
		}), errtext.ErrNotFound)

		storetest.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		ccs, err = env.Store.CardChanges(ctx, gid)
		storetest.WantOK(t, "CardChanges after DeleteLast", err)
		if len(ccs) != 0 {
			t.Fatalf("owned card changes survived DeleteLast: %+v", ccs)
		}
		pcs, err = env.Store.PlayerChanges(ctx, gid)
		storetest.WantOK(t, "PlayerChanges after DeleteLast", err)
		if len(pcs) != 2 || pcs[0].UseWorld || pcs[0].NewText != "" || !pcs[1].UseWorld {
			t.Fatalf("player changes after DeleteLast = %+v", pcs)
		}
	})
}

func testLLMMessages(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		storetest.WantErr(t, "bad role", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: "bad", Kind: story.CallNarration})
			return e
		}(), errtext.ErrInvalidInput)
		storetest.WantErr(t, "bad kind", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: "bad"})
			return e
		}(), errtext.ErrInvalidInput)
		storetest.WantErr(t, "negative duration_ms", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: story.CallNarration, DurationMS: -1})
			return e
		}(), errtext.ErrInvalidInput)
		storetest.WantErr(t, "missing gameID", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(999), Role: failure.Narrator, Kind: story.CallNarration})
			return e
		}(), errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-llm", DisplayName: "LLM", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		est := time.FixedZone("EST", -5*3600)
		rawAt := time.Date(2026, 5, 1, 8, 0, 0, 555666777, est)
		id1, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: nil, Role: failure.Trigger, Kind: story.CallQuantifier, At: rawAt, DurationMS: 6420,
			RawRequest: []byte("not-json{{{"), RawResponse: []byte("bad-json"), Error: "timeout",
		})
		storetest.WantOK(t, "RecordCall nil game", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: storetest.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration, ParsedText: "ok",
		})
		storetest.WantOK(t, "RecordCall game", err)

		g, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after RecordCall", err)
		if g.Failure != nil {
			t.Fatalf("RecordCall modified Game.Failure: %+v", g.Failure)
		}
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		all, err := env.Store.ListLLMMessages(ctx, nil, 0)
		storetest.WantOK(t, "ListLLMMessages nil", err)
		if len(all) != 2 || all[0].ID != id2 || all[1].ID != id1 || string(all[1].RawRequest) != "not-json{{{" ||
			!all[1].At.Equal(rawAt) || all[1].At.Location() != time.UTC || all[1].DurationMS != 6420 || all[0].DurationMS != 0 {
			t.Fatalf("ListLLMMessages nil = %+v", all)
		}
		gotOne, err := env.Store.LLMMessage(ctx, id1)
		storetest.WantOK(t, "LLMMessage id1", err)
		if gotOne.ID != id1 || string(gotOne.RawRequest) != "not-json{{{" || !gotOne.At.Equal(rawAt) || gotOne.DurationMS != 6420 {
			t.Fatalf("LLMMessage(id1) = %+v", gotOne)
		}
		_, err = env.Store.LLMMessage(ctx, id2+999)
		storetest.WantErr(t, "LLMMessage missing", err, errtext.ErrNotFound)
		asc, err := env.Store.ListAllLLMMessages(ctx)
		storetest.WantOK(t, "ListAllLLMMessages", err)
		if len(asc) != 2 || asc[0].ID != id1 || asc[1].ID != id2 {
			t.Fatalf("ListAllLLMMessages order = %+v", asc)
		}
		missing, err := env.Store.ListLLMMessages(ctx, storetest.GameIDPtr(999), 10)
		storetest.WantOK(t, "ListLLMMessages missing game", err)
		if missing == nil || len(missing) != 0 {
			t.Fatalf("missing gameFilter = %#v, want non-nil empty slice", missing)
		}
		newest, err := env.Store.NewestPerRole(ctx)
		storetest.WantOK(t, "NewestPerRole", err)
		if len(newest) != 2 || newest[failure.Trigger].ID != id1 || newest[failure.Narrator].ID != id2 {
			t.Fatalf("NewestPerRole = %+v", newest)
		}
		check, err := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.ObjectiveCheck, Kind: story.CallObjectiveCheck})
		storetest.WantOK(t, "RecordCall Objective check", err)
		newest, err = env.Store.NewestPerRole(ctx)
		storetest.WantOK(t, "NewestPerRole with the Objective check", err)
		if got := newest[failure.ObjectiveCheck]; got.ID != check || got.Kind != story.CallObjectiveCheck {
			t.Fatalf("NewestPerRole Objective check = %+v", got)
		}
	})
}

func testPruneLLMMessages(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		_, err := env.Store.PruneLLMMessages(ctx, -1)
		storetest.WantErr(t, "negative keepPerGame", err, errtext.ErrInvalidInput)

		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr1", DisplayName: "P1", Settings: storetest.SampleGameSettings()})
		storetest.WantOK(t, "g1", err)
		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr2", DisplayName: "P2", Settings: storetest.SampleGameSettings()})
		storetest.WantOK(t, "g2", err)

		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(g1), Role: failure.Narrator, Kind: story.CallNarration})
		storetest.WantOK(t, "id1", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: nil, Role: failure.Options, Kind: story.CallOptions})
		storetest.WantOK(t, "id2", err)
		id3, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(g2), Role: failure.Narrator, Kind: story.CallNarration})
		storetest.WantOK(t, "id3", err)

		deleted, err := env.Store.PruneLLMMessages(ctx, 0)
		storetest.WantOK(t, "PruneLLMMessages(0)", err)
		if deleted != 1 {
			t.Fatalf("deleted = %d, want 1", deleted)
		}
		env.Commits.Reset()
		deleted, err = env.Store.PruneLLMMessages(ctx, 0)
		storetest.WantOK(t, "PruneLLMMessages noop", err)
		if deleted != 0 {
			t.Fatalf("noop deleted = %d, want 0", deleted)
		}
		storetest.AssertCommits(t, "prune 0 rows", env.Commits, 0)

		rem, err := env.Store.ListAllLLMMessages(ctx)
		storetest.WantOK(t, "ListAllLLMMessages", err)
		if len(rem) != 2 || rem[0].ID != id2 || rem[1].ID != id3 {
			t.Fatalf("remaining after prune(0) = %+v, want [%d, %d]", rem, id2, id3)
		}
	})

	t.Run("swipe_llm_message_id_survives_prune_and_edit_sets_edited", func(t *testing.T) {
		forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
			ctx := t.Context()
			gid, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-link-prune", DisplayName: "LP", Settings: storetest.SampleGameSettings()})
			storetest.WantOK(t, "CreateGame", err)
			callID, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration})
			storetest.WantOK(t, "RecordCall narrator", err)
			draftCallID, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallRewrite})
			storetest.WantOK(t, "RecordCall rewrite", err)
			var msgID ident.MessageID
			var draftID ident.DraftID
			storetest.WantOK(t, "SaveText + Edit + StoreDraft + UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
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
			gOther, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-link-other", DisplayName: "LO", Settings: storetest.SampleGameSettings()})
			storetest.WantOK(t, "CreateGame other", err)
			_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: storetest.GameIDPtr(gOther), Role: failure.Narrator, Kind: story.CallNarration})
			storetest.WantOK(t, "RecordCall newer narrator", err)
			_, err = env.Store.PruneLLMMessages(ctx, 0)
			storetest.WantOK(t, "PruneLLMMessages(0)", err)
			if b.SQLite {
				env.Reopen(ctx, t)
			}
			msgs, err := env.Store.Story(ctx, gid)
			storetest.WantOK(t, "Story", err)
			if sw0 := msgs[1].Swipes[0]; sw0.LLMMessageID == nil || *sw0.LLMMessageID != callID || !sw0.Edited {
				t.Fatalf("swipe 0 = %+v, want LLMMessageID=%d Edited=true", sw0, callID)
			}
			if sw1 := msgs[1].Swipes[1]; sw1.LLMMessageID == nil || *sw1.LLMMessageID != draftCallID || sw1.Edited {
				t.Fatalf("swipe 1 = %+v, want LLMMessageID=%d Edited=false", sw1, draftCallID)
			}
		})
	})
}

func testPurgeLLMPrompts(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	const (
		reqSentinel   = "RAW_DISK_PROMPT_SENTINEL_94817"
		respSentinel  = "RAW_DISK_REPLY_SENTINEL_58392"
		parseSentinel = "RAW_DISK_PARSED_SENTINEL_71625"
		errSentinel   = "RAW_DISK_ERR_ECHO_SENTINEL_30491"
	)
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-purge", DisplayName: "Purge", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		ts := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
		id1, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID:            storetest.GameIDPtr(gid),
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
		storetest.WantOK(t, "RecordCall ok", err)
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
		storetest.WantOK(t, "RecordCall fail", err)

		sentinels := [][]byte{
			[]byte(reqSentinel),
			[]byte(respSentinel),
			[]byte(parseSentinel),
			[]byte(errSentinel),
		}
		if b.SQLite {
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
		storetest.WantOK(t, "PurgeLLMPrompts", err)
		if purged != 2 {
			t.Fatalf("purged = %d, want 2", purged)
		}
		storetest.AssertCommits(t, "PurgeLLMPrompts dirty", env.Commits, 1)

		purged2, err := env.Store.PurgeLLMPrompts(ctx, calls.SafeErrorText)
		storetest.WantOK(t, "PurgeLLMPrompts noop", err)
		if purged2 != 0 {
			t.Fatalf("second purge = %d, want 0", purged2)
		}
		storetest.AssertCommits(t, "PurgeLLMPrompts clean", env.Commits, 0)

		all, err := env.Store.ListAllLLMMessages(ctx)
		storetest.WantOK(t, "ListAllLLMMessages", err)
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
		storetest.WantOK(t, "NewestPerRole", err)
		if newest[failure.Quantifier].Error != "LLM API returned HTTP 400" {
			t.Fatalf("NewestPerRole Quantifier = %+v", newest[failure.Quantifier])
		}

		if b.SQLite {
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
			storetest.WantOK(t, "ListAllLLMMessages after reopen", err)
			if len(afterReopen) != 2 || afterReopen[1].Error != "LLM API returned HTTP 400" {
				t.Fatalf("after reopen = %+v", afterReopen)
			}
		}
	})
}

func testImagesAndGC(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		// An image that an edit brings is checked, also when no card names it.
		bring := func(img world.Image) error {
			return env.Store.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
				c.NewImages = []world.Image{img}
				return nil
			})
		}
		storetest.WantErr(t, "empty data", bring(world.Image{Hash: storetest.HashBytes(nil), MIMEType: world.ImagePNG}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "bad mime", bring(storetest.MakeImage("image/gif", []byte("gif"))), errtext.ErrInvalidInput)
		badHash := storetest.MakeImage(world.ImagePNG, []byte("abc"))
		badHash.Hash = strings.ToUpper(badHash.Hash)
		storetest.WantErr(t, "uppercase hash", bring(badHash), errtext.ErrInvalidInput)
		wrongHash := storetest.MakeImage(world.ImagePNG, []byte("abc"))
		wrongHash.Hash = storetest.HashBytes([]byte("xyz"))
		storetest.WantErr(t, "wrong hash", bring(wrongHash), errtext.ErrInvalidInput)

		img1 := storetest.MakeImage(world.ImagePNG, []byte("portrait-one"))
		img2 := storetest.MakeImage(world.ImageJPEG, []byte("portrait-two"))
		imgUnref := storetest.MakeImage(world.ImageWebP, []byte("uploaded-concurrently"))

		env.Commits.Reset()
		storetest.WantOK(t, "an image that no card names", bring(img1))
		storetest.AssertCommits(t, "an image that no card names", env.Commits, 0)
		free := world.Persona{Key: "holder", CardSheet: world.CardSheet{ProfileImage: world.UploadedImagePrefix + img1.Hash}}
		sent := storetest.MakeImage(world.ImagePNG, []byte("portrait-one"))
		storetest.WantOK(t, "a card with its image", env.Store.SavePersona(ctx, free, sent))
		storetest.AssertCommits(t, "a card with its image", env.Commits, 1)
		sent.Data[0] = 'X'
		got, err := env.Store.Image(ctx, img1.Hash)
		storetest.WantOK(t, "Image img1", err)
		if !bytes.Equal(got.Data, []byte("portrait-one")) {
			t.Fatalf("the store did not copy the data")
		}
		got.Data[0] = 'Y'
		got2, err := env.Store.Image(ctx, img1.Hash)
		storetest.WantOK(t, "Image copy check", err)
		if !bytes.Equal(got2.Data, []byte("portrait-one")) {
			t.Fatalf("Image did not copy data")
		}
		env.Commits.Reset()
		storetest.WantOK(t, "the same card and image", env.Store.SavePersona(ctx, free, img1))
		storetest.WantOK(t, "delete the holder", env.Store.DeletePersona(ctx, free.Key))
		_, err = env.Store.Image(ctx, img1.Hash)
		storetest.WantErr(t, "an image goes with the last card that names it", err, errtext.ErrNotFound)

		storetest.WantOK(t, "seed img1", storetest.PutImage(ctx, env.Store, img1))
		storetest.WantOK(t, "seed img2", storetest.PutImage(ctx, env.Store, img2))
		storetest.WantOK(t, "seed imgUnref", storetest.PutImage(ctx, env.Store, imgUnref))
		hashes, err := env.Store.ListImageHashes(ctx)
		storetest.WantOK(t, "ListImageHashes initial", err)
		if !slices.Equal(hashes, []string{img1.Hash, img2.Hash, imgUnref.Hash}) {
			t.Fatalf("ListImageHashes initial = %v, want [%s %s %s]", hashes, img1.Hash, img2.Hash, imgUnref.Hash)
		}

		storetest.WantErr(t, "Char unknown image", storetest.SaveCharacter(ctx, env.Store, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + storetest.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)
		storetest.WantErr(t, "Persona unknown image", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", HeadshotImage: world.UploadedImagePrefix + storetest.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)

		storetest.WantOK(t, "SaveCharacter aria imgs", storetest.SaveCharacter(ctx, env.Store, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash, HeadshotImage: world.UploadedImagePrefix + img2.Hash},
		}))
		storetest.WantOK(t, "SavePersona hero-alpha img1", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		storetest.WantOK(t, "Update aria drop img2", storetest.SaveCharacter(ctx, env.Store, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		_, err = env.Store.Image(ctx, img2.Hash)
		storetest.WantOK(t, "the history of alpha holds img2", err)
		_, err = env.Store.Image(ctx, img1.Hash)
		storetest.WantOK(t, "img1 kept", err)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		storetest.WantOK(t, "imgUnref not swept", err)

		storetest.WantOK(t, "DeleteWorld alpha", env.Store.DeleteWorld(ctx, "alpha"))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		_, err = env.Store.Image(ctx, img1.Hash)
		storetest.WantErr(t, "img1 GC'd after world delete", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, img2.Hash)
		storetest.WantErr(t, "img2 GC'd with the history of its World", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		storetest.WantOK(t, "imgUnref still kept", err)

		imgChar := storetest.MakeImage(world.ImagePNG, []byte("beta-char-portrait"))
		imgPers := storetest.MakeImage(world.ImagePNG, []byte("free-persona-portrait"))
		storetest.WantOK(t, "PutImage char", storetest.PutImage(ctx, env.Store, imgChar))
		storetest.WantOK(t, "PutImage pers", storetest.PutImage(ctx, env.Store, imgPers))
		storetest.WantOK(t, "SaveCharacter beta/aria img", storetest.SaveCharacter(ctx, env.Store, world.Character{
			WorldKey: "beta", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + imgChar.Hash},
		}))
		storetest.WantOK(t, "SavePersona free img", storetest.SavePersona(ctx, env.Store, world.Persona{
			Key: "traveler-free", CardSheet: world.CardSheet{Name: "Morgan", HeadshotImage: world.UploadedImagePrefix + imgPers.Hash},
		}))
		storetest.WantOK(t, "DeleteCharacter beta/aria", storetest.DeleteCharacter(ctx, env.Store, "beta", "aria"))
		storetest.WantOK(t, "DeletePersona traveler-free", storetest.DeletePersona(ctx, env.Store, "traveler-free"))
		_, err = env.Store.Image(ctx, imgChar.Hash)
		storetest.WantOK(t, "the history of beta holds imgChar", err)
		_, err = env.Store.Image(ctx, imgPers.Hash)
		storetest.WantErr(t, "imgPers GC'd after DeletePersona", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		storetest.WantOK(t, "imgUnref survived card deletes", err)
		storetest.WantOK(t, "DeleteWorld beta", env.Store.DeleteWorld(ctx, "beta"))
		_, err = env.Store.Image(ctx, imgChar.Hash)
		storetest.WantErr(t, "imgChar GC'd with the history of its World", err, errtext.ErrNotFound)
		hashes, err = env.Store.ListImageHashes(ctx)
		storetest.WantOK(t, "ListImageHashes final", err)
		if !slices.Equal(hashes, []string{imgUnref.Hash}) {
			t.Fatalf("ListImageHashes final = %v, want [%s]", hashes, imgUnref.Hash)
		}
	})
}
