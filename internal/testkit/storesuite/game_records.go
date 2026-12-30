package storesuite

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func recordsOfAGameGroup() group {
	return group{
		Name: "records_of_a_game",
		Scenarios: []scenario{
			{Name: "all_records_in_order_and_equal_in_both_stores", Covers: "S7,S33", Run: testGameRecords},
		},
	}
}

func testGameRecords(t *testing.T, design memstore.Design) {
	var first *ports.GameRecords
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		rec := fullGame(t, env)
		if len(rec.Characters) != 2 || rec.Characters[0].ID != "aria" || rec.Characters[1].ID != "bram" {
			t.Errorf("Characters = %+v, want aria, bram", rec.Characters)
		}
		if len(rec.Presets) != 4 || rec.Presets[0].ID != "sys-default" || rec.Presets[1].ID != "custom-q" || rec.Presets[2].ID != "obj-default" {
			t.Errorf("Presets = %+v, want the shipped, the custom, and no empty slot", rec.Presets)
		}
		if len(rec.Story) != 2 || len(rec.Story[1].Swipes) != 3 {
			t.Fatalf("Story = %+v, want the opening and a Message with 3 Swipes", rec.Story)
		}
		if n := len(rec.MemoryEntries); n != 3 || rec.MemoryEntries[0].OwningSwipeIndex != 0 ||
			rec.MemoryEntries[1].Position != 0 || rec.MemoryEntries[2].Position != 2 {
			t.Errorf("MemoryEntries = %+v, want those of every Swipe, by Swipe and Position", rec.MemoryEntries)
		}
		if len(rec.CardChanges) != 1 || rec.CardChanges[0].OwningMessageID == nil || !rec.CardChanges[0].Undone {
			t.Errorf("CardChanges = %+v, want 1 undone swipe card change", rec.CardChanges)
		}
		if len(rec.HistoryCuts) != 1 || rec.HistoryCuts[0].OwningSwipeIndex != 1 {
			t.Errorf("HistoryCuts = %+v, want 1 swipe 1 history cut", rec.HistoryCuts)
		}
		if len(rec.PlayerChanges) != 1 || rec.PlayerChanges[0].NewText != "player-cc" {
			t.Errorf("PlayerChanges = %+v, want 1 player change", rec.PlayerChanges)
		}
		if len(rec.LLMMessages) != 2 || rec.LLMMessages[0].ID >= rec.LLMMessages[1].ID {
			t.Errorf("LLMMessages = %+v, want 2 by ID", rec.LLMMessages)
		}
		assertRecordsAreCopies(t, env, rec)
		if first == nil {
			first = &rec
		} else if !reflect.DeepEqual(*first, rec) {
			t.Errorf("the two stores differ:\n%+v\n%+v", *first, rec)
		}
	})
}

func assertRecordsAreCopies(t *testing.T, env *memstore.Env, want ports.GameRecords) {
	t.Helper()
	read := func() ports.GameRecords {
		rec, err := env.Store.GameRecords(t.Context(), want.Game.ID)
		memstore.WantOK(t, "GameRecords", err)
		return rec
	}
	changed := read()
	changed.Game.Failure.Line = "changed"
	changed.World.Scenarios[0].Name = "changed"
	changed.Persona.Inventory = append(changed.Persona.Inventory[:0], "changed")
	changed.Characters[0].Name = "changed"
	changed.Settings.Connections[0].Name = "changed"
	changed.Presets[0].AllowedModes[0] = "changed"
	changed.Story[1].Swipes[0].EventRecord.Name = "changed"
	changed.Story[1].Swipes[0].State.CharactersPresent[0] = "changed"
	changed.MemoryEntries[2].TookPart[0] = "changed"
	*changed.CardChanges[0].OwningMessageID = 999
	changed.HistoryCuts[0].DroppedLoreIDs[0] = "changed"
	changed.PlayerChanges[0].NewText = "changed"
	changed.LLMMessages[0].RawRequest[0] = 'x'
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("a change of the records that were read changed the store:\n%+v\n%+v", got, want)
	}
}

func fullGame(t *testing.T, env *memstore.Env) ports.GameRecords {
	t.Helper()
	ctx := context.Background()
	temp := 0.5
	memstore.WantOK(t, "SavePreset custom-q", env.Store.SavePreset(ctx, preset.Preset{
		ID: "custom-q", Name: "Custom Q", Type: preset.Quantifier,
		AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		Parameters:   preset.GenerationParameters{Temperature: &temp, Custom: map[string]any{"top_k": float64(20)}},
	}))
	gs := memstore.SampleGameSettings()
	gs.Presets.Quantifier = "custom-q"
	gs.Presets.Impersonate = ""
	gid, err := env.Store.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-full", DisplayName: "Full Game", Settings: gs,
	})
	memstore.WantOK(t, "CreateGame", err)

	env.Clock.Advance(time.Minute)
	memstore.WantOK(t, "populate story", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
		st := memstore.SampleSwipeState("yard")
		st.EventRecord = &story.EventRecord{TriggerKey: "held-ev", Repeat: true, Name: "State Ev", Direction: "Hold."}
		st.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("bell_lore"), world.CharacterEntryKey("aria")}
		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
			Text:         "turn-a",
			LLMMessageID: memstore.Int64Ptr(1),
			EventRecord:  &story.EventRecord{TriggerKey: "swipe-ev", Repeat: true, Name: "Swipe Ev", Direction: "Ring."},
			State:        st,
		}})
		if e != nil {
			return e
		}
		if e = tx.EditMessage(ids[0], "turn-a-edited"); e != nil {
			return e
		}
		if _, e = tx.AddSwipe(ids[0], story.NewSwipe{Text: "turn-b"}); e != nil {
			return e
		}
		ccIDs, e := tx.SaveCardChanges(ids[0], 1, []story.NewCardChange{
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "sw-cc"},
		})
		if e != nil {
			return e
		}
		if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
			return e
		}
		if _, e = tx.AddSwipe(ids[0], story.NewSwipe{Text: "turn-c"}); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(ids[0], 1, []story.NewMemoryEntry{
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "later", TookPart: []string{"Aria"}, Position: 2},
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "earlier", Position: 0},
		}); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(ids[0], 0, []story.NewMemoryEntry{
			{FirstMessageID: ids[0], LastMessageID: ids[0], WhatHappened: "saved last, first Swipe", Position: 1},
		}); e != nil {
			return e
		}
		if _, e = tx.SaveHistoryCuts(ids[0], 1, []story.NewHistoryCutRecord{
			{FirstLeftMessageID: ids[0], LastLeftMessageID: ids[0], DroppedLoreIDs: []ident.LoreKey{"bell_lore"}, DroppedCharacterIDs: []ident.CharacterID{"aria"}},
		}); e != nil {
			return e
		}
		if e = tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "player-cc",
		}); e != nil {
			return e
		}
		return tx.SetFailure(&failure.Failure{Line: "warn", Raw: "details"})
	}))
	env.Clock.Advance(time.Second)
	for _, text := range []string{"first call", "second call"} {
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: memstore.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration,
			RawRequest: []byte("{}"), RawResponse: []byte("not-json{!"), ParsedText: text,
		})
		memstore.WantOK(t, "RecordCall", err)
	}
	rec, err := env.Store.GameRecords(ctx, gid)
	memstore.WantOK(t, "GameRecords", err)
	return rec
}
