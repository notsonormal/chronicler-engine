package views_test

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestGameCharactersDialogListsPersonaFirstAndAllWorldCharacters(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	if err := f.store.SaveCharacter(ctx, world.Character{
		WorldKey:  "tower",
		ID:        "bob",
		CardSheet: world.CardSheet{Name: "Bob", Scenario: "Bob world"},
	}); err != nil {
		t.Fatal(err)
	}
	msgs, err := f.store.Story(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona,
			Field:      story.FieldSecrets,
			NewText:    "Amy player secret",
			WorldText:  "",
		}); err != nil {
			return err
		}
		_, err := tx.SaveCardChanges(msgs[0].ID, 0, []story.NewCardChange{{
			SourceMessageID: msgs[0].ID,
			TargetKind:      story.CardCharacter,
			TargetID:        "bob",
			Field:           story.FieldScenario,
			ReplacedText:    "Bob world",
			NewText:         "Bob story scenario",
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	dlg, err := f.reader.GameCharactersDialog(ctx, f.game)
	if err != nil {
		t.Fatal(err)
	}
	if len(dlg.Items) != 3 {
		t.Fatalf("items = %+v, want 3", dlg.Items)
	}
	if !dlg.Items[0].IsPersona || dlg.Items[0].Name != "Amy" || !dlg.Items[0].HasPlayerChanges || dlg.Items[0].HasStoryChanges {
		t.Fatalf("unexpected persona row: %+v", dlg.Items[0])
	}
	if dlg.Items[1].TargetID != "ann" || !dlg.Items[1].Present || dlg.Items[1].HasPlayerChanges || dlg.Items[1].HasStoryChanges {
		t.Fatalf("unexpected present character row: %+v", dlg.Items[1])
	}
	if dlg.Items[2].TargetID != "bob" || dlg.Items[2].Present || dlg.Items[2].HasPlayerChanges || !dlg.Items[2].HasStoryChanges {
		t.Fatalf("unexpected absent character row: %+v", dlg.Items[2])
	}

	card, err := f.reader.GameCharacterCard(ctx, f.game, story.CardCharacter, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if card.Name != "Bob" || len(card.Fields) != 5 {
		t.Fatalf("unexpected card: %+v", card)
	}
	if err := card.ApplyConflictAndDraft(
		"Conflict",
		[]jobspec.CardFieldConflict{{Field: story.FieldScenario, CurrentText: "Bob story scenario", LastEditor: story.EditorStory}},
		map[story.CardField]string{story.FieldScenario: "Bob player draft"},
		nil,
	); err != nil {
		t.Fatal(err)
	}
	var scen views.GameCardFieldView
	for _, fld := range card.Fields {
		if fld.Field == story.FieldScenario {
			scen = fld
		}
	}
	if !scen.HasConflict || scen.DraftText != "Bob player draft" || scen.ConflictCurrentText != "Bob story scenario" {
		t.Fatalf("unexpected scenario conflict view: %+v", scen)
	}
}

func TestGameCharacterCardFiltersPresentPartnersFromAddOptions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	if err := f.store.SaveCharacter(ctx, world.Character{
		WorldKey: "tower",
		ID:       "bob",
		CardSheet: world.CardSheet{
			Name:          "Bob",
			Relationships: []world.Relationship{{With: "Amy", Static: "Bob knows Amy."}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.SaveCharacter(ctx, world.Character{
		WorldKey:  "tower",
		ID:        "cara",
		CardSheet: world.CardSheet{Name: "Cara"},
	}); err != nil {
		t.Fatal(err)
	}
	// Resetting a non-World relationship toward Ann to UseWorld keeps Ann available in PartnerOptions.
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
		card.PartnerOptions[0].Value != "character:ann" ||
		card.PartnerOptions[1].Value != "character:cara" {
		t.Fatalf("PartnerOptions = %+v, want [character:ann, character:cara]", card.PartnerOptions)
	}
	if err := card.ApplyConflictAndDraft(
		"Conflict",
		nil,
		nil,
		[]views.GameRelationshipDraftItem{{PartnerKind: story.CardCharacter, PartnerID: "cara", NewText: "Draft"}},
	); err != nil {
		t.Fatal(err)
	}
	if len(card.Relationships) != 2 || card.Relationships[1].PartnerName != "Cara" {
		t.Fatalf("added draft relationship missing partner name: %+v", card.Relationships)
	}
}
