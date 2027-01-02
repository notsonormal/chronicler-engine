package world

import (
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// CharacterEdit holds the fields to change of a Character, with her loading mode and key words,
// which the Lorebook holds. A nil or empty field changes nothing, and so does a value that she
// already has. An edit of a list names one thing that comes or goes.
type CharacterEdit struct {
	Name            *string
	Description     *string
	Personality     *string
	Scenario        *string
	Secrets         *string
	ExampleDialogue *string
	ProfileImage    *string
	HeadshotImage   *string
	Colour          *string
	Mode            *LoadingMode

	// AddKey starts a list that replaces the key words she has from her name.
	AddKey     string
	RemoveKey  string
	AddItem    string
	RemoveItem string
	// SetRelationship adds the relationship, or changes the text of the one with the same partner.
	SetRelationship *Relationship
	// RemoveRelationship names the partner: a Character, or the Persona.
	RemoveRelationship *Relationship
}

// AddCharacter puts a new Character into the World and gives her id.
func (c *Contents) AddCharacter(name, tag string) (ident.CharacterID, error) {
	name, key, err := newNamed(name, "Character", tag)
	if err != nil {
		return "", err
	}
	id := ident.CharacterID(key)
	if _, ok := c.Characters[id]; ok {
		return "", keyTaken("Character", key)
	}
	sheet, err := PrepareCardSheet("", CardSheet{Name: name}, c.namedCharacters(), "Character", CardScopePhrase(c.World.Name))
	if err != nil {
		return "", err
	}
	c.Characters[id] = sheet
	return id, nil
}

// EditCharacter changes the fields that edit names.
func (c *Contents) EditCharacter(id ident.CharacterID, edit CharacterEdit) (AlsoChanged, error) {
	stored, ok := c.Characters[id]
	if !ok {
		return AlsoChanged{}, partMissing("Character", string(id))
	}
	sheet := stored.Clone()
	if edit.Name != nil && *edit.Name != sheet.Name {
		renamed, err := PrepareCardSheet(string(id), CardSheet{Name: *edit.Name}, c.namedCharacters(), "Character", CardScopePhrase(c.World.Name))
		if err != nil {
			return AlsoChanged{}, err
		}
		sheet.Name = renamed.Name
	}
	setText(&sheet.Description, edit.Description)
	setText(&sheet.Personality, edit.Personality)
	setText(&sheet.Scenario, edit.Scenario)
	setText(&sheet.Secrets, edit.Secrets)
	setText(&sheet.ExampleDialogue, edit.ExampleDialogue)
	setText(&sheet.ProfileImage, edit.ProfileImage)
	setText(&sheet.HeadshotImage, edit.HeadshotImage)
	if edit.Colour != nil {
		colour, err := ParseCardColour(*edit.Colour)
		if err != nil {
			return AlsoChanged{}, err
		}
		sheet.Colour = colour
	}
	if item := strings.TrimSpace(edit.AddItem); item != "" && !slices.Contains(sheet.Inventory, item) {
		sheet.Inventory = with(sheet.Inventory, item)
	}
	if slices.Contains(sheet.Inventory, edit.RemoveItem) {
		sheet.Inventory = without(sheet.Inventory, edit.RemoveItem)
	}
	if err := c.editRelationships(id, &sheet, edit); err != nil {
		return AlsoChanged{}, err
	}
	if err := c.editLoading(id, edit); err != nil {
		return AlsoChanged{}, err
	}
	c.Characters[id] = sheet
	return AlsoChanged{}, nil
}

// DeleteCharacter takes a Character out of the World, its starting scenarios, its Lorebook and what
// its Triggers load. A condition or a Relationship that names her stays.
func (c *Contents) DeleteCharacter(id ident.CharacterID) (AlsoChanged, error) {
	if _, ok := c.Characters[id]; !ok {
		return AlsoChanged{}, partMissing("Character", string(id))
	}
	var changes AlsoChanged
	delete(c.Characters, id)
	scenarios := slices.Clone(c.World.Scenarios)
	for i, s := range scenarios {
		if slices.Contains(s.Characters, id) {
			scenarios[i].Characters = without(s.Characters, id)
			changes.Scenarios = append(changes.Scenarios, s.ID)
		}
	}
	c.World.Scenarios = scenarios
	isHers := func(r CharacterLoadRule) bool { return r.CharacterID == id }
	if slices.ContainsFunc(c.World.Lorebook.CharacterModes, isHers) {
		c.World.Lorebook.CharacterModes = slices.DeleteFunc(slices.Clone(c.World.Lorebook.CharacterModes), isHers)
	}
	c.World.unload(func(l *TriggerLoads) { l.Characters = without(l.Characters, id) }, &changes)
	return changes, nil
}

func (c Contents) namedCharacters() []NamedCard {
	var out []NamedCard
	for _, id := range slices.Sorted(maps.Keys(c.Characters)) {
		out = append(out, NamedCard{Key: string(id), Name: c.Characters[id].Name})
	}
	return out
}

// editRelationships checks only the relationship that the edit sets, so that a broken one that she
// already has is no reason to refuse.
func (c Contents) editRelationships(id ident.CharacterID, sheet *CardSheet, edit CharacterEdit) error {
	samePartner := func(with Relationship) func(Relationship) bool {
		return func(r Relationship) bool { return r.With == with.With && r.WithPersona == with.WithPersona }
	}
	if gone := edit.RemoveRelationship; gone != nil && slices.ContainsFunc(sheet.Relationships, samePartner(*gone)) {
		sheet.Relationships = slices.DeleteFunc(slices.Clone(sheet.Relationships), samePartner(*gone))
	}
	if edit.SetRelationship == nil {
		return nil
	}
	cleaned, err := ValidateAndCleanRelationships(id, []Relationship{*edit.SetRelationship})
	if err != nil || len(cleaned) == 0 {
		return err
	}
	set := cleaned[0]
	at := slices.IndexFunc(sheet.Relationships, samePartner(set))
	if at >= 0 {
		sheet.Relationships = slices.Clone(sheet.Relationships)
		sheet.Relationships[at] = set
		return nil
	}
	if _, ok := c.Characters[set.With]; !ok && !set.WithPersona {
		return errtext.Errorf("The World has no Character '%s'.", set.With)
	}
	sheet.Relationships = append(slices.Clone(sheet.Relationships), set)
	return nil
}

// editLoading changes the rule of the Lorebook for her. A Character without one is always on and
// has the key words of her name, so a rule that says only that is dropped.
func (c *Contents) editLoading(id ident.CharacterID, edit CharacterEdit) error {
	modes := c.World.Lorebook.CharacterModes
	at := slices.IndexFunc(modes, func(r CharacterLoadRule) bool { return r.CharacterID == id })
	had := CharacterLoadRule{CharacterID: id, Mode: LoadAlwaysOn}
	if at >= 0 {
		had = modes[at]
	}
	rule := had
	if mode := edit.Mode; mode != nil && *mode != rule.Mode {
		if err := checkLoadingMode(*mode); err != nil {
			return err
		}
		rule.Mode = *mode
	}
	rule.Keys = editKeys(rule.Keys, edit.AddKey, edit.RemoveKey)
	if rule.Mode == had.Mode && slices.Equal(rule.Keys, had.Keys) {
		return nil
	}
	modes = slices.Clone(modes)
	plain := rule.Mode == LoadAlwaysOn && len(rule.Keys) == 0
	switch {
	case plain:
		modes = slices.Delete(modes, at, at+1)
	case at < 0:
		modes = append(modes, rule)
	default:
		modes[at] = rule
	}
	c.World.Lorebook.CharacterModes = modes
	return nil
}
