package worldeditor

import (
	"slices"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// PartPage is the page of one part. A starting scenario, a Character, a World Persona and a Lore
// entry have their fields. Any other part shows what is written of it, and the dialog that edits it.
type PartPage struct {
	Ref  world.PartRef
	Noun string
	Name string

	Scenario *ScenarioFields
	Card     *CardFields
	Lore     *LoreFields
	// DeleteQuestion asks before the delete of a part with fields, and names what else changes. A
	// Character has a dialog of its own instead, which also counts the Games.
	DeleteQuestion string

	// Facts are short lines on the part, such as when a Trigger fires.
	Facts []string
	// Flags say why a Trigger never fires.
	Flags []TriggerFlag
	Texts []PartText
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
	text := func(label, value string) { page.Texts = append(page.Texts, PartText{label, value}) }
	switch part.Kind {
	case world.PartScenario:
		i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return string(s.ID) == part.Key })
		if i < 0 {
			return nil
		}
		after := w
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
		page.Name = o.DisplayName()
		text("Direction", o.Direction)
		if o.DoneBy == "" {
			text("What has happened by then", o.DoneWhen)
		}
	case world.PartTrigger:
		i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return string(t.Key) == part.Key })
		if i < 0 {
			return nil
		}
		t := w.Triggers[i]
		page.Name, page.Noun = t.DisplayName(), t.Kind().String()
		repeat := "once"
		if t.Repeat || t.Every != nil && *t.Every > 0 {
			repeat = "more than once"
		}
		page.Facts = []string{
			TriggerWhen(w, c.CharacterList(), t) + ", " + repeat + ".",
			"The first matching Trigger in the World’s order fires. This is " + strconv.Itoa(i+1) + " of " + strconv.Itoa(len(w.Triggers)) + ".",
			"Key: " + string(t.Key),
		}
		page.Flags = TriggerFlags(w, c.CharacterList(), t)
		if t.Kind() == world.TriggerNudge {
			text("Note to the narrator", t.Text())
		} else {
			text("Direction", t.Text())
		}
		_, _, page.CanMoveUp = w.TriggerNeighbour(t.Key, world.MoveUp)
		_, _, page.CanMoveDown = w.TriggerNeighbour(t.Key, world.MoveDown)
	case world.PartRegion:
		i := slices.IndexFunc(w.Map.Regions, func(r world.Region) bool { return string(r.ID) == part.Key })
		if i < 0 {
			return nil
		}
		region := w.Map.Regions[i]
		page.Name = region.Name
		page.Facts = []string{count(len(region.Rooms), "Room", "Rooms") + "."}
		if region.Hidden {
			page.Facts = append(page.Facts, "Hidden on the Room map until the player visits one of its Rooms or an Objective names it.")
		}
	case world.PartRoom:
		room, ok := w.Map.Room(ident.RoomID(part.Key))
		if !ok {
			return nil
		}
		page.Name = room.Name
		if room.Hidden {
			page.Facts = []string{"Hidden on the Room map until the player visits it or an Objective names it."}
		}
		text("Description", room.Description)
		text("Navigation", room.NavigationDescription)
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
		after := w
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
