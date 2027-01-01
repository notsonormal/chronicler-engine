package prompt_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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

func TestSteeringMatchesPlacePreCutLoreOnlyForGuideAndImpersonateAction(t *testing.T) {
	t.Parallel()
	base := func() prompt.Narration {
		n := loreSample()
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain."},
			{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 260)},
			{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("fog ", 260)},
			{ID: 4, Role: ports.RoleUser, Text: "Wait quietly."},
		}
		n.LoadedEntries = story.LoadedEntries{
			Lore: map[ident.LoreKey]ident.MessageID{"vault": 2},
		}
		return n
	}
	budget := prompt.Budget{MaxContext: 4096, MaxHistory: 500, MaxOutput: 512}

	for _, tc := range []struct {
		name     string
		edit     func(*prompt.Narration)
		wantCard bool
	}{
		{
			name: "guide steers pre-cut lore to last kept row",
			edit: func(n *prompt.Narration) {
				n.Guide = "Remember the vault."
			},
			wantCard: true,
		},
		{
			name: "impersonate action steers pre-cut lore",
			edit: func(n *prompt.Narration) {
				n.Impersonate = true
				n.Action = "I head toward the vault."
			},
			wantCard: true,
		},
		{
			name: "normal narration action does not steer pre-cut lore",
			edit: func(n *prompt.Narration) {
				n.Action = "I head toward the vault."
			},
			wantCard: false,
		},
		{
			name: "input rewrite with action does not steer pre-cut lore",
			edit: func(n *prompt.Narration) {
				n.Rewrite = &prompt.Rewrite{
					Of:          story.DraftOfInput,
					CurrentText: "Wait quietly.",
					Chat:        []story.ChatLine{story.RequestLine("Shorter.")},
				}
				n.Action = "I head toward the vault."
			},
			wantCard: false,
		},
		{
			name: "options call with action does not steer pre-cut lore",
			edit: func(n *prompt.Narration) {
				n.Impersonate = true
				n.Options = &prompt.Options{Count: 3}
				n.Action = "I head toward the vault."
			},
			wantCard: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			n := base()
			tc.edit(&n)
			reserved := prompt.ReserveCut(n, budget)
			if reserved.Cut().KeptFrom() < 2 {
				t.Fatalf("expected cut past message 2, got KeptFrom=%d", reserved.Cut().KeptFrom())
			}
			built, err := prompt.AssembleWithCut(n, budget, reserved)
			if err != nil {
				t.Fatalf("AssembleWithCut: %v", err)
			}
			var all strings.Builder
			for _, m := range built.Messages {
				all.WriteString(m.Text)
				all.WriteByte('\n')
			}
			got := strings.Contains(all.String(), "--- Vault ---")
			if got != tc.wantCard {
				t.Fatalf("contains Vault = %v, want %v:\n%s", got, tc.wantCard, all.String())
			}
		})
	}

	t.Run("steering with zero kept rows does not panic", func(t *testing.T) {
		t.Parallel()
		n := base()
		n.Guide = "Remember the vault."
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain."},
			{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 400)},
		}
		tiny := prompt.Budget{MaxContext: 900, MaxHistory: 50, MaxOutput: 100}
		reserved := prompt.ReserveCut(n, tiny)
		if reserved.Cut().KeptFrom() != len(n.History) {
			t.Fatalf("expected all history dropped (KeptFrom=%d, len=%d)", reserved.Cut().KeptFrom(), len(n.History))
		}
		insp := prompt.InspectWithCut(n, tiny, reserved)
		if insp.KeptFrom != len(n.History) {
			t.Fatalf("KeptFrom = %d, want %d", insp.KeptFrom, len(n.History))
		}
	})
}

