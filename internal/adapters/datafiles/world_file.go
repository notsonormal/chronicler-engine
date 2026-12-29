package datafiles

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type formatFile struct {
	FormatVersion int `json:"format_version"`
}

// WorldFileCodec encodes and decodes World file zips using the data/ layout.
type WorldFileCodec struct{}

// EncodeWorldFile writes a single World, its Characters, its World Personas, its images,
// and format.json into a zip in memory.
func (WorldFileCodec) EncodeWorldFile(wf catalogue.WorldFile) ([]byte, error) {
	key := string(wf.World.Key)
	if !world.IsValidWorldFolderName(key) {
		return nil, fmt.Errorf("%w: invalid world key %q for export", errtext.ErrInvalidInput, key)
	}
	version := wf.FormatVersion
	if version == 0 {
		version = catalogue.WorldFileFormatVersion
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := writeZipJSON(zw, "format.json", formatFile{FormatVersion: version}); err != nil {
		return nil, err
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
		return nil, err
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
		return nil, err
	}

	if err := writeZipJSON(zw, path.Join("worlds", key, "triggers.json"), encodeTriggerDTOs(w.Triggers)); err != nil {
		return nil, err
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "lorebook.json"), encodeLorebookDTO(w.Lorebook)); err != nil {
		return nil, err
	}
	if err := writeZipJSON(zw, path.Join("worlds", key, "objectives.json"), encodeObjectiveDTOs(w.Objectives)); err != nil {
		return nil, err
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
			return nil, err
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
			return nil, err
		}
	}

	imagePaths := make([]string, 0, len(wf.Images))
	for p := range wf.Images {
		imagePaths = append(imagePaths, p)
	}
	sort.Strings(imagePaths)
	for _, p := range imagePaths {
		if err := writeZipBytes(zw, p, wf.Images[p]); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DecodeWorldFile reads a zip World file into memory, enforces size, count, path, and
// format-version checks, and parses the World through LoadShipped without writing to disk.
func (WorldFileCodec) DecodeWorldFile(raw []byte) (catalogue.WorldFile, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return catalogue.WorldFile{}, invalidWorldFile("not a valid zip")
	}
	if len(zr.File) == 0 {
		return catalogue.WorldFile{}, invalidWorldFile("the zip is empty")
	}
	if len(zr.File) > catalogue.MaxWorldZipEntries {
		return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("the zip has too many files (maximum %d)", catalogue.MaxWorldZipEntries))
	}

	memFS := fstest.MapFS{}
	seen := make(map[string]bool, len(zr.File))
	totalUnpacked := 0

	for _, f := range zr.File {
		if f.Mode()&fs.ModeSymlink != 0 {
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("unsafe link entry %q in World file", f.Name))
		}
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/")
		cleanName, ok := safeZipEntryPath(f.Name, isDir)
		if !ok {
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("unsafe path %q in World file", f.Name))
		}
		if isDir {
			continue
		}
		if seen[cleanName] {
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("duplicate file %q in World file", cleanName))
		}
		seen[cleanName] = true

		entryMax := catalogue.MaxWorldJSONEntryBytes
		if strings.HasPrefix(cleanName, "images/") {
			entryMax = catalogue.MaxPortraitBytes
		}
		remaining := catalogue.MaxWorldUnpackedBytes - totalUnpacked
		if f.UncompressedSize64 > uint64(entryMax) {
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("file %q exceeds the %d MB entry limit", cleanName, entryMax/(1024*1024)))
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("unpacked World file exceeds the %d MB size limit", catalogue.MaxWorldUnpackedBytes/(1024*1024)))
		}

		limit := min(entryMax, remaining)
		rc, err := f.Open()
		if err != nil {
			return catalogue.WorldFile{}, invalidWorldFile("the zip is damaged")
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, int64(limit)+1))
		closeErr := rc.Close()
		if readErr != nil || closeErr != nil {
			return catalogue.WorldFile{}, invalidWorldFile("the zip is damaged")
		}
		if len(data) > limit {
			if len(data) > entryMax {
				return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("file %q exceeds the %d MB entry limit", cleanName, entryMax/(1024*1024)))
			}
			return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("unpacked World file exceeds the %d MB size limit", catalogue.MaxWorldUnpackedBytes/(1024*1024)))
		}
		totalUnpacked += len(data)
		memFS[cleanName] = &fstest.MapFile{Data: data}
	}

	fmtRaw, err := fs.ReadFile(memFS, "format.json")
	if err != nil {
		return catalogue.WorldFile{}, invalidWorldFile("missing format.json")
	}
	var fmtInfo formatFile
	if err := json.Unmarshal(fmtRaw, &fmtInfo); err != nil {
		return catalogue.WorldFile{}, invalidWorldFile("invalid format.json")
	}
	if fmtInfo.FormatVersion <= 0 {
		return catalogue.WorldFile{}, invalidWorldFile("invalid format version in format.json")
	}
	if fmtInfo.FormatVersion != catalogue.WorldFileFormatVersion {
		return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf(
			"unsupported World file format version %d (this engine supports version %d)",
			fmtInfo.FormatVersion, catalogue.WorldFileFormatVersion,
		))
	}

	worldKeys, err := subdirs(memFS, "worlds")
	if err != nil || len(worldKeys) == 0 {
		return catalogue.WorldFile{}, invalidWorldFile("missing worlds/ folder")
	}
	if len(worldKeys) != 1 {
		return catalogue.WorldFile{}, invalidWorldFile("the World file must contain exactly one World")
	}
	worldKey := worldKeys[0]
	if !world.IsValidWorldFolderName(worldKey) {
		return catalogue.WorldFile{}, invalidWorldFile(fmt.Sprintf("World key %q is not valid", worldKey))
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

	images := map[string][]byte{}
	for name, mf := range memFS {
		if strings.HasPrefix(name, "images/") {
			images[name] = mf.Data
		}
	}
	return catalogue.WorldFile{
		FormatVersion: fmtInfo.FormatVersion,
		World:         shipped.Worlds[0],
		Characters:    shipped.Characters,
		Personas:      shipped.Personas,
		Images:        images,
	}, nil
}

