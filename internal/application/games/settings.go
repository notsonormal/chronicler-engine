package games

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// SettingsFields are the Game settings as a form sends them: a nil field was not sent.
type SettingsFields struct {
	NarratorMode, Perspective, Tense         *string
	System, Quantifier, Impersonate, Options *string
	// ObjectiveCheck can be left out: the Game then keeps the preset that it has, and a new Game
	// takes the built-in one, not the Mode default.
	ObjectiveCheck  *string
	OptionsAlwaysOn *string
	AllowRoomChange *string
	Nudges          *string
	Events          *string
	AuthorsNote     *string
}

// Read turns the fields into Game settings. Every field but the Objective check preset, the
// checkboxes and the Author's Note must be there; a value that the engine does not know is
// refused. An Objective check preset that was not sent, or is blank, reads as empty.
func (f SettingsFields) Read() (story.GameSettings, error) {
	incomplete := &InvalidError{"The Game settings are incomplete"}
	for _, field := range []*string{f.NarratorMode, f.Perspective, f.Tense, f.System, f.Quantifier, f.Impersonate, f.Options} {
		if field == nil {
			return story.GameSettings{}, incomplete
		}
	}
	mode, err := story.ParseNarratorMode(*f.NarratorMode)
	if err != nil {
		return story.GameSettings{}, &InvalidError{err.Error()}
	}
	perspective, err := story.ParsePerspective(*f.Perspective)
	if err != nil {
		return story.GameSettings{}, &InvalidError{err.Error()}
	}
	tense, err := story.ParseTense(*f.Tense)
	if err != nil {
		return story.GameSettings{}, &InvalidError{err.Error()}
	}
	out := story.GameSettings{
		NarratorMode: mode, Perspective: perspective, Tense: tense,
		Presets: settings.ModePresetBundle{
			System: ident.PresetID(*f.System), Quantifier: ident.PresetID(*f.Quantifier),
			Impersonate: ident.PresetID(*f.Impersonate), Options: ident.PresetID(*f.Options),
		},
	}
	if f.ObjectiveCheck != nil && strings.TrimSpace(*f.ObjectiveCheck) != "" {
		out.Presets.ObjectiveCheck = ident.PresetID(*f.ObjectiveCheck)
	}
	if out.OptionsAlwaysOn, err = readCheckboxDefaultOff(f.OptionsAlwaysOn, "Generate options after each narration"); err != nil {
		return story.GameSettings{}, err
	}
	if out.AllowRoomChange, err = readCheckboxDefaultOff(f.AllowRoomChange, "Allow changing the Room"); err != nil {
		return story.GameSettings{}, err
	}
	if f.Nudges == nil || strings.TrimSpace(*f.Nudges) == "" {
		out.Nudges = story.NudgesNormal
	} else if out.Nudges, err = story.ParseNudgesMode(*f.Nudges); err != nil {
		return story.GameSettings{}, &InvalidError{err.Error()}
	}
	if f.Events == nil || strings.TrimSpace(*f.Events) == "" {
		out.Events = story.EventsNormal
	} else if out.Events, err = story.ParseEventsMode(*f.Events); err != nil {
		return story.GameSettings{}, &InvalidError{err.Error()}
	}
	if f.AuthorsNote != nil {
		out.AuthorsNote = *f.AuthorsNote
	}
	return out, nil
}

func readCheckboxDefaultOff(field *string, label string) (bool, error) {
	if field == nil {
		return false, nil
	}
	if *field != "true" && *field != "false" {
		return false, &InvalidError{"Invalid value for " + label + ": " + *field}
	}
	return *field == "true", nil
}
