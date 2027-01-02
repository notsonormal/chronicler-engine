package catalogue

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

const (
	WorldFileFormatVersion = 1
	MaxWorldFileBytes      = 100 * 1024 * 1024
	MaxWorldUnpackedBytes  = 128 * 1024 * 1024
	MaxWorldZipEntries     = 1000
	MaxWorldJSONEntryBytes = 4 * 1024 * 1024

	worldImageZipPrefix  = "images/"
	worldImageDataPrefix = "data/images/"
)

var ErrWorldFileTooLarge = errors.New("world file too large")

// Image keys are clean zip-relative paths under "images/".
type WorldFile struct {
	FormatVersion int
	World         world.World
	Characters    []world.Character
	Personas      []world.Persona
	Images        map[string][]byte
}

type WorldFileCodec interface {
	EncodeWorldFile(wf WorldFile) ([]byte, error)
	DecodeWorldFile(raw []byte) (WorldFile, error)
}

type StaticImageReader interface {
	ReadStaticImage(storedPath string) ([]byte, bool, error)
}

type ImageLoader func(context.Context, string) (world.Image, error)

type WorldExportResult struct {
	Filename string
	Data     []byte
}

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
	wf, err := BundleWorldForExport(ctx, s.store, s.staticImages, w)
	if err != nil {
		return WorldExportResult{}, err
	}
	raw, err := s.codec.EncodeWorldFile(wf)
	if err != nil {
		return WorldExportResult{}, err
	}
	return WorldExportResult{
		Filename: string(key) + ".zip",
		Data:     raw,
	}, nil
}

func BundleWorldForExport(ctx context.Context, store ports.Store, staticImages StaticImageReader, w world.World) (WorldFile, error) {
	key := w.Key
	if !world.IsValidWorldFolderName(string(key)) {
		return WorldFile{}, invalid(fmt.Sprintf("World key %q is not valid for export", key))
	}
	chars, err := store.Characters(ctx, key)
	if err != nil {
		return WorldFile{}, err
	}
	allPersonas, err := store.Personas(ctx)
	if err != nil {
		return WorldFile{}, err
	}
	var worldPersonas []world.Persona
	for _, p := range allPersonas {
		if p.BelongsToWorld(key) {
			worldPersonas = append(worldPersonas, p.Clone())
		}
	}
	return BundleWorldSnapshot(ctx, store.Image, staticImages, w, chars, worldPersonas)
}

func BundleWorldSnapshot(
	ctx context.Context,
	loadImage ImageLoader,
	staticImages StaticImageReader,
	w world.World,
	chars []world.Character,
	worldPersonas []world.Persona,
) (WorldFile, error) {
	key := w.Key
	if !world.IsValidWorldFolderName(string(key)) {
		return WorldFile{}, invalid(fmt.Sprintf("World key %q is not valid for export", key))
	}
	w = w.Clone()
	w.Characters = nil
	charsCopy := make([]world.Character, len(chars))
	for i, c := range chars {
		charsCopy[i] = c.Clone()
	}
	personasCopy := make([]world.Persona, len(worldPersonas))
	for i, p := range worldPersonas {
		personasCopy[i] = p.Clone()
	}

	images := map[string][]byte{}
	bundleRef := func(ref string) (string, error) {
		return BundleExportImageRef(ctx, loadImage, staticImages, key, ref, images)
	}
	var err error
	if w.DefaultRoomImage, err = bundleRef(w.DefaultRoomImage); err != nil {
		return WorldFile{}, err
	}
	if w.Description, err = world.RewriteMarkdownImages(w.Description, bundleRef); err != nil {
		return WorldFile{}, err
	}
	for ri := range w.Map.Regions {
		for rmi := range w.Map.Regions[ri].Rooms {
			rm := &w.Map.Regions[ri].Rooms[rmi]
			if rm.ImagePath, err = bundleRef(rm.ImagePath); err != nil {
				return WorldFile{}, err
			}
		}
	}
	for si := range w.Scenarios {
		if w.Scenarios[si].Text, err = world.RewriteMarkdownImages(w.Scenarios[si].Text, bundleRef); err != nil {
			return WorldFile{}, err
		}
	}
	for ci := range charsCopy {
		if err := RewriteCardImages(&charsCopy[ci].CardSheet, bundleRef); err != nil {
			return WorldFile{}, err
		}
	}
	for pi := range personasCopy {
		if err := RewriteCardImages(&personasCopy[pi].CardSheet, bundleRef); err != nil {
			return WorldFile{}, err
		}
	}

	return WorldFile{
		FormatVersion: WorldFileFormatVersion,
		World:         w,
		Characters:    charsCopy,
		Personas:      personasCopy,
		Images:        images,
	}, nil
}

