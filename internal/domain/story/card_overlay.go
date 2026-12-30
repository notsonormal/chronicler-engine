package story

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type CardFieldEditor string

const (
	EditorWorld  CardFieldEditor = "world"
	EditorStory  CardFieldEditor = "story"
	EditorPlayer CardFieldEditor = "player"
)

// PlayerEditableFields lists the scalar fields of a card in dialog display order.
var PlayerEditableFields = []CardField{
	FieldDescription,
	FieldPersonality,
	FieldScenario,
	FieldExampleDialogue,
	FieldSecrets,
}

type SkippedCardChange struct {
	Change CardChange
	Reason string
}

type CardFieldState struct {
	Field               CardField
	PartnerKind         CardTargetKind
	PartnerID           string
	PartnerName         string
	EffectiveText       string
	WorldText           string
	WorldHasLine        bool
	EffectiveHasLine    bool
	LastEditor          CardFieldEditor
	PriorText           string
	PlayerChange        *PlayerChange
	WorldChanged        bool
	AppliedStoryChanges []CardChange
	UndoneStoryChanges  []CardChange
	SkippedStoryChanges []SkippedCardChange
	CoveredStoryChanges []CardChange
	LatestAppliedID     ident.CardChangeID
}

type CardOverlayMetadata struct {
	TargetKind    CardTargetKind
	TargetID      string
	Name          string
	Fields        map[CardField]CardFieldState
	Relationships []CardFieldState
}

func (m CardOverlayMetadata) Field(field CardField, partnerKind CardTargetKind, partnerID string) (CardFieldState, bool) {
	canonical := CanonicalCardField(field)
	if canonical != FieldRelationship {
		st, ok := m.Fields[canonical]
		return st, ok
	}
	if partnerKind == CardPersona {
		partnerID = ""
	}
	for _, rel := range m.Relationships {
		if rel.PartnerKind == partnerKind && rel.PartnerID == partnerID {
			return rel, true
		}
	}
	return CardFieldState{
		Field:       FieldRelationship,
		PartnerKind: partnerKind,
		PartnerID:   partnerID,
		LastEditor:  EditorWorld,
	}, false
}

type OverlaidCards struct {
	Characters    []world.Character
	Persona       world.Persona
	Skipped       []string
	PersonaMeta   CardOverlayMetadata
	CharacterMeta []CardOverlayMetadata
}

func (o OverlaidCards) Card(kind CardTargetKind, id string) (CardOverlayMetadata, bool) {
	if kind == CardPersona {
		return o.PersonaMeta, true
	}
	for _, meta := range o.CharacterMeta {
		if meta.TargetID == id {
			return meta, true
		}
	}
	return CardOverlayMetadata{}, false
}

type slotKey struct {
	target  cardTarget
	field   CardField
	partner cardTarget
}

