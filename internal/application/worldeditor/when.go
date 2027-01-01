package worldeditor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TriggerWhen says in words when an Event or a Nudge fires.
func TriggerWhen(w world.World, characters []world.Character, trigger world.Trigger) string {
	var parts []string
	if trigger.After != nil && *trigger.After > 0 {
		parts = append(parts, "after "+count(*trigger.After, "Narration", "Narrations"))
	}
	if place := w.PlaceName(trigger.Place()); place != "" {
		parts = append(parts, "in "+place)
	}
	if trigger.CharacterID != "" && trigger.Requirement != nil {
		times := count(trigger.Requirement.Threshold, "time", "times")
		parts = append(parts, "when the player has met "+characterName(characters, trigger.CharacterID)+" "+
			ComparisonText(trigger.Requirement.Operator, times))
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

// TriggerFlag is a name of a Trigger that is not in the World, so that it never fires.
type TriggerFlag struct {
	KindLabel  string
	MissingKey string
	PlaceLabel string
}

// TriggerFlags says which names of a Trigger are not in the World.
func TriggerFlags(w world.World, characters []world.Character, t world.Trigger) []TriggerFlag {
	var flags []TriggerFlag
	if t.CharacterID != "" && !slices.ContainsFunc(characters, func(c world.Character) bool { return c.ID == t.CharacterID }) {
		flags = append(flags, TriggerFlag{KindLabel: "Character", MissingKey: string(t.CharacterID), PlaceLabel: "is not in this World"})
	}
	if _, ok := w.Map.Room(t.RoomID); !ok && t.RoomID != "" {
		flags = append(flags, TriggerFlag{KindLabel: "Room", MissingKey: string(t.RoomID), PlaceLabel: "is not on this World’s map"})
	}
	return flags
}
