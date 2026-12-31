package datafiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type triggerReqDTO struct {
	Operator  world.RequirementOperator `json:"operator"`
	Threshold int                       `json:"threshold"`
}

type triggerNarrationDTO struct {
	Name            string `json:"name"`
	NarrationPrompt string `json:"narration_prompt"`
}

type triggerLoadsDTO struct {
	Characters []ident.CharacterID `json:"characters"`
	Lore       []ident.LoreKey     `json:"lore"`
}

type triggerDTO struct {
	Key         ident.TriggerKey     `json:"key"`
	CharacterID ident.CharacterID    `json:"character_id"`
	Requirement *triggerReqDTO       `json:"requirement"`
	Narration   *triggerNarrationDTO `json:"narration"`
	Repeat      bool                 `json:"repeat"`
	RoomID      ident.RoomID         `json:"room_id"`
	RegionID    ident.RegionID       `json:"region_id"`
	Loads       triggerLoadsDTO      `json:"loads"`
	Objective   ident.ObjectiveKey   `json:"objective"`
	After       *int                 `json:"after"`
	Nudge       string               `json:"nudge"`
	Every       *int                 `json:"every"`
}

type charLoadRuleDTO struct {
	CharacterID ident.CharacterID `json:"character_id"`
	Mode        world.LoadingMode `json:"mode"`
	Keys        []string          `json:"keys"`
}

type loreEntryDTO struct {
	Key  ident.LoreKey     `json:"key"`
	Name string            `json:"name"`
	Text string            `json:"text"`
	Mode world.LoadingMode `json:"mode"`
	Keys []string          `json:"keys"`
}

type lorebookDTO struct {
	CharacterModes []charLoadRuleDTO `json:"character_modes"`
	Entries        []loreEntryDTO    `json:"entries"`
}

type objectiveDTO struct {
	Key       ident.ObjectiveKey   `json:"key"`
	Name      string               `json:"name"`
	Direction string               `json:"direction"`
	DoneWhen  string               `json:"done_when,omitempty"`
	DoneBy    ident.TriggerKey     `json:"done_by,omitempty"`
	Place     string               `json:"place,omitempty"`
	Shows     []ident.RoomID       `json:"shows,omitempty"`
	Needs     []ident.ObjectiveKey `json:"needs"`
	Material  []ident.LoreKey      `json:"material"`
}

type ShippedSource struct {
	Path string
	FS   fs.FS
}

func LoadShipped(fsys fs.FS) (ports.Shipped, error) {
	return LoadShippedSources([]ShippedSource{{FS: fsys}})
}

func LoadShippedDirs(dirs []string) (ports.Shipped, error) {
	if len(dirs) == 0 {
		return ports.Shipped{}, errors.New("at least one data folder is required")
	}
	sources := make([]ShippedSource, 0, len(dirs))
	for _, dir := range dirs {
		if strings.TrimSpace(dir) == "" {
			return ports.Shipped{}, errors.New("data folder path must not be empty")
		}
		info, err := os.Stat(dir)
		if err != nil {
			return ports.Shipped{}, fmt.Errorf("data folder %q: %w", dir, err)
		}
		if !info.IsDir() {
			return ports.Shipped{}, fmt.Errorf("data folder %q: not a directory", dir)
		}
		sources = append(sources, ShippedSource{Path: dir, FS: os.DirFS(dir)})
	}
	return LoadShippedSources(sources)
}

