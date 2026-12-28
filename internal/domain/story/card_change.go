package story

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	appearanceMarker     = "Appearance:"
	namelessPersonaLabel = "Player"
)

// PersonaLabel returns name, or "Player" when name is empty or whitespace.
func PersonaLabel(name string) string {
	if strings.TrimSpace(name) == "" {
		return namelessPersonaLabel
	}
	return name
}

// RoleOfDescription returns the role text before "Appearance:" in description, if non-empty.
func RoleOfDescription(description string) (string, bool) {
	before, _, found := strings.Cut(description, appearanceMarker)
	if !found {
		return "", false
	}
	role := strings.TrimSpace(before)
	if role == "" {
		return "", false
	}
	return role, true
}

// ReplaceRoleInDescription replaces the first occurrence of replaces inside the role section
// before "Appearance:" while preserving surrounding whitespace.
func ReplaceRoleInDescription(description, replaces, text string) (string, bool) {
	before, after, found := strings.Cut(description, appearanceMarker)
	if !found {
		return "", false
	}
	role := strings.TrimSpace(before)
	if role == "" || !strings.Contains(role, replaces) {
		return "", false
	}
	updated := strings.TrimSpace(strings.Replace(role, replaces, text, 1))
	if updated == "" {
		return appearanceMarker + after, true
	}
	leadLen := len(before) - len(strings.TrimLeftFunc(before, unicode.IsSpace))
	leading := before[:leadLen]
	sep := before[len(strings.TrimRightFunc(before, unicode.IsSpace)):]
	return leading + updated + sep + appearanceMarker + after, true
}

// CardChangesShownBefore holds back writer changes whose source Message is still in kept history
// so cards before history stay stable between cuts. Unowned player edits (SourceMessageID == 0)
// always apply.
func CardChangesShownBefore(changes []CardChange, firstKept *ident.MessageID) []CardChange {
	return ItemsBefore(changes, firstKept, func(c CardChange, cut ident.MessageID) bool {
		return c.SourceMessageID == 0 || c.SourceMessageID < cut
	})
}

// ApplyCardChanges overlays changes in chronological order onto copies of characters and persona.
// Stale or invalid changes are skipped and returned as warnings.
func ApplyCardChanges(
	characters []world.Character,
	persona world.Persona,
	changes []CardChange,
) ([]world.Character, world.Persona, []string) {
	if len(changes) == 0 {
		return cloneCharacters(characters), persona.Clone(), nil
	}
	deck := NewCardDeck(characters, persona, PersonaLabel(persona.Name))
	var skipped []string
	for _, change := range changes {
		if _, err := deck.applyOne(newChangeOf(change), false); err != nil {
			skipped = append(skipped, fmt.Sprintf("card change (%s/%s/%s): %s", change.TargetKind, change.TargetID, change.Field, err.Error()))
		}
	}
	chars, per := deck.Cards()
	return chars, per, skipped
}

func newChangeOf(c CardChange) NewCardChange {
	return NewCardChange{
		Origin:          c.Origin,
		SourceMessageID: c.SourceMessageID,
		TargetKind:      c.TargetKind,
		TargetID:        c.TargetID,
		TargetName:      c.TargetName,
		Field:           c.Field,
		PartnerKind:     c.PartnerKind,
		PartnerID:       c.PartnerID,
		PartnerName:     c.PartnerName,
		ReplacedText:    c.ReplacedText,
		NewText:         c.NewText,
	}
}

type cardTarget struct {
	kind CardTargetKind
	id   string
}

func targetOfChange(c NewCardChange) cardTarget {
	if c.TargetKind == CardPersona {
		return cardTarget{kind: CardPersona}
	}
	return cardTarget{kind: CardCharacter, id: c.TargetID}
}

func partnerOfChange(c NewCardChange) (cardTarget, bool) {
	if c.Field != FieldRelationship {
		return cardTarget{}, false
	}
	if c.PartnerKind == CardPersona {
		return cardTarget{kind: CardPersona}, true
	}
	return cardTarget{kind: CardCharacter, id: c.PartnerID}, true
}

type fieldPlace struct {
	field   CardField
	partner cardTarget
}

