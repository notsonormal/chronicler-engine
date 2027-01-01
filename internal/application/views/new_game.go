package views

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type ChoiceOption struct {
	Value, Label, Description string
	Selected                  bool
}

// Modes lists the Narrator Modes that allow the preset, for the script that hides the presets
// of the Mode that the player picks.
type PresetOption struct {
	Value, Label, Modes string
	Selected, Hidden    bool
}

type GameSettingsValues struct {
	NarratorMode, Perspective, Tense         string
	System, Quantifier, Impersonate, Options string
	ObjectiveCheck                           string
	OptionsAlwaysOn                          bool
}

type WorldChoice struct {
	Key, Name, Description string
	Settings               GameSettingsValues
	ModeDefaults           map[string]ModeDefaults
}

type ModeDefaults struct {
	Perspective, System, Quantifier, Impersonate, Options string
	ObjectiveCheck                                        string
}

// FitsWorlds drives the script that hides the Personas of other Worlds when the player picks
// a World. Hidden is the initial state, for the first World of the form.
type PersonaChoice struct {
	Key, Name, Description string
	FitsWorlds             []string
	Hidden, Selected       bool
}

type PersonaPicker struct {
	WorldGroup, FreeGroup []PersonaChoice
	WorldGroupHidden      bool
	HasAny, HasVisible    bool
	FirstDescription      string
}

// With no World the form is empty.
type NewGameForm struct {
	Worlds                []WorldChoice // the first is the chosen one
	FirstWorldDescription string
	Mode                  []ChoiceOption
	ModeDescription       string
	Perspectives, Tenses  []ChoiceOption
	OptionsAlwaysOn       bool
	System, Quantifier    []PresetOption
	ObjectiveCheck        []PresetOption
	Impersonate, Options  []PresetOption
	Personas              PersonaPicker
}

// The active Game's World comes first; the others and the Personas are sorted by name. Any
// read error fails the whole form, so a dialog never offers a partial list.
func (r *Reader) NewGameForm(ctx context.Context, active *ident.GameID) (NewGameForm, error) {
	worlds, err := r.store.Worlds(ctx)
	if err != nil {
		return NewGameForm{}, err
	}
	var activeWorld ident.WorldKey
	if active != nil {
		game, err := r.store.Game(ctx, *active)
		if err != nil {
			return NewGameForm{}, err
		}
		activeWorld = game.WorldKey
	}
	byName(worlds, func(w world.World) (string, string) { return w.Name, string(w.Key) })
	sort.SliceStable(worlds, func(i, j int) bool { return worlds[i].Key == activeWorld && worlds[j].Key != activeWorld })
	if len(worlds) == 0 {
		return NewGameForm{}, nil
	}
	personas, err := r.store.Personas(ctx)
	if err != nil {
		return NewGameForm{}, err
	}
	byName(personas, func(p world.Persona) (string, string) { return p.Name, string(p.Key) })
	presets, err := r.store.Presets(ctx)
	if err != nil {
		return NewGameForm{}, err
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return NewGameForm{}, err
	}
	form := NewGameForm{Personas: pickPersona(personas, worlds)}
	for _, w := range worlds {
		bundle, _ := cfg.PresetsOf(w.NarratorMode)
		form.Worlds = append(form.Worlds, WorldChoice{
			Key: string(w.Key), Name: w.Name, Description: w.Description,
			Settings: valuesOf(story.SettingsOf(w, bundle)), ModeDefaults: modeDefaultsForWorld(cfg, w),
		})
	}
	first := form.Worlds[0]
	form.FirstWorldDescription = first.Description
	v := first.Settings
	form.Mode = choices(story.NarratorModes, world.NarratorMode(v.NarratorMode), story.NarratorModeLabel, story.NarratorModeDescription)
	form.ModeDescription = story.NarratorModeDescription(world.NarratorMode(v.NarratorMode))
	form.Perspectives = choices(story.Perspectives, world.Perspective(v.Perspective), story.PerspectiveLabel, nil)
	form.Tenses = choices(story.Tenses, world.Tense(v.Tense), story.TenseLabel, nil)
	form.OptionsAlwaysOn = v.OptionsAlwaysOn
	form.System = presetOptions(presets, preset.System, world.NarratorMode(v.NarratorMode), v.System)
	form.Quantifier = presetOptions(presets, preset.Quantifier, world.NarratorMode(v.NarratorMode), v.Quantifier)
	form.ObjectiveCheck = presetOptions(presets, preset.ObjectiveCheck, world.NarratorMode(v.NarratorMode), v.ObjectiveCheck)
	form.Impersonate = presetOptions(presets, preset.Impersonate, world.NarratorMode(v.NarratorMode), v.Impersonate)
	form.Options = presetOptions(presets, preset.Options, world.NarratorMode(v.NarratorMode), v.Options)
	return form, nil
}

func byName[T any](list []T, nameAndKey func(T) (string, string)) {
	sort.SliceStable(list, func(i, j int) bool {
		ni, ki := nameAndKey(list[i])
		nj, kj := nameAndKey(list[j])
		if a, b := strings.ToLower(ni), strings.ToLower(nj); a != b {
			return a < b
		}
		return ki < kj
	})
}