func TestLoadedEntriesAtCutBoundaryAndAlwaysOnEntries(t *testing.T) {
	t.Parallel()
	n := loreSample()
	// Message 3 is firstKept; vault is loaded at 3, mentioned in opening (msg 1),
	// and not mentioned in msg 3 or 4. Always-on entries in LoadedEntries must not
	// render in <LoadedLore>.
	n.History = []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "The vault and charter open the night."},
		{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("stride ", 260)},
		{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("stone ", 260)},
		{ID: 4, Role: ports.RoleUser, Text: "Listen closely."},
	}
	n.LoadedEntries = story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"laurie": 1},
		Lore: map[ident.LoreKey]ident.MessageID{
			"vault":   3,
			"charter": 1,
		},
	}
	budget := prompt.Budget{MaxContext: 4096, MaxHistory: 700, MaxOutput: 512}
	reserved := prompt.ReserveCut(n, budget)
	if reserved.Cut().KeptFrom() != 2 {
		t.Fatalf("KeptFrom = %d, want 2 (firstKept=3)", reserved.Cut().KeptFrom())
	}
	built, err := prompt.AssembleWithCut(n, budget, reserved)
	if err != nil {
		t.Fatalf("AssembleWithCut: %v", err)
	}
	if strings.Contains(built.Messages[1].Text, "Still active from earlier in the story:") {
		t.Fatalf("atMessage == firstKept or always-on entry leaked into post-cut block:\n%s", built.Messages[1].Text)
	}
	var all strings.Builder
	for _, m := range built.Messages {
		all.WriteString(m.Text)
		all.WriteByte('\n')
	}
	full := all.String()
	if !strings.Contains(full, "Added to the story here:\n--- Vault ---") {
		t.Fatalf("expected Vault inline at firstKept:\n%s", full)
	}
	if strings.Contains(full, "Added to the story here:\n--- Laurie ---") || strings.Contains(full, "Added to the story here:\n--- Charter ---") {
		t.Fatalf("always-on entry rendered in <LoadedLore>:\n%s", full)
	}
}

func TestPartnerVisibilityAcrossPerKeptAndPostCutBlocks(t *testing.T) {
	t.Parallel()
	makeSample := func() prompt.Narration {
		n := loreSample()
		maren := world.Character{
			ID: "maren",
			CardSheet: world.CardSheet{
				Name: "Maren", Description: "Courier.", Personality: "Brisk.",
				Relationships: []world.Relationship{
					{With: "katryn", Static: "Owes Katryn a cipher."},
				},
			},
		}
		n.World.Characters = append(n.World.Characters, maren)
		n.World.Lorebook.CharacterModes = append(n.World.Lorebook.CharacterModes,
			world.CharacterLoadRule{CharacterID: "maren", Mode: world.LoadKeyed, Keys: []string{"Maren"}},
		)
		return n
	}

	t.Run("earlier perKept character reveals partner relationship on later perKept character", func(t *testing.T) {
		t.Parallel()
		n := makeSample()
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Rain starts."},
			{ID: 2, Role: ports.RoleUser, Text: "Katryn arrives."},
			{ID: 3, Role: ports.RoleAssistant, Text: "Maren follows."},
		}
		n.LoadedEntries = story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"katryn": 2, "maren": 3},
		}
		built, err := assemble(n, roomy)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		var all strings.Builder
		for _, m := range built.Messages {
			all.WriteString(m.Text)
		}
		if !strings.Contains(all.String(), "Owes Katryn a cipher.") {
			t.Fatalf("expected Maren card to show Katryn relationship:\n%s", all.String())
		}
	})

	t.Run("post-cut characters reveal partner relationships within post-cut and into perKept", func(t *testing.T) {
		t.Parallel()
		n := makeSample()
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "Katryn waits by the pier."},
			{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 260)},
			{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("step ", 260)},
			{ID: 4, Role: ports.RoleUser, Text: "Maren knocks on the door."},
		}
		n.LoadedEntries = story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"katryn": 1, "maren": 4},
		}
		budget := prompt.Budget{MaxContext: 4096, MaxHistory: 500, MaxOutput: 512}
		built, err := assemble(n, budget)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		var all strings.Builder
		for _, m := range built.Messages {
			all.WriteString(m.Text)
		}
		if !strings.Contains(all.String(), "Owes Katryn a cipher.") {
			t.Fatalf("expected perKept Maren card to show post-cut Katryn relationship:\n%s", all.String())
		}

		// Now put Maren before the cut too, matched via StoryMemory, so both are in post-cut <LoadedLore>.
		n.History[3].Text = "Look around the empty room."
		n.LoadedEntries.Characters["maren"] = 2
		n.MemoryEntries = []story.MemoryEntry{
			{FirstMessageID: 1, LastMessageID: 2, StoryTime: "Dusk", Place: "Pier", TookPart: []string{"Maren"}, WhatHappened: "Maren crossed the pier."},
		}
		builtPost, err := assemble(n, budget)
		if err != nil {
			t.Fatalf("assemble post-cut: %v", err)
		}
		if !strings.Contains(builtPost.Messages[1].Text, "Owes Katryn a cipher.") {
			t.Fatalf("expected post-cut Maren card to show post-cut Katryn relationship:\n%s", builtPost.Messages[1].Text)
		}
	})
}

