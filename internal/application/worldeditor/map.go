package worldeditor

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file holds the screen "Map".

// MapScreen is the Rooms of a World, and the drawer of the selected Room or Region.
type MapScreen struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally

	// Areas are the maps of the author. At a moment there are none, and Player is set.
	Areas  []MapArea
	Player *roommap.Map

	Regions []Option
	Rooms   []Option
	// Moments are the starting scenarios, Objectives, Events and Nudges at which the map can be seen as the player sees
	// it, and Moment the chosen one.
	Moments []Moment
	Moment  world.PartRef
	// At says where the player was put at a moment that names no Place. Player is nil when the
	// World does not say it.
	At *PlaceNote

	// Selected is the Room or Region of the drawer, and Part its page. Both are empty when none is.
	Selected world.PartRef
	Part     *PartPage
	Links    []LinkGroup
}

// Moment is a point of the story: a start of a Game, an Objective, or an Event or a Nudge that
// happens in a Place. Tag says which of the last two, as Item.Tag does.
type Moment struct {
	Ref       world.PartRef
	Name, Tag string
}

// MapArea is one drawing of the author's map, with the Regions that its Rooms lie in.
type MapArea struct {
	Regions []Option
	Rooms   []MapRoom
	Ways    []roommap.Way
}

// MapRoom is a Room of the drawing. FreeSides are the compass sides on which it has no exit.
type MapRoom struct {
	roommap.Room
	FreeSides []string
}

// Map reads the screen "Map" of a World. A part that is no Room or Region of it selects nothing,
// and so does a moment that is none of its moments. found is false when there is no such World.
func (r *Reader) Map(ctx context.Context, key ident.WorldKey, selected, moment world.PartRef) (screen MapScreen, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return MapScreen{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return MapScreen{}, false, err
	}
	screen = mapScreen(c, selected, moment)
	screen.CanUndo, screen.CanRedo, screen.Tally = undo, redo, checked(c).Tally
	return screen, true, nil
}

func mapScreen(c world.Contents, selected, moment world.PartRef) MapScreen {
	w := c.World
	screen := MapScreen{Key: w.Key, Name: w.Name, Rooms: RoomOptions(w)}
	names := map[ident.RegionID]string{}
	for _, region := range w.Map.Regions {
		names[region.ID] = region.Name
		screen.Regions = append(screen.Regions, Option{string(region.ID), region.Name})
	}
	for _, s := range w.Scenarios {
		screen.Moments = append(screen.Moments, Moment{Ref: world.PartRef{Kind: world.PartScenario, Key: string(s.ID)}, Name: s.Name})
	}
	for _, k := range inStoryOrder(w.Objectives) {
		o, _ := w.Objective(k)
		screen.Moments = append(screen.Moments, Moment{Ref: world.PartRef{Kind: world.PartObjective, Key: string(k)}, Name: o.DisplayName()})
	}
	for _, t := range w.Triggers {
		if t.Place() != "" {
			screen.Moments = append(screen.Moments, Moment{Ref: world.PartRef{Kind: world.PartTrigger, Key: string(t.Key)}, Name: t.DisplayName(), Tag: t.Kind().String()})
		}
	}
	if slices.ContainsFunc(screen.Moments, func(m Moment) bool { return m.Ref == moment }) {
		screen.Moment = moment
		if moment.Kind == world.PartObjective {
			screen.At = placeNote(w, ident.ObjectiveKey(moment.Key))
		}
		if drawn, _, found := playerMap(w, moment); found {
			screen.Player = &drawn
		}
		return screen
	}
	for _, area := range roommap.Whole(w) {
		drawn := MapArea{Ways: area.Ways}
		for _, id := range area.Regions {
			drawn.Regions = append(drawn.Regions, Option{string(id), names[id]})
		}
		for _, room := range area.Rooms {
			stored, _ := w.Map.Room(room.ID)
			free := MapRoom{Room: room}
			for _, side := range world.CompassSides {
				if _, taken := stored.Exits[side]; !taken {
					free.FreeSides = append(free.FreeSides, side)
				}
			}
			drawn.Rooms = append(drawn.Rooms, free)
		}
		screen.Areas = append(screen.Areas, drawn)
	}
	if selected.Kind == world.PartRoom || selected.Kind == world.PartRegion {
		if screen.Part = partPage(c, selected); screen.Part != nil {
			screen.Selected, screen.Links = selected, links(c, selected)
		}
	}
	return screen
}

// playerMap is the Room map of a Game that starts at the moment: with its starting scenario, at its
// Objective, or at the one that an
// Event or a Nudge belongs to, with the player in its Place. A moment without a Place of its own
// takes the one of its Objective, and standing says which. found is false when the World does not
// say where the player is.
func playerMap(w world.World, moment world.PartRef) (drawn roommap.Map, standing world.Standing, found bool) {
	var scenario world.Scenario
	key := ident.ObjectiveKey(moment.Key)
	if moment.Kind == world.PartTrigger {
		i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return string(t.Key) == moment.Key })
		key, standing.Place = w.Triggers[i].Objective, w.Triggers[i].Place()
		found = w.PlaceName(standing.Place) != ""
	}
	if moment.Kind == world.PartScenario {
		i := slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return string(s.ID) == moment.Key })
		scenario = w.Scenarios[i]
		standing.Place, found = string(scenario.StartingRoomID), true
	}
	if o, ok := w.Objective(key); ok {
		scenario.Objectives = []ident.ObjectiveKey{o.Key}
		if !found {
			standing, found = w.ObjectiveStanding(o.Key)
		}
	}
	room, ok := w.PlaceRoom(standing.Place)
	if !found || !ok {
		return roommap.Map{}, standing, false
	}
	return roommap.Build(w, []story.SwipeState{story.StartingState(&scenario, w, room)}), standing, true
}
