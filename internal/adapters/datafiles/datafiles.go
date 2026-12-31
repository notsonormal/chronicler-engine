// Package datafiles reads the authored data folder (`data/`) into domain values.
package datafiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type manifest struct {
	world.World
	MapFile       string `json:"map_file"`
	CharactersDir string `json:"characters_dir"`
}

type mapFile struct {
	Overworld world.Map `json:"overworld"`
}

type modePresetsDTO struct {
	Mode                         world.NarratorMode `json:"mode"`
	SystemPromptPresetID         ident.PresetID     `json:"system_prompt_preset_id"`
	QuantifierPromptPresetID     ident.PresetID     `json:"quantifier_prompt_preset_id"`
	ObjectiveCheckPromptPresetID ident.PresetID     `json:"objective_check_prompt_preset_id"`
	ImpersonatePromptPresetID    ident.PresetID     `json:"impersonate_prompt_preset_id"`
	OptionsPromptPresetID        ident.PresetID     `json:"options_prompt_preset_id"`
}

type textCheckDTO struct {
	Mode         string   `json:"mode"`
	IgnoredWords []string `json:"ignored_words"`
}

type settingsDTO struct {
	TextCheck          textCheckDTO     `json:"text_check"`
	Agents             []settings.Agent `json:"agents"`
	ModePresetRegistry []modePresetsDTO `json:"mode_preset_registry"`
	StopStoringPrompts bool             `json:"stop_storing_prompts"`
}

type connectionsDTO struct {
	Connections              []settings.Connection `json:"connections"`
	NarrationConnection      ident.ConnectionID    `json:"narration_connection_id"`
	QuantifierConnection     ident.ConnectionID    `json:"quantifier_connection_id"`
	ObjectiveCheckConnection ident.ConnectionID    `json:"objective_check_connection_id"`
	ImpersonateConnection    ident.ConnectionID    `json:"impersonate_connection_id"`
	OptionsConnection        ident.ConnectionID    `json:"options_connection_id"`
}

var connectionFields = []string{
	"connections", "narration_connection_id", "quantifier_connection_id",
	"objective_check_connection_id", "impersonate_connection_id", "options_connection_id",
}

func (dto settingsDTO) toDomain() (settings.Settings, error) {
	mode, err := parseTextCheckMode(dto.TextCheck.Mode)
	if err != nil {
		return settings.Settings{}, err
	}
	defaults := make(map[world.NarratorMode]settings.ModePresetBundle, len(dto.ModePresetRegistry))
	for _, b := range dto.ModePresetRegistry {
		defaults[b.Mode] = settings.ModePresetBundle{
			System:         b.SystemPromptPresetID,
			Quantifier:     b.QuantifierPromptPresetID,
			ObjectiveCheck: b.ObjectiveCheckPromptPresetID,
			Impersonate:    b.ImpersonatePromptPresetID,
			Options:        b.OptionsPromptPresetID,
		}
	}
	return settings.Settings{
		TextCheck: settings.TextCheck{
			Mode:         mode,
			IgnoredWords: dto.TextCheck.IgnoredWords,
		},
		Agents:             dto.Agents,
		ModeDefaults:       defaults,
		StopStoringPrompts: dto.StopStoringPrompts,
	}, nil
}

func parseTextCheckMode(raw string) (settings.TextCheckMode, error) {
	if raw == "" || raw == "Disabled" {
		return settings.TextCheckDisabled, nil
	}
	mode, err := settings.ParseTextCheckMode(raw)
	if err != nil {
		return "", fmt.Errorf("settings.json: unknown text_check.mode %q", raw)
	}
	return mode, nil
}

