package render

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type gameCardFieldSpec struct {
	Field             story.CardField
	InputID           string
	InputName         string
	StartingInputName string
	WorldInputName    string
	Rows              int
}

func gameCardScalarSpecs() []gameCardFieldSpec {
	scalar := func(field story.CardField, inputID, inputName, startingInputName, worldInputName string, rows int) gameCardFieldSpec {
		return gameCardFieldSpec{
			Field:             field,
			InputID:           inputID,
			InputName:         inputName,
			StartingInputName: startingInputName,
			WorldInputName:    worldInputName,
			Rows:              rows,
		}
	}
	return []gameCardFieldSpec{
		scalar(story.FieldDescription, "game-card-description", "description", "starting_description", "starting_world_description", 4),
		scalar(story.FieldPersonality, "game-card-personality", "personality", "starting_personality", "starting_world_personality", 3),
		scalar(story.FieldScenario, "game-card-scenario", "scenario", "starting_scenario", "starting_world_scenario", 3),
		scalar(story.FieldExampleDialogue, "game-card-example-dialogue", "example_dialogue", "starting_example_dialogue", "starting_world_example_dialogue", 3),
		scalar(story.FieldSecrets, "game-card-secrets", "secrets", "starting_secrets", "starting_world_secrets", 3),
	}
}

type gameCardStoryChangeData struct {
	ID           ident.CardChangeID
	ReplacedText string
	NewText      string
	Reason       string
	RedoVals     string
}

type gameCardFieldData struct {
	Field               story.CardField
	FieldKey            string
	Label               string
	InputID             string
	InputName           string
	StartingInputName   string
	WorldInputName      string
	Rows                int
	PartnerKind         story.CardTargetKind
	PartnerID           ident.CharacterID
	PartnerName         string
	PartnerLabel        string
	IsNewRelationship   bool
	EffectiveText       string
	UnsavedText         string
	StartingText        string
	WorldText           string
	LastEditor          story.CardFieldEditor
	LastEditorLabel     string
	PriorText           string
	ShowPrior           bool
	WorldChanged        bool
	CanResetToWorld     bool
	ResetVals           string
	LatestAppliedID     ident.CardChangeID
	UndoVals            string
	AppliedStoryChanges []gameCardStoryChangeData
	UndoneStoryChanges  []gameCardStoryChangeData
	SkippedStoryChanges []gameCardStoryChangeData
	HasConflict         bool
	ConflictCurrentText string
	ConflictEditorLabel string
	ConflictWorldText   string
}

type gameCardPartnerOptionData struct {
	Value string
	Label string
}

type gameCharacterCardData struct {
	GameID            ident.GameID
	GameDisplayName   string
	WorldName         string
	TargetKind        story.CardTargetKind
	TargetID          ident.CharacterID
	IsPersona         bool
	Name              string
	ReloadURL         string
	SaveAction        string
	ResetAction       string
	CardChangeAction  string
	ErrorBanner       string
	Fields            []gameCardFieldData
	Relationships     []gameCardFieldData
	RelationshipsJSON string
	PartnerOptions    []gameCardPartnerOptionData
}

func (r *Renderer) GameCharacterPreview(v views.GameCharacterPreview) (string, error) {
	return r.run("game-character-preview", v)
}

