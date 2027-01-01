package datafiles

import (
	"archive/zip"
	"bytes"
	"fmt"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldFileCodec struct{}

func (WorldFileCodec) EncodeWorldFile(wf catalogue.WorldFile) ([]byte, error) {
	version := wf.FormatVersion
	if version == 0 {
		version = catalogue.WorldFileFormatVersion
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := writeZipJSON(zw, "format.json", formatFile{FormatVersion: version}); err != nil {
		return nil, err
	}
	if err := encodeWorldZipEntries(zw, wf); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeWorldZipEntries(zw *zip.Writer, wf catalogue.WorldFile) error {
	key := string(wf.World.Key)
	if !world.IsValidWorldFolderName(key) {
		return fmt.Errorf("%w: invalid world key %q for export", errtext.ErrInvalidInput, key)
	}

	w := wf.World.Clone()
	w.Characters = nil
	if w.Scenarios == nil {
		w.Scenarios = []world.Scenario{}
	}
	for i := range w.Scenarios {
		if w.Scenarios[i].Characters == nil {
			w.Scenarios[i].Characters = []ident.CharacterID{}
		}
	}
	m := manifest{
		World:         w,
		MapFile:       "map.json",
		CharactersDir: key,
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "world.json"), m); err != nil {
		return err
	}

	worldMap := w.Map.Clone()
	if worldMap.Regions == nil {
		worldMap.Regions = []world.Region{}
	}
	for i := range worldMap.Regions {
		if worldMap.Regions[i].Rooms == nil {
			worldMap.Regions[i].Rooms = []world.Room{}
		}
		for j := range worldMap.Regions[i].Rooms {
			if worldMap.Regions[i].Rooms[j].Exits == nil {
				worldMap.Regions[i].Rooms[j].Exits = map[string]ident.RoomID{}
			}
		}
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "map.json"), mapFile{Overworld: worldMap}); err != nil {
		return err
	}

	if err := writeZipJSON(zw, path.Join("worlds", key, "triggers.json"), encodeTriggerDTOs(w.Triggers)); err != nil {
		return err
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "lorebook.json"), encodeLorebookDTO(w.Lorebook)); err != nil {
		return err
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "objectives.json"), encodeObjectiveDTOs(w.Objectives)); err != nil {
		return err
	}

	chars := make([]world.Character, len(wf.Characters))
	for i, c := range wf.Characters {
		chars[i] = c.Clone()
		if chars[i].Inventory == nil {
			chars[i].Inventory = []string{}
		}
	}
	sort.Slice(chars, func(i, j int) bool { return chars[i].ID < chars[j].ID })
	for _, c := range chars {
		if err := writeZipJSON(zw, path.Join("characters", key, string(c.ID)+".json"), c); err != nil {
			return err
		}
	}

	personas := make([]world.Persona, len(wf.Personas))
	for i, p := range wf.Personas {
		personas[i] = p.Clone()
		if personas[i].Inventory == nil {
			personas[i].Inventory = []string{}
		}
	}
	sort.Slice(personas, func(i, j int) bool { return personas[i].Key < personas[j].Key })
	for _, p := range personas {
		if err := writeZipJSON(zw, path.Join("personas", key, string(p.Key)+".json"), p.CardSheet); err != nil {
			return err
		}
	}

	for _, p := range slices.Sorted(maps.Keys(wf.Images)) {
		if err := writeZipBytes(zw, p, wf.Images[p]); err != nil {
			return err
		}
	}
	return nil
}

func (WorldFileCodec) DecodeWorldFile(raw []byte) (catalogue.WorldFile, error) {
	memFS, err := readZipToMapFS(raw, catalogue.MaxWorldZipEntries, catalogue.MaxWorldUnpackedBytes, func(name string) int {
		if strings.HasPrefix(name, "images/") {
			return catalogue.MaxImageBytes
		}
		return catalogue.MaxWorldJSONEntryBytes
	}, "World file")
	if err != nil {
		return catalogue.WorldFile{}, err
	}

	fmtInfo, err := readFormatInfo(memFS)
	if err != nil {
		return catalogue.WorldFile{}, err
	}
	if fmtInfo.FormatKind != "" && fmtInfo.FormatKind != "world" {
		return catalogue.WorldFile{}, invalidWorldFile("this file is not a World file")
	}
	if fmtInfo.FormatVersion != catalogue.WorldFileFormatVersion {
		return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf(
			"unsupported World file format version %d (this engine supports version %d)",
			fmtInfo.FormatVersion, catalogue.WorldFileFormatVersion,
		))
	}

	worldKey, err := extractSingleWorldKey(memFS, "World file")
	if err != nil {
		return catalogue.WorldFile{}, err
	}
	if err := validateWorldFileLayout(memFS, worldKey); err != nil {
		return catalogue.WorldFile{}, err
	}

	shipped, err := LoadShipped(memFS)
	if err != nil {
		return catalogue.WorldFile{}, invalidWorldFile(err.Error())
	}
	if len(shipped.Worlds) != 1 {
		return catalogue.WorldFile{}, invalidWorldFile("the World file must contain exactly one World")
	}

	return catalogue.WorldFile{
		FormatVersion: fmtInfo.FormatVersion,
		World:         shipped.Worlds[0],
		Characters:    shipped.Characters,
		Personas:      shipped.Personas,
		Images:        collectZipImages(memFS),
	}, nil
}

