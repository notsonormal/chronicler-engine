package prompt_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestStoryMemoryBlockRendersOpeningAndEntriesAfterCut(t *testing.T) {
	t.Parallel()
	n := sample()
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain over the spire."},
		{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("look ", 160)},
		{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("mist ", 160)},
		{ID: 4, Role: ports.RoleUser, Text: strings.Repeat("wait ", 160)},
		{ID: 5, Role: ports.RoleAssistant, Text: "Final rooftop beat."},
	}
	n.MemoryEntries = []story.MemoryEntry{
		{
			FirstMessageID: 1, LastMessageID: 2,
			StoryTime: "Day 1, dusk", Place: "Spire",
			TookPart: []string{"Amy", "Ann"}, Others: []string{"a porter"},
			WhatHappened: "Amy met Ann beneath the bell.",
		},
		{
			FirstMessageID: 3, LastMessageID: 4,
			StoryTime: "Day 1, night", Place: "Hall",
			WhatHappened: "Quiet footsteps echoed below.",
		},
	}
	built, err := assemble(n, prompt.Budget{MaxContext: 4096, MaxHistory: 500, MaxOutput: 512})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	before := built.Messages[1].Text
	memIdx := strings.Index(before, "<StoryMemory>\n")
	if memIdx < 0 {
		t.Fatalf("expected <StoryMemory> in first user message:\n%s", before)
	}
	wantOpening := "<Opening>\nOpening rain over the spire.\n</Opening>\n\n<MemoryEntries>\n" +
		"Past scenes, oldest first. Each entry records what happened then. " +
		"A state that an entry describes (a place, a mood, an object, a plan) may have changed since.\n\n" +
		"[#1-#2] Day 1, dusk. Spire. Took part: Amy, Ann. Others: a porter.\nAmy met Ann beneath the bell."
	if !strings.Contains(before, wantOpening) {
		t.Fatalf("missing expected StoryMemory opening/entry:\nwant:\n%s\ngot:\n%s", wantOpening, before[memIdx:])
	}
	if !strings.Contains(before, "[#3-#4] Day 1, night. Hall. Took part: nobody of the cast.\nQuiet footsteps echoed below.") {
		t.Fatalf("missing empty-cast formatting:\n%s", before[memIdx:])
	}
	if strings.Contains(before, "Opening rain over the spire.") && strings.Count(before, "Opening rain over the spire.") != 1 {
		t.Fatalf("opening should appear once inside <StoryMemory>:\n%s", before)
	}
}

func TestStoryMemoryOmittedWhenHistoryFits(t *testing.T) {
	t.Parallel()
	n := sample()
	n.History = []prompt.HistoryMessage{{ID: 1, Role: ports.RoleAssistant, Text: "Opening scene."}}
	n.MemoryEntries = []story.MemoryEntry{{FirstMessageID: 1, LastMessageID: 1, StoryTime: "Day 1", Place: "Roof", WhatHappened: "Pre-written entry."}}
	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	if strings.Contains(built.Messages[1].Text, "<StoryMemory>") {
		t.Fatalf("uncut history must omit <StoryMemory>:\n%s", built.Messages[1].Text)
	}
}

