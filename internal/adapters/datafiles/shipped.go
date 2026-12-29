package datafiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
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
	Key       ident.ObjectiveKey `json:"key"`
	Direction string             `json:"direction"`
	DoneWhen  string             `json:"done_when"`
	DoneBy    ident.TriggerKey   `json:"done_by"`
	Place     string             `json:"place"`
	// Shows, Needs and Material are optional.
	Shows    []ident.RoomID       `json:"shows"`
	Needs    []ident.ObjectiveKey `json:"needs"`
	Material []ident.LoreKey      `json:"material"`
}

// LoadShipped reads the shipped data folder at the root of fsys into ports.Shipped,
// including optional triggers.json, lorebook.json, and objectives.json.
func LoadShipped(fsys fs.FS) (ports.Shipped, error) {
	var shipped ports.Shipped
	worldKeys, err := subdirs(fsys, "worlds")
	if err != nil {
		return ports.Shipped{}, err
	}
	for _, key := range worldKeys {
		w, chars, err := loadWorld(fsys, key)
		if err != nil {
			return ports.Shipped{}, err
		}
		if w.Triggers, err = loadTriggers(fsys, key); err != nil {
			return ports.Shipped{}, err
		}
		if w.Lorebook, err = loadLorebook(fsys, key); err != nil {
			return ports.Shipped{}, err
		}
		if w.Objectives, err = loadObjectives(fsys, key); err != nil {
			return ports.Shipped{}, err
		}
		shipped.Worlds = append(shipped.Worlds, w)
		shipped.Characters = append(shipped.Characters, chars...)
	}
	if shipped.Personas, err = loadPersonas(fsys, worldKeys); err != nil {
		return ports.Shipped{}, err
	}
	if shipped.Presets, err = loadPresets(fsys); err != nil {
		return ports.Shipped{}, err
	}
	if shipped.DefaultSettings, err = loadSettings(fsys); err != nil {
		return ports.Shipped{}, err
	}
	return shipped, nil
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
	return out, nil
}

func loadLorebook(fsys fs.FS, worldKey string) (world.Lorebook, error) {
	var dto lorebookDTO
	ok, err := readOptionalJSON(fsys, path.Join("worlds", worldKey, "lorebook.json"), &dto)
	if err != nil || !ok {
		return world.Lorebook{}, err
	}
	modes := make([]world.CharacterLoadRule, len(dto.CharacterModes))
	for i, m := range dto.CharacterModes {
		modes[i] = world.CharacterLoadRule{
			CharacterID: m.CharacterID,
			Mode:        m.Mode,
			Keys:        m.Keys,
		}
	}
	entries := make([]world.LoreEntry, len(dto.Entries))
	for i, e := range dto.Entries {
		entries[i] = world.LoreEntry{
			Key:  e.Key,
			Name: e.Name,
			Text: e.Text,
			Mode: e.Mode,
			Keys: e.Keys,
		}
	}
	return world.Lorebook{CharacterModes: modes, Entries: entries}, nil
}

func loadObjectives(fsys fs.FS, worldKey string) ([]world.Objective, error) {
	var dtos []objectiveDTO
	ok, err := readOptionalJSON(fsys, path.Join("worlds", worldKey, "objectives.json"), &dtos)
	if err != nil || !ok {
		return nil, err
	}
	out := make([]world.Objective, len(dtos))
	for i, d := range dtos {
		out[i] = world.Objective{
			Key:       d.Key,
			Direction: d.Direction,
			DoneWhen:  d.DoneWhen,
			DoneBy:    d.DoneBy,
			Place:     d.Place,
			Shows:     d.Shows,
			Needs:     d.Needs,
			Material:  d.Material,
		}
	}
	return out, nil
}
