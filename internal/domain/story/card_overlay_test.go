package story_test

import (
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestOverlayCardsPlayerChangesCoverEarlierStoryAndAllowLaterStory(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	cardChanges := []story.CardChange{
		{
			ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole,
			ReplacedText: "Royal spy.", NewText: "Turncoat spy.", CreatedAt: t0,
		},
		{
			ID: 2, Origin: story.OriginMemoryWriter, SourceMessageID: 4,
			TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole,
			ReplacedText: "Exiled diplomat.", NewText: "Trusted envoy.", CreatedAt: t0.Add(2 * time.Minute),
		},
		{
			ID: 3, Origin: story.OriginMemoryWriter, SourceMessageID: 6,
			TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole,
			ReplacedText: "Trusted envoy.", NewText: "Double agent.", CreatedAt: t0.Add(3 * time.Minute),
			Undone: true,
		},
	}
	playerChanges := []story.PlayerChange{
		{
			ID: 10, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldDescription,
			NewText: "Exiled diplomat. Appearance: Velvet cloak.", WorldText: "Royal spy. Appearance: Dark coat.",
			CreatedAt: t0.Add(time.Minute),
		},
	}

	cut := ident.MessageID(5)
	got := story.OverlayCards(chars, persona, cardChanges, playerChanges, &cut)
	if len(got.Skipped) != 0 {
		t.Fatalf("unexpected skipped: %v", got.Skipped)
	}
	if want := "Trusted envoy. Appearance: Velvet cloak."; got.Characters[0].Description != want {
		t.Fatalf("Aria description = %q, want %q", got.Characters[0].Description, want)
	}
	ariaMeta, ok := got.Card(story.CardCharacter, "aria")
	if !ok {
		t.Fatal("missing aria metadata")
	}
	desc, _ := ariaMeta.Field(story.FieldDescription, "", "")
	if desc.LastEditor != story.EditorStory || desc.PriorText != "Exiled diplomat. Appearance: Velvet cloak." || desc.LatestAppliedID != 2 {
		t.Fatalf("desc metadata = %+v", desc)
	}
	if len(desc.CoveredStoryChanges) != 1 || desc.CoveredStoryChanges[0].ID != 1 {
		t.Fatalf("CoveredStoryChanges = %+v, want [ID=1]", desc.CoveredStoryChanges)
	}

	full := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
	fullAria, _ := full.Card(story.CardCharacter, "aria")
	fullDesc, _ := fullAria.Field(story.FieldDescription, "", "")
	if len(fullDesc.UndoneStoryChanges) != 1 || fullDesc.UndoneStoryChanges[0].ID != 3 {
		t.Fatalf("UndoneStoryChanges = %+v, want [ID=3]", fullDesc.UndoneStoryChanges)
	}
	if full.Characters[0].Description != "Trusted envoy. Appearance: Velvet cloak." {
		t.Fatalf("undone change leaked into description: %q", full.Characters[0].Description)
	}

	earlyCut := ident.MessageID(4)
	early := story.OverlayCards(chars, persona, cardChanges, playerChanges, &earlyCut)
	if early.Characters[0].Description != "Exiled diplomat. Appearance: Velvet cloak." {
		t.Fatalf("early cut description = %q", early.Characters[0].Description)
	}
	earlyAria, _ := early.Card(story.CardCharacter, "aria")
	earlyDesc, _ := earlyAria.Field(story.FieldDescription, "", "")
	if earlyDesc.LastEditor != story.EditorPlayer || earlyDesc.PriorText != "Royal spy. Appearance: Dark coat." {
		t.Fatalf("early desc metadata = %+v", earlyDesc)
	}
}

func TestOverlayCardsUseWorldDistinguishedFromBlankAndWorldEditDetection(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	cardChanges := []story.CardChange{
		{
			ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets,
			ReplacedText: "forged seal", NewText: "silver dagger", CreatedAt: t0,
		},
	}
	playerChanges := []story.PlayerChange{
		{
			ID: 1, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets,
			UseWorld: true, CreatedAt: t0.Add(time.Minute),
		},
		{
			ID: 2, TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldScenario,
			UseWorld: false, NewText: "", WorldText: "Protects the vault.", CreatedAt: t0.Add(time.Minute),
		},
		{
			ID: 3, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldPersonality,
			UseWorld: false, NewText: "Cold and calculating.", WorldText: "Old personality.", CreatedAt: t0.Add(time.Minute),
		},
		{
			ID: 4, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship,
			PartnerKind: story.CardCharacter, PartnerID: "bram",
			UseWorld: false, NewText: "", WorldText: "Distrusts Bram's haste.", CreatedAt: t0.Add(time.Minute),
		},
	}
	chars[0].Personality = "Warm and patient."

	got := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
	if got.Characters[0].Secrets != "Hides a forged seal." {
		t.Fatalf("UseWorld secrets = %q, want World text", got.Characters[0].Secrets)
	}
	if got.Characters[1].Scenario != "" {
		t.Fatalf("blank player scenario = %q, want empty string", got.Characters[1].Scenario)
	}
	if len(got.Characters[0].Relationships) != 0 {
		t.Fatalf("blank player relationship = %+v, want removed", got.Characters[0].Relationships)
	}

	ariaMeta, _ := got.Card(story.CardCharacter, "aria")
	secrets, _ := ariaMeta.Field(story.FieldSecrets, "", "")
	if secrets.LastEditor != story.EditorWorld || secrets.WorldChanged {
		t.Fatalf("UseWorld secrets meta = %+v", secrets)
	}
	pers, _ := ariaMeta.Field(story.FieldPersonality, "", "")
	if pers.LastEditor != story.EditorPlayer || !pers.WorldChanged || pers.WorldText != "Warm and patient." || pers.EffectiveText != "Cold and calculating." {
		t.Fatalf("personality meta = %+v", pers)
	}
	rel, ok := ariaMeta.Field(story.FieldRelationship, story.CardCharacter, "bram")
	if !ok || rel.LastEditor != story.EditorPlayer || rel.EffectiveHasLine || !rel.WorldHasLine || rel.EffectiveText != "" {
		t.Fatalf("removed relationship meta = %+v (ok=%v)", rel, ok)
	}

	bramMeta, _ := got.Card(story.CardCharacter, "bram")
	scen, _ := bramMeta.Field(story.FieldScenario, "", "")
	if scen.LastEditor != story.EditorPlayer || scen.WorldChanged || scen.EffectiveText != "" {
		t.Fatalf("blank scenario meta = %+v", scen)
	}
}

func TestOverlayCardsSkipsDeletedCharacterAndTracksSkippedStoryChange(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	cardChanges := []story.CardChange{
		{
			ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardCharacter, TargetID: "deleted_npc", Field: story.FieldScenario,
			ReplacedText: "Old", NewText: "New", CreatedAt: t0,
		},
		{
			ID: 2, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldScenario,
			ReplacedText: "passage missing after world edit", NewText: "Never applied", CreatedAt: t0,
		},
	}
	playerChanges := []story.PlayerChange{
		{
			ID: 1, TargetKind: story.CardCharacter, TargetID: "deleted_npc", Field: story.FieldScenario,
			NewText: "Should be skipped.", CreatedAt: t0,
		},
		{
			ID: 2, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship,
			PartnerKind: story.CardCharacter, PartnerID: "deleted_npc",
			NewText: "Should also be skipped.", CreatedAt: t0,
		},
		{
			ID: 3, TargetKind: story.CardPersona, Field: story.FieldExampleDialogue,
			NewText: `"Hold the gate."`, WorldText: "", CreatedAt: t0,
		},
	}

	got := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
	if len(got.Skipped) != 2 {
		t.Fatalf("Skipped = %v, want 2 (deleted_npc card change + stale bram change)", got.Skipped)
	}
	if len(got.Characters[0].Relationships) != 1 || got.Characters[0].Relationships[0].With != "bram" {
		t.Fatalf("deleted partner leaked into Aria relationships: %+v", got.Characters[0].Relationships)
	}
	if got.Persona.ExampleDialogue != `"Hold the gate."` {
		t.Fatalf("Persona ExampleDialogue = %q", got.Persona.ExampleDialogue)
	}
	bramMeta, _ := got.Card(story.CardCharacter, "bram")
	scen, _ := bramMeta.Field(story.FieldScenario, "", "")
	if len(scen.SkippedStoryChanges) != 1 || scen.SkippedStoryChanges[0].Change.ID != 2 || scen.LastEditor != story.EditorWorld {
		t.Fatalf("Bram skipped story metadata = %+v", scen)
	}
}

func TestOverlayCardsSkipsDeletedCharacterRelationshipPartner(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	t.Run("story CardChange only", func(t *testing.T) {
		t.Parallel()
		chars, persona := cardFixture()
		cardChanges := []story.CardChange{
			{
				ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
				TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship,
				PartnerKind: story.CardCharacter, PartnerID: "deleted_npc", PartnerName: "Deleted NPC",
				NewText: "Should not leak.", CreatedAt: t0,
			},
		}
		got := story.OverlayCards(chars, persona, cardChanges, nil, nil)
		if len(got.Characters[0].Relationships) != 1 || got.Characters[0].Relationships[0].With != "bram" {
			t.Fatalf("deleted partner leaked into Aria relationships: %+v", got.Characters[0].Relationships)
		}
		ariaMeta, _ := got.Card(story.CardCharacter, "aria")
		if len(ariaMeta.Relationships) != 1 || ariaMeta.Relationships[0].PartnerID != "bram" {
			t.Fatalf("deleted partner leaked into Aria Meta.Relationships: %+v", ariaMeta.Relationships)
		}
	})

	t.Run("combined PlayerChange and CardChange", func(t *testing.T) {
		t.Parallel()
		chars, persona := cardFixture()
		playerChanges := []story.PlayerChange{
			{
				ID: 1, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship,
				PartnerKind: story.CardCharacter, PartnerID: "deleted_npc",
				NewText: "Player edit toward deleted NPC.", CreatedAt: t0,
			},
		}
		cardChanges := []story.CardChange{
			{
				ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
				TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship,
				PartnerKind: story.CardCharacter, PartnerID: "deleted_npc", PartnerName: "Deleted NPC",
				ReplacedText: "Player edit toward deleted NPC.", NewText: "Story update toward deleted NPC.",
				CreatedAt: t0.Add(time.Minute),
			},
		}
		got := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
		if len(got.Characters[0].Relationships) != 1 || got.Characters[0].Relationships[0].With != "bram" {
			t.Fatalf("deleted partner leaked into Aria relationships: %+v", got.Characters[0].Relationships)
		}
		ariaMeta, _ := got.Card(story.CardCharacter, "aria")
		if len(ariaMeta.Relationships) != 1 || ariaMeta.Relationships[0].PartnerID != "bram" {
			t.Fatalf("deleted partner leaked into Aria Meta.Relationships: %+v", ariaMeta.Relationships)
		}
	})
}

func TestOverlayCardsOmitsUseWorldRelationshipWithNoWorldLineAndNoStoryChanges(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	playerChanges := []story.PlayerChange{
		{
			ID: 1, TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldRelationship,
			PartnerKind: story.CardCharacter, PartnerID: "aria", UseWorld: true, CreatedAt: t0,
		},
		{
			ID: 2, TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldRelationship,
			PartnerKind: story.CardPersona, UseWorld: true, CreatedAt: t0,
		},
	}
	cardChanges := []story.CardChange{
		{
			ID: 1, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldRelationship,
			PartnerKind: story.CardPersona, PartnerName: "Rowan",
			ReplacedText: "", NewText: "Wary of Rowan.", CreatedAt: t0.Add(time.Minute),
		},
	}

	got := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
	bramMeta, ok := got.Card(story.CardCharacter, "bram")
	if !ok {
		t.Fatal("missing bram metadata")
	}
	if len(bramMeta.Relationships) != 1 || bramMeta.Relationships[0].PartnerKind != story.CardPersona {
		t.Fatalf("Bram relationships = %+v, want only Persona post-reset story row", bramMeta.Relationships)
	}
}

func TestPlayerChangeValidation(t *testing.T) {
	t.Parallel()
	valid := []story.NewPlayerChange{
		{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldDescription, NewText: "x"},
		{TargetKind: story.CardPersona, TargetID: "ignored", Field: story.FieldPersonality, NewText: ""},
		{TargetKind: story.CardPersona, Field: story.FieldSecrets, UseWorld: true},
		{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardPersona, PartnerID: "ignored", NewText: "ally"},
		{TargetKind: story.CardPersona, Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "aria", NewText: "ally"},
	}
	for i, c := range valid {
		checked, err := c.Checked()
		if err != nil {
			t.Fatalf("valid[%d] failed: %v", i, err)
		}
		if checked.TargetKind == story.CardPersona && checked.TargetID != "" {
			t.Fatalf("valid[%d] did not normalize Persona TargetID", i)
		}
		if checked.PartnerKind == story.CardPersona && checked.PartnerID != "" {
			t.Fatalf("valid[%d] did not normalize Persona PartnerID", i)
		}
	}

	invalid := []story.NewPlayerChange{
		{TargetKind: story.CardCharacter, TargetID: "", Field: story.FieldDescription, NewText: "x"},
		{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "x"},
		{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldDescription, PartnerKind: story.CardPersona},
		{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "aria"},
		{TargetKind: story.CardPersona, Field: story.FieldRelationship, PartnerKind: story.CardPersona},
		{TargetKind: story.CardPersona, Field: story.FieldDescription, UseWorld: true, NewText: "non-empty"},
	}
	for i, c := range invalid {
		if _, err := c.Checked(); err == nil {
			t.Fatalf("invalid[%d] unexpectedly passed: %+v", i, c)
		}
	}
}

func TestOverlayCardsAndCardChangesPreserveColour(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	chars[0].Colour = "#ff9ecb"
	chars[1].Colour = "#7fd9ff"
	persona.Colour = "#8ee6a8"
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	deck := story.NewCardDeck(chars, persona, persona.Name)
	applied, err := deck.ApplyOrPlace(story.NewCardChange{
		Origin:          story.OriginMemoryWriter,
		SourceMessageID: 2,
		TargetKind:      story.CardCharacter,
		TargetID:        "aria",
		Field:           story.FieldSecrets,
		ReplacedText:    "forged seal",
		NewText:         "silver dagger",
	})
	if err != nil {
		t.Fatalf("ApplyOrPlace failed: %v", err)
	}
	deckChars, deckPersona := deck.Cards()
	if deckChars[0].Colour != "#ff9ecb" || deckChars[1].Colour != "#7fd9ff" || deckPersona.Colour != "#8ee6a8" {
		t.Fatalf("deck colours changed after ApplyOrPlace: aria=%q bram=%q persona=%q",
			deckChars[0].Colour, deckChars[1].Colour, deckPersona.Colour)
	}

	got := story.OverlayCards(chars, persona, []story.CardChange{
		{
			ID: 1, Origin: applied.Origin, SourceMessageID: applied.SourceMessageID,
			TargetKind: applied.TargetKind, TargetID: applied.TargetID, Field: applied.Field,
			ReplacedText: applied.ReplacedText, NewText: applied.NewText, CreatedAt: t0,
		},
		{
			ID: 2, Origin: story.OriginMemoryWriter, SourceMessageID: 2,
			TargetKind: story.CardPersona, Field: story.FieldSecrets,
			ReplacedText: "a coin", NewText: "a key", CreatedAt: t0,
		},
	}, []story.PlayerChange{
		{
			ID: 3, TargetKind: story.CardCharacter, TargetID: "bram", Field: story.FieldScenario,
			NewText: "Holds the gate.", WorldText: "Guards the gate.", CreatedAt: t0,
		},
	}, nil)

	if got.Characters[0].Colour != "#ff9ecb" || got.Characters[1].Colour != "#7fd9ff" || got.Persona.Colour != "#8ee6a8" {
		t.Fatalf("OverlayCards colours = [%q %q %q], want [#ff9ecb #7fd9ff #8ee6a8]",
			got.Characters[0].Colour, got.Characters[1].Colour, got.Persona.Colour)
	}
}