func BundleExportImageRef(ctx context.Context, loadImage ImageLoader, staticImages StaticImageReader, worldKey ident.WorldKey, ref string, out map[string][]byte) (string, error) {
	if ref == "" {
		return "", nil
	}
	if hash, ok := strings.CutPrefix(ref, world.UploadedImagePrefix); ok {
		if loadImage == nil {
			return "", fmt.Errorf("%w: image %q", errtext.ErrNotFound, hash)
		}
		img, err := loadImage(ctx, hash)
		if err != nil {
			return "", err
		}
		ext := extForImageMIME(img.MIMEType)
		zipPath := path.Join("images", string(worldKey), hash+ext)
		out[zipPath] = img.Data
		return "data/" + zipPath, nil
	}
	if rel, ok := stripDataImagesRef(ref); ok {
		if staticImages != nil {
			data, found, err := staticImages.ReadStaticImage(worldImageDataPrefix + rel)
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
	prepared, _, err := PrepareWorldImport(ctx, wf, "World file")
	if err != nil {
		return world.World{}, err
	}
	if faults := worldcheck.Faults(prepared.World); len(faults) > 0 {
		return world.World{}, invalid(faults[0].Text)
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
		batchPersonaUsed := make(map[string]bool, len(prepared.Personas))
		imp, _, err := ResolveWorldCopy(
			prepared,
			func(cand string) bool { return worldTaken[cand] || worldReserved[cand] },
			worldNames,
			func(cand string) bool { return personaTaken[cand] || personaReserved[cand] },
			batchPersonaUsed,
		)
		if err != nil {
			return world.World{}, err
		}
		err = s.store.ImportWorld(ctx, imp)
		if err == nil {
			return imp.World, nil
		}
		var col *ports.ImportCollisionError
		if !errors.As(err, &col) {
			return world.World{}, err
		}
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

func PrepareWorldImport(ctx context.Context, wf WorldFile, fileLabel string) (ports.WorldImport, *ImageImportResolver, error) {
	if wf.FormatVersion != WorldFileFormatVersion {
		return ports.WorldImport{}, nil, invalid(fmt.Sprintf("Unsupported World file format version %d (this engine supports version %d)", wf.FormatVersion, WorldFileFormatVersion))
	}
	w := wf.World.Clone()
	w.Characters = nil
	if !world.IsValidWorldFolderName(string(w.Key)) {
		return ports.WorldImport{}, nil, invalid(fmt.Sprintf("World key %q is not valid", w.Key))
	}
	if strings.TrimSpace(w.Name) == "" {
		return ports.WorldImport{}, nil, invalid("World name cannot be empty")
	}
	if _, err := story.ParseNarratorMode(string(w.NarratorMode)); err != nil {
		return ports.WorldImport{}, nil, invalid(err.Error())
	}
	if _, err := story.ParsePerspective(string(w.Perspective)); err != nil {
		return ports.WorldImport{}, nil, invalid(err.Error())
	}
	if _, err := story.ParseTense(string(w.Tense)); err != nil {
		return ports.WorldImport{}, nil, invalid(err.Error())
	}
	for _, tr := range w.Triggers {
		if err := world.ValidateTriggerFields(tr); err != nil {
			return ports.WorldImport{}, nil, invalid(fmt.Sprintf("Event or Nudge %q: %s", tr.Key, err.Error()))
		}
	}

	resolver := NewImageImportResolver(ctx, wf.Images, fileLabel)
	resolveRef := resolver.Resolve

	var err error
	if w.DefaultRoomImage, err = resolveRef(w.DefaultRoomImage); err != nil {
		return ports.WorldImport{}, nil, err
	}
	if w.Description, err = world.RewriteMarkdownImages(w.Description, resolveRef); err != nil {
		return ports.WorldImport{}, nil, err
	}
	for ri := range w.Map.Regions {
		for rmi := range w.Map.Regions[ri].Rooms {
			rm := &w.Map.Regions[ri].Rooms[rmi]
			if rm.ImagePath, err = resolveRef(rm.ImagePath); err != nil {
				return ports.WorldImport{}, nil, err
			}
		}
	}
	for si := range w.Scenarios {
		if w.Scenarios[si].Text, err = world.RewriteMarkdownImages(w.Scenarios[si].Text, resolveRef); err != nil {
			return ports.WorldImport{}, nil, err
		}
	}

	chars := make([]world.Character, 0, len(wf.Characters))
	seenCharIDs := make(map[string]bool, len(wf.Characters))
	seenCharNames := make(map[string]bool, len(wf.Characters))
	for _, c := range wf.Characters {
		sheet, err := PrepareImportedCard("Character", string(c.ID), c.CardSheet, seenCharIDs, seenCharNames, resolveRef)
		if err != nil {
			return ports.WorldImport{}, nil, err
		}
		chars = append(chars, world.Character{WorldKey: w.Key, ID: c.ID, CardSheet: sheet})
	}

	personas := make([]world.Persona, 0, len(wf.Personas))
	seenPersonaKeys := make(map[string]bool, len(wf.Personas))
	seenPersonaNames := make(map[string]bool, len(wf.Personas))
	for _, p := range wf.Personas {
		sheet, err := PrepareImportedCard("Persona", string(p.Key), p.CardSheet, seenPersonaKeys, seenPersonaNames, resolveRef)
		if err != nil {
			return ports.WorldImport{}, nil, err
		}
		personas = append(personas, world.Persona{Key: p.Key, WorldKey: w.Key, CardSheet: sheet})
	}

	return ports.WorldImport{
		World:      w,
		Characters: chars,
		Personas:   personas,
		Images:     resolver.Used(),
	}, resolver, nil
}

// Cleans and hashes an image only when a record references it; unreferenced zip images never enter the image check.
type ImageImportResolver struct {
	ctx       context.Context
	rawImages map[string][]byte
	decoded   map[string]world.Image
	used      map[string]world.Image
	fileLabel string
}

func NewImageImportResolver(ctx context.Context, rawImages map[string][]byte, fileLabel string) *ImageImportResolver {
	return &ImageImportResolver{
		ctx:       ctx,
		rawImages: rawImages,
		decoded:   make(map[string]world.Image),
		used:      make(map[string]world.Image),
		fileLabel: fileLabel,
	}
}

func (r *ImageImportResolver) Resolve(ref string) (string, error) {
	if ref == "" {
		return "", nil
	}
	if hasUnsafePathChars(ref) {
		return "", invalid(fmt.Sprintf("Unsafe image path %q in %s", ref, r.fileLabel))
	}
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return ref, nil
	}
	zipPath, ok := resolveZipImagePath(ref)
	if !ok {
		return "", invalid(fmt.Sprintf("Unsupported image path %q in %s", ref, r.fileLabel))
	}
	img, exists := r.decoded[zipPath]
	if !exists {
		raw, found := r.rawImages[zipPath]
		if !found {
			return "", invalid(fmt.Sprintf("The %s is missing image %q", r.fileLabel, zipPath))
		}
		if err := r.ctx.Err(); err != nil {
			return "", err
		}
		checked, err := IntakeImage(raw, fmt.Sprintf("image %q", zipPath))
		if err != nil {
			return "", err
		}
		img = checked
		r.decoded[zipPath] = img
	}
	r.used[img.Hash] = img
	return PathFor(img.Hash), nil
}

func (r *ImageImportResolver) Used() []world.Image {
	return SortedUsedImages(r.used)
}

func SortedUsedImages(usedByHash map[string]world.Image) []world.Image {
	usedHashes := make([]string, 0, len(usedByHash))
	for h := range usedByHash {
		usedHashes = append(usedHashes, h)
	}
	sort.Strings(usedHashes)
	usedImages := make([]world.Image, 0, len(usedHashes))
	for _, h := range usedHashes {
		usedImages = append(usedImages, usedByHash[h])
	}
	return usedImages
}

func PrepareImportedCard(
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
	cp.Inventory = world.CleanItems(cp.Inventory)
	if err := RewriteCardImages(&cp, resolveRef); err != nil {
		return world.CardSheet{}, err
	}
	return cp, nil
}

func RewriteCardImages(sheet *world.CardSheet, rewrite func(string) (string, error)) error {
	var err error
	if sheet.ProfileImage, err = rewrite(sheet.ProfileImage); err != nil {
		return err
	}
	if sheet.HeadshotImage, err = rewrite(sheet.HeadshotImage); err != nil {
		return err
	}
	return nil
}

func ResolveWorldCopy(
	prepared ports.WorldImport,
	isWorldTaken func(string) bool,
	worldNames map[string]bool,
	isPersonaTaken func(string) bool,
	batchPersonaUsed map[string]bool,
) (ports.WorldImport, map[ident.PersonaKey]ident.PersonaKey, error) {
	newKeyStr, err := ChooseCopyKey(string(prepared.World.Key), KeepBaseIfFree, func(cand string) (bool, error) {
		return isWorldTaken(cand), nil
	})
	if err != nil {
		return ports.WorldImport{}, nil, err
	}
	w := prepared.World.Clone()
	w.Key = ident.WorldKey(newKeyStr)
	if w.Key != prepared.World.Key {
		w.Name = ChooseCopyName(prepared.World.Name, "Imported World", worldNames)
	}

	chars := make([]world.Character, len(prepared.Characters))
	for i, c := range prepared.Characters {
		cp := c.Clone()
		cp.WorldKey = w.Key
		chars[i] = cp
	}

	personas := make([]world.Persona, len(prepared.Personas))
	personaKeyMap := make(map[ident.PersonaKey]ident.PersonaKey, len(prepared.Personas))
	for i, p := range prepared.Personas {
		cp := p.Clone()
		cp.WorldKey = w.Key
		pk, err := ChooseCopyKey(string(p.Key), KeepBaseIfFree, func(cand string) (bool, error) {
			return isPersonaTaken(cand) || batchPersonaUsed[cand], nil
		})
		if err != nil {
			return ports.WorldImport{}, nil, err
		}
		cp.Key = ident.PersonaKey(pk)
		batchPersonaUsed[pk] = true
		personaKeyMap[p.Key] = cp.Key
		personas[i] = cp
	}

	return ports.WorldImport{
		World:      w,
		Characters: chars,
		Personas:   personas,
		Images:     prepared.Images,
	}, personaKeyMap, nil
}

func NormalizeStaticRefForCompare(staticImages StaticImageReader, ref string) (string, error) {
	if staticImages == nil || ref == "" {
		return ref, nil
	}
	rel, ok := stripDataImagesRef(ref)
	if !ok {
		return ref, nil
	}
	data, found, err := staticImages.ReadStaticImage(worldImageDataPrefix + rel)
	if err != nil || !found {
		return ref, err
	}
	if img, checkErr := IntakeImage(data, ref); checkErr == nil {
		return PathFor(img.Hash), nil
	}
	return ref, nil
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
