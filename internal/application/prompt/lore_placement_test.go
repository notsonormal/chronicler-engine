package prompt_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func loreSample() prompt.Narration {
	laurie := world.Character{
		ID: "laurie",
		CardSheet: world.CardSheet{
			Name: "Laurie", Description: "Archivist.", Personality: "Sharp.",
			Relationships: []world.Relationship{
				{With: "katryn", Static: "Wary of Katryn."},
				{With: "julian", Static: "Allied with Julian."},
			},
		},
	}
	katryn := world.Character{
		ID: "katryn",
		CardSheet: world.CardSheet{
			Name: "Katryn", Description: "Broker.", Personality: "Calm.", Secrets: "Holds the cipher.",
		},
	}
	w := world.World{
		WorldMeta: world.WorldMeta{Name: "City", Description: "Rainy city."},
		Characters: []world.Character{
			laurie, katryn,
		},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "laurie", Mode: world.LoadAlwaysOn},
				{CharacterID: "katryn", Mode: world.LoadKeyed},
			},
			Entries: []world.LoreEntry{
				{Key: "charter", Name: "Charter", Text: "Old city charter.", Mode: world.LoadAlwaysOn},
				{Key: "vault", Name: "Vault", Text: "Under the east quay.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
				{Key: "unloaded", Name: "Hidden Order", Text: "Secret society.", Mode: world.LoadKeyed, Keys: []string{"hidden order"}},
			},
		},
	}
	return prompt.Narration{
		World:       w,
		Persona:     world.Persona{CardSheet: world.CardSheet{Name: "Julian"}},
		Perspective: "third",
		Tense:       "past",
		Room:        world.Room{ID: "r1", Name: "Alley"},
		Present:     []world.Character{laurie},
	}
}

func TestLorebookFiltersAlwaysOnAndPlacesLoadedEntriesAcrossIDGaps(t *testing.T) {
	t.Parallel()
	n := loreSample()
	// Gap between message ID 1 and 5 simulates deleted Messages; entries anchor at real IDs 5 and 8.
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain."},
		{ID: 5, Role: ports.RoleUser, Text: "I ask about Katryn."},
		{ID: 8, Role: ports.RoleAssistant, Text: "Laurie points toward the vault."},
	}
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"katryn": 5},
		Lore:       map[ident.LoreKey]ident.MessageID{"vault": 8},
	}
	n.Impersonate = true
	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	cards := built.Messages[1].Text
	if strings.Contains(cards, "Wary of Katryn.") {
		t.Fatalf("always-on card must hide unloaded keyed partner relationship:\n%s", cards)
	}
	if !strings.Contains(cards, "- julian: Allied with Julian.") {
		t.Fatalf("Persona relationship must stay visible:\n%s", cards)
	}
	if !strings.Contains(cards, "--- Charter ---\nOld city charter.") {
		t.Fatalf("always-on lore entry missing from <WorldLore>:\n%s", cards)
	}
	if strings.Contains(cards, "Hidden Order") || strings.Contains(cards, "Secret society.") {
		t.Fatalf("unloaded keyed entry leaked:\n%s", cards)
	}
	// Message 5 is a User message carrying Katryn's <LoadedLore>; message 8 is Assistant so Vault queues after it.
	var joined strings.Builder
	for _, msg := range built.Messages {
		joined.WriteString(msg.Text)
		joined.WriteByte('\n')
	}
	all := joined.String()
	for _, want := range []string{
		"<LoadedLore>\nAdded to the story here:\n--- Katryn ---",
		"Secrets (dramatic irony): Holds the cipher.",
		"<LoadedLore>\nAdded to the story here:\n--- Vault ---\nUnder the east quay.",
		"Secrets work as dramatic irony:",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("prompt missing %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Still active from earlier in the story:") {
		t.Fatalf("uncut prompt must not render post-cut header:\n%s", all)
	}
	wantPrompted := []world.LoadedEntryKey{world.CharacterEntryKey("katryn"), world.LoreEntryKey("vault")}
	if !slices.Equal(built.PromptedEntries, wantPrompted) {
		t.Fatalf("PromptedEntries = %v, want %v", built.PromptedEntries, wantPrompted)
	}
}