type editableCard struct {
	target      cardTarget
	displayName string
	sheet       *world.CardSheet
	relTargets  []cardTarget
}

func (c *editableCard) fieldText(place fieldPlace) (string, bool) {
	switch place.field {
	case FieldRole:
		return RoleOfDescription(c.sheet.Description)
	case FieldScenario:
		s := strings.TrimSpace(c.sheet.Scenario)
		return s, s != ""
	case FieldSecrets:
		s := strings.TrimSpace(c.sheet.Secrets)
		return s, s != ""
	case FieldRelationship:
		for i, target := range c.relTargets {
			if target == place.partner {
				return c.sheet.Relationships[i].Static, true
			}
		}
		return "", false
	default:
		return "", false
	}
}

func (c *editableCard) candidatePlaces(named fieldPlace) []fieldPlace {
	places := make([]fieldPlace, 0, 4+len(c.relTargets))
	places = append(places, named,
		fieldPlace{field: FieldRole},
		fieldPlace{field: FieldScenario},
		fieldPlace{field: FieldSecrets},
	)
	for _, target := range c.relTargets {
		places = append(places, fieldPlace{field: FieldRelationship, partner: target})
	}
	return places
}

// CardDeck holds cloned Character and Persona cards with `{{user}}` expanded so validated card
// changes can be applied sequentially.
type CardDeck struct {
	characters   []world.Character
	persona      world.Persona
	cards        []editableCard
	partnerNames map[cardTarget]string
	personaName  string
}

// NewCardDeck clones characters and persona, expands `{{user}}`, and prepares sequential edits.
func NewCardDeck(characters []world.Character, persona world.Persona, personaLabel string) *CardDeck {
	charsCopy := cloneCharacters(characters)
	personaCopy := persona.Clone()
	charIDs := make(map[ident.CharacterID]bool, len(charsCopy))
	namesToIDs := make(map[string]ident.CharacterID, len(charsCopy))
	partnerNames := make(map[cardTarget]string, len(charsCopy)+1)
	for _, ch := range charsCopy {
		charIDs[ch.ID] = true
		namesToIDs[ch.Name] = ch.ID
		partnerNames[cardTarget{kind: CardCharacter, id: string(ch.ID)}] = ch.Name
	}
	effectivePersona := PersonaLabel(personaLabel)
	partnerNames[cardTarget{kind: CardPersona}] = effectivePersona

	d := &CardDeck{
		characters:   charsCopy,
		persona:      personaCopy,
		cards:        make([]editableCard, 0, len(charsCopy)+1),
		partnerNames: partnerNames,
		personaName:  effectivePersona,
	}
	for i := range d.characters {
		expandCardUser(&d.characters[i].CardSheet, effectivePersona)
		relTargets := make([]cardTarget, len(d.characters[i].Relationships))
		for j, rel := range d.characters[i].Relationships {
			relTargets[j] = charRelTarget(rel.With, charIDs, effectivePersona)
		}
		d.cards = append(d.cards, editableCard{
			target:      cardTarget{kind: CardCharacter, id: string(d.characters[i].ID)},
			displayName: d.characters[i].Name,
			sheet:       &d.characters[i].CardSheet,
			relTargets:  relTargets,
		})
	}

	expandCardUser(&d.persona.CardSheet, effectivePersona)
	personaRelTargets := make([]cardTarget, len(d.persona.Relationships))
	for j, rel := range d.persona.Relationships {
		personaRelTargets[j] = personaRelTarget(rel.With, namesToIDs)
	}
	d.cards = append(d.cards, editableCard{
		target:      cardTarget{kind: CardPersona},
		displayName: effectivePersona,
		sheet:       &d.persona.CardSheet,
		relTargets:  personaRelTargets,
	})
	return d
}

// Cards returns the deck's current Character and Persona copies.
func (d *CardDeck) Cards() ([]world.Character, world.Persona) {
	return d.characters, d.persona
}

// ApplyOrPlace validates and applies change, re-aiming a non-empty ReplacedText to the first
// matching field or relationship line on the target card when the named field lacks it.
func (d *CardDeck) ApplyOrPlace(change NewCardChange) (NewCardChange, error) {
	return d.applyOne(change, true)
}

