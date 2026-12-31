package jobsteps

import (
	"context"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func loadWorld(ctx context.Context, st ports.Store, key ident.WorldKey) (world.World, error) {
	w, err := st.World(ctx, key)
	if err != nil {
		return world.World{}, err
	}
	chars, err := st.Characters(ctx, key)
	if err != nil {
		return world.World{}, err
	}
	w.Characters = chars
	return w, nil
}

func loadPersona(ctx context.Context, st ports.Store, key ident.PersonaKey) (world.Persona, error) {
	return st.Persona(ctx, key)
}

func overlayCards(
	characters []world.Character,
	persona world.Persona,
	cardChanges []story.CardChange,
	playerChanges []story.PlayerChange,
	cut *ident.MessageID,
) story.OverlaidCards {
	return story.OverlayCards(characters, persona, cardChanges, playerChanges, cut)
}

type fieldSlotKey struct {
	field       story.CardField
	partnerKind story.CardTargetKind
	partnerID   ident.CharacterID
}

func normalizeCardTarget(kind story.CardTargetKind, id ident.CharacterID) (ident.CharacterID, error) {
	switch kind {
	case story.CardCharacter:
		if id == "" {
			return "", &jobspec.InvalidError{Why: "Character ID is required."}
		}
		return id, nil
	case story.CardPersona:
		return "", nil
	default:
		return "", &jobspec.InvalidError{Why: "Unknown card target."}
	}
}

func normalizeFieldSlot(
	targetKind story.CardTargetKind,
	targetID ident.CharacterID,
	field story.CardField,
	partnerKind story.CardTargetKind,
	partnerID ident.CharacterID,
) (fieldSlotKey, error) {
	if !story.IsPlayerEditableField(field) {
		return fieldSlotKey{}, &jobspec.InvalidError{Why: "Field cannot be edited here."}
	}
	if field != story.FieldRelationship {
		if partnerKind != "" || partnerID != "" {
			return fieldSlotKey{}, &jobspec.InvalidError{Why: "Only relationships take a partner."}
		}
		return fieldSlotKey{field: field}, nil
	}
	switch partnerKind {
	case story.CardCharacter:
		if partnerID == "" {
			return fieldSlotKey{}, &jobspec.InvalidError{Why: "Relationship partner ID is required."}
		}
	case story.CardPersona:
		partnerID = ""
	default:
		return fieldSlotKey{}, &jobspec.InvalidError{Why: "Relationship partner is required."}
	}
	if partnerKind == targetKind && partnerID == targetID {
		return fieldSlotKey{}, &jobspec.InvalidError{Why: "A card cannot have a relationship with itself."}
	}
	return fieldSlotKey{field: field, partnerKind: partnerKind, partnerID: partnerID}, nil
}

func fieldConflict(st story.CardFieldState) jobspec.CardFieldConflict {
	return jobspec.CardFieldConflict{
		Field:       st.Field,
		PartnerKind: st.PartnerKind,
		PartnerID:   st.PartnerID,
		CurrentText: st.EffectiveText,
		WorldText:   st.WorldText,
		LastEditor:  st.LastEditor,
	}
}

func savePlayerChanges(tx ports.GameTx, edit jobspec.PlayerCardEdit) (bool, error) {
	targetID, err := normalizeCardTarget(edit.TargetKind, edit.TargetID)
	if err != nil {
		return false, err
	}
	slots := make([]fieldSlotKey, len(edit.Fields))
	seen := make(map[fieldSlotKey]bool, len(edit.Fields))
	for i, f := range edit.Fields {
		slot, err := normalizeFieldSlot(edit.TargetKind, targetID, f.Field, f.PartnerKind, f.PartnerID)
		if err != nil {
			return false, err
		}
		if seen[slot] {
			return false, &jobspec.InvalidError{Why: "Duplicate field in edit request."}
		}
		seen[slot] = true
		slots[i] = slot
	}
	chars, persona, err := tx.Cards()
	if err != nil {
		return false, err
	}
	cardChanges, err := tx.CardChanges()
	if err != nil {
		return false, err
	}
	playerChanges, err := tx.PlayerChanges()
	if err != nil {
		return false, err
	}
	overlaid := overlayCards(chars, persona, cardChanges, playerChanges, nil)
	meta, ok := overlaid.Card(edit.TargetKind, targetID)
	if !ok {
		return false, &jobspec.InvalidError{Why: "Character not found in this World."}
	}
	var conflicts []jobspec.CardFieldConflict
	toSave := make([]story.NewPlayerChange, 0, len(edit.Fields))
	for i, f := range edit.Fields {
		slot := slots[i]
		cur, exists := meta.Field(slot.field, slot.partnerKind, slot.partnerID)
		if slot.field == story.FieldRelationship && slot.partnerKind == story.CardCharacter && !exists {
			if !slices.ContainsFunc(chars, func(c world.Character) bool { return c.ID == slot.partnerID }) {
				return false, &jobspec.InvalidError{Why: "Partner Character not found in this World."}
			}
		}
		if cur.EffectiveText != f.StartingText || (f.StartingWorldText != nil && cur.WorldText != *f.StartingWorldText) {
			conflicts = append(conflicts, fieldConflict(cur))
			continue
		}
		nextText := f.NewText
		if slot.field == story.FieldRelationship {
			nextText = strings.TrimSpace(nextText)
		}
		if nextText == f.StartingText {
			continue
		}
		toSave = append(toSave, story.NewPlayerChange{
			TargetKind:  edit.TargetKind,
			TargetID:    targetID,
			Field:       slot.field,
			PartnerKind: slot.partnerKind,
			PartnerID:   slot.partnerID,
			UseWorld:    false,
			NewText:     nextText,
			WorldText:   cur.WorldText,
		})
	}
	if len(conflicts) > 0 {
		return false, &jobspec.ConflictError{
			Why:       "The card changed while you were editing it.",
			Conflicts: conflicts,
		}
	}
	if len(toSave) == 0 {
		return false, nil
	}
	if err := tx.SavePlayerChanges(toSave...); err != nil {
		return false, err
	}
	return true, nil
}

func resetPlayerField(tx ports.GameTx, reset jobspec.PlayerFieldReset) (bool, error) {
	targetID, err := normalizeCardTarget(reset.TargetKind, reset.TargetID)
	if err != nil {
		return false, err
	}
	slot, err := normalizeFieldSlot(reset.TargetKind, targetID, reset.Field, reset.PartnerKind, reset.PartnerID)
	if err != nil {
		return false, err
	}
	chars, persona, err := tx.Cards()
	if err != nil {
		return false, err
	}
	cardChanges, err := tx.CardChanges()
	if err != nil {
		return false, err
	}
	playerChanges, err := tx.PlayerChanges()
	if err != nil {
		return false, err
	}
	overlaid := overlayCards(chars, persona, cardChanges, playerChanges, nil)
	meta, ok := overlaid.Card(reset.TargetKind, targetID)
	if !ok {
		return false, &jobspec.InvalidError{Why: "Character not found in this World."}
	}
	cur, _ := meta.Field(slot.field, slot.partnerKind, slot.partnerID)
	if cur.EffectiveText != reset.StartingText || (reset.StartingWorldText != nil && cur.WorldText != *reset.StartingWorldText) {
		return false, &jobspec.ConflictError{
			Why:       "The card changed while you were editing it.",
			Conflicts: []jobspec.CardFieldConflict{fieldConflict(cur)},
		}
	}
	if cur.LastEditor == story.EditorWorld && len(cur.AppliedStoryChanges) == 0 &&
		(cur.PlayerChange == nil || cur.PlayerChange.UseWorld) {
		return false, nil
	}
	if err := tx.SavePlayerChanges(story.NewPlayerChange{
		TargetKind:  reset.TargetKind,
		TargetID:    targetID,
		Field:       slot.field,
		PartnerKind: slot.partnerKind,
		PartnerID:   slot.partnerID,
		UseWorld:    true,
	}); err != nil {
		return false, err
	}
	return true, nil
}

func setCardChangeUndone(tx ports.GameTx, undo jobspec.CardChangeUndo) (bool, error) {
	if undo.CardChangeID <= 0 {
		return false, &jobspec.InvalidError{Why: "Card change ID is required."}
	}
	chars, persona, err := tx.Cards()
	if err != nil {
		return false, err
	}
	cardChanges, err := tx.CardChanges()
	if err != nil {
		return false, err
	}
	var target *story.CardChange
	for i := range cardChanges {
		if cardChanges[i].ID == undo.CardChangeID {
			target = &cardChanges[i]
			break
		}
	}
	if target == nil {
		return false, &jobspec.InvalidError{Why: "Card change not found."}
	}
	playerChanges, err := tx.PlayerChanges()
	if err != nil {
		return false, err
	}
	overlaid := overlayCards(chars, persona, cardChanges, playerChanges, nil)
	meta, ok := overlaid.Card(target.TargetKind, target.TargetID)
	if !ok {
		return false, &jobspec.InvalidError{Why: "Character not found in this World."}
	}
	if undo.StartingText != nil {
		cur, _ := meta.Field(target.Field, target.PartnerKind, target.PartnerID)
		if cur.EffectiveText != *undo.StartingText {
			return false, &jobspec.ConflictError{
				Why:       "The card changed while you were editing it.",
				Conflicts: []jobspec.CardFieldConflict{fieldConflict(cur)},
			}
		}
	}
	if target.Undone == undo.Undone {
		return false, nil
	}
	if err := tx.SetCardChangeUndone(undo.CardChangeID, undo.Undone); err != nil {
		return false, err
	}
	return true, nil
}
