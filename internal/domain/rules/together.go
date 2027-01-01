package rules

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// CanComeTogether says that two Events can be due after the same Narration. Only the first of them
// in the order of the World gets its scene then, and the other waits for a later Narration.
func CanComeTogether(m world.Map, a, b world.Trigger) bool {
	return a.Narration != nil && b.Narration != nil && samePlace(m, a.Place(), b.Place()) && sameMeetings(a, b)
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
