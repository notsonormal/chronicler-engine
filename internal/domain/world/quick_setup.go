package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// QuickSetup is the one form that makes a playable World. The names must not be empty. The
// descriptions and the opening may be.
type QuickSetup struct {
	Name                 string
	Description          string
	Room                 string
	RoomDescription      string
	Character            string
	CharacterDescription string
	Opening              string
}

// NewContents makes the World of the form: one Region with one Room, one Character, and one
// starting scenario in that Room with her in it. The Region and the scenario have the name of the
// World. newTag gives a new tag for each key.
func (q QuickSetup) NewContents(newTag func() string) (Contents, error) {
	name, key, err := newNamed(q.Name, "World", newTag())
	if err != nil {
		return Contents{}, err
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
		return Contents{}, err
	}
	if _, err := c.World.EditRoom(room, RoomEdit{Description: &q.RoomDescription}); err != nil {
		return Contents{}, err
	}
	character, err := c.AddCharacter(q.Character, newTag())
	if err != nil {
		return Contents{}, err
	}
	if _, err := c.EditCharacter(character, CharacterEdit{Description: &q.CharacterDescription}); err != nil {
		return Contents{}, err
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
