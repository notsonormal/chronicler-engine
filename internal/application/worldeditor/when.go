package worldeditor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TriggerWhen says in words when an Event or a Nudge comes. The page of the part, what is
// connected to it and the World page all say it with these words.
func TriggerWhen(w world.World, characters []world.Character, trigger world.Trigger) string {
	var parts []string
	if trigger.After != nil && *trigger.After > 0 {
		parts = append(parts, "after "+count(*trigger.After, "Narration", "Narrations")+" of the "+countedFrom(w, trigger))
	}
	if place := w.PlaceName(trigger.Place()); place != "" {
		parts = append(parts, "in "+place)
	}
	if trigger.CharacterID != "" && trigger.Requirement != nil {
		parts = append(parts, "when the player "+MeetingText(characterName(characters, trigger.CharacterID), *trigger.Requirement))
	}
	if len(parts) == 0 {
		parts = append(parts, "at once")
	}
	if trigger.Every != nil && *trigger.Every > 0 {
		parts = append(parts, "then every "+count(*trigger.Every, "Narration", "Narrations"))
	}
	text := strings.Join(parts, ", ")
	return strings.ToUpper(text[:1]) + text[1:]
}

// countedFrom says from where the Narrations of a condition are counted.
func countedFrom(w world.World, t world.Trigger) string {
	if t.Objective != "" || slices.ContainsFunc(w.Objectives, func(o world.Objective) bool { return o.DoneBy == t.Key }) {
		return "Objective"
	}
	return "Game"
}

// MeetingText says what a condition on the meetings with a Character asks.
func MeetingText(name string, r world.TriggerRequirement) string {
	switch {
	case r.Operator == world.OperatorGte && r.Threshold == 1, r.Operator == world.OperatorGt && r.Threshold == 0:
		return "has met " + name + " before"
	case r.Operator == world.OperatorEq && r.Threshold == 0, r.Operator == world.OperatorLt && r.Threshold == 1,
		r.Operator == world.OperatorLte && r.Threshold == 0:
		return "has not met " + name + " yet"
	}
	return "has met " + name + " " + ComparisonText(r.Operator, count(r.Threshold, "time", "times"))
}

func ComparisonText(op world.RequirementOperator, times string) string {
	switch op {
	case world.OperatorEq:
		return times
	case world.OperatorLt:
		return "fewer than " + times
	case world.OperatorGte:
		return "at least " + times
	case world.OperatorLte:
		return "at most " + times
	case world.OperatorGt:
		return "more than " + times
	default:
		return times
	}
}

func characterName(characters []world.Character, id ident.CharacterID) string {
	for _, c := range characters {
		if c.ID == id {
			return c.Name
		}
	}
	return string(id)
}

func count(n int, singular, plural string) string {
	if n == 1 {
		return strconv.Itoa(n) + " " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

// TriggerFlag is something in a Trigger that keeps it from ever coming.
type TriggerFlag struct {
	KindLabel  string
	MissingKey string
	PlaceLabel string
}

// TriggerFlags says why a Trigger never comes, and is empty when it can.
func TriggerFlags(w world.World, characters []world.Character, t world.Trigger) []TriggerFlag {
	var flags []TriggerFlag
	flag := func(kind, key, why string) {
		flags = append(flags, TriggerFlag{KindLabel: kind, MissingKey: key, PlaceLabel: why})
	}
	if _, ok := w.Objective(t.Objective); !ok && t.Objective != "" {
		flag("Objective", string(t.Objective), "is not in this World")
	}
	if t.CharacterID != "" && !slices.ContainsFunc(characters, func(c world.Character) bool { return c.ID == t.CharacterID }) {
		flag("Character", string(t.CharacterID), "is not in this World")
	}
	if (t.CharacterID == "") != (t.Requirement == nil) {
		flag("Character", string(t.CharacterID), "has half a meeting condition")
	}
	if _, ok := w.Map.Room(t.RoomID); !ok && t.RoomID != "" {
		flag("Room", string(t.RoomID), "is not on this World’s map")
	}
	if t.RegionID != "" && !w.Map.HasRegion(t.RegionID) {
		flag("Region", string(t.RegionID), "is not on this World’s map")
	}
	if t.RoomID != "" && t.RegionID != "" {
		flag("Region", string(t.RegionID), "stands beside a Room, and a condition names one place")
	}
	return flags
}