func LoadShippedSources(sources []ShippedSource) (ports.Shipped, error) {
	var shipped ports.Shipped
	worldPaths := map[ident.WorldKey]string{}
	var allWorldKeys []string

	for _, src := range sources {
		worldKeys, err := optionalSubdirs(src.FS, "worlds")
		if err != nil {
			return ports.Shipped{}, wrapSourceErr(src.Path, err)
		}
		for _, key := range worldKeys {
			loc := sourceLocation(src.Path, path.Join("worlds", key))
			if prev, dup := worldPaths[ident.WorldKey(key)]; dup {
				return ports.Shipped{}, fmt.Errorf("duplicate World %q in %s and %s", key, prev, loc)
			}
			w, chars, err := loadWorld(src.FS, key)
			if err != nil {
				return ports.Shipped{}, wrapSourceErr(src.Path, err)
			}
			if w.Triggers, err = loadTriggers(src.FS, key); err != nil {
				return ports.Shipped{}, wrapSourceErr(src.Path, err)
			}
			if w.Lorebook, err = loadLorebook(src.FS, key); err != nil {
				return ports.Shipped{}, wrapSourceErr(src.Path, err)
			}
			if w.Objectives, err = loadObjectives(src.FS, key); err != nil {
				return ports.Shipped{}, wrapSourceErr(src.Path, err)
			}
			worldPaths[w.Key] = loc
			allWorldKeys = append(allWorldKeys, key)
			shipped.Worlds = append(shipped.Worlds, w)
			shipped.Characters = append(shipped.Characters, chars...)
		}
	}

	personaPaths := map[ident.PersonaKey]string{}
	for _, src := range sources {
		personas, relFiles, err := loadPersonasWithPaths(src.FS, allWorldKeys)
		if err != nil {
			return ports.Shipped{}, wrapSourceErr(src.Path, err)
		}
		for i, p := range personas {
			loc := sourceLocation(src.Path, relFiles[i])
			if prev, dup := personaPaths[p.Key]; dup {
				return ports.Shipped{}, fmt.Errorf("duplicate Persona %q in %s and %s", p.Key, prev, loc)
			}
			personaPaths[p.Key] = loc
			shipped.Personas = append(shipped.Personas, p)
		}
	}

	presetPaths := map[ident.PresetID]string{}
	for _, src := range sources {
		presets, relFiles, err := loadPresetsWithPaths(src.FS)
		if err != nil {
			return ports.Shipped{}, wrapSourceErr(src.Path, err)
		}
		for i, p := range presets {
			loc := sourceLocation(src.Path, relFiles[i])
			if prev, dup := presetPaths[p.ID]; dup {
				return ports.Shipped{}, fmt.Errorf("duplicate Preset %q in %s and %s", p.ID, prev, loc)
			}
			presetPaths[p.ID] = loc
			shipped.Presets = append(shipped.Presets, p)
		}
	}

	settingsPath := ""
	for _, src := range sources {
		cfg, ok, err := loadSettingsPresence(src.FS)
		if err != nil {
			return ports.Shipped{}, wrapSourceErr(src.Path, err)
		}
		if !ok {
			continue
		}
		loc := sourceLocation(src.Path, "settings.json")
		if settingsPath != "" {
			return ports.Shipped{}, fmt.Errorf("duplicate settings.json in %s and %s", settingsPath, loc)
		}
		settingsPath = loc
		shipped.DefaultSettings = cfg
	}

	conns, slots, err := loadConnections(sources)
	if err != nil {
		return ports.Shipped{}, err
	}
	shipped.DefaultSettings.Connections = conns
	shipped.DefaultSettings.Slots = slots
	return shipped, nil
}

func loadConnections(sources []ShippedSource) ([]settings.Connection, settings.ConnectionSlots, error) {
	var merged []settings.Connection
	var slots settings.ConnectionSlots
	slotPaths := map[string]string{}
	connIDPaths := map[ident.ConnectionID]string{}
	connNamePaths := map[string]string{}
	setSlot := func(slot string, id ident.ConnectionID, path string) error {
		if id == "" {
			return nil
		}
		if prev, dup := slotPaths[slot]; dup {
			return fmt.Errorf("connections.json sets slot %s in %s and %s", slot, prev, path)
		}
		slotPaths[slot] = path
		switch slot {
		case "narration_connection_id":
			slots.Narration = id
		case "quantifier_connection_id":
			slots.Quantifier = id
		case "objective_check_connection_id":
			slots.ObjectiveCheck = id
		case "impersonate_connection_id":
			slots.Impersonate = id
		case "options_connection_id":
			slots.Options = id
		}
		return nil
	}
	for _, src := range sources {
		loc := sourceLocation(src.Path, "connections.json")
		dto, ok, err := loadConnectionsPresence(src.FS)
		if err != nil {
			return nil, settings.ConnectionSlots{}, fmt.Errorf("%s: %w", loc, err)
		}
		if !ok {
			continue
		}
		for _, c := range dto.Connections {
			if prev, dup := connIDPaths[c.ID]; dup {
				return nil, settings.ConnectionSlots{}, fmt.Errorf("duplicate Connection id %q in %s and %s", c.ID, prev, loc)
			}
			connIDPaths[c.ID] = loc
			nameKey := strings.ToLower(strings.TrimSpace(c.Name))
			if prev, dup := connNamePaths[nameKey]; dup {
				return nil, settings.ConnectionSlots{}, fmt.Errorf("duplicate Connection name %q in %s and %s", c.Name, prev, loc)
			}
			connNamePaths[nameKey] = loc
			merged = append(merged, c)
		}
		for _, s := range []struct {
			key   string
			value ident.ConnectionID
		}{
			{"narration_connection_id", dto.NarrationConnection},
			{"quantifier_connection_id", dto.QuantifierConnection},
			{"objective_check_connection_id", dto.ObjectiveCheckConnection},
			{"impersonate_connection_id", dto.ImpersonateConnection},
			{"options_connection_id", dto.OptionsConnection},
		} {
			if err := setSlot(s.key, s.value, loc); err != nil {
				return nil, settings.ConnectionSlots{}, err
			}
		}
	}
	if len(merged) > 0 {
		if slots.Narration == "" {
			slots.Narration = merged[0].ID
		}
		if slots.Quantifier == "" {
			slots.Quantifier = merged[0].ID
		}
	}
	for _, slot := range []struct {
		key   string
		value ident.ConnectionID
	}{
		{"narration_connection_id", slots.Narration},
		{"quantifier_connection_id", slots.Quantifier},
		{"objective_check_connection_id", slots.ObjectiveCheck},
		{"impersonate_connection_id", slots.Impersonate},
		{"options_connection_id", slots.Options},
	} {
		if slot.value == "" {
			continue
		}
		if _, ok := connIDPaths[slot.value]; !ok {
			loc := slotPaths[slot.key]
			return nil, settings.ConnectionSlots{}, fmt.Errorf("%s: %s names no Connection %q", loc, slot.key, slot.value)
		}
	}
	return merged, slots, nil
}