func TestStoryMemoryWriterPromptMatchesReferenceFormat(t *testing.T) {
	t.Parallel()
	leaving, ok := story.NewLeavingMessages([]story.Row{
		{ID: 8, Kind: story.MessageTypedInput, Text: "  I ask about a room.  "},
		{ID: 9, Kind: story.MessageNarration, Text: "The innkeeper slides over a brass key."},
	})
	if !ok {
		t.Fatal("expected non-empty LeavingMessages")
	}
	chars := []world.Character{
		{
			ID: "bob",
			CardSheet: world.CardSheet{
				Name:        "Bob",
				Description: "Watch captain. Appearance: Tall.",
				Personality: "Blunt.",
				Scenario:    "Guards the gate for {{user}}.",
				Secrets:     "Owes money.",
				Relationships: []world.Relationship{
					{With: "ann", Static: "Trusts Ann with {{user}}'s mail."},
				},
			},
		},
		{
			ID: "ann",
			CardSheet: world.CardSheet{
				Name:        "Ann",
				Description: "Clerk.",
				Personality: "Careful.",
			},
		},
	}
	persona := world.Persona{
		CardSheet: world.CardSheet{
			Name:          "Julian",
			Description:   "Traveler. Appearance: Worn coat.",
			Scenario:      "Arrived at dusk.",
			Relationships: []world.Relationship{{With: "ann", Static: "Met briefly."}},
		},
	}
	prev := story.MemoryEntry{
		FirstMessageID: 4, LastMessageID: 7,
		StoryTime: "Day 1, evening", Place: "The inn",
		TookPart: []string{"Julian"}, WhatHappened: "Julian rented a room for three nights.",
	}
	sys, user := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		PreviousEntry: &prev,
		Characters:    chars,
		Persona:       persona,
		Leaving:       leaving,
	})
	wantSys := "You write the memory entries of the memory of an interactive story. " +
		"The oldest Messages of the story leave the narrator's context now. You record them as memory entries, " +
		"so that the narrator can continue the story without contradicting them. An entry is written once and " +
		"never changes. You also keep the Character cards true: you change a card only where the Messages make " +
		"a passage of it no longer true. Answer with one JSON object only."
	if sys != wantSys {
		t.Fatalf("system mismatch:\ngot:  %q\nwant: %q", sys, wantSys)
	}
	for _, want := range []string{
		"The cast: Julian, Ann, Bob. Julian is the player character.",
		"<CharacterCards>\n--- Ann ---",
		"<PreviousEntry>\n[#4-#7] Day 1, evening. The inn. Took part: Julian.\nJulian rented a room for three nights.\n</PreviousEntry>",
		"<Messages>\n[#8 Julian]\nI ask about a room.\n\n[#9 Narration]\nThe innkeeper slides over a brass key.\n</Messages>",
		"These are the story Messages #8 to #9, which leave the narrator's context now.",
		"<Cards>\n--- Ann ---\nRelationships: (none)\n\n--- Bob ---\nRole: Watch captain.\nScenario: Guards the gate for Julian.\nSecrets: Owes money.\nRelationships:\n- Ann: Trusts Ann with Julian's mail.\n\n--- Julian (the player character) ---\nRole: Traveler.\nScenario: Arrived at dusk.\nRelationships:\n- ann: Met briefly.\n</Cards>",
		"\"card_changes\": [{\"card\": \"\", \"field\": \"role|scenario|secrets|relationship\", \"with\": \"\", \"replaces\": \"\", \"text\": \"\", \"message\": 0}]}",
	} {
		if !strings.Contains(user, want) {
			t.Errorf("writer user prompt missing %q:\n%s", want, user)
		}
	}

	// First cut uses the nameless persona fallback label and "(none: ...)" previous entry marker.
	firstLeaving, _ := story.NewLeavingMessages([]story.Row{{ID: 1, Kind: story.MessageTypedInput, Text: "Hello"}})
	_, firstUser := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters: chars,
		Persona:    world.Persona{CardSheet: world.CardSheet{Name: "   "}},
		Leaving:    firstLeaving,
	})
	for _, want := range []string{
		"The cast: Player, Ann, Bob. Player is the player character.",
		"<PreviousEntry>\n(none: these are the first Messages of the story)\n</PreviousEntry>",
		"<Messages>\n[#1 Player]\nHello\n</Messages>",
		"--- Player (the player character) ---",
	} {
		if !strings.Contains(firstUser, want) {
			t.Errorf("first-cut writer prompt missing %q:\n%s", want, firstUser)
		}
	}
}

func TestStoryMemoryWriterPromptIncludesWorldTextsOnlyWhenSet(t *testing.T) {
	t.Parallel()
	leaving, ok := story.NewLeavingMessages([]story.Row{
		{ID: 12, Kind: story.MessageTypedInput, Text: "We press on."},
		{ID: 15, Kind: story.MessageNarration, Text: "The gate closes."},
	})
	if !ok {
		t.Fatal("expected leaving Messages")
	}
	chars := []world.Character{{ID: "bob", CardSheet: world.CardSheet{Name: "Bob", Description: "Guard."}}}
	persona := world.Persona{CardSheet: world.CardSheet{Name: "Julian"}}
	_, filled := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters:   chars,
		Persona:      persona,
		StoryFrame:   "Escalate threats around {{user}}.",
		WritingStyle: "Plain, dry prose.",
		Leaving:      leaving,
	})
	cardsEnd := strings.Index(filled, "</CharacterCards>")
	framePos := strings.Index(filled, preset.StoryFrameLeadIn)
	stylePos := strings.Index(filled, "<WorldWritingStyle>")
	prevPos := strings.Index(filled, "<PreviousEntry>")
	if cardsEnd < 0 || framePos < 0 || stylePos < 0 || prevPos < 0 ||
		cardsEnd >= framePos || framePos >= stylePos || stylePos >= prevPos {
		t.Fatalf("filled writer prompt out of order:\n%s", filled)
	}
	if !strings.Contains(filled, "<StoryFrame>\nEscalate threats around Julian.\n</StoryFrame>") {
		t.Errorf("filled writer prompt lacks rendered Story frame:\n%s", filled)
	}
	if !strings.Contains(filled, "<WorldWritingStyle>\nPlain, dry prose.\n</WorldWritingStyle>") {
		t.Errorf("filled writer prompt lacks rendered Writing style:\n%s", filled)
	}

	_, empty := prompt.BuildStoryMemoryWriterPrompt(prompt.StoryMemoryWriterInput{
		Characters: chars,
		Persona:    persona,
		Leaving:    leaving,
	})
	for _, forbidden := range []string{
		"<StoryFrame>", preset.StoryFrameLeadIn, "{{story_frame}}",
		"<WorldWritingStyle>", "{{writing_style}}", "</CharacterCards>\n\n\n",
	} {
		if strings.Contains(empty, forbidden) {
			t.Errorf("empty writer prompt contains %q:\n%s", forbidden, empty)
		}
	}
}