func validateWorldFileLayout(memFS fstest.MapFS, worldKey string) error {
	var m manifest
	if err := readJSON(memFS, path.Join("worlds", worldKey, "world.json"), &m); err != nil {
		return invalidWorldFile(fmt.Sprintf("missing or invalid worlds/%s/world.json", worldKey))
	}
	if m.MapFile != "" {
		mapRel := path.Clean(m.MapFile)
		if strings.Contains(mapRel, "/") || mapRel == "." || mapRel == ".." {
			return invalidWorldFile(fmt.Sprintf("unsafe map_file %q", m.MapFile))
		}
	}
	if m.CharactersDir != "" && m.CharactersDir != worldKey {
		return invalidWorldFile(fmt.Sprintf("characters_dir %q does not match World key %q", m.CharactersDir, worldKey))
	}
	for name := range memFS {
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
		case name == "settings.json" || strings.HasPrefix(name, "prompt_presets/"):
			return invalidWorldFile("a World file cannot include settings or prompt presets")
		}
	}
	return nil
}

func safeZipEntryPath(name string, isDir bool) (string, bool) {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\\') ||
		strings.ContainsRune(name, '\x00') || strings.Contains(name, "//") {
		return "", false
	}
	trimmed := name
	if isDir {
		trimmed = strings.TrimSuffix(trimmed, "/")
		if trimmed == "" {
			return "", false
		}
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", false
		}
	}
	if !fs.ValidPath(trimmed) {
		return "", false
	}
	return trimmed, true
}

func invalidWorldFile(msg string) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, msg)
}

func writeZipJSON(zw *zip.Writer, name string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return writeZipBytes(zw, name, buf.Bytes())
}

func writeZipBytes(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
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
			Direction: o.Direction,
			DoneWhen:  o.DoneWhen,
			DoneBy:    o.DoneBy,
			Needs:     needs,
			Material:  mat,
		}
	}
	return out
}

// StaticImageReader reads image files referenced as data/images/... from configured data folders in order.
type StaticImageReader struct {
	roots []string
}

// NewStaticImageReader constructs a StaticImageReader over ordered dataDirs (matching HTTP image serving).
func NewStaticImageReader(dataDirs []string) StaticImageReader {
	var roots []string
	for _, dir := range dataDirs {
		if dir != "" {
			roots = append(roots, filepath.Join(dir, "images"))
		}
	}
	return StaticImageReader{roots: roots}
}

// ErrUnsafeStaticImage reports a static image path or symlink that escapes its configured images root.
var ErrUnsafeStaticImage = errors.New("unsafe static image path")

// ResolveStaticImage resolves rel across ordered image roots without following symlinks
// outside a root. It returns found=false and a nil error when no root holds rel as a regular file.
func ResolveStaticImage(roots []string, rel string) (resolved string, found bool, err error) {
	if rel == "" || strings.Contains(rel, "..") || strings.ContainsRune(rel, '\\') ||
		strings.ContainsRune(rel, '\x00') || strings.HasPrefix(rel, "/") || strings.Contains(rel, "//") {
		return "", false, fmt.Errorf("%w: %s", ErrUnsafeStaticImage, rel)
	}
	for _, root := range roots {
		realRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", false, err
		}
		candidate := filepath.Join(root, filepath.FromSlash(rel))
		realFile, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", false, err
		}
		relToRoot, err := filepath.Rel(realRoot, realFile)
		if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
			return "", false, fmt.Errorf("%w: %s", ErrUnsafeStaticImage, rel)
		}
		info, err := os.Stat(realFile)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		return realFile, true, nil
	}
	return "", false, nil
}

// ReadStaticImage loads a file referenced by storedPath (e.g. "data/images/foo.png") without following
// symlinks outside any configured root.
func (r StaticImageReader) ReadStaticImage(storedPath string) ([]byte, bool, error) {
	rel, ok := strings.CutPrefix(strings.TrimPrefix(storedPath, "/"), "data/images/")
	if !ok {
		return nil, false, nil
	}
	resolved, found, err := ResolveStaticImage(r.roots, rel)
	if err != nil || !found {
		return nil, false, err
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}