func sourceLocation(root, rel string) string {
	if root == "" {
		return rel
	}
	return filepath.Join(root, filepath.FromSlash(rel))
}

func wrapSourceErr(root string, err error) error {
	if root == "" {
		return err
	}
	return fmt.Errorf("read %s: %w", root, err)
}

func readOptionalJSON(fsys fs.FS, name string, into any) (bool, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return true, nil
}

func loadTriggers(fsys fs.FS, worldKey string) ([]world.Trigger, error) {
	var dtos []triggerDTO
	ok, err := readOptionalJSON(fsys, path.Join("worlds", worldKey, "triggers.json"), &dtos)
	if err != nil || !ok {
		return nil, err
	}
	return triggersFromDTOs(dtos), nil
}

func triggersFromDTOs(dtos []triggerDTO) []world.Trigger {
	if dtos == nil {
		return nil
	}
	out := make([]world.Trigger, len(dtos))
	for i, d := range dtos {
		tr := world.Trigger{
			Key:         d.Key,
			CharacterID: d.CharacterID,
			Repeat:      d.Repeat,
			RoomID:      d.RoomID,
			RegionID:    d.RegionID,
			Loads: world.TriggerLoads{
				Characters: d.Loads.Characters,
				Lore:       d.Loads.Lore,
			},
			Objective: d.Objective,
			After:     d.After,
			Nudge:     d.Nudge,
			Every:     d.Every,
		}
		if d.Requirement != nil {
			tr.Requirement = &world.TriggerRequirement{
				Operator:  d.Requirement.Operator,
				Threshold: d.Requirement.Threshold,
			}
		}
		if d.Narration != nil {
			tr.Narration = &world.TriggerNarration{
				Name:      d.Narration.Name,
				Direction: d.Narration.NarrationPrompt,
			}
		}
		out[i] = tr
	}
	return out
}

func loadLorebook(fsys fs.FS, worldKey string) (world.Lorebook, error) {
	var dto lorebookDTO
	ok, err := readOptionalJSON(fsys, path.Join("worlds", worldKey, "lorebook.json"), &dto)
	if err != nil || !ok {
		return world.Lorebook{}, err
	}
	return lorebookFromDTO(dto), nil
}

func lorebookFromDTO(dto lorebookDTO) world.Lorebook {
	var modes []world.CharacterLoadRule
	if dto.CharacterModes != nil {
		modes = make([]world.CharacterLoadRule, len(dto.CharacterModes))
		for i, m := range dto.CharacterModes {
			modes[i] = world.CharacterLoadRule{
				CharacterID: m.CharacterID,
				Mode:        m.Mode,
				Keys:        m.Keys,
			}
		}
	}
	var entries []world.LoreEntry
	if dto.Entries != nil {
		entries = make([]world.LoreEntry, len(dto.Entries))
		for i, e := range dto.Entries {
			entries[i] = world.LoreEntry{
				Key:  e.Key,
				Name: e.Name,
				Text: e.Text,
				Mode: e.Mode,
				Keys: e.Keys,
			}
		}
	}
	return world.Lorebook{CharacterModes: modes, Entries: entries}
}

func loadObjectives(fsys fs.FS, worldKey string) ([]world.Objective, error) {
	var dtos []objectiveDTO
	ok, err := readOptionalJSON(fsys, path.Join("worlds", worldKey, "objectives.json"), &dtos)
	if err != nil || !ok {
		return nil, err
	}
	return objectivesFromDTOs(dtos), nil
}

func objectivesFromDTOs(dtos []objectiveDTO) []world.Objective {
	if dtos == nil {
		return nil
	}
	out := make([]world.Objective, len(dtos))
	for i, d := range dtos {
		out[i] = world.Objective{
			Key:       d.Key,
			Name:      d.Name,
			Direction: d.Direction,
			DoneWhen:  d.DoneWhen,
			DoneBy:    d.DoneBy,
			Place:     d.Place,
			Shows:     d.Shows,
			Needs:     d.Needs,
			Material:  d.Material,
		}
	}
	return out
}