func (r *Renderer) GameCharacterCard(v views.GameCharacterCard) (string, error) {
	specs := gameCardScalarSpecs()
	specByField := make(map[story.CardField]gameCardFieldSpec, len(specs))
	for _, sp := range specs {
		specByField[sp.Field] = sp
	}

	fields := make([]gameCardFieldData, 0, len(v.Fields))
	for _, fv := range v.Fields {
		sp := specByField[fv.Field]
		fd, err := buildGameCardFieldData(v.TargetKind, v.TargetID, fv, sp)
		if err != nil {
			return "", err
		}
		fields = append(fields, fd)
	}

	rels := make([]gameCardFieldData, 0, len(v.Relationships))
	unsavedRels := make([]views.GameRelationshipUnsavedItem, 0, len(v.Relationships))
	for _, rv := range v.Relationships {
		fd, err := buildGameCardFieldData(v.TargetKind, v.TargetID, rv, gameCardFieldSpec{})
		if err != nil {
			return "", err
		}
		rels = append(rels, fd)
		var worldPtr *string
		if !rv.IsNewRelationship {
			w := rv.WorldText
			worldPtr = &w
		}
		unsavedRels = append(unsavedRels, views.GameRelationshipUnsavedItem{
			PartnerKind:       rv.PartnerKind,
			PartnerID:         rv.PartnerID,
			StartingText:      rv.StartingText,
			StartingWorldText: worldPtr,
			NewText:           rv.UnsavedText,
		})
	}
	rawRels, err := json.Marshal(unsavedRels)
	if err != nil {
		return "", err
	}

	partnerOpts := make([]gameCardPartnerOptionData, 0, len(v.PartnerOptions))
	for _, opt := range v.PartnerOptions {
		val := string(story.CardCharacter) + ":" + string(opt.ID)
		label := opt.Name
		if opt.Kind == story.CardPersona {
			val = string(story.CardPersona)
			label = opt.Name + " (Persona)"
		}
		partnerOpts = append(partnerOpts, gameCardPartnerOptionData{
			Value: val,
			Label: label,
		})
	}

	reloadURL := "/fragment/game/persona"
	if !v.IsPersona && v.TargetKind != story.CardPersona {
		reloadURL = "/fragment/game/characters/" + url.PathEscape(string(v.TargetID))
	}

	return r.run("game-character-form", gameCharacterCardData{
		GameID:            v.GameID,
		GameDisplayName:   v.GameDisplayName,
		WorldName:         v.WorldName,
		TargetKind:        v.TargetKind,
		TargetID:          v.TargetID,
		IsPersona:         v.IsPersona,
		Name:              v.Name,
		ReloadURL:         reloadURL,
		SaveAction:        "/game/characters/save",
		ResetAction:       "/game/characters/reset",
		CardChangeAction:  "/game/characters/card-change",
		ErrorBanner:       v.ErrorBanner,
		Fields:            fields,
		Relationships:     rels,
		RelationshipsJSON: string(rawRels),
		PartnerOptions:    partnerOpts,
	})
}