func loadWorld(fsys fs.FS, key string) (world.World, []world.Character, error) {
	var m manifest
	if err := readJSON(fsys, path.Join("worlds", key, "world.json"), &m); err != nil {
		return world.World{}, nil, err
	}
	w := m.World
	if string(w.Key) != key {
		return world.World{}, nil, fmt.Errorf("worlds/%s/world.json: the id %q is not the folder name", key, w.Key)
	}
	if m.MapFile != "" {
		var mf mapFile
		if err := readJSON(fsys, path.Join("worlds", key, m.MapFile), &mf); err != nil {
			return world.World{}, nil, err
		}
		w.Map = mf.Overworld
	}
	var chars []world.Character
	if m.CharactersDir != "" {
		files, err := jsonFiles(fsys, path.Join("characters", m.CharactersDir))
		if err != nil {
			return world.World{}, nil, err
		}
		for _, file := range files {
			var c world.Character
			if err := readJSON(fsys, file, &c); err != nil {
				return world.World{}, nil, err
			}
			c.WorldKey = w.Key
			chars = append(chars, c)
		}
	}
	return w.WithDefaults(), chars, nil
}

func loadSettingsPresence(fsys fs.FS) (settings.Settings, bool, error) {
	raw, err := fs.ReadFile(fsys, "settings.json")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return settings.Settings{}, false, nil
		}
		return settings.Settings{}, false, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return settings.Settings{}, true, fmt.Errorf("settings.json: %w", err)
	}
	for _, key := range connectionFields {
		if _, ok := fields[key]; ok {
			return settings.Settings{}, true, fmt.Errorf("settings.json: %s belongs in connections.json, not settings.json", key)
		}
	}
	var dto settingsDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		return settings.Settings{}, true, fmt.Errorf("settings.json: %w", err)
	}
	cfg, err := dto.toDomain()
	if err != nil {
		return settings.Settings{}, true, err
	}
	return cfg, true, nil
}

func loadConnectionsPresence(fsys fs.FS) (connectionsDTO, bool, error) {
	raw, err := fs.ReadFile(fsys, "connections.json")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return connectionsDTO{}, false, nil
		}
		return connectionsDTO{}, false, err
	}
	var dto connectionsDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		return connectionsDTO{}, true, err
	}
	return dto, true, nil
}

func loadPersonasWithPaths(fsys fs.FS, worldKeys []string) ([]world.Persona, []string, error) {
	var out []world.Persona
	var paths []string
	add := func(dir string, owner ident.WorldKey) error {
		files, err := jsonFiles(fsys, dir)
		if err != nil {
			return err
		}
		for _, file := range files {
			p := world.Persona{
				Key:      ident.PersonaKey(strings.TrimSuffix(path.Base(file), ".json")),
				WorldKey: owner,
			}
			if err := readJSON(fsys, file, &p.CardSheet); err != nil {
				return err
			}
			out = append(out, p)
			paths = append(paths, file)
		}
		return nil
	}
	if err := add("personas", ""); err != nil {
		return nil, nil, err
	}
	for _, key := range worldKeys {
		if err := add(path.Join("personas", key), ident.WorldKey(key)); err != nil {
			return nil, nil, err
		}
	}
	return out, paths, nil
}

func loadPresetsWithPaths(fsys fs.FS) ([]preset.Preset, []string, error) {
	if _, err := fs.Stat(fsys, "prompt_presets"); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	kinds, err := subdirs(fsys, "prompt_presets")
	if err != nil {
		return nil, nil, err
	}
	var out []preset.Preset
	var paths []string
	for _, kind := range kinds {
		files, err := jsonFiles(fsys, path.Join("prompt_presets", kind))
		if err != nil {
			return nil, nil, err
		}
		for _, file := range files {
			var p preset.Preset
			if err := readJSON(fsys, file, &p); err != nil {
				return nil, nil, err
			}
			out = append(out, p)
			paths = append(paths, file)
		}
	}
	return out, paths, nil
}

func optionalSubdirs(fsys fs.FS, dir string) ([]string, error) {
	names, err := subdirs(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return names, err
}

func readJSON(fsys fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func subdirs(fsys fs.FS, dir string) ([]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// A missing folder yields no files and no error.
func jsonFiles(fsys fs.FS, dir string) ([]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		if _, statErr := fs.Stat(fsys, dir); statErr != nil {
			return nil, nil //nolint:nilerr // a folder that is not there holds no files
		}
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			names = append(names, path.Join(dir, entry.Name()))
		}
	}
	sort.Strings(names)
	return names, nil
}