func validateWorldFileLayout(memFS fstest.MapFS, worldKey string) error {
	if err := validateWorldManifest(memFS, worldKey); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(memFS)) {
		switch {
		case name == "format.json":
		case strings.HasPrefix(name, "worlds/"+worldKey+"/"):
		case strings.HasPrefix(name, "characters/"+worldKey+"/"):
		case strings.HasPrefix(name, "personas/"+worldKey+"/"):
		case strings.HasPrefix(name, "images/"):
		case strings.HasPrefix(name, "personas/"):
			return invalidWorldFile("a World file cannot include Free Personas or Personas of another World")
		case strings.HasPrefix(name, "characters/"):
			return invalidWorldFile("a World file cannot include Characters of another World")
		case name == "settings.json" || name == "connections.json" || strings.HasPrefix(name, "prompt_presets/"):
			return invalidWorldFile("a World file cannot include settings, connections or prompt presets")
		case name == "game.json" || name == "presets.json":
			return invalidWorldFile("this file is not a World file")
		default:
			return invalidWorldFile(fmt.Sprintf("unexpected entry %q in World file", name))
		}
	}
	return nil
}

func encodeTriggerDTOs(in []world.Trigger) []triggerDTO {
	out := make([]triggerDTO, len(in))
	for i, t := range in {
		chars := t.Loads.Characters
		if chars == nil {
			chars = []ident.CharacterID{}
		}
		lore := t.Loads.Lore
		if lore == nil {
			lore = []ident.LoreKey{}
		}
		dto := triggerDTO{
			Key:         t.Key,
			Name:        t.Name,
			CharacterID: t.CharacterID,
			Repeat:      t.Repeat,
			RoomID:      t.RoomID,
			RegionID:    t.RegionID,
			Loads: triggerLoadsDTO{
				Characters: chars,
				Lore:       lore,
			},
			Objective: t.Objective,
			After:     t.After,
			Nudge:     t.Nudge,
			Every:     t.Every,
		}
		if t.Requirement != nil {
			dto.Requirement = &triggerReqDTO{
				Operator:  t.Requirement.Operator,
				Threshold: t.Requirement.Threshold,
			}
		}
		if t.Narration != nil {
			dto.Narration = &triggerNarrationDTO{
				Name:            t.Narration.Name,
				NarrationPrompt: t.Narration.Direction,
			}
		}
		out[i] = dto
	}
	return out
}

func encodeLorebookDTO(l world.Lorebook) lorebookDTO {
	modes := make([]charLoadRuleDTO, len(l.CharacterModes))
	for i, m := range l.CharacterModes {
		keys := m.Keys
		if keys == nil {
			keys = []string{}
		}
		modes[i] = charLoadRuleDTO{
			CharacterID: m.CharacterID,
			Mode:        m.Mode,
			Keys:        keys,
		}
	}
	entries := make([]loreEntryDTO, len(l.Entries))
	for i, e := range l.Entries {
		keys := e.Keys
		if keys == nil {
			keys = []string{}
		}
		entries[i] = loreEntryDTO{
			Key:  e.Key,
			Name: e.Name,
			Text: e.Text,
			Mode: e.Mode,
			Keys: keys,
		}
	}
	return lorebookDTO{CharacterModes: modes, Entries: entries}
}

func encodeObjectiveDTOs(in []world.Objective) []objectiveDTO {
	out := make([]objectiveDTO, len(in))
	for i, o := range in {
		needs := o.Needs
		if needs == nil {
			needs = []ident.ObjectiveKey{}
		}
		mat := o.Material
		if mat == nil {
			mat = []ident.LoreKey{}
		}
		out[i] = objectiveDTO{
			Key:       o.Key,
			Name:      o.Name,
			Direction: o.Direction,
			DoneWhen:  o.DoneWhen,
			DoneBy:    o.DoneBy,
			Place:     o.Place,
			Shows:     o.Shows,
			Needs:     needs,
			Material:  mat,
		}
	}
	return out
}
