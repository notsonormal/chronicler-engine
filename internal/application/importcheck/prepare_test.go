package importcheck_test

import (
	"errors"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestCheckPersonaWorld(t *testing.T) {
	t.Parallel()
	if err := importcheck.CheckPersonaWorld(world.Persona{Key: "free"}, "alpha"); err != nil {
		t.Fatalf("free persona: %v", err)
	}
	if err := importcheck.CheckPersonaWorld(world.Persona{Key: "p1", WorldKey: "alpha"}, "alpha"); err != nil {
		t.Fatalf("matching world persona: %v", err)
	}
	err := importcheck.CheckPersonaWorld(world.Persona{Key: "p1", WorldKey: "beta"}, "alpha")
	if !errors.Is(err, ports.ErrPersonaMismatch) {
		t.Fatalf("mismatch err = %v, want ErrPersonaMismatch", err)
	}
}

func TestPrepareGameRecordsNormalizesAndRemaps(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	explicit := time.Date(2026, 1, 1, 10, 0, 0, 0, time.FixedZone("EST", -5*3600))
	startID := ident.MessageID(10)

	imp := baseValidGameImport()
	imp.Game.DisplayName = "  Trimmed Title  "
	imp.Game.CreatedAt = explicit
	imp.Messages = []ports.ImportedMessage{
		{
			SourceID: 10,
			Kind:     story.MessageOpeningNarration,
			Swipes: []ports.ImportedSwipe{{
				Swipe: story.NewSwipe{Text: "Opening."},
			}},
		},
		{
			SourceID:  20,
			Kind:      story.MessageNarration,
			Timestamp: explicit,
			Swipes: []ports.ImportedSwipe{{
				Swipe: story.NewSwipe{
					Text: "Next.",
					State: story.SwipeState{
						LoadedEntries: story.LoadedEntries{
							Characters: map[ident.CharacterID]ident.MessageID{"aria": 10},
							Lore:       map[ident.LoreKey]ident.MessageID{"lore": 20},
						},
						Objectives: story.ObjectiveProgress{
							"o1": {StartedAt: &startID},
						},
					},
				},
				RewriteChat: []story.RewriteRequest{{
					Text:   "shorter",
					Drafts: []story.Draft{{Text: "draft 1"}},
				}},
				MemoryEntries: []story.NewMemoryEntry{{
					FirstMessageID: 10, LastMessageID: 20, WhatHappened: "scene",
				}},
				CardChanges: []ports.ImportedCardChange{{
					Undone: true,
					Change: story.NewCardChange{
						Origin: story.OriginMemoryWriter, SourceMessageID: 10,
						TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "ally",
					},
				}},
				HistoryCuts: []ports.ImportedHistoryCut{{
					Cut: story.NewHistoryCutRecord{FirstLeftMessageID: 10, LastLeftMessageID: 20},
				}},
			}},
		},
	}
	imp.PlayerChanges = []story.PlayerChange{{
		TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "Secret.",
	}}

	prep, err := importcheck.PrepareGameRecords(imp, []ident.MessageID{100, 200}, now)
	if err != nil {
		t.Fatalf("PrepareGameRecords: %v", err)
	}
	if prep.Game.DisplayName != "Trimmed Title" || !prep.Game.CreatedAt.Equal(explicit.UTC()) || !prep.Game.UpdatedAt.Equal(explicit.UTC()) {
		t.Fatalf("Game = %+v", prep.Game)
	}
	if !prep.Messages[0].Timestamp.Equal(now) || !prep.Messages[1].Timestamp.Equal(explicit.UTC()) {
		t.Fatalf("Message timestamps = (%v, %v)", prep.Messages[0].Timestamp, prep.Messages[1].Timestamp)
	}
	sw := prep.Messages[1].Swipes[0]
	if sw.Swipe.State.LoadedEntries.Characters["aria"] != 100 || sw.Swipe.State.LoadedEntries.Lore["lore"] != 200 {
		t.Fatalf("LoadedEntries = %+v", sw.Swipe.State.LoadedEntries)
	}
	if *sw.Swipe.State.Objectives["o1"].StartedAt != 100 {
		t.Fatalf("Objective StartedAt = %d, want 100", *sw.Swipe.State.Objectives["o1"].StartedAt)
	}
	if !sw.RewriteChat[0].Drafts[0].CreatedAt.Equal(now) {
		t.Fatalf("Draft CreatedAt = %v, want %v", sw.RewriteChat[0].Drafts[0].CreatedAt, now)
	}
	if sw.MemoryEntries[0].FirstMessageID != 100 || sw.MemoryEntries[0].LastMessageID != 200 {
		t.Fatalf("MemoryEntry = %+v", sw.MemoryEntries[0])
	}
	if sw.CardChanges[0].Change.SourceMessageID != 100 || !sw.CardChanges[0].CreatedAt.Equal(now) || !sw.CardChanges[0].Undone {
		t.Fatalf("CardChange = %+v", sw.CardChanges[0])
	}
	if sw.HistoryCuts[0].Cut.FirstLeftMessageID != 100 || sw.HistoryCuts[0].Cut.LastLeftMessageID != 200 || !sw.HistoryCuts[0].CreatedAt.Equal(now) {
		t.Fatalf("HistoryCut = %+v", sw.HistoryCuts[0])
	}
	if !prep.PlayerChanges[0].CreatedAt.Equal(now) {
		t.Fatalf("PlayerChange CreatedAt = %v, want %v", prep.PlayerChanges[0].CreatedAt, now)
	}

	if _, err := importcheck.PrepareGameRecords(imp, []ident.MessageID{100}, now); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("mismatched message IDs err = %v, want ErrInvalidInput", err)
	}
}
