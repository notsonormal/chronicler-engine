package worldeditor

import (
	"slices"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// PartPage is the page of one part. Until a part has a page with fields, it shows what is written
// of it, and the dialog that edits it.
type PartPage struct {
	Ref  world.PartRef
	Noun string
	Name string
	// Facts are short lines on the part, such as when a Trigger fires.
	Facts []string
	// Flags say why a Trigger never fires.
	Flags []TriggerFlag
	Texts []PartText
	Lists []PartList
	// Relationships are those of a Character, and nil for any other part.
	Relationships []Relationship
	// Pictures is set for a card, which has a profile picture and a headshot.
	Pictures      bool
	ProfileImage  string
	HeadshotImage string
	// CanMoveUp and CanMoveDown say how a Trigger can move among the Triggers of the World.
	CanMoveUp   bool
	CanMoveDown bool
}

// PartText is one written field. Label is the name of the field.
type PartText struct {
	Label string
	Text  string
}

type PartList struct {
	Label string
	Items []string
}

type Relationship struct {
	With string
	Text string
	// Missing says that With names no Character of the World.
	Missing bool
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
		s := w.Scenarios[i]
		page.Name = s.Name
		text("Description", s.Description)
		text("Opening text", s.Text)
		text("Start premise", s.StartPremise)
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
		sheet, ok := c.Characters[ident.CharacterID(part.Key)]
		if !ok {
			return nil
		}
		cardPage(page, sheet)
		page.Relationships = relationships(c, sheet)
		for _, rule := range w.Lorebook.CharacterModes {
			if string(rule.CharacterID) == part.Key {
				page.Facts = []string{loadingMode(rule.Mode)}
				if len(rule.Keys) > 0 {
					page.Lists = append(page.Lists, PartList{"Key words", rule.Keys})
				}
			}
		}
	case world.PartPersona:
		sheet, ok := c.Personas[ident.PersonaKey(part.Key)]
		if !ok {
			return nil
		}
		cardPage(page, sheet)
	case world.PartLoreEntry:
		i := slices.IndexFunc(w.Lorebook.Entries, func(e world.LoreEntry) bool { return string(e.Key) == part.Key })
		if i < 0 {
			return nil
		}
		e := w.Lorebook.Entries[i]
		page.Name = e.DisplayName()
		page.Facts = []string{loadingMode(e.Mode)}
		text("Text", e.Text)
		if len(e.Keys) > 0 {
			page.Lists = []PartList{{"Key words", e.Keys}}
		}
	case world.PartSettings:
		return nil
	}
	return page
}

func cardPage(page *PartPage, sheet world.CardSheet) {
	page.Name = sheet.Name
	page.Texts = []PartText{
		{"Description", sheet.Description},
		{"Personality", sheet.Personality},
		{"Scenario", sheet.Scenario},
		{"Example dialogue", sheet.ExampleDialogue},
		{"Secrets", sheet.Secrets},
	}
	page.Lists = []PartList{{"Inventory", sheet.Inventory}}
	page.Pictures, page.ProfileImage, page.HeadshotImage = true, sheet.ProfileImage, sheet.HeadshotImage
}

func relationships(c world.Contents, sheet world.CardSheet) []Relationship {
	out := make([]Relationship, len(sheet.Relationships))
	for i, rel := range sheet.Relationships {
		out[i] = Relationship{With: string(rel.With), Text: rel.Static, Missing: true}
		if rel.WithPersona {
			out[i].With, out[i].Missing = "Persona", false
		} else if other, ok := c.Characters[rel.With]; ok {
			out[i].With, out[i].Missing = other.Name, false
		}
	}
	return out
}

func loadingMode(mode world.LoadingMode) string {
	if mode == world.LoadKeyed {
		return "Loading mode: Keyed."
	}
	return "Loading mode: Always on."
}
