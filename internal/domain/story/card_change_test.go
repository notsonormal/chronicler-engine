package story_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func cardFixture() ([]world.Character, world.Persona) {
	chars := []world.Character{
		{
			ID: "aria",
			CardSheet: world.CardSheet{
				Name:        "Aria",
				Description: "Royal spy. Appearance: Dark coat.",
				Scenario:    "Watches {{user}} from the gallery.",
				Secrets:     "Hides a forged seal.",
				Relationships: []world.Relationship{
					{With: "bram", Static: "Distrusts Bram's haste."},
				},
			},
		},
		{
			ID: "bram",
			CardSheet: world.CardSheet{
				Name:        "Bram",
				Description: "Guard captain. Appearance: Iron helm.",
				Scenario:    "Protects the vault.",
			},
		},
	}
	persona := world.Persona{
		CardSheet: world.CardSheet{
			Name:        "Leon",
			Description: "Exiled noble. Appearance: Signet ring.",
			Scenario:    "Seeks an ally inside the castle.",
		},
	}
	return chars, persona
}

func TestApplyCardChangesOverlaysFieldsRelationshipsAndSkipsStale(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	changes := []story.CardChange{
		{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: 2,
			TargetKind:      story.CardCharacter,
			TargetID:        "aria",
			Field:           story.FieldRole,
			ReplacedText:    "Royal spy.",
			NewText:         "Turncoat spy.",
		},
		{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: 2,
			TargetKind:      story.CardCharacter,
			TargetID:        "aria",
			Field:           story.FieldScenario,
			ReplacedText:    "Watches Leon",
			NewText:         "Works with Leon",
		},
		{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: 3,
			TargetKind:      story.CardPersona,
			Field:           story.FieldRelationship,
			PartnerKind:     story.CardCharacter,
			PartnerID:       "aria",
			NewText:         "Relies on her forged seal.",
		},
		{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: 3,
			TargetKind:      story.CardCharacter,
			TargetID:        "bram",
			Field:           story.FieldScenario,
			ReplacedText:    "passage that an author edit removed",
			NewText:         "Should be skipped.",
		},
		{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: 4,
			TargetKind:      story.CardCharacter,
			TargetID:        "bram",
			Field:           story.FieldScenario,
			ReplacedText:    "the vault",
			NewText:         "the throne",
		},
	}

	overlaid := story.OverlayCards(chars, persona, changes, nil, nil)
	gotChars, gotPersona, skipped := overlaid.Characters, overlaid.Persona, overlaid.Skipped
	if len(skipped) != 1 {
		t.Fatalf("skipped = %v, want 1 stale change", skipped)
	}
	if !strings.HasPrefix(gotChars[0].Description, "Turncoat spy. Appearance: Dark coat.") {
		t.Fatalf("Aria description = %q", gotChars[0].Description)
	}
	if gotChars[0].Scenario != "Works with Leon from the gallery." {
		t.Fatalf("Aria scenario = %q", gotChars[0].Scenario)
	}
	if gotChars[1].Scenario != "Protects the throne." {
		t.Fatalf("Bram scenario = %q", gotChars[1].Scenario)
	}
	if len(gotPersona.Relationships) != 1 || gotPersona.Relationships[0].With != "aria" || gotPersona.Relationships[0].Static != "Relies on her forged seal." {
		t.Fatalf("Persona relationships = %+v", gotPersona.Relationships)
	}
	if chars[0].Description != "Royal spy. Appearance: Dark coat." || len(persona.Relationships) != 0 {
		t.Fatal("OverlayCards mutated caller slices")
	}
}

func TestCardChangesShownBeforeHoldsBackKeptSourceMessages(t *testing.T) {
	t.Parallel()
	changes := []story.CardChange{
		{SourceMessageID: 0, TargetID: "manual"},
		{SourceMessageID: 2, TargetID: "dropped"},
		{SourceMessageID: 5, TargetID: "kept"},
	}
	cut := ident.MessageID(5)
	shown := story.CardChangesShownBefore(changes, &cut)
	if len(shown) != 2 || shown[0].TargetID != "manual" || shown[1].TargetID != "dropped" {
		t.Fatalf("shown = %+v, want manual and dropped", shown)
	}
	all := story.CardChangesShownBefore(changes, nil)
	if len(all) != 3 {
		t.Fatalf("shown(nil) = %d, want 3", len(all))
	}
}