func buildGameCardFieldData(
	targetKind story.CardTargetKind,
	targetID ident.CharacterID,
	fv views.GameCardFieldView,
	sp gameCardFieldSpec,
) (gameCardFieldData, error) {
	worldCopy := fv.WorldText
	resetVals, err := marshalHxVals(struct {
		TargetKind        story.CardTargetKind `json:"target_kind"`
		TargetID          ident.CharacterID    `json:"target_id"`
		Field             story.CardField      `json:"field"`
		PartnerKind       story.CardTargetKind `json:"partner_kind,omitempty"`
		PartnerID         ident.CharacterID    `json:"partner_id,omitempty"`
		StartingText      string               `json:"starting_text"`
		StartingWorldText *string              `json:"starting_world_text"`
	}{
		TargetKind:        targetKind,
		TargetID:          targetID,
		Field:             fv.Field,
		PartnerKind:       fv.PartnerKind,
		PartnerID:         fv.PartnerID,
		StartingText:      fv.StartingText,
		StartingWorldText: &worldCopy,
	})
	if err != nil {
		return gameCardFieldData{}, err
	}
	var undoVals string
	if fv.LatestAppliedID != 0 {
		undoVals, err = cardChangeHxVals(targetKind, targetID, fv.LatestAppliedID, true, fv.StartingText)
		if err != nil {
			return gameCardFieldData{}, err
		}
	}

	applied := make([]gameCardStoryChangeData, 0, len(fv.AppliedStoryChanges))
	for _, cc := range fv.AppliedStoryChanges {
		applied = append(applied, gameCardStoryChangeData{
			ID:           cc.ID,
			ReplacedText: cc.ReplacedText,
			NewText:      cc.NewText,
		})
	}
	undone := make([]gameCardStoryChangeData, 0, len(fv.UndoneStoryChanges))
	for _, cc := range fv.UndoneStoryChanges {
		redoVals, err := cardChangeHxVals(targetKind, targetID, cc.ID, false, fv.StartingText)
		if err != nil {
			return gameCardFieldData{}, err
		}
		undone = append(undone, gameCardStoryChangeData{
			ID:           cc.ID,
			ReplacedText: cc.ReplacedText,
			NewText:      cc.NewText,
			RedoVals:     redoVals,
		})
	}
	skipped := make([]gameCardStoryChangeData, 0, len(fv.SkippedStoryChanges))
	for _, sk := range fv.SkippedStoryChanges {
		skipped = append(skipped, gameCardStoryChangeData{
			ID:           sk.ID,
			ReplacedText: sk.ReplacedText,
			NewText:      sk.NewText,
			Reason:       sk.Reason,
		})
	}

	fieldKey := string(fv.Field)
	var partnerLabel string
	if fv.Field == story.FieldRelationship {
		fieldKey = fmt.Sprintf("relationship:%s:%s", fv.PartnerKind, fv.PartnerID)
		if fv.PartnerKind == story.CardPersona {
			partnerLabel = "Persona"
		} else {
			partnerLabel = "Character"
		}
	}

	conflictLabel := cardEditorDisplayLabel(fv.ConflictLastEditor)
	if conflictLabel == "" {
		conflictLabel = "World"
	}

	return gameCardFieldData{
		Field:               fv.Field,
		FieldKey:            fieldKey,
		Label:               cardFieldLabel(fv.Field),
		InputID:             sp.InputID,
		InputName:           sp.InputName,
		StartingInputName:   sp.StartingInputName,
		WorldInputName:      sp.WorldInputName,
		Rows:                sp.Rows,
		PartnerKind:         fv.PartnerKind,
		PartnerID:           fv.PartnerID,
		PartnerName:         fv.PartnerName,
		PartnerLabel:        partnerLabel,
		IsNewRelationship:   fv.IsNewRelationship,
		EffectiveText:       fv.EffectiveText,
		UnsavedText:         fv.UnsavedText,
		StartingText:        fv.StartingText,
		WorldText:           fv.WorldText,
		LastEditor:          fv.LastEditor,
		LastEditorLabel:     cardEditorDisplayLabel(fv.LastEditor),
		PriorText:           fv.PriorText,
		ShowPrior:           fv.ShowPrior,
		WorldChanged:        fv.WorldChanged,
		CanResetToWorld:     fv.CanResetToWorld,
		ResetVals:           resetVals,
		LatestAppliedID:     fv.LatestAppliedID,
		UndoVals:            undoVals,
		AppliedStoryChanges: applied,
		UndoneStoryChanges:  undone,
		SkippedStoryChanges: skipped,
		HasConflict:         fv.HasConflict,
		ConflictCurrentText: fv.ConflictCurrentText,
		ConflictEditorLabel: conflictLabel,
		ConflictWorldText:   fv.ConflictWorldText,
	}, nil
}

func cardEditorDisplayLabel(ed story.CardFieldEditor) string {
	switch ed {
	case story.EditorPlayer:
		return "Changed by you"
	case story.EditorStory:
		return "Changed by the story"
	case story.EditorWorld:
		return ""
	default:
		return ""
	}
}

func marshalHxVals(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func cardChangeHxVals(
	targetKind story.CardTargetKind,
	targetID ident.CharacterID,
	id ident.CardChangeID,
	undone bool,
	startingText string,
) (string, error) {
	return marshalHxVals(struct {
		TargetKind   story.CardTargetKind `json:"target_kind"`
		TargetID     ident.CharacterID    `json:"target_id"`
		CardChangeID ident.CardChangeID   `json:"card_change_id"`
		Undone       bool                 `json:"undone"`
		StartingText *string              `json:"starting_text"`
	}{
		TargetKind:   targetKind,
		TargetID:     targetID,
		CardChangeID: id,
		Undone:       undone,
		StartingText: &startingText,
	})
}
