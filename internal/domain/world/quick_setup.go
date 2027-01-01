package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// QuickSetup is the one form that makes a playable World. The names must not be empty. The
// descriptions and the opening may be. The Persona is the World Persona that the player plays.
type QuickSetup struct {
	Name                 string
	Description          string
	Room                 string
	RoomDescription      string
	Character            string
	CharacterDescription string
	Persona              string
	PersonaDescription   string
	Opening              string
}

// QuickSetupField names the field of the form that a refusal is about.
type QuickSetupField string

const (
	QuickSetupName      QuickSetupField = "name"
	QuickSetupRoom      QuickSetupField = "room"
	QuickSetupCharacter QuickSetupField = "character"
	QuickSetupPersona   QuickSetupField = "persona"
)

// FieldError is a refusal of the Quick setup that the person can put right in one field.
type FieldError struct {
	Field QuickSetupField
	Err   error
}

func (e *FieldError) Error() string { return e.Err.Error() }

func (e *FieldError) Unwrap() error { return e.Err }

// NewContents makes the World of the form: one Region with one Room, one Character, one World
// Persona, and one starting scenario in that Room with the Character in it. The Region and the
// scenario have the name of the World. newTag gives a new tag for each key.
func (q QuickSetup) NewContents(newTag func() string) (Contents, error) {
	name, key, err := newNamed(q.Name, "World", newTag())
	if err != nil {
		return Contents{}, &FieldError{QuickSetupName, err}
	}
	w := World{WorldMeta: WorldMeta{Name: name, Description: strings.TrimSpace(q.Description), Map: Map{Name: name}}}.WithDefaults()
	w.Key, w.Map.ID = ident.WorldKey(key), key
	c := Contents{World: w, Characters: map[ident.CharacterID]CardSheet{}, Personas: map[ident.PersonaKey]CardSheet{}}
	region, err := c.World.AddRegion(name, newTag())
	if err != nil {
		return Contents{}, err
	}
	room, err := c.World.AddRoom(region, q.Room, newTag())
	if err != nil {
		return Contents{}, &FieldError{QuickSetupRoom, err}
	}
	if _, err := c.World.EditRoom(room, RoomEdit{Description: &q.RoomDescription}); err != nil {
		return Contents{}, err
	}
	character, err := c.AddCharacter(q.Character, newTag())
	if err != nil {
		return Contents{}, &FieldError{QuickSetupCharacter, err}
	}
	if _, err := c.EditCharacter(character, CharacterEdit{CardEdit: CardEdit{Description: &q.CharacterDescription}}); err != nil {
		return Contents{}, err
	}
	if err := c.addPersona(q.Persona, q.PersonaDescription, newTag()); err != nil {
		return Contents{}, &FieldError{QuickSetupPersona, err}
	}
	scenario, err := c.World.AddScenario(name, room, newTag())
	if err != nil {
		return Contents{}, err
	}
	edit := ScenarioEdit{Text: &q.Opening, AddCharacter: character}
	if _, err := c.World.EditScenario(scenario, edit, c.CharacterList()); err != nil {
		return Contents{}, err
	}
	c.World.DefaultScenarioID = scenario
	return c, nil
}

// addPersona puts the first World Persona into c.
func (c *Contents) addPersona(name, description, tag string) error {
	name, key, err := newNamed(name, "Persona", tag)
	if err != nil {
		return err
	}
	card := CardSheet{Name: name, Description: strings.TrimSpace(description)}
	sheet, err := PrepareCardSheet("", card, nil, "Persona", CardScopePhrase(c.World.Name))
	if err != nil {
		return err
	}
	c.Personas[ident.PersonaKey(key)] = sheet
	return nil
}