func TestCardDeckApplyOrPlaceReaimsMislabelledFieldAndRemovesEmptyLine(t *testing.T) {
	t.Parallel()
	chars, persona := cardFixture()
	deck := story.NewCardDeck(chars, persona, "Leon")
	placed, err := deck.ApplyOrPlace(story.NewCardChange{
		TargetKind:   story.CardCharacter,
		TargetID:     "aria",
		Field:        story.FieldRole,
		ReplacedText: "Hides a forged seal.",
		NewText:      "Carries the king's real seal.",
	})
	if err != nil {
		t.Fatalf("ApplyOrPlace failed: %v", err)
	}
	if placed.Field != story.FieldSecrets {
		t.Fatalf("placed.Field = %s, want secrets", placed.Field)
	}
	if _, err := deck.ApplyOrPlace(story.NewCardChange{
		TargetKind:   story.CardCharacter,
		TargetID:     "aria",
		Field:        story.FieldRelationship,
		PartnerKind:  story.CardCharacter,
		PartnerID:    "bram",
		ReplacedText: "Distrusts Bram's haste.",
		NewText:      "",
	}); err != nil {
		t.Fatalf("remove relationship failed: %v", err)
	}
	gotChars, _ := deck.Cards()
	if gotChars[0].Secrets != "Carries the king's real seal." {
		t.Fatalf("Aria secrets = %q", gotChars[0].Secrets)
	}
	if len(gotChars[0].Relationships) != 0 {
		t.Fatalf("Aria relationships = %+v, want empty", gotChars[0].Relationships)
	}
}

func TestReplaceRoleInDescriptionPreservesWhitespaceOrStripsRole(t *testing.T) {
	t.Parallel()
	updated, ok := story.ReplaceRoleInDescription("  Royal spy.\nAppearance: Dark coat.", "Royal spy.", "Envoy.")
	if !ok || updated != "  Envoy.\nAppearance: Dark coat." {
		t.Fatalf("updated = (%q, %v)", updated, ok)
	}
	stripped, ok := story.ReplaceRoleInDescription("Royal spy. Appearance: Dark coat.", "Royal spy.", "")
	if !ok || stripped != "Appearance: Dark coat." {
		t.Fatalf("stripped = (%q, %v)", stripped, ok)
	}
}

func TestNewCardDeckAndOverlayCardsExpandUserAcrossAllCardFields(t *testing.T) {
	t.Parallel()
	chars := []world.Character{{
		ID: "aria",
		CardSheet: world.CardSheet{
			Name:            "Aria",
			Description:     "Protects {{user}}. Appearance: Silver cloak.",
			Personality:     "Loyal to {{user}}.",
			Scenario:        "Waits for {{user}} at the gate.",
			ExampleDialogue: `"Over here, {{user}}!"`,
			Secrets:         "Hides a letter from {{user}}.",
			Relationships: []world.Relationship{
				{WithPersona: true, Static: "Trusts {{user}} deeply."},
			},
		},
	}}
	persona := world.Persona{
		CardSheet: world.CardSheet{
			Name:            "Aria", // Deliberately matches Character's display name to verify typed ID separation.
			Description:     "{{user}} is a courier.",
			Personality:     "{{user}} keeps promises.",
			Scenario:        "{{user}} carries a sealed satchel.",
			ExampleDialogue: `"My name is {{user}}."`,
			Secrets:         "{{user}} lost the key.",
			Relationships: []world.Relationship{
				{With: "aria", Static: "{{user}} relies on Aria."},
			},
		},
	}

	overlaid := story.OverlayCards(chars, persona, nil, nil, nil)
	gotChar := overlaid.Characters[0]
	if gotChar.Description != "Protects Aria. Appearance: Silver cloak." ||
		gotChar.Personality != "Loyal to Aria." ||
		gotChar.Scenario != "Waits for Aria at the gate." ||
		gotChar.ExampleDialogue != `"Over here, Aria!"` ||
		gotChar.Secrets != "Hides a letter from Aria." ||
		len(gotChar.Relationships) != 1 || !gotChar.Relationships[0].WithPersona ||
		gotChar.Relationships[0].Static != "Trusts Aria deeply." {
		t.Fatalf("expanded Character = %+v", gotChar)
	}
	gotPersona := overlaid.Persona
	if gotPersona.Description != "Aria is a courier." ||
		gotPersona.Personality != "Aria keeps promises." ||
		gotPersona.Scenario != "Aria carries a sealed satchel." ||
		gotPersona.ExampleDialogue != `"My name is Aria."` ||
		gotPersona.Secrets != "Aria lost the key." ||
		len(gotPersona.Relationships) != 1 || gotPersona.Relationships[0].With != "aria" || gotPersona.Relationships[0].WithPersona ||
		gotPersona.Relationships[0].Static != "Aria relies on Aria." {
		t.Fatalf("expanded Persona = %+v", gotPersona)
	}

	deck := story.NewCardDeck(chars, persona, persona.Name)
	placed, err := deck.ApplyOrPlace(story.NewCardChange{
		TargetKind:   story.CardCharacter,
		TargetID:     "aria",
		Field:        story.FieldRelationship,
		PartnerKind:  story.CardPersona,
		ReplacedText: "Trusts Aria deeply.",
		NewText:      "Guards Aria with her life.",
	})
	if err != nil {
		t.Fatalf("ApplyOrPlace toward Persona failed: %v", err)
	}
	if placed.PartnerKind != story.CardPersona || placed.PartnerID != "" {
		t.Fatalf("placed = %+v, want PartnerKind=persona PartnerID=\"\"", placed)
	}
	deckChars, _ := deck.Cards()
	if !deckChars[0].Relationships[0].WithPersona || deckChars[0].Relationships[0].Static != "Guards Aria with her life." {
		t.Fatalf("updated Character relationship = %+v", deckChars[0].Relationships)
	}
}
