package prompt_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestStartPremiseEmptyMatchesBaseBytes(t *testing.T) {
	t.Parallel()
	base := sample()
	base.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Opening."},
		{ID: 2, Role: ports.RoleUser, Text: "Look around."},
	}
	want, err := assemble(base, roomy)
	if err != nil {
		t.Fatalf("assemble base: %v", err)
	}

	blank := base
	blank.StartPremise = "  \n\t "
	got, err := assemble(blank, roomy)
	if err != nil {
		t.Fatalf("assemble blank: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("blank StartPremise altered prompt:\ngot:  %+v\nwant: %+v", got, want)
	}

	leaving, _ := story.NewLeavingMessages([]story.Row{{ID: 1, Kind: story.MessageOpeningNarration, Text: "Opening."}})
	wantSys, wantUser := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters: base.World.Characters,
		Persona:    base.Persona,
		Leaving:    leaving,
	})
	gotSys, gotUser := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters:   base.World.Characters,
		Persona:      base.Persona,
		StartPremise: "  \n\t ",
		Leaving:      leaving,
	})
	if gotSys != wantSys || gotUser != wantUser {
		t.Fatalf("blank StartPremise altered story memory writer prompt:\ngot:  %q\nwant: %q", gotUser, wantUser)
	}
}

func TestStartPremisePlacementAndSurvivalAcrossCut(t *testing.T) {
	t.Parallel()
	n := loreSample()
	n.World.Objectives = []world.Objective{{Key: "find_vault", Direction: "Search the alley."}}
	startMsg := ident.MessageID(1)
	n.ObjectiveProgress = story.ObjectiveProgress{
		"find_vault": {Status: story.ObjectiveCurrent, StartedAt: &startMsg},
	}
	n.StartPremise = "  Julian met Katryn in the cafe and knows the vault exists.  "
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"katryn": 0},
		Lore:       map[ident.LoreKey]ident.MessageID{"vault": 0},
	}

	// Empty History (Retry or Draft of Message 1) still renders <StartPremise> after opening objectives.
	retryBuilt, err := assemble(n, roomy)
	if err != nil {
		t.Fatalf("assemble retry: %v", err)
	}
	retryUser := retryBuilt.Messages[1].Text
	wantBlock := "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nJulian met Katryn in the cafe and knows the vault exists.\n</StartPremise>"
	objPos := strings.Index(retryUser, "</ObjectiveStarted>")
	premPos := strings.Index(retryUser, wantBlock)
	histPos := strings.Index(retryUser, "<ConversationHistory>")
	if objPos < 0 || premPos < 0 || histPos < 0 || objPos >= premPos || premPos >= histPos {
		t.Fatalf("retry prompt order wrong:\n%s", retryUser)
	}

	// Across a history cut, <StartPremise> sits right before <StoryMemory>, is not trimmed by
	// MemorySpace, and post-cut <LoadedLore> retains Katryn and Vault scanned from StartPremise.
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Rain falls on the alley."},
		{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 120)},
		{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("step ", 120)},
		{ID: 4, Role: ports.RoleUser, Text: "Look around now."},
	}
	n.MemoryEntries = []story.MemoryEntry{
		{FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1", Place: "Alley", WhatHappened: "Julian walked in the rain."},
	}
	tight := prompt.BudgetOf(settings.Connection{
		MaxContextTokens: 4000,
		MaxHistoryTokens: 200,
		MaxOutputTokens:  256,
	})
	reserved := prompt.ReserveCut(n, tight)
	if reserved.Cut().KeptFrom() == 0 {
		t.Fatalf("expected tight budget to cut history, keptFrom=0")
	}
	cutBuilt, err := prompt.AssembleWithCut(n, tight, reserved)
	if err != nil {
		t.Fatalf("AssembleWithCut: %v", err)
	}
	cutUser := cutBuilt.Messages[1].Text
	premPos = strings.Index(cutUser, wantBlock)
	memPos := strings.Index(cutUser, "<StoryMemory>")
	lorePos := strings.Index(cutUser, "<LoadedLore>")
	if premPos < 0 || memPos < 0 || lorePos < 0 || premPos >= memPos || memPos >= lorePos {
		t.Fatalf("cut prompt order wrong:\n%s", cutUser)
	}
	if !strings.Contains(cutUser, "--- Katryn ---") || !strings.Contains(cutUser, "--- Vault ---") {
		t.Fatalf("expected Katryn and Vault in post-cut <LoadedLore>:\n%s", cutUser)
	}
}

func TestStoryMemoryWriterRendersStartPremiseInMessages(t *testing.T) {
	t.Parallel()
	leaving, ok := story.NewLeavingMessages([]story.Row{
		{ID: 1, Kind: story.MessageOpeningNarration, Text: "Rain on the cobbles."},
		{ID: 2, Kind: story.MessageTypedInput, Text: "I check the alley."},
	})
	if !ok {
		t.Fatal("expected leaving Messages")
	}
	_, user := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters:   []world.Character{{ID: "laurie", CardSheet: world.CardSheet{Name: "Laurie"}}},
		Persona:      world.Persona{CardSheet: world.CardSheet{Name: "Julian"}},
		StartPremise: "Julian came alone and knows nobody.",
		Leaving:      leaving,
	})
	want := "<Messages>\n<StartPremise>\nHow things stood when the story began. The player does not see this note.\nJulian came alone and knows nobody.\n</StartPremise>\n\n[#1 Narration]\nRain on the cobbles."
	if !strings.Contains(user, want) {
		t.Fatalf("writer prompt missing <StartPremise> beside Message 1:\n%s", user)
	}
}
