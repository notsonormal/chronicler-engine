package rules

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// CountedBy are the Objectives that a Trigger can come in, and whose Narrations it counts: its own,
// or else those that it ends. A Trigger that has neither counts the Narrations of the Game and can
// come at any time, which loose says. A Trigger of an Objective that is not in the World has no
// Objective and is not loose, so it never comes.
func CountedBy(w world.World, t world.Trigger) (objectives []world.Objective, loose bool) {
	if t.Objective != "" {
		if own, ok := w.Objective(t.Objective); ok {
			return []world.Objective{own}, false
		}
		return nil, false
	}
	for _, o := range w.Objectives {
		if o.DoneBy == t.Key {
			objectives = append(objectives, o)
		}
	}
	return objectives, len(objectives) == 0
}

// CanComeTogether says that two Events can be due after the same Narration. Only the first of them
// in the order of the World gets its scene then, and the other waits for a later Narration.
func CanComeTogether(w world.World, a, b world.Trigger) bool {
	return a.Narration != nil && b.Narration != nil && samePlace(w.Map, a.Place(), b.Place()) &&
		sameMeetings(a, b) && sameTime(w, a, b)
}

// sameTime says that the Objectives of the two can be current at once: one Objective, or two of
// which neither waits for the other.
func sameTime(w world.World, a, b world.Trigger) bool {
	ofA, looseA := CountedBy(w, a)
	ofB, looseB := CountedBy(w, b)
	if looseA || looseB {
		return (looseA || len(ofA) > 0) && (looseB || len(ofB) > 0)
	}
	for _, x := range ofA {
		for _, y := range ofB {
			if x.Key == y.Key || !world.ObjectiveNeeds(w.Objectives, x.Key)[y.Key] && !world.ObjectiveNeeds(w.Objectives, y.Key)[x.Key] {
				return true
			}
		}
	}
	return false
}

// samePlace says that the player can be in both places at once. "" is anywhere.
func samePlace(m world.Map, a, b string) bool {
	return a == "" || b == "" || a == b || inRegion(m, a, b) || inRegion(m, b, a)
}

func inRegion(m world.Map, room, region string) bool {
	stored, ok := m.Room(ident.RoomID(room))
	return ok && string(stored.RegionID) == region
}

// sameMeetings says that some count of meetings meets both conditions on a Character.
func sameMeetings(a, b world.Trigger) bool {
	if a.Requirement == nil || b.Requirement == nil || a.CharacterID != b.CharacterID {
		return true
	}
	for met := range max(a.Requirement.Threshold, b.Requirement.Threshold) + 2 {
		if checkRequirement(met, *a.Requirement) && checkRequirement(met, *b.Requirement) {
			return true
		}
	}
	return false
}
