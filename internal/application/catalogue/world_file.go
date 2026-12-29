package catalogue

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	// WorldFileFormatVersion is the format version written into format.json of an exported World file.
	WorldFileFormatVersion = 1
	// MaxWorldFileBytes caps the compressed size of an imported World file upload (100 MB).
	MaxWorldFileBytes = 100 * 1024 * 1024
	// MaxWorldUnpackedBytes caps the total uncompressed byte size read from an imported zip (128 MB).
	MaxWorldUnpackedBytes = 128 * 1024 * 1024
	// MaxWorldZipEntries caps the number of entries in an imported World file zip.
	MaxWorldZipEntries = 1000
	// MaxWorldJSONEntryBytes caps any single JSON file inside an imported World file (4 MB).
	MaxWorldJSONEntryBytes = 4 * 1024 * 1024

	worldImageZipPrefix  = "images/"
	worldImageDataPrefix = "data/images/"
)

// ErrWorldFileTooLarge indicates an imported World file exceeds MaxWorldFileBytes.
var ErrWorldFileTooLarge = errors.New("world file too large")

// WorldFile is the in-memory representation of a World file zip.
// Image keys are clean zip-relative paths under "images/".
type WorldFile struct {
	FormatVersion int
	World         world.World
	Characters    []world.Character
	Personas      []world.Persona
	Images        map[string][]byte
}

// WorldFileCodec serializes and parses World file zips in memory.
type WorldFileCodec interface {
	EncodeWorldFile(wf WorldFile) ([]byte, error)
	DecodeWorldFile(raw []byte) (WorldFile, error)
}

// StaticImageReader reads static image files from configured data/seed directories.
type StaticImageReader interface {
	ReadStaticImage(storedPath string) ([]byte, bool, error)
}

// WorldExportResult holds the zip payload and suggested download filename for an exported World.
type WorldExportResult struct {
	Filename string
	Data     []byte
}

// Export builds a self-contained World file zip reflecting what the player currently sees for key.
func (s *Worlds) Export(ctx context.Context, key ident.WorldKey) (WorldExportResult, error) {
	if s.codec == nil {
		return WorldExportResult{}, errors.New("world file codec is not configured")
	}
	if !world.IsValidWorldFolderName(string(key)) {
		return WorldExportResult{}, invalid(fmt.Sprintf("World key %q is not valid for export", key))
	}
	w, err := s.Get(ctx, key)
	if err != nil {
		return WorldExportResult{}, err
	}
	chars, err := s.store.Characters(ctx, key)
	if err != nil {
		return WorldExportResult{}, err
	}
	allPersonas, err := s.store.Personas(ctx)
	if err != nil {
		return WorldExportResult{}, err
	}
	var worldPersonas []world.Persona
	for _, p := range allPersonas {
		if p.BelongsToWorld(key) {
			worldPersonas = append(worldPersonas, p.Clone())
		}
	}

	w = w.Clone()
	w.Characters = nil
	charsCopy := make([]world.Character, len(chars))
	for i, c := range chars {
		charsCopy[i] = c.Clone()
	}

	images := map[string][]byte{}
	bundleRef := func(ref string) (string, error) {
		return s.bundleExportImageRef(ctx, key, ref, images)
	}
	if w.DefaultRoomImage, err = bundleRef(w.DefaultRoomImage); err != nil {
		return WorldExportResult{}, err
	}
	if w.Description, err = world.RewriteMarkdownImages(w.Description, bundleRef); err != nil {
		return WorldExportResult{}, err
	}
	for ri := range w.Map.Regions {
		for rmi := range w.Map.Regions[ri].Rooms {
			rm := &w.Map.Regions[ri].Rooms[rmi]
			if rm.ImagePath, err = bundleRef(rm.ImagePath); err != nil {
				return WorldExportResult{}, err
			}
		}
	}
	for si := range w.Scenarios {
		if w.Scenarios[si].Text, err = world.RewriteMarkdownImages(w.Scenarios[si].Text, bundleRef); err != nil {
			return WorldExportResult{}, err
		}
	}
	for ci := range charsCopy {
		if err := rewriteCardImages(&charsCopy[ci].CardSheet, bundleRef); err != nil {
			return WorldExportResult{}, err
		}
	}
	for pi := range worldPersonas {
		if err := rewriteCardImages(&worldPersonas[pi].CardSheet, bundleRef); err != nil {
			return WorldExportResult{}, err
		}
	}

	raw, err := s.codec.EncodeWorldFile(WorldFile{
		FormatVersion: WorldFileFormatVersion,
		World:         w,
		Characters:    charsCopy,
		Personas:      worldPersonas,
		Images:        images,
	})
	if err != nil {
		return WorldExportResult{}, err
	}
	return WorldExportResult{
		Filename: string(key) + ".zip",
		Data:     raw,
	}, nil
}

