package worldeditor

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// PlaceNote says in parts how the Place of an Objective that has none was taken, for a screen that
// puts the player there. Place is nil when the World does not say where the player is. Event is the
// Event that happens there, Scenario the starting scenario that begins there, and Needed the Objective that it needs and that gave the Place.
type PlaceNote struct {
	Objective                      string
	Place, Event, Scenario, Needed *NamedPart
}

// NamedPart is a part of the World that a sentence names, with its page.
type NamedPart struct {
	Ref  world.PartRef
	Name string
}

// placeNote is nil when the Objective has a Place of its own, which needs no words.
func placeNote(w world.World, key ident.ObjectiveKey) *PlaceNote {
	o, ok := w.Objective(key)
	if !ok {
		return nil
	}
	standing, found := w.ObjectiveStanding(key)
	if found && standing.Of == key && standing.Event == "" && standing.Scenario == "" {
		return nil
	}
	note := &PlaceNote{Objective: o.DisplayName()}
	if !found {
		return note
	}
	kind := world.PartRegion
	if _, isRoom := w.Map.Room(ident.RoomID(standing.Place)); isRoom {
		kind = world.PartRoom
	}
	note.Place = &NamedPart{world.PartRef{Kind: kind, Key: standing.Place}, w.PlaceName(standing.Place)}
	if i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == standing.Event }); standing.Event != "" && i >= 0 {
		note.Event = &NamedPart{world.PartRef{Kind: world.PartTrigger, Key: string(standing.Event)}, w.Triggers[i].DisplayName()}
	}
	if i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == standing.Scenario }); standing.Scenario != "" && i >= 0 {
		note.Scenario = &NamedPart{world.PartRef{Kind: world.PartScenario, Key: string(standing.Scenario)}, w.Scenarios[i].Name}
	}
	if needed, ok := w.Objective(standing.Of); ok && standing.Of != key {
		note.Needed = &NamedPart{world.PartRef{Kind: world.PartObjective, Key: string(standing.Of)}, needed.DisplayName()}
	}
	return note
}