// OverlayCards builds the Characters and Persona cards as a Game sees them by laying active,
// non-undone story CardChanges (filtered by cut when non-nil) and PlayerChanges over the
// World's cards in chronological order, and returns per-field resolution metadata.
func OverlayCards(
	characters []world.Character,
	persona world.Persona,
	cardChanges []CardChange,
	playerChanges []PlayerChange,
	cut *ident.MessageID,
) OverlaidCards {
	shown := CardChangesShownBefore(cardChanges, cut)
	deck := NewCardDeck(characters, persona, PersonaLabel(persona.Name))

	out := OverlaidCards{
		CharacterMeta: make([]CardOverlayMetadata, 0, len(characters)),
	}

	knownChar := make(map[string]bool, len(characters))
	for _, ch := range characters {
		knownChar[string(ch.ID)] = true
	}

	playerBySlot := make(map[slotKey]PlayerChange, len(playerChanges))
	var playerRelPartners []slotKey
	for _, pc := range playerChanges {
		target := cardTargetOf(pc.TargetKind, pc.TargetID)
		if deck.findCard(target) == nil {
			continue
		}
		var partner cardTarget
		if pc.Field == FieldRelationship {
			partner, _ = partnerTargetOf(pc.PartnerKind, pc.PartnerID)
		}
		key := slotKey{target: target, field: CanonicalCardField(pc.Field), partner: partner}
		playerBySlot[key] = pc
		if pc.Field == FieldRelationship {
			playerRelPartners = append(playerRelPartners, key)
		}
	}

	storyBySlot := make(map[slotKey][]CardChange, len(shown))
	var storyRelPartners []slotKey
	storyPartnerNames := make(map[cardTarget]string)
	for _, cc := range shown {
		target := cardTargetOf(cc.TargetKind, cc.TargetID)
		if deck.findCard(target) == nil {
			if !cc.Undone {
				out.Skipped = append(out.Skipped, fmt.Sprintf("card change (%s/%s/%s): card `%s` does not exist", cc.TargetKind, cc.TargetID, cc.Field, formatTarget(target)))
			}
			continue
		}
		var partner cardTarget
		if cc.Field == FieldRelationship {
			partner, _ = partnerTargetOf(cc.PartnerKind, cc.PartnerID)
			if cc.PartnerName != "" && storyPartnerNames[partner] == "" {
				storyPartnerNames[partner] = cc.PartnerName
			}
		}
		key := slotKey{target: target, field: CanonicalCardField(cc.Field), partner: partner}
		storyBySlot[key] = append(storyBySlot[key], cc)
		if cc.Field == FieldRelationship {
			storyRelPartners = append(storyRelPartners, key)
		}
	}

	for i := range deck.cards {
		card := &deck.cards[i]
		meta := CardOverlayMetadata{
			TargetKind: card.target.kind,
			TargetID:   card.target.id,
			Name:       card.displayName,
			Fields:     make(map[CardField]CardFieldState, len(PlayerEditableFields)),
		}
		for _, field := range PlayerEditableFields {
			key := slotKey{target: card.target, field: field}
			var pcPtr *PlayerChange
			if pc, ok := playerBySlot[key]; ok {
				cp := pc
				pcPtr = &cp
			}
			worldText := scalarSheetField(card.sheet, field)
			st, skippedStrs := resolveScalarSlot(card.displayName, field, worldText, pcPtr, storyBySlot[key])
			out.Skipped = append(out.Skipped, skippedStrs...)
			meta.Fields[field] = st
			setScalarSheetField(card.sheet, field, st.EffectiveText)
		}

		// Collect relationship partners in World order, then player/story additions.
		worldIdx := make(map[cardTarget]int, len(card.relTargets))
		orderedPartners := make([]cardTarget, 0, len(card.relTargets)+len(playerRelPartners)+len(storyRelPartners))
		seenPartner := make(map[cardTarget]bool, len(card.relTargets)+4)
		for idx, partner := range card.relTargets {
			worldIdx[partner] = idx
			if !seenPartner[partner] {
				seenPartner[partner] = true
				orderedPartners = append(orderedPartners, partner)
			}
		}
		for _, key := range playerRelPartners {
			if key.target != card.target || seenPartner[key.partner] {
				continue
			}
			if key.partner.kind == CardCharacter && !knownChar[key.partner.id] {
				continue
			}
			seenPartner[key.partner] = true
			orderedPartners = append(orderedPartners, key.partner)
		}
		for _, key := range storyRelPartners {
			if key.target != card.target || seenPartner[key.partner] {
				continue
			}
			seenPartner[key.partner] = true
			orderedPartners = append(orderedPartners, key.partner)
		}

		nextRels := make([]world.Relationship, 0, len(orderedPartners))
		for _, partner := range orderedPartners {
			key := slotKey{target: card.target, field: FieldRelationship, partner: partner}
			var pcPtr *PlayerChange
			if pc, ok := playerBySlot[key]; ok {
				cp := pc
				pcPtr = &cp
			}
			worldText := ""
			worldHasLine := false
			if idx, ok := worldIdx[partner]; ok {
				worldText = card.sheet.Relationships[idx].Static
				worldHasLine = true
			}
			partnerLabel := deck.partnerNames[partner]
			if partnerLabel == "" {
				if partner.kind == CardPersona {
					partnerLabel = deck.personaName
				} else if name := storyPartnerNames[partner]; name != "" {
					partnerLabel = name
				} else {
					partnerLabel = partner.id
				}
			}
			st, skippedStrs := resolveRelationshipSlot(card.displayName, partner, partnerLabel, worldText, worldHasLine, pcPtr, storyBySlot[key])
			out.Skipped = append(out.Skipped, skippedStrs...)
			if !worldHasLine && pcPtr != nil && pcPtr.UseWorld &&
				len(st.AppliedStoryChanges) == 0 && len(st.UndoneStoryChanges) == 0 && len(st.SkippedStoryChanges) == 0 {
				continue
			}
			meta.Relationships = append(meta.Relationships, st)
			if st.EffectiveHasLine {
				var with string
				if idx, ok := worldIdx[partner]; ok {
					with = string(card.sheet.Relationships[idx].With)
				} else {
					with = deck.partnerRelationshipWith(card.target, partner)
					if with == "" {
						with = partnerLabel
					}
				}
				nextRels = append(nextRels, world.Relationship{
					With:   ident.CharacterID(with),
					Static: st.EffectiveText,
				})
			}
		}
		if len(nextRels) == 0 {
			card.sheet.Relationships = nil
		} else {
			card.sheet.Relationships = nextRels
		}

		if card.target.kind == CardPersona {
			out.PersonaMeta = meta
		} else {
			out.CharacterMeta = append(out.CharacterMeta, meta)
		}
	}

	if len(shown) == 0 && len(playerChanges) == 0 {
		out.Characters = cloneCharacters(characters)
		out.Persona = persona.Clone()
		return out
	}
	out.Characters, out.Persona = deck.Cards()
	return out
}

