package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Standing is where the player is while an Objective is current, as far as the World says it. Of is
// the Objective that gave the Place: the asked one, or one that it needs. Event is the Event of Of
// that happens there, and "" when the Place is the one of Of itself.
type Standing struct {
	Place string
	Of    ident.ObjectiveKey
	Event ident.TriggerKey
}

// ObjectiveStanding takes the Place of the Objective, else the Place of one of its Events, else the
// same of the nearest Objective that it needs. found is false when none of them names a Place: the
// World then does not say where the player is.
func (w World) ObjectiveStanding(key ident.ObjectiveKey) (standing Standing, found bool) {
	open, seen := []ident.ObjectiveKey{key}, map[ident.ObjectiveKey]bool{key: true}
	for len(open) > 0 {
		o, ok := w.Objective(open[0])
		open = open[1:]
		if !ok {
			continue
		}
		if w.PlaceName(o.Place) != "" {
			return Standing{Place: o.Place, Of: o.Key}, true
		}
		at := slices.IndexFunc(w.Triggers, func(t Trigger) bool {
			return t.Kind() == TriggerEvent && (t.Objective == o.Key || o.DoneBy == t.Key) && w.PlaceName(t.Place()) != ""
		})
		if at >= 0 {
			return Standing{Place: w.Triggers[at].Place(), Of: o.Key, Event: w.Triggers[at].Key}, true
		}
		for _, need := range o.Needs {
			if !seen[need] {
				seen[need], open = true, append(open, need)
			}
		}
	}
	return Standing{}, false
}

// PlaceRoom is the Room in which a player at the Place stands: the Room itself, or the first Room of
// a Region.
func (w World) PlaceRoom(place string) (ident.RoomID, bool) {
	if _, ok := w.Map.Room(ident.RoomID(place)); ok {
		return ident.RoomID(place), true
	}
	for _, region := range w.Map.Regions {
		if string(region.ID) == place && len(region.Rooms) > 0 {
			return region.Rooms[0].ID, true
		}
	}
	return "", false
}
