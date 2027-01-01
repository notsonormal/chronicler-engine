package prompt_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestInspectWithCutReportsDroppedMemoryEntriesAndOverflow(t *testing.T) {
	t.Parallel()
	n := sample()
	n.History = nil
	for i := 1; i <= 10; i++ {
		role := ports.RoleAssistant
		if i%2 == 0 {
			role = ports.RoleUser
		}
		n.History = append(n.History, prompt.HistoryMessage{
			ID:   ident.MessageID(i),
			Role: role,
			Text: fmt.Sprintf("Message %d: %s", i, strings.Repeat("story text ", 35)),
		})
	}
	n.MemoryEntries = []story.MemoryEntry{
		{
			ID:             1,
			FirstMessageID: 1,
			LastMessageID:  2,
			StoryTime:      "Day 1, morning",
			Place:          "Courtyard",
			WhatHappened:   strings.Repeat("Old memory that will not fit. ", 60),
		},
		{
			ID:             2,
			FirstMessageID: 3,
			LastMessageID:  4,
			StoryTime:      "Day 1, afternoon",
			Place:          "Gatehouse",
			WhatHappened:   "Short recent memory entry.",
		},
	}

	budget := prompt.Budget{MaxContext: 2200, MaxHistory: 400, MaxOutput: 400}
	reserved := prompt.ReserveCut(n, budget)
	built, err := prompt.AssembleWithCut(n, budget, reserved)
	if err != nil {
		t.Fatalf("AssembleWithCut: %v", err)
	}
	insp := prompt.InspectWithCut(n, budget, reserved)

	if len(built.DroppedMemoryEntries) == 0 {
		t.Fatalf("expected at least one dropped memory entry, got none (MemorySpace=%d, MemoryUsed=%d)", insp.MemorySpace, insp.MemoryUsed)
	}
	if built.DroppedMemoryEntries[0].ID != 1 {
		t.Fatalf("dropped entry ID = %d, want 1", built.DroppedMemoryEntries[0].ID)
	}
	if len(insp.Built.DroppedMemoryEntries) != len(built.DroppedMemoryEntries) {
		t.Fatalf("inspection dropped = %d, built dropped = %d", len(insp.Built.DroppedMemoryEntries), len(built.DroppedMemoryEntries))
	}
	if insp.HistorySpace <= 0 || insp.HistoryUsed > insp.HistorySpace {
		t.Fatalf("history meter = %d/%d", insp.HistoryUsed, insp.HistorySpace)
	}
	if insp.MemorySpace <= 0 || insp.MemoryUsed > insp.MemorySpace {
		t.Fatalf("memory meter = %d/%d", insp.MemoryUsed, insp.MemorySpace)
	}

	n.World.Characters[0].Description = strings.Repeat("A towering figure of stone and shadow. ", 250)
	tiny := prompt.Budget{MaxContext: 2000, MaxHistory: 1000, MaxOutput: 400}
	tinyReserved := prompt.ReserveCut(n, tiny)
	if _, err := prompt.AssembleWithCut(n, tiny, tinyReserved); err == nil {
		t.Fatal("expected AssembleWithCut to overflow")
	}
	overflowInsp := prompt.InspectWithCut(n, tiny, tinyReserved)
	if overflowInsp.Overflow == nil {
		t.Fatal("expected InspectWithCut.Overflow != nil")
	}
	if len(overflowInsp.Built.Parts) == 0 || len(overflowInsp.Built.Messages) == 0 {
		t.Fatal("expected InspectWithCut to return parts and messages even on overflow")
	}
}

func TestInspectWithCutReportsHistoryUsedCardPartnersAndSystemOverflowBoundary(t *testing.T) {
	t.Parallel()

	t.Run("HistoryUsed sums kept entry tokens and CardPartners records perKept characters", func(t *testing.T) {
		t.Parallel()
		n := loreSample()
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain."},
			{ID: 2, Role: ports.RoleUser, Text: "Ask Katryn about the vault."},
			{ID: 3, Role: ports.RoleAssistant, Text: "Look closely."},
		}
		n.LoadedEntries = story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"katryn": 2},
			Lore:       map[ident.LoreKey]ident.MessageID{"vault": 2},
		}
		res := prompt.ReserveCut(n, roomy)
		insp := prompt.InspectWithCut(n, roomy, res)
		var wantHist int
		for _, tok := range res.EntryTokens()[insp.KeptFrom:] {
			wantHist += tok
		}
		if wantHist <= 0 || insp.HistoryUsed != wantHist {
			t.Fatalf("HistoryUsed = %d, want %d", insp.HistoryUsed, wantHist)
		}
		if !insp.CardPartners["laurie"]["laurie"] || insp.CardPartners["laurie"]["katryn"] {
			t.Fatalf("laurie partners = %v, want only laurie", insp.CardPartners["laurie"])
		}
		if !insp.CardPartners["katryn"]["laurie"] || !insp.CardPartners["katryn"]["katryn"] {
			t.Fatalf("katryn partners = %v, want laurie and katryn", insp.CardPartners["katryn"])
		}
	})

	t.Run("SystemOverflow boundary matches ResponseTokens system limit", func(t *testing.T) {
		t.Parallel()
		n := sample()
		n.Preset.Role = strings.Repeat("Follow the scene rules carefully. ", 25)
		probe := prompt.ReserveCut(n, roomy)
		probeInsp := prompt.InspectWithCut(n, roomy, probe)
		// Query the exported ResponseTokens overflow guard to get the exact system reserve (safety margin + min input budget).
		_, probeErr := (prompt.Budget{MaxContext: 1200, MaxOutput: 1}).ResponseTokens(1200, 0)
		var oe *prompt.OverflowError
		if !errors.As(probeErr, &oe) {
			t.Fatalf("expected OverflowError, got %v", probeErr)
		}
		threshold := probeInsp.SystemTokens + (1200 - oe.Max)

		atBoundary := prompt.Budget{MaxContext: threshold, MaxHistory: 1000, MaxOutput: 100}
		inspAt := prompt.InspectWithCut(n, atBoundary, prompt.ReserveCut(n, atBoundary))
		if inspAt.SystemOverflow {
			t.Fatalf("SystemOverflow = true at MaxContext == threshold (%d), want false", threshold)
		}

		overBoundary := prompt.Budget{MaxContext: threshold - 1, MaxHistory: 1000, MaxOutput: 100}
		inspOver := prompt.InspectWithCut(n, overBoundary, prompt.ReserveCut(n, overBoundary))
		if !inspOver.SystemOverflow {
			t.Fatalf("SystemOverflow = false at MaxContext == threshold-1 (%d), want true", threshold-1)
		}
	})
}