func (s *Worlds) bundleExportImageRef(ctx context.Context, worldKey ident.WorldKey, ref string, out map[string][]byte) (string, error) {
	if ref == "" {
		return "", nil
	}
	if hash, ok := strings.CutPrefix(ref, world.UploadedImagePrefix); ok {
		img, err := s.store.Image(ctx, hash)
		if err != nil {
			return "", err
		}
		ext := extForImageMIME(img.MIMEType)
		zipPath := path.Join("images", string(worldKey), hash+ext)
		out[zipPath] = img.Data
		return "data/" + zipPath, nil
	}
	if rel, ok := stripDataImagesRef(ref); ok {
		if s.staticImages != nil {
			data, found, err := s.staticImages.ReadStaticImage(worldImageDataPrefix + rel)
			if err != nil {
				return "", err
			}
			if !found {
				return "", fmt.Errorf("%w: static image %q", errtext.ErrNotFound, worldImageDataPrefix+rel)
			}
			out[worldImageZipPrefix+rel] = data
		}
		return worldImageDataPrefix + rel, nil
	}
	if strings.HasPrefix(ref, worldImageDataPrefix) || strings.HasPrefix(ref, "/"+worldImageDataPrefix) {
		return "", invalid(fmt.Sprintf("Unsafe image path %q", ref))
	}
	return ref, nil
}

// Import validates a World file zip in memory and commits the World, its Characters, its World
// Personas, and its images atomically. When the World key is already in use or reserved, Import
// stores a copy with a new key and a clear copy name.
func (s *Worlds) Import(ctx context.Context, raw []byte) (world.World, error) {
	if s.codec == nil {
		return world.World{}, errors.New("world file codec is not configured")
	}
	if len(raw) == 0 {
		return world.World{}, invalid("Choose a World file (.zip) to import")
	}
	if len(raw) > MaxWorldFileBytes {
		return world.World{}, fmt.Errorf("%w: The World file is larger than %d MB", ErrWorldFileTooLarge, MaxWorldFileBytes/(1024*1024))
	}
	wf, err := s.codec.DecodeWorldFile(raw)
	if err != nil {
		return world.World{}, err
	}
	prepared, err := validateAndPrepareImport(wf)
	if err != nil {
		return world.World{}, err
	}

	existingWorlds, err := s.store.Worlds(ctx)
	if err != nil {
		return world.World{}, err
	}
	existingPersonas, err := s.store.Personas(ctx)
	if err != nil {
		return world.World{}, err
	}

	worldTaken := make(map[string]bool, len(existingWorlds))
	worldNames := make(map[string]bool, len(existingWorlds))
	for _, w := range existingWorlds {
		worldTaken[string(w.Key)] = true
		if norm := strings.ToLower(strings.TrimSpace(w.Name)); norm != "" {
			worldNames[norm] = true
		}
	}
	personaTaken := make(map[string]bool, len(existingPersonas))
	for _, p := range existingPersonas {
		personaTaken[string(p.Key)] = true
	}

	worldReserved := map[string]bool{}
	personaReserved := map[string]bool{}

	for {
		newKeyStr, err := ChooseCopyKey(string(prepared.World.Key), KeepBaseIfFree, func(cand string) (bool, error) {
			return worldTaken[cand] || worldReserved[cand], nil
		})
		if err != nil {
			return world.World{}, err
		}
		w := prepared.World.Clone()
		w.Key = ident.WorldKey(newKeyStr)
		if w.Key != prepared.World.Key {
			w.Name = chooseCopyWorldName(prepared.World.Name, worldNames)
		}

		chars := make([]world.Character, len(prepared.Characters))
		for i, c := range prepared.Characters {
			cp := c.Clone()
			cp.WorldKey = w.Key
			chars[i] = cp
		}

		personas := make([]world.Persona, len(prepared.Personas))
		batchPersonaUsed := make(map[string]bool, len(prepared.Personas))
		for i, p := range prepared.Personas {
			cp := p.Clone()
			cp.WorldKey = w.Key
			pk, err := ChooseCopyKey(string(p.Key), KeepBaseIfFree, func(cand string) (bool, error) {
				return personaTaken[cand] || personaReserved[cand] || batchPersonaUsed[cand], nil
			})
			if err != nil {
				return world.World{}, err
			}
			cp.Key = ident.PersonaKey(pk)
			batchPersonaUsed[pk] = true
			personas[i] = cp
		}

		imp := ports.WorldImport{
			World:      w,
			Characters: chars,
			Personas:   personas,
			Images:     prepared.Images,
		}
		err = s.store.ImportWorld(ctx, imp)
		if err == nil {
			return w, nil
		}
		var col *ports.ImportCollisionError
		if !errors.As(err, &col) {
			return world.World{}, err
		}
		// Only mark the exact key that collided so a reserved Persona key never renames a free World key or vice versa.
		if col.Record == failure.RecordWorld {
			if errors.Is(col.Err, errtext.ErrDuplicateName) {
				worldTaken[col.Key] = true
			} else {
				worldReserved[col.Key] = true
			}
			continue
		}
		if col.Record == failure.RecordPersona {
			if errors.Is(col.Err, errtext.ErrDuplicateName) {
				personaTaken[col.Key] = true
			} else {
				personaReserved[col.Key] = true
			}
			continue
		}
		return world.World{}, err
	}
}

