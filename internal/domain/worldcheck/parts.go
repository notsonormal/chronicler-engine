package worldcheck

import (
	"slices"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Flag is something in a Trigger that keeps it from ever coming.
type Flag struct {
	KindLabel  string
	MissingKey string
	PlaceLabel string
}

// Sentence is the flag in words, without a full stop.
func (f Flag) Sentence() string {
	if f.MissingKey == "" {
		return f.KindLabel + " " + f.PlaceLabel
	}
	return f.KindLabel + " “" + f.MissingKey + "” " + f.PlaceLabel
}

// Flags says why a Trigger never comes, and is empty when it can. never is what
// story.NeverStarts gives for the World.
func Flags(w world.World, characters []world.Character, t world.Trigger, never map[ident.ObjectiveKey]bool) []Flag {
	var flags []Flag
	flag := func(kind, key, why string) {
		flags = append(flags, Flag{KindLabel: kind, MissingKey: key, PlaceLabel: why})
	}
	if _, ok := w.Objective(t.Objective); !ok && t.Objective != "" {
		flag("Objective", string(t.Objective), "is not in this World")
	}
	if objectives, _ := rules.CountedBy(w, t); len(objectives) > 0 &&
		!slices.ContainsFunc(objectives, func(o world.Objective) bool { return !never[o.Key] }) {
		flag("the Objective “"+objectives[0].DisplayName()+"”", "", "never starts")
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

// Together gives the names of the Events that can be due after the same Narration as t, with t, in
// the order of the World. blocker is the first one before t that repeats, which t waits behind for
// as long as its conditions stay met.
func Together(w world.World, t world.Trigger) (names []string, blocker string) {
	before := true
	for _, other := range w.Triggers {
		switch {
		case other.Key == t.Key:
			before = false
			names = append(names, other.DisplayName())
		case other.Nudge == "" && rules.CanComeTogether(w, t, other):
			names = append(names, other.DisplayName())
			if before && other.Repeat && blocker == "" {
				blocker = other.DisplayName()
			}
		}
	}
	if len(names) < 2 {
		return nil, ""
	}
	return names, blocker
}

// NeverStarts says why no Game can make the Objective current, and is empty when one can.
func NeverStarts(w world.World, o world.Objective) string {
	if !story.NeverStarts(w.Objectives, w.Scenarios)[o.Key] {
		return ""
	}
	needed := world.ObjectiveNeeds(w.Objectives, o.Key)
	needed[o.Key] = true
	for _, other := range w.Objectives {
		for _, need := range other.Needs {
			if _, ok := w.Objective(need); !ok && needed[other.Key] {
				return "an Objective that it waits for is not in this World"
			}
		}
	}
	return "the Objectives that it waits for need each other in a circle"
}

// Unended says that nothing ends the Objective.
func Unended(w world.World, o world.Objective) bool {
	return o.DoneWhen == "" && !slices.ContainsFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == o.DoneBy })
}

// UnendedResult says what follows from an Objective without an ending.
func UnendedResult(w world.World, o world.Objective) string {
	if slices.ContainsFunc(w.Objectives, func(other world.Objective) bool { return slices.Contains(other.Needs, o.Key) }) {
		return "A Game never gets past it, and what needs it never starts."
	}
	return "It stays current until the Game ends. That is right only for the last one of a story."
}

// Exit is an exit of a Room.
type Exit struct {
	Side string
	To   ident.RoomID
	Name string
}

// sideWords are the words, as they begin, by which a Description can speak of a side.
var sideWords = map[string][]string{
	world.North: {"north"}, world.South: {"south"}, world.East: {"east"}, world.West: {"west"},
	"up":   {"up", "above", "stair", "ladder", "climb"},
	"down": {"down", "below", "beneath", "stair", "ladder", "descend"},
}

// fillerWords are words of a name that say nothing of which Room is meant.
var fillerWords = []string{"the", "a", "an", "of", "and", "to", "in", "on", "at", "room"}

// Unmentioned are the exits that the Description of the Room says nothing of. The narrator reads
// only the Description, so it may not know of them. A Room without one has none to name.
func Unmentioned(m world.Map, room world.Room) []Exit {
	if strings.TrimSpace(room.Description) == "" {
		return nil
	}
	var out []Exit
	for _, side := range world.ExitSides {
		to, ok := room.Exits[side]
		if !ok {
			continue
		}
		// A broken exit is a fault of its own, and has no name to mention.
		target, there := m.Room(to)
		if there && !mentions(room.Description, side, target.Name) {
			out = append(out, Exit{Side: side, To: to, Name: target.Name})
		}
	}
	return out
}

// mentions says that a text can be read to speak of the exit: it has a word for the side, or a
// word of the name of the Room that the exit leads to. It is generous on purpose, because a
// warning that is wrong is worse than none.
func mentions(text, side, name string) bool {
	words := wordsOf(text)
	begins := slices.Clone(sideWords[side])
	named := wordsOf(name)
	for _, part := range named {
		if !slices.Contains(fillerWords, part) || len(named) == 1 {
			// A plural or an ending in -y does not hide the word: "stable(s)", "galler(y|ies)".
			if len(part) > 3 {
				part = strings.TrimSuffix(strings.TrimSuffix(part, "s"), "y")
			}
			begins = append(begins, part)
		}
	}
	return slices.ContainsFunc(words, func(word string) bool {
		return slices.ContainsFunc(begins, func(b string) bool { return strings.HasPrefix(word, b) })
	})
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}
