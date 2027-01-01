package story

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// The values of the Game settings that a form offers, in the order it lists them.
var (
	NarratorModes = []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	Perspectives  = []world.Perspective{world.PerspectiveSecond, world.PerspectiveThird}
	Tenses        = []world.Tense{world.TensePresent, world.TensePast}
	NudgeModes    = []NudgesMode{NudgesOff, NudgesNormal, NudgesInstant}
	EventModes    = []EventsMode{EventsManual, EventsNormal, EventsInstant}
)

func (m NudgesMode) OrDefault() NudgesMode {
	if m == "" {
		return NudgesNormal
	}
	return m
}

func (m EventsMode) OrDefault() EventsMode {
	if m == "" {
		return EventsNormal
	}
	return m
}

func (s GameSettings) WithDefaults() GameSettings {
	s.Nudges = s.Nudges.OrDefault()
	s.Events = s.Events.OrDefault()
	return s
}

func (s GameSettings) Validate() error {
	if _, err := ParseNarratorMode(string(s.NarratorMode)); err != nil {
		return err
	}
	if _, err := ParsePerspective(string(s.Perspective)); err != nil {
		return err
	}
	if _, err := ParseTense(string(s.Tense)); err != nil {
		return err
	}
	if s.Nudges != "" {
		if _, err := ParseNudgesMode(string(s.Nudges)); err != nil {
			return err
		}
	}
	if s.Events != "" {
		if _, err := ParseEventsMode(string(s.Events)); err != nil {
			return err
		}
	}
	return nil
}

func (s GameSettings) NormalizeAndCheck() (GameSettings, error) {
	out := s.WithDefaults()
	if _, err := ParseNudgesMode(string(out.Nudges)); err != nil {
		return GameSettings{}, err
	}
	if _, err := ParseEventsMode(string(out.Events)); err != nil {
		return GameSettings{}, err
	}
	return out, nil
}

func ParseNarratorMode(text string) (world.NarratorMode, error) {
	return oneOf(NarratorModes, world.NarratorMode(text), "narrator mode")
}

func ParsePerspective(text string) (world.Perspective, error) {
	return oneOf(Perspectives, world.Perspective(text), "narrative perspective")
}

func ParseTense(text string) (world.Tense, error) {
	return oneOf(Tenses, world.Tense(text), "narrative tense")
}

func ParseNudgesMode(text string) (NudgesMode, error) {
	return oneOf(NudgeModes, NudgesMode(text), "nudges setting")
}

func ParseEventsMode(text string) (EventsMode, error) {
	return oneOf(EventModes, EventsMode(text), "events setting")
}

func oneOf[T ~string](known []T, value T, what string) (T, error) {
	if !slices.Contains(known, value) {
		return "", errtext.Errorf("Unknown %s: %s", what, value)
	}
	return value, nil
}

// PresetsForWorldMode is the single home of the rule that a World's System preset replaces
// the Mode default in the World's own Narrator Mode only.
func PresetsForWorldMode(w world.World, mode world.NarratorMode, bundle settings.ModePresetBundle) settings.ModePresetBundle {
	if mode == w.NarratorMode && w.SystemPreset != "" {
		bundle.System = w.SystemPreset
	}
	return bundle
}

func SettingsOf(w world.World, bundle settings.ModePresetBundle) GameSettings {
	return GameSettings{
		NarratorMode:    w.NarratorMode,
		Perspective:     w.Perspective,
		Tense:           w.Tense,
		OptionsAlwaysOn: w.OptionsAlwaysOn,
		Nudges:          NudgesNormal,
		Events:          EventsNormal,
		Presets:         PresetsForWorldMode(w, w.NarratorMode, bundle),
	}
}

func DefaultPerspective(mode world.NarratorMode) world.Perspective {
	if mode == world.ModeInteractiveFiction {
		return world.PerspectiveSecond
	}
	return world.PerspectiveThird
}

func NarratorModeLabel(mode world.NarratorMode) string {
	if mode == world.ModeInteractiveFiction {
		return "Interactive Fiction"
	}
	return "Novel"
}

func NarratorModeDescription(mode world.NarratorMode) string {
	if mode == world.ModeInteractiveFiction {
		return "You type short Actions. The narrator turns them into what your Persona does and says."
	}
	return "You write what your Persona does and says. The narrator plays the World and every Character."
}

func PerspectiveLabel(p world.Perspective) string {
	if p == world.PerspectiveSecond {
		return "Second person"
	}
	return "Third person"
}

func TenseLabel(t world.Tense) string {
	if t == world.TensePresent {
		return "Present"
	}
	return "Past"
}

func NudgesModeLabel(mode NudgesMode) string {
	switch mode {
	case NudgesOff:
		return "Off"
	case NudgesInstant:
		return "Instant"
	case NudgesNormal:
		return "Normal"
	default:
		return "Normal"
	}
}

func EventsModeLabel(mode EventsMode) string {
	switch mode {
	case EventsManual:
		return "Manual"
	case EventsInstant:
		return "Instant"
	case EventsNormal:
		return "Normal"
	default:
		return "Normal"
	}
}
