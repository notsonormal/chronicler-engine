package render

import (
	"encoding/json"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
)

type worldOption struct {
	views.WorldChoice
	SettingsJSON string
}

type personaOption struct {
	views.PersonaChoice
	WorldsJSON string
}

type personaPickerData struct {
	views.PersonaPicker
	WorldGroup, FreeGroup []personaOption
}

type newGameData struct {
	views.NewGameForm
	Worlds           []worldOption
	Personas         personaPickerData
	ModeDefaultsJSON string
}

// settingsFields are the names that the form sends and the dialog script reads back from
// the `data-settings` of a World option.
type settingsFields struct {
	NarratorMode    string  `json:"narrator_mode"`
	Perspective     string  `json:"narrative_perspective"`
	Tense           string  `json:"narrative_tense"`
	System          string  `json:"system_preset_id"`
	Quantifier      string  `json:"quantifier_preset_id"`
	ObjectiveCheck  string  `json:"objective_check_preset_id"`
	Impersonate     string  `json:"impersonate_preset_id"`
	Options         string  `json:"options_preset_id"`
	OptionsAlwaysOn *string `json:"options_always_on"`
}

type modeFields struct {
	Perspective    string `json:"narrative_perspective"`
	System         string `json:"system_preset_id"`
	Quantifier     string `json:"quantifier_preset_id"`
	ObjectiveCheck string `json:"objective_check_preset_id"`
	Impersonate    string `json:"impersonate_preset_id"`
	Options        string `json:"options_preset_id"`
}

type gameSettingsFormData struct {
	views.GameSettingsForm
	ModeDefaultsJSON string
}

func marshalModeDefaults(defaults map[string]views.ModeDefaults) (string, error) {
	modes := map[string]modeFields{}
	for mode, d := range defaults {
		modes[mode] = modeFields{d.Perspective, d.System, d.Quantifier, d.ObjectiveCheck, d.Impersonate, d.Options}
	}
	raw, err := json.Marshal(modes)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func personaOptions(list []views.PersonaChoice) ([]personaOption, error) {
	out := make([]personaOption, 0, len(list))
	for _, p := range list {
		fits := p.FitsWorlds
		if fits == nil {
			fits = []string{}
		}
		raw, err := json.Marshal(fits)
		if err != nil {
			return nil, err
		}
		out = append(out, personaOption{PersonaChoice: p, WorldsJSON: string(raw)})
	}
	return out, nil
}

func (r *Renderer) NewGameForm(f views.NewGameForm) (string, error) {
	worldGroup, err := personaOptions(f.Personas.WorldGroup)
	if err != nil {
		return "", err
	}
	freeGroup, err := personaOptions(f.Personas.FreeGroup)
	if err != nil {
		return "", err
	}
	data := newGameData{
		NewGameForm: f,
		Personas:    personaPickerData{PersonaPicker: f.Personas, WorldGroup: worldGroup, FreeGroup: freeGroup},
	}
	for _, w := range f.Worlds {
		fields := settingsFields{
			NarratorMode: w.Settings.NarratorMode, Perspective: w.Settings.Perspective, Tense: w.Settings.Tense,
			System: w.Settings.System, Quantifier: w.Settings.Quantifier, ObjectiveCheck: w.Settings.ObjectiveCheck,
			Impersonate: w.Settings.Impersonate, Options: w.Settings.Options,
		}
		if w.Settings.OptionsAlwaysOn {
			on := "true"
			fields.OptionsAlwaysOn = &on
		}
		raw, err := json.Marshal(fields)
		if err != nil {
			return "", err
		}
		data.Worlds = append(data.Worlds, worldOption{WorldChoice: w, SettingsJSON: string(raw)})
	}
	modesJSON, err := marshalModeDefaults(f.ModeDefaults)
	if err != nil {
		return "", err
	}
	data.ModeDefaultsJSON = modesJSON
	return r.run("new-game-form", data)
}

func (r *Renderer) Games(v views.GamesPanel) (string, error) { return r.run("games", v) }

func (r *Renderer) GameSettingsForm(f views.GameSettingsForm) (string, error) {
	modesJSON, err := marshalModeDefaults(f.ModeDefaults)
	if err != nil {
		return "", err
	}
	return r.run("game-settings-form", gameSettingsFormData{
		GameSettingsForm: f,
		ModeDefaultsJSON: modesJSON,
	})
}

func (r *Renderer) GameImportForm() (string, error) {
	return r.run("game-import-form", nil)
}