func validateAndPrepareImport(wf WorldFile) (ports.WorldImport, error) {
	if wf.FormatVersion != WorldFileFormatVersion {
		return ports.WorldImport{}, invalid(fmt.Sprintf("Unsupported World file format version %d (this engine supports version %d)", wf.FormatVersion, WorldFileFormatVersion))
	}
	w := wf.World.Clone()
	w.Characters = nil
	if !world.IsValidWorldFolderName(string(w.Key)) {
		return ports.WorldImport{}, invalid(fmt.Sprintf("World key %q is not valid", w.Key))
	}
	if strings.TrimSpace(w.Name) == "" {
		return ports.WorldImport{}, invalid("World name cannot be empty")
	}
	if _, err := story.ParseNarratorMode(string(w.NarratorMode)); err != nil {
		return ports.WorldImport{}, invalid(err.Error())
	}
	if _, err := story.ParsePerspective(string(w.Perspective)); err != nil {
		return ports.WorldImport{}, invalid(err.Error())
	}
	if _, err := story.ParseTense(string(w.Tense)); err != nil {
		return ports.WorldImport{}, invalid(err.Error())
	}
	for _, tr := range w.Triggers {
		if err := world.ValidateTriggerFields(tr); err != nil {
			return ports.WorldImport{}, invalid(fmt.Sprintf("Trigger %q: %s", tr.Key, err.Error()))
		}
	}

	// Validate every image entry in the World file first using the portrait upload checks.
	decodedImages := make(map[string]world.Image, len(wf.Images))
	zipPaths := make([]string, 0, len(wf.Images))
	for zp := range wf.Images {
		zipPaths = append(zipPaths, zp)
	}
	sort.Strings(zipPaths)
	for _, zp := range zipPaths {
		img, err := checkPortraitBytes(wf.Images[zp], zp)
		if err != nil {
			return ports.WorldImport{}, err
		}
		decodedImages[zp] = img
	}

	usedByHash := map[string]world.Image{}
	resolveRef := func(ref string) (string, error) {
		if ref == "" {
			return "", nil
		}
		if hasUnsafePathChars(ref) {
			return "", invalid(fmt.Sprintf("Unsafe image path %q in World file", ref))
		}
		if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
			return ref, nil
		}
		zipPath, ok := resolveZipImagePath(ref)
		if !ok {
			return "", invalid(fmt.Sprintf("Unsupported image path %q in World file", ref))
		}
		img, exists := decodedImages[zipPath]
		if !exists {
			return "", invalid(fmt.Sprintf("The World file is missing image %q", zipPath))
		}
		usedByHash[img.Hash] = img
		return PathFor(img.Hash), nil
	}

	var err error
	if w.DefaultRoomImage, err = resolveRef(w.DefaultRoomImage); err != nil {
		return ports.WorldImport{}, err
	}
	if w.Description, err = world.RewriteMarkdownImages(w.Description, resolveRef); err != nil {
		return ports.WorldImport{}, err
	}
	for ri := range w.Map.Regions {
		for rmi := range w.Map.Regions[ri].Rooms {
			rm := &w.Map.Regions[ri].Rooms[rmi]
			if rm.ImagePath, err = resolveRef(rm.ImagePath); err != nil {
				return ports.WorldImport{}, err
			}
		}
	}
	for si := range w.Scenarios {
		if w.Scenarios[si].Text, err = world.RewriteMarkdownImages(w.Scenarios[si].Text, resolveRef); err != nil {
			return ports.WorldImport{}, err
		}
	}

	chars := make([]world.Character, 0, len(wf.Characters))
	seenCharIDs := make(map[string]bool, len(wf.Characters))
	seenCharNames := make(map[string]bool, len(wf.Characters))
	for _, c := range wf.Characters {
		sheet, err := prepareImportedCard("Character", string(c.ID), c.CardSheet, seenCharIDs, seenCharNames, resolveRef)
		if err != nil {
			return ports.WorldImport{}, err
		}
		chars = append(chars, world.Character{WorldKey: w.Key, ID: c.ID, CardSheet: sheet})
	}

	personas := make([]world.Persona, 0, len(wf.Personas))
	seenPersonaKeys := make(map[string]bool, len(wf.Personas))
	seenPersonaNames := make(map[string]bool, len(wf.Personas))
	for _, p := range wf.Personas {
		sheet, err := prepareImportedCard("Persona", string(p.Key), p.CardSheet, seenPersonaKeys, seenPersonaNames, resolveRef)
		if err != nil {
			return ports.WorldImport{}, err
		}
		personas = append(personas, world.Persona{Key: p.Key, WorldKey: w.Key, CardSheet: sheet})
	}

	usedHashes := make([]string, 0, len(usedByHash))
	for h := range usedByHash {
		usedHashes = append(usedHashes, h)
	}
	sort.Strings(usedHashes)
	usedImages := make([]world.Image, 0, len(usedHashes))
	for _, h := range usedHashes {
		usedImages = append(usedImages, usedByHash[h])
	}

	return ports.WorldImport{
		World:      w,
		Characters: chars,
		Personas:   personas,
		Images:     usedImages,
	}, nil
}