func (d *CardDeck) applyOne(change NewCardChange, allowPlaced bool) (NewCardChange, error) {
	target := targetOfChange(change)
	partner, _ := partnerOfChange(change)
	resolved := fieldPlace{field: change.Field, partner: partner}
	if allowPlaced {
		resolved = d.placed(target, resolved, change.ReplacedText)
	}

	allowMissingPartner := !allowPlaced
	if resolved.field == FieldRelationship {
		_, knownPartner := d.partnerNames[resolved.partner]
		if resolved.partner == target || (!allowMissingPartner && !knownPartner) {
			return NewCardChange{}, fmt.Errorf(
				"%s cannot have a relationship line toward `%s`",
				d.cardDisplayName(target),
				formatTarget(resolved.partner),
			)
		}
	}

	var partnerLabel, storedWith string
	if resolved.field == FieldRelationship {
		partnerLabel = d.partnerNames[resolved.partner]
		if partnerLabel == "" {
			if resolved.partner.kind == CardPersona {
				partnerLabel = d.personaName
			} else {
				partnerLabel = resolved.partner.id
			}
		}
		storedWith = d.partnerRelationshipWith(target, resolved.partner)
		if storedWith == "" {
			storedWith = partnerLabel
		}
	}

	card := d.findCard(target)
	if card == nil {
		return NewCardChange{}, fmt.Errorf("card `%s` does not exist", formatTarget(target))
	}

	var err error
	switch resolved.field {
	case FieldRole:
		err = applyRole(card, change.ReplacedText, change.NewText)
	case FieldScenario:
		err = applyPlainField(&card.sheet.Scenario, card.displayName, "scenario", change.ReplacedText, change.NewText)
	case FieldSecrets:
		err = applyPlainField(&card.sheet.Secrets, card.displayName, "secrets", change.ReplacedText, change.NewText)
	case FieldRelationship:
		err = applyRelationship(card, resolved.partner, partnerLabel, storedWith, change.ReplacedText, change.NewText)
	default:
		err = fmt.Errorf("unknown card change field `%s`", resolved.field)
	}
	if err != nil {
		return NewCardChange{}, err
	}

	out := change
	out.Field = resolved.field
	if resolved.field == FieldRelationship {
		out.PartnerKind = resolved.partner.kind
		out.PartnerID = resolved.partner.id
		out.PartnerName = partnerLabel
	} else {
		out.PartnerKind = ""
		out.PartnerID = ""
		out.PartnerName = ""
	}
	return out, nil
}

func (d *CardDeck) placed(target cardTarget, named fieldPlace, replaces string) fieldPlace {
	if replaces == "" {
		return named
	}
	card := d.findCard(target)
	if card == nil {
		return named
	}
	for _, candidate := range card.candidatePlaces(named) {
		if text, ok := card.fieldText(candidate); ok && strings.Contains(text, replaces) {
			return candidate
		}
	}
	return named
}

func (d *CardDeck) findCard(target cardTarget) *editableCard {
	for i := range d.cards {
		if d.cards[i].target == target {
			return &d.cards[i]
		}
	}
	return nil
}

func (d *CardDeck) cardDisplayName(target cardTarget) string {
	if name, ok := d.partnerNames[target]; ok {
		return name
	}
	return "unknown card"
}

func (d *CardDeck) partnerRelationshipWith(owner, with cardTarget) string {
	switch {
	case owner.kind == CardCharacter && with.kind == CardCharacter:
		return with.id
	case owner.kind == CardCharacter && with.kind == CardPersona:
		return d.personaName
	case owner.kind == CardPersona && with.kind == CardCharacter:
		return d.partnerNames[with]
	default:
		return ""
	}
}

func applyRole(card *editableCard, replaces, text string) error {
	if _, ok := RoleOfDescription(card.sheet.Description); !ok {
		return fmt.Errorf("the card of %s has no role", card.displayName)
	}
	if replaces == "" {
		return fmt.Errorf("names no passage of %s's role", card.displayName)
	}
	updated, ok := ReplaceRoleInDescription(card.sheet.Description, replaces, text)
	if !ok {
		return missingPassage(card.displayName, "role", replaces)
	}
	card.sheet.Description = updated
	return nil
}

