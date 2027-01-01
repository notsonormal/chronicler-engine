package views_test

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestGameCharacterPreviewAndCardOverlay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	if err := storetest.SaveCharacter(ctx, f.store, world.Character{
		WorldKey: "tower",
		ID:       "bob",
		CardSheet: world.CardSheet{
			Name:          "Bob",
			Description:   "Bob guards {{user}}.\nAppearance: Blue coat.",
			Personality:   "Stoic around {{user}}.",
			Scenario:      "Bob world",
			Secrets:       "Bob secret",
			Inventory:     []string{"Key for {{user}}"},
			ProfileImage:  "data/images/bob_profile.png",
			HeadshotImage: "data/images/bob_head.png",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SaveCharacter(ctx, f.store, world.Character{
		WorldKey: "tower",
		ID:       "cara",
		CardSheet: world.CardSheet{
			Name:          "Cara",
			HeadshotImage: "data/images/cara_head.png",
		},
	}); err != nil {
		t.Fatal(err)
	}
	msgs, err := f.store.Story(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter,
			TargetID:   "bob",
			Field:      story.FieldPersonality,
			NewText:    "Gentle around {{user}}.",
			WorldText:  "Stoic around {{user}}.",
		}); err != nil {
			return err
		}
		_, err := tx.SaveCardChanges(msgs[0].ID, 0, []story.NewCardChange{{
			SourceMessageID: msgs[0].ID,
			TargetKind:      story.CardCharacter,
			TargetID:        "bob",
			Field:           story.FieldRole,
			ReplacedText:    "Bob guards Amy.",
			NewText:         "Bob shields Amy.",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	preview, err := f.reader.GameCharacterPreview(ctx, f.game, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Name != "Bob" ||
		preview.ImageURL != "/data/images/bob_profile.png" ||
		preview.Description != "Bob shields Amy.\nAppearance: Blue coat." ||
		preview.Personality != "Gentle around Amy." ||
		preview.Inventory != "Key for Amy" {
		t.Fatalf("unexpected bob preview: %+v", preview)
	}

	fallbackPreview, err := f.reader.GameCharacterPreview(ctx, f.game, "cara")
	if err != nil {
		t.Fatal(err)
	}
	if fallbackPreview.ImageURL != "/data/images/cara_head.png" ||
		fallbackPreview.Description != "" ||
		fallbackPreview.Personality != "" ||
		fallbackPreview.Inventory != "" {
		t.Fatalf("unexpected cara fallback preview: %+v", fallbackPreview)
	}

	if _, err := f.reader.GameCharacterPreview(ctx, f.game, "missing"); err == nil {
		t.Fatal("expected error for missing character")
	}

	card, err := f.reader.GameCharacterCard(ctx, f.game, story.CardCharacter, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if card.Name != "Bob" || len(card.Fields) != 5 {
		t.Fatalf("unexpected card: %+v", card)
	}
	card.ApplyConflictAndUnsaved(
		"Conflict",
		[]jobspec.CardFieldConflict{{Field: story.FieldScenario, CurrentText: "Bob story scenario", LastEditor: story.EditorStory}},
		map[story.CardField]string{story.FieldScenario: "Bob player unsaved"},
		nil,
	)
	var scen views.GameCardFieldView
	for _, fld := range card.Fields {
		if fld.Field == story.FieldScenario {
			scen = fld
		}
	}
	if !scen.HasConflict || scen.UnsavedText != "Bob player unsaved" || scen.ConflictCurrentText != "Bob story scenario" {
		t.Fatalf("unexpected scenario conflict view: %+v", scen)
	}
}

func TestGameCharacterCardFiltersPresentPartnersFromAddOptions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	if err := storetest.SaveCharacter(ctx, f.store, world.Character{
		WorldKey: "tower",
		ID:       "bob",
		CardSheet: world.CardSheet{
			Name:          "Bob",
			Relationships: []world.Relationship{{WithPersona: true, Static: "Bob knows Amy."}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SaveCharacter(ctx, f.store, world.Character{
		WorldKey:  "tower",
		ID:        "cara",
		CardSheet: world.CardSheet{Name: "Cara"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind:  story.CardCharacter,
			TargetID:    "bob",
			Field:       story.FieldRelationship,
			PartnerKind: story.CardCharacter,
			PartnerID:   "ann",
			UseWorld:    true,
		})
	}); err != nil {
		t.Fatal(err)
	}

	card, err := f.reader.GameCharacterCard(ctx, f.game, story.CardCharacter, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if len(card.Relationships) != 1 || card.Relationships[0].PartnerKind != story.CardPersona {
		t.Fatalf("Relationships = %+v, want only Persona", card.Relationships)
	}
	if len(card.PartnerOptions) != 2 ||
		card.PartnerOptions[0].Kind != story.CardCharacter || card.PartnerOptions[0].ID != "ann" ||
		card.PartnerOptions[1].Kind != story.CardCharacter || card.PartnerOptions[1].ID != "cara" {
		t.Fatalf("PartnerOptions = %+v, want [character:ann, character:cara]", card.PartnerOptions)
	}
	card.ApplyConflictAndUnsaved(
		"Conflict",
		nil,
		nil,
		[]views.GameRelationshipUnsavedItem{{PartnerKind: story.CardCharacter, PartnerID: "cara", NewText: "Unsaved"}},
	)
	if len(card.Relationships) != 2 || card.Relationships[1].PartnerName != "Cara" {
		t.Fatalf("added unsaved relationship missing partner name: %+v", card.Relationships)
	}
}