func prepareImportedCard(
	kindLabel, key string,
	sheet world.CardSheet,
	seenKeys, seenNames map[string]bool,
	resolveRef func(string) (string, error),
) (world.CardSheet, error) {
	if _, err := world.ValidateCardKey(key, kindLabel); err != nil {
		return world.CardSheet{}, invalid(err.Error())
	}
	if seenKeys[key] {
		return world.CardSheet{}, invalid(fmt.Sprintf("Duplicate %s key %q in World file", kindLabel, key))
	}
	seenKeys[key] = true
	name, err := world.ValidateCardName(sheet.Name)
	if err != nil {
		return world.CardSheet{}, invalid(fmt.Sprintf("%s %q: %s", kindLabel, key, err.Error()))
	}
	lowerName := strings.ToLower(name)
	if seenNames[lowerName] {
		return world.CardSheet{}, invalid(fmt.Sprintf("Duplicate %s name %q in World file", kindLabel, name))
	}
	seenNames[lowerName] = true
	cp := sheet.Clone()
	cp.Name = name
	if err := rewriteCardImages(&cp, resolveRef); err != nil {
		return world.CardSheet{}, err
	}
	return cp, nil
}

func rewriteCardImages(sheet *world.CardSheet, rewrite func(string) (string, error)) error {
	var err error
	if sheet.ProfileImage, err = rewrite(sheet.ProfileImage); err != nil {
		return err
	}
	if sheet.HeadshotImage, err = rewrite(sheet.HeadshotImage); err != nil {
		return err
	}
	return nil
}

func chooseCopyWorldName(base string, existingNames map[string]bool) string {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		trimmed = "Imported World"
	}
	cand := trimmed + " (Copy)"
	if !existingNames[strings.ToLower(cand)] {
		return cand
	}
	for n := 2; ; n++ {
		cand = trimmed + " (Copy " + strconv.Itoa(n) + ")"
		if !existingNames[strings.ToLower(cand)] {
			return cand
		}
	}
}

func hasUnsafePathChars(p string) bool {
	if strings.ContainsRune(p, '\x00') || strings.ContainsRune(p, '\\') {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func stripDataImagesRef(ref string) (string, bool) {
	if rel, ok := strings.CutPrefix(ref, worldImageDataPrefix); ok {
		return cleanImageRel(rel)
	}
	if rel, ok := strings.CutPrefix(ref, "/"+worldImageDataPrefix); ok {
		return cleanImageRel(rel)
	}
	return "", false
}

func resolveZipImagePath(ref string) (string, bool) {
	if rel, ok := stripDataImagesRef(ref); ok {
		return worldImageZipPrefix + rel, true
	}
	if rel, ok := strings.CutPrefix(ref, worldImageZipPrefix); ok {
		if cleaned, ok := cleanImageRel(rel); ok {
			return worldImageZipPrefix + cleaned, true
		}
	}
	return "", false
}

func cleanImageRel(rel string) (string, bool) {
	if rel == "" || hasUnsafePathChars(rel) {
		return "", false
	}
	cleaned := path.Clean(rel)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	return cleaned, true
}

func extForImageMIME(mimeType string) string {
	switch mimeType {
	case world.ImagePNG:
		return ".png"
	case world.ImageJPEG:
		return ".jpg"
	case world.ImageWebP:
		return ".webp"
	default:
		return ".bin"
	}
}
