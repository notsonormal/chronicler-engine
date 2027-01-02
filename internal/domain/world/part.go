package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// AlsoChanged is what an edit of one part of a World changed besides what it names.
type EndingChange struct {
	Objective ident.ObjectiveKey
	// Before and After are the Events that end it, and empty while the AI judges its end condition.
	Before, After ident.TriggerKey
}

type AlsoChanged struct {
	// Needs are the Objectives that now wait for something else.
	Needs []ident.ObjectiveKey
	// Objectives lost a place, a Room that they show, or a Lore entry.
	Objectives []ident.ObjectiveKey
	// Scenarios are the starting scenarios that changed, each once.
	Scenarios []ident.ScenarioID
	// Ending is an Objective that the switch of an Event gave another ending.
	Ending *EndingChange
	// Starts are those of Scenarios that now start with other Objectives.
	Starts []ident.ScenarioID
	// DefaultScenario says that the World no longer has a chosen default starting scenario.
	DefaultScenario bool
	// SystemPreset says that the World no longer has its own System preset.
	SystemPreset bool
	// Triggers are the deleted ones.
	Triggers []Trigger
	// Switched is an Event or a Nudge as it was before it became the other.
	Switched *Trigger
	// Loads are the Triggers that stay and load less.
	Loads []ident.TriggerKey
	// Stranded are the Triggers that stay and never come, because their place is gone.
	Stranded []ident.TriggerKey
	// Regions lost a travel direction.
	Regions []ident.RegionID
	// NewExits and GoneExits are ways back that came and went with the named exit, and the exits
	// that led to a deleted Room.
	NewExits  []Exit
	GoneExits []Exit
	// OneWay is a new exit whose way back is missing, because that side of the other Room leads
	// somewhere else.
	OneWay []Exit
}

// setText puts v, without the space around it, in field. A nil v and the value that the field
// holds change nothing.
func setText(field, v *string) {
	if v == nil {
		return
	}
	if text := withLF(*v); text != *field {
		*field = strings.TrimSpace(text)
	}
}

// withLF gives the line breaks of a text as a World holds them. A browser posts a text box with CRLF.
func withLF(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }

// setName is setText for a name, which cannot be emptied. part is what has the name.
func setName(field, v *string, part string) error {
	if v == nil || *v == *field {
		return nil
	}
	name := strings.TrimSpace(withLF(*v))
	if name == "" {
		return errtext.Errorf("%s name cannot be empty.", part)
	}
	*field = name
	return nil
}

// newNamed gives the name and the key of a new part of a World. part is what it is called in a
// sentence and in the key of a name with no usable letters.
func newNamed(name, part, tag string) (trimmed, key string, err error) {
	trimmed = strings.TrimSpace(name)
	if trimmed == "" {
		return "", "", errtext.Errorf("%s name cannot be empty.", part)
	}
	word, _, _ := strings.Cut(strings.ToLower(strings.TrimPrefix(part, "Starting ")), " ")
	return trimmed, newPartKey(trimmed, word, tag), nil
}

func partMissing(part, key string) error {
	return errtext.Wrapf(errtext.ErrNotFound, "The %s '%s' no longer exists.", part, key)
}

func keyTaken(part, key string) error {
	return errtext.Errorf("The World already has the key '%s', so the %s cannot be added.", key, part)
}