func resolveScalarSlot(
	cardName string,
	field CardField,
	worldText string,
	pc *PlayerChange,
	changes []CardChange,
) (CardFieldState, []string) {
	st := CardFieldState{
		Field:            field,
		WorldText:        worldText,
		EffectiveHasLine: true,
		PlayerChange:     pc,
	}
	covered, after := partitionByPlayerChange(changes, pc)
	st.CoveredStoryChanges = covered

	switch {
	case pc == nil:
		st.EffectiveText = worldText
		st.LastEditor = EditorWorld
	case pc.UseWorld:
		st.EffectiveText = worldText
		st.LastEditor = EditorWorld
	default:
		st.EffectiveText = pc.NewText
		st.LastEditor = EditorPlayer
		st.PriorText = worldText
		st.WorldChanged = worldText != pc.WorldText
	}

	var skippedStrs []string
	for _, cc := range after {
		if cc.Undone {
			st.UndoneStoryChanges = append(st.UndoneStoryChanges, cc)
			continue
		}
		var next string
		var err error
		if cc.Field == FieldRole {
			next, err = applyRoleText(st.EffectiveText, cardName, cc.ReplacedText, cc.NewText)
		} else {
			next, err = applyPlainText(st.EffectiveText, cardName, string(cc.Field), cc.ReplacedText, cc.NewText)
		}
		if err != nil {
			st.SkippedStoryChanges = append(st.SkippedStoryChanges, SkippedCardChange{Change: cc, Reason: err.Error()})
			skippedStrs = append(skippedStrs, fmt.Sprintf("card change (%s/%s/%s): %s", cc.TargetKind, cc.TargetID, cc.Field, err.Error()))
			continue
		}
		st.PriorText = st.EffectiveText
		st.EffectiveText = next
		st.LastEditor = EditorStory
		st.AppliedStoryChanges = append(st.AppliedStoryChanges, cc)
		st.LatestAppliedID = cc.ID
	}
	return st, skippedStrs
}

func resolveRelationshipSlot(
	cardName string,
	partner cardTarget,
	partnerLabel string,
	worldText string,
	worldHasLine bool,
	pc *PlayerChange,
	changes []CardChange,
) (CardFieldState, []string) {
	st := CardFieldState{
		Field:        FieldRelationship,
		PartnerKind:  partner.kind,
		PartnerID:    partner.id,
		PartnerName:  partnerLabel,
		WorldText:    worldText,
		WorldHasLine: worldHasLine,
		PlayerChange: pc,
	}
	covered, after := partitionByPlayerChange(changes, pc)
	st.CoveredStoryChanges = covered

	switch {
	case pc == nil:
		st.EffectiveText = worldText
		st.EffectiveHasLine = worldHasLine
		st.LastEditor = EditorWorld
	case pc.UseWorld:
		st.EffectiveText = worldText
		st.EffectiveHasLine = worldHasLine
		st.LastEditor = EditorWorld
	default:
		trimmed := strings.TrimSpace(pc.NewText)
		st.EffectiveText = trimmed
		st.EffectiveHasLine = trimmed != ""
		st.LastEditor = EditorPlayer
		st.PriorText = worldText
		st.WorldChanged = worldText != pc.WorldText
	}

	var skippedStrs []string
	for _, cc := range after {
		if cc.Undone {
			st.UndoneStoryChanges = append(st.UndoneStoryChanges, cc)
			continue
		}
		next, keep, err := applyRelationshipText(st.EffectiveText, st.EffectiveHasLine, cardName, partnerLabel, cc.ReplacedText, cc.NewText)
		if err != nil {
			st.SkippedStoryChanges = append(st.SkippedStoryChanges, SkippedCardChange{Change: cc, Reason: err.Error()})
			skippedStrs = append(skippedStrs, fmt.Sprintf("card change (%s/%s/%s): %s", cc.TargetKind, cc.TargetID, cc.Field, err.Error()))
			continue
		}
		st.PriorText = st.EffectiveText
		st.EffectiveText = next
		st.EffectiveHasLine = keep
		st.LastEditor = EditorStory
		st.AppliedStoryChanges = append(st.AppliedStoryChanges, cc)
		st.LatestAppliedID = cc.ID
	}
	return st, skippedStrs
}

func partitionByPlayerChange(changes []CardChange, pc *PlayerChange) (covered, after []CardChange) {
	if pc == nil {
		return nil, slices.Clone(changes)
	}
	for _, cc := range changes {
		if !cc.CreatedAt.After(pc.CreatedAt) {
			covered = append(covered, cc)
		} else {
			after = append(after, cc)
		}
	}
	return covered, after
}

func scalarSheetField(sheet *world.CardSheet, field CardField) string {
	switch field {
	case FieldDescription:
		return sheet.Description
	case FieldPersonality:
		return sheet.Personality
	case FieldScenario:
		return sheet.Scenario
	case FieldExampleDialogue:
		return sheet.ExampleDialogue
	case FieldSecrets:
		return sheet.Secrets
	case FieldRole, FieldRelationship:
		return ""
	default:
		return ""
	}
}

func setScalarSheetField(sheet *world.CardSheet, field CardField, value string) {
	switch field {
	case FieldDescription:
		sheet.Description = value
	case FieldPersonality:
		sheet.Personality = value
	case FieldScenario:
		sheet.Scenario = value
	case FieldExampleDialogue:
		sheet.ExampleDialogue = value
	case FieldSecrets:
		sheet.Secrets = value
	case FieldRole, FieldRelationship:
	}
}