func TestExtraPartnerDeltaTokensAccountsForCandidateRelationshipsInMemoryBudget(t *testing.T) {
	t.Parallel()
	makeWorld := func() prompt.Narration {
		laurie := world.Character{ID: "laurie", CardSheet: world.CardSheet{Name: "Laurie", Description: "Archivist."}}
		katryn := world.Character{ID: "katryn", CardSheet: world.CardSheet{Name: "Katryn", Description: "Broker."}}
		maren := world.Character{
			ID: "maren",
			CardSheet: world.CardSheet{
				Name: "Maren", Description: "Courier.",
				Relationships: []world.Relationship{
					{With: "julian", WithPersona: true, Static: "Met Julian."},
					{With: "katryn", Static: "Trusted Katryn."},
				},
			},
		}
		doran := world.Character{
			ID: "doran",
			CardSheet: world.CardSheet{
				Name: "Doran", Description: "Watchman.",
				Relationships: []world.Relationship{
					{With: "katryn", Static: "Watched Katryn."},
				},
			},
		}
		lyra := world.Character{
			ID: "lyra",
			CardSheet: world.CardSheet{
				Name: "Lyra", Description: "Clerk.",
				Relationships: []world.Relationship{
					{With: "katryn", Static: "Tracked Katryn."},
				},
			},
		}
		w := world.World{
			WorldMeta:  world.WorldMeta{Name: "City", Description: "Rainy city."},
			Characters: []world.Character{laurie, katryn, maren, doran, lyra},
			Lorebook: world.Lorebook{
				CharacterModes: []world.CharacterLoadRule{
					{CharacterID: "laurie", Mode: world.LoadAlwaysOn},
					{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}},
					{CharacterID: "maren", Mode: world.LoadKeyed, Keys: []string{"Maren"}},
					{CharacterID: "doran", Mode: world.LoadKeyed, Keys: []string{"Doran"}},
					{CharacterID: "lyra", Mode: world.LoadKeyed, Keys: []string{"Lyra"}},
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
			History: []prompt.HistoryMessage{
				{ID: 1, Role: ports.RoleAssistant, Text: "Opening rain."},
				{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 450)},
				{ID: 3, Role: ports.RoleAssistant, Text: "Maren and Doran arrive."},
				{ID: 4, Role: ports.RoleUser, Text: "Lyra waits."},
			},
			LoadedEntries: story.LoadedEntries{
				Characters: map[ident.CharacterID]ident.MessageID{
					"katryn": 2,
					"maren":  3,
					"doran":  3,
					"lyra":   4,
				},
			},
			MemoryEntries: []story.MemoryEntry{
				{ID: 1, FirstMessageID: 1, LastMessageID: 2, StoryTime: "Dusk", Place: "Alley", TookPart: []string{"Katryn"}, WhatHappened: "Katryn passed the alley."},
			},
		}
	}

	// Compare MemoryUsed with the identical Katryn MemoryEntry when only the Katryn
	// relationships on Maren/Doran/Lyra are present vs removed.
	withPartner := makeWorld()
	withoutPartner := makeWorld()
	withoutPartner.World.Characters[2].Relationships = withoutPartner.World.Characters[2].Relationships[:1] // keep only julian (WithPersona)
	withoutPartner.World.Characters[3].Relationships = nil
	withoutPartner.World.Characters[4].Relationships = nil

	budget := prompt.Budget{MaxContext: 4096, MaxHistory: 500, MaxOutput: 512}
	resWith := prompt.ReserveCut(withPartner, budget)
	inspWith := prompt.InspectWithCut(withPartner, budget, resWith)
	resWithout := prompt.ReserveCut(withoutPartner, budget)
	inspWithout := prompt.InspectWithCut(withoutPartner, budget, resWithout)
	if len(inspWithout.Built.DroppedMemoryEntries) != 0 || len(inspWith.Built.DroppedMemoryEntries) != 0 {
		t.Fatalf("expected memory entry to fit under 500 history budget, dropped with=%d without=%d",
			len(inspWith.Built.DroppedMemoryEntries), len(inspWithout.Built.DroppedMemoryEntries))
	}

	// Derive the expected partner delta from the actual rendered per-kept <LoadedLore> blocks
	// in Built.Parts, independently of extraPartnerDeltaTokens (inspWith.MemoryUsed).
	addedBlockRunes := func(parts []prompt.Part) []int {
		var blocks []int
		inAdded := false
		for _, p := range parts {
			if p.Kind != prompt.PartLoadedCharacter && p.Kind != prompt.PartLoadedLore {
				continue
			}
			if strings.Contains(p.Text, "<LoadedLore>\nAdded to the story here:") {
				blocks = append(blocks, 0)
				inAdded = true
			} else if strings.Contains(p.Text, "<LoadedLore>") {
				inAdded = false
			}
			if inAdded && p.Kind == prompt.PartLoadedCharacter {
				blocks[len(blocks)-1] += utf8.RuneCountInString(p.Text)
			}
			if strings.Contains(p.Text, "</LoadedLore>") {
				inAdded = false
			}
		}
		return blocks
	}
	withRunes := addedBlockRunes(inspWith.Built.Parts)
	withoutRunes := addedBlockRunes(inspWithout.Built.Parts)
	if len(withRunes) == 0 || len(withRunes) != len(withoutRunes) {
		t.Fatalf("unexpected per-kept character card blocks: with=%v without=%v", withRunes, withoutRunes)
	}
	expectedDelta := 0
	for i := range withRunes {
		expectedDelta += prompt.EstimateTokensFromRunes(withRunes[i] - withoutRunes[i])
	}
	if expectedDelta <= 0 {
		t.Fatalf("expected positive partner delta from rendered cards, got %d", expectedDelta)
	}

	baseline := inspWithout.MemoryUsed
	target := baseline + expectedDelta
	if inspWith.MemoryUsed != target {
		t.Fatalf("MemoryUsed = %d, want baseline (%d) + expected partner delta (%d) = %d",
			inspWith.MemoryUsed, baseline, expectedDelta, target)
	}

	// Derive tight budgets from the baseline plus expected partner delta (MemorySpace == MaxHistory / 2).
	exactBudget := prompt.Budget{MaxContext: 4096, MaxHistory: target * 2, MaxOutput: 512}
	exactRes := prompt.ReserveCut(withPartner, exactBudget)
	exactInsp := prompt.InspectWithCut(withPartner, exactBudget, exactRes)
	if exactInsp.MemorySpace != target || len(exactInsp.Built.DroppedMemoryEntries) != 0 {
		t.Fatalf("exact boundary: MemorySpace=%d want %d, dropped=%d", exactInsp.MemorySpace, target, len(exactInsp.Built.DroppedMemoryEntries))
	}

	tightBudget := prompt.Budget{MaxContext: 4096, MaxHistory: (target - 1) * 2, MaxOutput: 512}
	tightRes := prompt.ReserveCut(withPartner, tightBudget)
	tightInsp := prompt.InspectWithCut(withPartner, tightBudget, tightRes)
	if tightInsp.MemorySpace != target-1 || len(tightInsp.Built.DroppedMemoryEntries) != 1 {
		t.Fatalf("tight boundary: MemorySpace=%d want %d, dropped=%d want 1", tightInsp.MemorySpace, target-1, len(tightInsp.Built.DroppedMemoryEntries))
	}
	if _, err := prompt.AssembleWithCut(withPartner, tightBudget, tightRes); err != nil {
		t.Fatalf("AssembleWithCut at tight boundary must not overflow: %v", err)
	}

	// Baseline without the Katryn relationships still fits comfortably in the tight MemorySpace.
	tightNoRelRes := prompt.ReserveCut(withoutPartner, tightBudget)
	tightNoRelInsp := prompt.InspectWithCut(withoutPartner, tightBudget, tightNoRelRes)
	if len(tightNoRelInsp.Built.DroppedMemoryEntries) != 0 {
		t.Fatalf("without relationships should fit in MemorySpace=%d, dropped=%d", target-1, len(tightNoRelInsp.Built.DroppedMemoryEntries))
	}
}
