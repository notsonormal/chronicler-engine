package worldeditor

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file holds the parts whose page edits each stored field.

// Option is a part, by key and name, that a field holds or can take.
type Option struct {
	Key  string
	Name string
}

// ScenarioFields are the fields of a starting scenario. Each list comes with what it can still take.
type ScenarioFields struct {
	Name, Description, Text, Premise string

	Room  string
	Rooms []Option

	Characters, OtherCharacters []Option
	Objectives, OtherObjectives []Option
	// Fired are the Events and Nudges that already happened.
	Fired, OtherFired []Option
}

// CardFields are the fields of a Character or of a World Persona.
type CardFields struct {
	Name, Description, Personality, Scenario, ExampleDialogue, Secrets string

	ProfileImage, HeadshotImage string
	Inventory                   []string

	// Character is what only a Character has, and nil for a World Persona.
	Character *CharacterFields
}

type CharacterFields struct {
	Loading       Loading
	Relationships []Relationship
	// OtherPartners can still get a Relationship.
	OtherPartners []Option
}

// Loading is the loading mode and the key words that a Character or a Lore entry has.
type Loading struct {
	Mode world.LoadingMode
	Keys []string
}

// PersonaPartner is the key of the Persona among the partners of a Relationship. The others are
// CharacterPartner and the key of a Character.
const (
	PersonaPartner   = "persona"
	CharacterPartner = "character:"
)

// Relationship is a Relationship of a Character.
type Relationship struct {
	Partner string
	With    string
	Text    string
	// Missing says that With names no Character of the World.
	Missing bool
}

type LoreFields struct {
	Name, Text string
	Loading    Loading
}

// split gives the options whose key is in keys, in the order of keys, and the rest. A key that
// names nothing stays in the first, with the key as its name, so that a person can take it out.
func split[K ~string](keys []K, all []Option) (held, other []Option) {
	for _, key := range keys {
		i := slices.IndexFunc(all, func(o Option) bool { return o.Key == string(key) })
		if i < 0 {
			held = append(held, Option{Key: string(key), Name: string(key) + " (not in this World)"})
			continue
		}
		held = append(held, all[i])
	}
	for _, o := range all {
		if !slices.Contains(keys, K(o.Key)) {
			other = append(other, o)
		}
	}
	return held, other
}

func characterOptions(c world.Contents) []Option {
	var out []Option
	for _, card := range cards(c.Characters, func(ident.CharacterID) bool { return true }) {
		out = append(out, Option{card.Key, card.Name})
	}
	return out
}

// RoomOptions are the Rooms of a World, each with the name of its Region.
func RoomOptions(w world.World) []Option {
	var out []Option
	for _, region := range w.Map.Regions {
		for _, room := range region.Rooms {
			name := room.Name
			if len(w.Map.Regions) > 1 {
				name += " (" + region.Name + ")"
			}
			out = append(out, Option{string(room.ID), name})
		}
	}
	return out
}

func scenarioFields(c world.Contents, s world.Scenario) *ScenarioFields {
	w := c.World
	fields := &ScenarioFields{
		Name: s.Name, Description: s.Description, Text: s.Text, Premise: s.StartPremise,
		Room: string(s.StartingRoomID), Rooms: RoomOptions(w),
	}
	fields.Characters, fields.OtherCharacters = split(s.Characters, characterOptions(c))
	var objectives, triggers []Option
	for _, key := range inStoryOrder(w.Objectives) {
		o, _ := w.Objective(key)
		objectives = append(objectives, Option{string(key), o.DisplayName()})
	}
	for _, t := range w.Triggers {
		triggers = append(triggers, Option{string(t.Key), t.DisplayName()})
	}
	fields.Objectives, fields.OtherObjectives = split(s.Objectives, objectives)
	fields.Fired, fields.OtherFired = split(s.FiredTriggers, triggers)
	return fields
}

func cardFields(sheet world.CardSheet) *CardFields {
	return &CardFields{
		Name: sheet.Name, Description: sheet.Description, Personality: sheet.Personality, Scenario: sheet.Scenario,
		ExampleDialogue: sheet.ExampleDialogue, Secrets: sheet.Secrets,
		ProfileImage: sheet.ProfileImage, HeadshotImage: sheet.HeadshotImage, Inventory: sheet.Inventory,
	}
}

// partnerName is the name of whom a Relationship is with: a name that stands for nobody is shown as it is.
func partnerName(c world.Contents, r world.Relationship) string {
	if r.WithPersona {
		return "Persona"
	}
	if other, ok := c.Characters[r.With]; ok {
		return other.Name
	}
	return string(r.With)
}

func characterFields(c world.Contents, id ident.CharacterID, sheet world.CardSheet) *CharacterFields {
	fields := &CharacterFields{Loading: Loading{Mode: world.LoadAlwaysOn}}
	for _, rule := range c.World.Lorebook.CharacterModes {
		if rule.CharacterID == id {
			fields.Loading = Loading{rule.Mode, rule.Keys}
		}
	}
	taken := map[string]bool{}
	for _, rel := range sheet.Relationships {
		r := Relationship{Partner: CharacterPartner + string(rel.With), With: partnerName(c, rel), Text: rel.Static}
		if rel.WithPersona {
			r.Partner = PersonaPartner
		} else if _, ok := c.Characters[rel.With]; !ok {
			r.Missing = true
		}
		taken[r.Partner] = true
		fields.Relationships = append(fields.Relationships, r)
	}
	partners := []Option{{PersonaPartner, "Persona"}}
	for _, o := range characterOptions(c) {
		if o.Key != string(id) {
			partners = append(partners, Option{CharacterPartner + o.Key, o.Name})
		}
	}
	for _, p := range partners {
		if !taken[p.Key] {
			fields.OtherPartners = append(fields.OtherPartners, p)
		}
	}
	return fields
}
