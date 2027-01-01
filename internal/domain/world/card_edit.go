package world

import (
	"maps"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// CardEdit holds the fields to change of a card, of a Character or of a World Persona. A nil or
// empty field changes nothing, and so does a value that the card already has.
type CardEdit struct {
	Name            *string
	Description     *string
	Personality     *string
	Scenario        *string
	Secrets         *string
	ExampleDialogue *string
	ProfileImage    *string
	HeadshotImage   *string

	AddItem string
	// SetItem writes one item of the Inventory anew, and RemoveItem takes one out. Both name it by
	// its place, which an edit of the text does not move.
	SetItem    *ItemEdit
	RemoveItem string
}

// ItemEdit gives the item that reads Old the text Text.
type ItemEdit struct {
	Old  string
	Text string
}

// apply changes sheet, which is the card key among samePlace.
func (e CardEdit) apply(sheet *CardSheet, key string, samePlace []NamedCard, kind, worldName string) error {
	if e.Name != nil && *e.Name != sheet.Name {
		renamed, err := PrepareCardSheet(key, CardSheet{Name: *e.Name}, samePlace, kind, CardScopePhrase(worldName))
		if err != nil {
			return err
		}
		sheet.Name = renamed.Name
	}
	setText(&sheet.Description, e.Description)
	setText(&sheet.Personality, e.Personality)
	setText(&sheet.Scenario, e.Scenario)
	setText(&sheet.Secrets, e.Secrets)
	setText(&sheet.ExampleDialogue, e.ExampleDialogue)
	setText(&sheet.ProfileImage, e.ProfileImage)
	setText(&sheet.HeadshotImage, e.HeadshotImage)
	if err := e.editItems(sheet); err != nil {
		return err
	}
	if item := strings.TrimSpace(e.AddItem); item != "" && !slices.Contains(sheet.Inventory, item) {
		sheet.Inventory = with(sheet.Inventory, item)
	}
	return nil
}

// An item is named by its text, not by its place, which another change can move. A stored card can
// hold one item twice, and a change of it leaves one.
func (e CardEdit) editItems(sheet *CardSheet) error {
	if set := e.SetItem; set != nil {
		text := strings.TrimSpace(set.Text)
		at := slices.Index(sheet.Inventory, set.Old)
		switch {
		case at < 0:
			return errtext.Wrap(errtext.ErrNotFound, "That item is no longer in the Inventory")
		case text == "":
			return errtext.New("An item needs a text. Use Remove to take it out.")
		case text != set.Old && slices.Contains(sheet.Inventory, text):
			return errtext.Errorf("“%s” is already in the Inventory.", text)
		}
		items := without(sheet.Inventory, set.Old)
		sheet.Inventory = slices.Insert(items, at, text)
	}
	if slices.Contains(sheet.Inventory, e.RemoveItem) {
		sheet.Inventory = without(sheet.Inventory, e.RemoveItem)
	}
	return nil
}

func namedCards[K ~string](sheets map[K]CardSheet) []NamedCard {
	var out []NamedCard
	for _, key := range slices.Sorted(maps.Keys(sheets)) {
		out = append(out, NamedCard{Key: string(key), Name: sheets[key].Name})
	}
	return out
}

// addCard puts a new card among sheets, which are the cards of one kind in one place, and gives its
// key.
func addCard[K ~string](sheets map[K]CardSheet, name, tag, kind, worldName string) (K, error) {
	name, made, err := newNamed(name, kind, tag)
	if err != nil {
		return "", err
	}
	key := K(made)
	if _, ok := sheets[key]; ok {
		return "", keyTaken(kind, made)
	}
	sheet, err := PrepareCardSheet("", CardSheet{Name: name}, namedCards(sheets), kind, CardScopePhrase(worldName))
	if err != nil {
		return "", err
	}
	sheets[key] = sheet
	return key, nil
}

// AddPersona puts a new World Persona into the World and gives her key.
func (c *Contents) AddPersona(name, tag string) (ident.PersonaKey, error) {
	return addCard(c.Personas, name, tag, "Persona", c.World.Name)
}

// EditPersona changes the fields that edit names of a World Persona.
func (c *Contents) EditPersona(key ident.PersonaKey, edit CardEdit) (AlsoChanged, error) {
	stored, ok := c.Personas[key]
	if !ok {
		return AlsoChanged{}, partMissing("World Persona", string(key))
	}
	sheet := stored.Clone()
	if err := edit.apply(&sheet, string(key), namedCards(c.Personas), "Persona", c.World.Name); err != nil {
		return AlsoChanged{}, err
	}
	c.Personas[key] = sheet
	return AlsoChanged{}, nil
}