func TestPostCutLoadedLoreRebuildsFromOpeningAndMemoryEntries(t *testing.T) {
	t.Parallel()
	n := loreSample()
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Katryn stands under the awning."},
		{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 260)},
		{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("rain ", 260)},
		{ID: 4, Role: ports.RoleUser, Text: "Wait quietly."},
	}
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"katryn": 1},
		Lore: map[ident.LoreKey]ident.MessageID{
			"vault":    1,
			"unloaded": 1,
		},
	}
	n.MemoryEntries = []story.MemoryEntry{
		{FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1", Place: "Quay", WhatHappened: "Checked the vault."},
	}
	built, err := assemble(n, prompt.Budget{MaxContext: 4096, MaxHistory: 500, MaxOutput: 512})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	before := built.Messages[1].Text
	memIdx := strings.Index(before, "<StoryMemory>")
	postCutIdx := strings.Index(before, "<LoadedLore>\nStill active from earlier in the story:")
	if memIdx < 0 || postCutIdx < 0 || postCutIdx <= memIdx {
		t.Fatalf("expected post-cut <LoadedLore> after <StoryMemory>:\n%s", before)
	}
	postCutBlock := before[postCutIdx:]
	if !strings.Contains(postCutBlock, "--- Katryn ---") || !strings.Contains(postCutBlock, "--- Vault ---") {
		t.Fatalf("expected opening-matched Katryn and memory-unlocked Vault:\n%s", postCutBlock)
	}
	if strings.Contains(postCutBlock, "Hidden Order") {
		t.Fatalf("unmentioned keyed entry must stay out of post-cut block:\n%s", postCutBlock)
	}
}

func TestOptionsPromptRendersLoadedLoreInlineWithRelationshipFiltering(t *testing.T) {
	t.Parallel()
	n := loreSample()
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Rain taps the glass."},
		{ID: 2, Role: ports.RoleUser, Text: "Look toward Katryn and the vault."},
	}
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"katryn": 2},
		Lore:       map[ident.LoreKey]ident.MessageID{"vault": 2},
	}
	n.Options = &prompt.Options{Count: 3}
	built, err := assemble(n, roomy)
	if err != nil {
		t.Fatalf("Assemble options: %v", err)
	}
	if strings.Contains(built.Messages[1].Text, "Wary of Katryn.") {
		t.Fatalf("always-on card leaked unloaded relationship:\n%s", built.Messages[1].Text)
	}
	var joined strings.Builder
	for _, msg := range built.Messages {
		joined.WriteString(msg.Text)
		joined.WriteByte('\n')
	}
	all := joined.String()
	for _, want := range []string{
		"<LoadedLore>\nAdded to the story here:\n--- Katryn ---",
		"--- Vault ---",
		"Secrets (dramatic irony): Holds the cipher.",
		"Secrets work as dramatic irony:",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Options prompt missing %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Still active from earlier in the story:") || strings.Contains(all, "Hidden Order") {
		t.Fatalf("unexpected post-cut or unloaded entry in Options prompt:\n%s", all)
	}
}

func TestDroppedByCutTracksKeyedLoreAndCharactersAcrossCut(t *testing.T) {
	t.Parallel()
	n := loreSample()
	n.World.Lorebook.Entries = append(n.World.Lorebook.Entries, world.LoreEntry{
		Key: "cipher", Name: "Cipher", Text: "Old cipher notes.", Mode: world.LoadKeyed, Keys: []string{"cipher"},
	})
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Rain falls outside."},
		{ID: 2, Role: ports.RoleUser, Text: "Meet Katryn about the vault and cipher."},
		{ID: 3, Role: ports.RoleAssistant, Text: "Walk along the river."},
		{ID: 4, Role: ports.RoleUser, Text: "Remember the cipher."},
	}
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"katryn": 2},
		Lore:       map[ident.LoreKey]ident.MessageID{"vault": 2, "cipher": 2},
	}
	budget := prompt.Budget{MaxContext: 4096, MaxHistory: 2000, MaxOutput: 512}
	newMem := []story.MemoryEntry{
		{FirstMessageID: 1, LastMessageID: 3, StoryTime: "Evening", Place: "River", TookPart: []string{"Katryn"}, WhatHappened: "Katryn walked by the river."},
	}
	// Katryn stays via MemoryEntry match; Cipher stays via kept Message 4; Vault drops out.
	lore, chars := prompt.DroppedByCut(n, budget, 1, 3, newMem)
	if !slices.Equal(lore, []ident.LoreKey{"vault"}) {
		t.Fatalf("dropped lore = %v, want [vault]", lore)
	}
	if len(chars) != 0 {
		t.Fatalf("dropped chars = %v, want empty", chars)
	}

	// Without Katryn in the MemoryEntry, Katryn also drops out.
	newMemNoKatryn := []story.MemoryEntry{
		{FirstMessageID: 1, LastMessageID: 3, StoryTime: "Evening", Place: "River", WhatHappened: "Walked by the river."},
	}
	lore, chars = prompt.DroppedByCut(n, budget, 1, 3, newMemNoKatryn)
	if !slices.Equal(lore, []ident.LoreKey{"vault"}) || !slices.Equal(chars, []ident.CharacterID{"katryn"}) {
		t.Fatalf("dropped = (%v, %v), want ([vault], [katryn])", lore, chars)
	}
}