// modeDefaultsForWorld computes each Narrator Mode's defaults for a World with the one rule
// that owns the World System preset override.
func modeDefaultsForWorld(cfg settings.Settings, w world.World) map[string]ModeDefaults {
	out := make(map[string]ModeDefaults, len(story.NarratorModes))
	for _, mode := range story.NarratorModes {
		bundle, _ := cfg.PresetsOf(mode)
		bundle = story.PresetsForWorldMode(w, mode, bundle)
		out[string(mode)] = ModeDefaults{
			Perspective: string(story.DefaultPerspective(mode)), System: string(bundle.System),
			Quantifier: string(bundle.Quantifier), ObjectiveCheck: string(bundle.ObjectiveCheck),
			Impersonate: string(bundle.Impersonate), Options: string(bundle.Options),
		}
	}
	return out
}

func valuesOf(s story.GameSettings) GameSettingsValues {
	return GameSettingsValues{
		NarratorMode: string(s.NarratorMode), Perspective: string(s.Perspective), Tense: string(s.Tense),
		System: string(s.Presets.System), Quantifier: string(s.Presets.Quantifier),
		ObjectiveCheck: string(s.Presets.ObjectiveCheck),
		Impersonate:    string(s.Presets.Impersonate), Options: string(s.Presets.Options), OptionsAlwaysOn: s.OptionsAlwaysOn,
	}
}

func choices[T ~string](values []T, selected T, label func(T) string, description func(T) string) []ChoiceOption {
	out := make([]ChoiceOption, len(values))
	for i, v := range values {
		out[i] = ChoiceOption{Value: string(v), Label: label(v), Selected: v == selected}
		if description != nil {
			out[i].Description = description(v)
		}
	}
	return out
}

// A preset that the Mode does not allow is hidden unless it is the selected one, and a selected
// id that no preset has shows as a "(missing)" option, so the select never sends another preset
// than the Game's own.
func presetOptions(all []preset.Preset, kind preset.Type, mode world.NarratorMode, selected string) []PresetOption {
	out := matchingPresetOptions(all, kind, mode, selected)
	found := slices.ContainsFunc(out, func(o PresetOption) bool { return o.Selected })
	if !found {
		out = append([]PresetOption{{Value: selected, Label: "(missing) " + selected, Modes: string(mode), Selected: true}}, out...)
	}
	return out
}

func matchingPresetOptions(all []preset.Preset, kind preset.Type, mode world.NarratorMode, selected string) []PresetOption {
	var out []PresetOption
	for _, p := range all {
		if p.Type != kind {
			continue
		}
		isSelected := string(p.ID) == selected
		var modes []string
		for _, m := range story.NarratorModes {
			if p.Allows(m) {
				modes = append(modes, string(m))
			}
		}
		out = append(out, PresetOption{
			Value: string(p.ID), Label: p.Name, Modes: strings.Join(modes, " "),
			Selected: isSelected, Hidden: !isSelected && !p.Allows(mode),
		})
	}
	return out
}

// systemPresetOptions lists "Mode default" first, then the System presets. The World form reads
// it, so a legacy empty slot is not shown as missing there.
func systemPresetOptions(all []preset.Preset, mode world.NarratorMode, selected string) []PresetOption {
	modes := make([]string, len(story.NarratorModes))
	for i, m := range story.NarratorModes {
		modes[i] = string(m)
	}
	out := []PresetOption{{Value: "", Label: "Mode default", Modes: strings.Join(modes, " "), Selected: selected == ""}}
	if selected == "" {
		return append(out, matchingPresetOptions(all, preset.System, mode, "")...)
	}
	return append(out, presetOptions(all, preset.System, mode, selected)...)
}

func pickPersona(personas []world.Persona, worlds []world.World) PersonaPicker {
	first := worlds[0].Key
	var mine, others []PersonaChoice
	picker := PersonaPicker{HasAny: len(personas) > 0}
	for _, p := range personas {
		var fits []string
		for _, w := range worlds {
			if p.FitsWorld(w.Key) {
				fits = append(fits, string(w.Key))
			}
		}
		c := PersonaChoice{
			Key: string(p.Key), Name: p.Name, Description: p.Description,
			FitsWorlds: fits, Hidden: !p.FitsWorld(first),
		}
		switch {
		case p.IsFree():
			picker.FreeGroup = append(picker.FreeGroup, c)
		case p.FitsWorld(first):
			mine = append(mine, c)
		default:
			others = append(others, c)
		}
	}
	picker.WorldGroup = slices.Concat(mine, others)
	picker.WorldGroupHidden = len(mine) == 0
	picker.HasVisible = len(mine) > 0 || len(picker.FreeGroup) > 0
	chosen := false
	for _, group := range [][]PersonaChoice{picker.WorldGroup, picker.FreeGroup} {
		for i := range group {
			if !chosen && !group[i].Hidden {
				group[i].Selected, chosen = true, true
				picker.FirstDescription = group[i].Description
			}
		}
	}
	return picker
}
