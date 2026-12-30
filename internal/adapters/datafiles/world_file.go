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
	FormatVersion int    `json:"format_version"`
	FormatKind    string `json:"format_kind,omitempty"`
}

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

	imagePaths := make([]string, 0, len(wf.Images))
	for p := range wf.Images {
		imagePaths = append(imagePaths, p)
	}
	sort.Strings(imagePaths)
	for _, p := range imagePaths {
		if err := writeZipBytes(zw, p, wf.Images[p]); err != nil {
			return err
		}
	}
	return nil
}

func (WorldFileCodec) DecodeWorldFile(raw []byte) (catalogue.WorldFile, error) {
	memFS, err := readZipToMapFS(raw, catalogue.MaxWorldZipEntries, catalogue.MaxWorldUnpackedBytes, func(name string) int {
		if strings.HasPrefix(name, "images/") {
			return catalogue.MaxPortraitBytes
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

func readZipToMapFS(
	raw []byte,
	maxEntries int,
	maxUnpacked int,
	entryLimit func(string) int,
	fileLabel string,
) (fstest.MapFS, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, invalidWorldFile("not a valid zip")
	}
	if len(zr.File) == 0 {
		return nil, invalidWorldFile("the zip is empty")
	}
	if len(zr.File) > maxEntries {
		return nil, invalidWorldFile(fmt.Sprintf("the zip has too many files (maximum %d)", maxEntries))
	}

	entries, err := checkZipEntries(zr.File, maxUnpacked, entryLimit, fileLabel)
	if err != nil {
		return nil, err
	}
	memFS := fstest.MapFS{}
	for _, f := range entries {
		data, err := unpackZipEntry(f)
		if err != nil {
			return nil, invalidWorldFile("the zip is damaged")
		}
		memFS[f.Name] = &fstest.MapFile{Data: data}
	}
	return memFS, nil
}

// checkZipEntries runs before any entry is unpacked, so refusing a hostile zip costs no memory.
func checkZipEntries(files []*zip.File, maxUnpacked int, entryLimit func(string) int, fileLabel string) ([]*zip.File, error) {
	entries := make([]*zip.File, 0, len(files))
	seen := make(map[string]bool, len(files))
	var totalUnpacked uint64
	for _, f := range files {
		if f.Mode()&fs.ModeSymlink != 0 {
			return nil, invalidWorldFile(fmt.Sprintf("unsafe link entry %q in %s", f.Name, fileLabel))
		}
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/")
		if !isSafeZipEntryPath(f.Name, isDir) {
			return nil, invalidWorldFile(fmt.Sprintf("unsafe path %q in %s", f.Name, fileLabel))
		}
		if isDir {
			continue
		}
		if seen[f.Name] {
			return nil, invalidWorldFile(fmt.Sprintf("duplicate file %q in %s", f.Name, fileLabel))
		}
		seen[f.Name] = true

		entryMax := entryLimit(f.Name)
		if f.UncompressedSize64 > uint64(entryMax) {
			return nil, invalidWorldFile(fmt.Sprintf("file %q exceeds the %d MB entry limit", f.Name, entryMax/(1024*1024)))
		}
		totalUnpacked += f.UncompressedSize64
		if totalUnpacked > uint64(maxUnpacked) {
			return nil, invalidWorldFile(fmt.Sprintf("unpacked %s exceeds the %d MB size limit", fileLabel, maxUnpacked/(1024*1024)))
		}
		entries = append(entries, f)
	}
	return entries, nil
}

// unpackZipEntry needs no size limit of its own: archive/zip fails an entry that unpacks to more
// than its listed size.
func unpackZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(rc)
	return data, errors.Join(err, rc.Close())
}

func readFormatInfo(memFS fstest.MapFS) (formatFile, error) {
	fmtRaw, err := fs.ReadFile(memFS, "format.json")
	if err != nil {
		return formatFile{}, invalidWorldFile("missing format.json")
	}
	var fmtInfo formatFile
	if err := json.Unmarshal(fmtRaw, &fmtInfo); err != nil {
		return formatFile{}, invalidWorldFile("invalid format.json")
	}
	if fmtInfo.FormatVersion <= 0 {
		return formatFile{}, invalidWorldFile("invalid format version in format.json")
	}
	return fmtInfo, nil
}

func extractSingleWorldKey(memFS fstest.MapFS, fileLabel string) (string, error) {
	worldKeys, err := subdirs(memFS, "worlds")
	if err != nil || len(worldKeys) == 0 {
		return "", invalidWorldFile("missing worlds/ folder")
	}
	if len(worldKeys) != 1 {
		return "", invalidWorldFile(fmt.Sprintf("the %s must contain exactly one World", fileLabel))
	}
	worldKey := worldKeys[0]
	if !world.IsValidWorldFolderName(worldKey) {
		return "", invalidWorldFile(fmt.Sprintf("World key %q is not valid", worldKey))
	}
	return worldKey, nil
}

func collectZipImages(memFS fstest.MapFS) map[string][]byte {
	images := map[string][]byte{}
	for name, mf := range memFS {
		if strings.HasPrefix(name, "images/") {
			images[name] = mf.Data
		}
	}
	return images
}

func validateWorldManifest(memFS fstest.MapFS, worldKey string) error {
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
	return nil
}

func validateWorldFileLayout(memFS fstest.MapFS, worldKey string) error {
	if err := validateWorldManifest(memFS, worldKey); err != nil {
		return err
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
		case name == "game.json" || name == "presets.json":
			return invalidWorldFile("this file is not a World file")
		}
	}
	return nil
}

func isSafeZipEntryPath(name string, isDir bool) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\\') ||
		strings.ContainsRune(name, '\x00') || strings.Contains(name, "//") {
		return false
	}
	trimmed := name
	if isDir {
		trimmed = strings.TrimSuffix(trimmed, "/")
		if trimmed == "" {
			return false
		}
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return fs.ValidPath(trimmed)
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

type StaticImageReader struct {
	roots []string
}

func NewStaticImageReader(dataDirs []string) StaticImageReader {
	var roots []string
	for _, dir := range dataDirs {
		if dir != "" {
			roots = append(roots, filepath.Join(dir, "images"))
		}
	}
	return StaticImageReader{roots: roots}
}

var ErrUnsafeStaticImage = errors.New("unsafe static image path")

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