func applyPlainField(value *string, cardName, fieldName, replaces, text string) error {
	if strings.TrimSpace(*value) == "" {
		return fmt.Errorf("the card of %s has no %s", cardName, fieldName)
	}
	if replaces == "" {
		return fmt.Errorf("names no passage of %s's %s", cardName, fieldName)
	}
	if !strings.Contains(*value, replaces) {
		return missingPassage(cardName, fieldName, replaces)
	}
	*value = strings.TrimSpace(strings.Replace(*value, replaces, text, 1))
	return nil
}

func applyRelationship(card *editableCard, with cardTarget, partnerLabel, storedWith, replaces, text string) error {
	existing := -1
	for i, target := range card.relTargets {
		if target == with {
			existing = i
			break
		}
	}
	if replaces == "" {
		if existing >= 0 {
			return fmt.Errorf("adds a line toward %s, but %s's card has one: name the passage it replaces", partnerLabel, card.displayName)
		}
		added := strings.TrimSpace(text)
		if added == "" {
			return fmt.Errorf("adds an empty relationship line")
		}
		card.sheet.Relationships = append(card.sheet.Relationships, world.Relationship{
			With:   ident.CharacterID(storedWith),
			Static: added,
		})
		card.relTargets = append(card.relTargets, with)
		return nil
	}
	if existing < 0 {
		return fmt.Errorf("%s's card has no line toward %s", card.displayName, partnerLabel)
	}
	before := card.sheet.Relationships[existing].Static
	if !strings.Contains(before, replaces) {
		return fmt.Errorf("the passage is not in %s's line toward %s: %q", card.displayName, partnerLabel, previewText(replaces))
	}
	updated := strings.TrimSpace(strings.Replace(before, replaces, text, 1))
	if updated == "" {
		card.sheet.Relationships = slices.Delete(card.sheet.Relationships, existing, existing+1)
		card.relTargets = slices.Delete(card.relTargets, existing, existing+1)
		return nil
	}
	card.sheet.Relationships[existing].Static = updated
	return nil
}

func expandCardUser(sheet *world.CardSheet, personaLabel string) {
	if strings.TrimSpace(personaLabel) == "" {
		return
	}
	sheet.Description = preset.ReplaceUserPlaceholder(sheet.Description, personaLabel)
	sheet.Scenario = preset.ReplaceUserPlaceholder(sheet.Scenario, personaLabel)
	sheet.Secrets = preset.ReplaceUserPlaceholder(sheet.Secrets, personaLabel)
	for i := range sheet.Relationships {
		sheet.Relationships[i].Static = preset.ReplaceUserPlaceholder(sheet.Relationships[i].Static, personaLabel)
	}
}

func charRelTarget(with ident.CharacterID, charIDs map[ident.CharacterID]bool, personaLabel string) cardTarget {
	if charIDs[with] {
		return cardTarget{kind: CardCharacter, id: string(with)}
	}
	if personaLabel != "" && string(with) == personaLabel {
		return cardTarget{kind: CardPersona}
	}
	return cardTarget{kind: CardCharacter, id: string(with)}
}

func personaRelTarget(with ident.CharacterID, namesToIDs map[string]ident.CharacterID) cardTarget {
	if id, ok := namesToIDs[string(with)]; ok {
		return cardTarget{kind: CardCharacter, id: string(id)}
	}
	return cardTarget{kind: CardCharacter, id: string(with)}
}

func missingPassage(cardName, fieldName, replaces string) error {
	return fmt.Errorf("the passage is not in %s's %s: %q", cardName, fieldName, previewText(replaces))
}

func previewText(text string) string {
	runes := []rune(text)
	if len(runes) <= 80 {
		return text
	}
	return string(runes[:80]) + "..."
}

func formatTarget(t cardTarget) string {
	if t.kind == CardPersona {
		return "Persona"
	}
	return "Character(" + t.id + ")"
}

func cloneCharacters(in []world.Character) []world.Character {
	out := make([]world.Character, len(in))
	for i, c := range in {
		out[i] = c.Clone()
	}
	return out
}
