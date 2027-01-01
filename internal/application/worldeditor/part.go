package worldeditor

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// PartPage is the page of one part, with the fields of its kind.
type PartPage struct {
	Ref  world.PartRef
	Noun string
	Name string

	Scenario  *ScenarioFields
	Objective *ObjectiveFields
	Event     *EventFields
	Card      *CardFields
	Lore      *LoreFields
	Room      *RoomFields
	Region    *RegionFields
	// DeleteQuestion asks before the delete of a part with fields, and names what else changes. A
	// Character has a dialog of its own instead, which also counts the Games.
	DeleteQuestion string

	// Facts are short lines on the part, such as when a Trigger fires.
	Facts []string
	// Flags say why a Trigger never fires.
	Flags []worldcheck.Flag
	// CanMoveUp and CanMoveDown say how a Trigger can move among the Triggers of the World.
	CanMoveUp   bool
	CanMoveDown bool
}

// PartText is one written field. Label is the name of the field.
type PartText struct {
	Label string
	Text  string
}

// partPage gives nil when the World has no such part.
func partPage(c world.Contents, part world.PartRef) *PartPage {
	w := c.World
	page := &PartPage{Ref: part, Noun: PartNoun(part.Kind)}
	switch part.Kind {
	case world.PartScenario:
		i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return string(s.ID) == part.Key })
		if i < 0 {
			return nil
		}
		after := w.Clone()
		changes, err := after.DeleteScenario(w.Scenarios[i].ID)
		if err != nil {
			return nil
		}
		page.Name, page.Scenario = w.Scenarios[i].Name, scenarioFields(c, w.Scenarios[i])
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, changes)
	case world.PartObjective:
		o, ok := w.Objective(ident.ObjectiveKey(part.Key))
		if !ok {
			return nil
		}
		page.Name, page.Objective = o.DisplayName(), objectiveFields(c, o)
		page.DeleteQuestion = objectiveDeleteQuestion(w, o)
	case world.PartTrigger:
		i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return string(t.Key) == part.Key })
		if i < 0 {
			return nil
		}
		t := w.Triggers[i]
		page.Name, page.Noun = t.DisplayName(), t.Kind().String()
		page.Event = eventFields(c, t)
		page.Flags = worldcheck.Flags(w, c.CharacterList(), t, story.NeverStarts(w.Objectives, w.Scenarios))
		page.Facts = []string{"Key: " + string(t.Key)}
		_, _, page.CanMoveUp = w.TriggerNeighbour(t.Key, world.MoveUp)
		_, _, page.CanMoveDown = w.TriggerNeighbour(t.Key, world.MoveDown)
		// A refused delete says why itself, so the question then names nothing else.
		after := w.Clone()
		changes, err := after.DeleteTrigger(t.Key)
		if err != nil {
			changes = world.AlsoChanged{}
		}
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, changes) +
			" Games keep the story that it already told."
	case world.PartRegion:
		i := slices.IndexFunc(w.Map.Regions, func(r world.Region) bool { return string(r.ID) == part.Key })
		if i < 0 {
			return nil
		}
		region := w.Map.Regions[i]
		after := w.Clone()
		changes, err := after.DeleteRegion(region.ID)
		if err != nil {
			changes = world.AlsoChanged{}
		}
		page.Name, page.Region = region.Name, regionFields(w, region)
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, changes)
	case world.PartRoom:
		room, ok := w.Map.Room(ident.RoomID(part.Key))
		if !ok {
			return nil
		}
		// A refused delete says why itself, so the question then names nothing else.
		after := w.Clone()
		changes, err := after.DeleteRoom(room.ID)
		if err != nil {
			changes = world.AlsoChanged{}
		}
		page.Name, page.Room = room.Name, roomFields(w, room)
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, changes)
	case world.PartCharacter:
		id := ident.CharacterID(part.Key)
		sheet, ok := c.Characters[id]
		if !ok {
			return nil
		}
		page.Name, page.Card = sheet.Name, cardFields(sheet)
		page.Card.Character = characterFields(c, id, sheet)
	case world.PartPersona:
		sheet, ok := c.Personas[ident.PersonaKey(part.Key)]
		if !ok {
			return nil
		}
		page.Name, page.Card = sheet.Name, cardFields(sheet)
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, world.AlsoChanged{})
	case world.PartLoreEntry:
		key := ident.LoreKey(part.Key)
		e, ok := w.Lorebook.Entry(key)
		if !ok {
			return nil
		}
		after := w.Clone()
		changes, err := after.DeleteLoreEntry(key)
		if err != nil {
			return nil
		}
		page.Name = e.DisplayName()
		page.Lore = &LoreFields{Name: e.Name, Text: e.Text, Loading: Loading{e.Mode, e.Keys}}
		page.DeleteQuestion = DeleteQuestion(w, page.Noun, page.Name, changes)
	case world.PartSettings:
		return nil
	}
	return page
}
