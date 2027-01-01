package worldeditor

import (
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// UndoneNote says what Undo took back, from the World before and after it.
func UndoneNote(edited, restored world.Contents) string {
	return revertedNote("Undone: ", world.ChangedParts(edited, restored), restored.World, edited.World, wording{
		added: "back", removed: "gone again", changed: "as it was", changedMany: "as they were",
	})
}

// RedoneNote says what Redo made again.
func RedoneNote(before, after world.Contents) string {
	return revertedNote("Redone: ", world.ChangedParts(before, after), after.World, before.World, wording{
		added: "back", removed: "gone", changed: "changed again", changedMany: "changed again",
	})
}

type wording struct{ added, removed, changed, changedMany string }

// mostNamed is how many parts a note names before it counts the rest.
const mostNamed = 3

// revertedNote names the parts that came back, else those that went, else those that changed: an edit
// that added or deleted a part also changes others, and the part is what the person knows it by.
func revertedNote(start string, changes []world.PartChange, now, before world.World, words wording) string {
	for _, action := range []world.PartAction{world.PartAdded, world.PartRemoved, world.PartChanged} {
		var names []string
		settingsOnly := true
		for _, c := range changes {
			if c.Action != action {
				continue
			}
			w := now
			if action == world.PartRemoved {
				w = before
			}
			names = append(names, partPhrase(w, c))
			settingsOnly = settingsOnly && c.Kind == world.PartSettings
		}
		if len(names) == 0 {
			continue
		}
		many := len(names) > 1 || settingsOnly
		if n := len(names) - mostNamed; n > 0 {
			names = append(names[:mostNamed], strconv.Itoa(n)+" more")
		}
		verb, state := " is ", words.changed
		if many {
			verb, state = " are ", words.changedMany
		}
		switch action {
		case world.PartAdded:
			state = words.added
		case world.PartRemoved:
			state = words.removed
		case world.PartChanged:
		}
		text := andList(names)
		return start + strings.ToUpper(text[:1]) + text[1:] + verb + state + "."
	}
	return start + "the last change."
}

func partPhrase(w world.World, c world.PartChange) string {
	if c.Kind == world.PartSettings {
		return "the World settings"
	}
	noun := PartNoun(c.Kind)
	if c.Kind == world.PartTrigger {
		for _, t := range w.Triggers {
			if string(t.Key) == c.Key {
				noun = t.Kind().String()
			}
		}
	}
	return "the " + noun + " “" + c.Name + "”"
}

// PartNoun is the term of the glossary for one part of a kind.
func PartNoun(kind world.PartKind) string {
	switch kind {
	case world.PartScenario:
		return "starting scenario"
	case world.PartObjective:
		return "Objective"
	case world.PartTrigger:
		return "Trigger"
	case world.PartRegion:
		return "Region"
	case world.PartRoom:
		return "Room"
	case world.PartCharacter:
		return "Character"
	case world.PartPersona:
		return "World Persona"
	case world.PartLoreEntry:
		return "Lore entry"
	case world.PartSettings:
		return "World settings"
	}
	return "part"
}

func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
