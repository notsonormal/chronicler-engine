package memstore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, fmt.Sprintf(format, a...))
}

func normalizedSettings(in settings.Settings) settings.Settings {
	out := cloneSettings(in)
	for i := range out.Connections {
		out.Connections[i].Name = strings.TrimSpace(out.Connections[i].Name)
	}
	return out
}

func (s *memStore) worldVisibleLocked(key ident.WorldKey) bool {
	if _, ok := s.worlds[key]; ok {
		return true
	}
	if _, shipped := s.shippedWorlds[key]; !shipped {
		return false
	}
	return !s.tombstones[tombKey{"world", "", string(key)}]
}

func (s *memStore) worldLocked(key ident.WorldKey) (world.World, error) {
	if w, ok := s.worlds[key]; ok {
		return w.Clone(), nil
	}
	if sw, shipped := s.shippedWorlds[key]; shipped && !s.tombstones[tombKey{"world", "", string(key)}] {
		return sw.Clone(), nil
	}
	return world.World{}, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
}

func (s *memStore) requireWorldLocked(key ident.WorldKey) error {
	if s.tombstones[tombKey{"world", "", string(key)}] {
		return fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, key)
	}
	if !s.worldVisibleLocked(key) {
		return fmt.Errorf("%w: world %q", errtext.ErrNotFound, key)
	}
	return nil
}

func visible[K ~string, T interface{ Clone() T }](shipped, stored map[K]T, hidden func(K) bool) []T {
	byKey := maps.Clone(stored)
	for k, v := range shipped {
		if _, ok := stored[k]; !ok && !hidden(k) {
			byKey[k] = v
		}
	}
	out := make([]T, 0, len(byKey))
	for _, k := range slices.Sorted(maps.Keys(byKey)) {
		out = append(out, byKey[k].Clone())
	}
	return out
}

func (s *memStore) Worlds(context.Context) ([]world.World, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return visible(s.shippedWorlds, s.worlds, func(k ident.WorldKey) bool { return s.tombstones[tombKey{"world", "", string(k)}] }), nil
}

func (s *memStore) World(_ context.Context, key ident.WorldKey) (world.World, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.worldLocked(key)
}

func (s *memStore) CreateWorld(_ context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	cp := meta.Clone()
	return s.write(func() (bool, error) {
		if s.tombstones[tombKey{"world", "", string(cp.Key)}] {
			return false, fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, cp.Key)
		}
		if s.worldVisibleLocked(cp.Key) {
			return false, fmt.Errorf("%w: world %q already exists", errtext.ErrDuplicateName, cp.Key)
		}
		newW := world.World{
			WorldMeta:  cp,
			Triggers:   []world.Trigger{},
			Lorebook:   world.Lorebook{CharacterModes: []world.CharacterLoadRule{}, Entries: []world.LoreEntry{}},
			Objectives: []world.Objective{},
		}
		add := newW.Bytes()
		if err := s.forgetHistoryLocked(cp.Key, add); err != nil {
			return false, err
		}
		s.worlds[cp.Key] = newW
		s.worldsBytes += add
		return true, nil
	})
}

func (s *memStore) checkRoomsLocked(before, after world.Contents) error {
	if len(story.RemovedMapRooms(before.World.Map, after.World.Map)) == 0 {
		return nil
	}
	return story.CheckWorldMapEdit(before.World.Map, after.World.Map, s.games.ActiveGameRoomsForWorld(after.World.Key))
}

// checkWriteLocked looks up the records that the Write names.
func (s *memStore) checkWriteLocked(w world.Write) error {
	key := w.After.World.Key
	for _, id := range w.FreeCharacters {
		if s.tombstones[tombKey{"character", string(key), string(id)}] {
			return fmt.Errorf("%w: character %q in world %q", errtext.ErrKeyReserved, id, key)
		}
	}
	for _, pk := range w.FreePersonas {
		if s.tombstones[tombKey{"persona", "", string(pk)}] {
			return fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, pk)
		}
	}
	for _, p := range w.Change.SavedPersonas {
		if old, err := s.personaLocked(p.Key); err == nil && old.WorldKey != key {
			return fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, p.Key)
		}
	}
	for _, pk := range w.Change.DeletedPersonas {
		if s.games.UsesPersona(pk) {
			return fmt.Errorf("%w: persona %q has games", errtext.ErrInUse, pk)
		}
	}
	return s.checkImageRefsLocked(w.Images, w.NeedImages)
}

// putWriteLocked writes the whole change with its history and its new images, or nothing when it
// passes the storage limit.
func (s *memStore) putWriteLocked(before world.Contents, write world.Write, images []world.Image) error {
	key, w, change := write.After.World.Key, write.After.World, write.Change
	var worldAdd, charsAdd, personasAdd, imagesAdd int64
	if change.World {
		worldAdd = w.Bytes()
		if stored, ok := s.worlds[key]; ok {
			worldAdd -= stored.Bytes()
		}
	}
	for _, ch := range change.SavedCharacters {
		charsAdd += charBytes(ch)
		if old, ok := s.chars[charKey{key, ch.ID}]; ok {
			charsAdd -= charBytes(old)
		}
	}
	for _, id := range change.DeletedCharacters {
		if old, ok := s.chars[charKey{key, id}]; ok {
			charsAdd -= charBytes(old)
		}
	}
	for _, p := range change.SavedPersonas {
		personasAdd += personaBytes(p)
		if old, ok := s.personas[p.Key]; ok {
			personasAdd -= personaBytes(old)
		}
	}
	for _, pk := range change.DeletedPersonas {
		if old, ok := s.personas[pk]; ok {
			personasAdd -= personaBytes(old)
		}
	}
	for _, img := range images {
		imagesAdd += imageBytes(img)
	}
	histories := maps.Clone(s.histories)
	if write.HistoryChanged {
		histories[key] = write.History
	}
	after := write.After.UploadedImageRefs()
	f, err := s.fitLocked(worldAdd+charsAdd+personasAdd+imagesAdd, histories, s.liveImageRefsLocked(key), after)
	if err != nil {
		return err
	}
	s.putImagesLocked(images)
	if change.World {
		stored := w.Clone()
		stored.Characters = nil
		s.worlds[key] = stored
	}
	for _, ch := range change.SavedCharacters {
		s.chars[charKey{key, ch.ID}] = ch
		delete(s.tombstones, tombKey{"character", string(key), string(ch.ID)})
	}
	for _, id := range change.DeletedCharacters {
		delete(s.chars, charKey{key, id})
		if _, shipped := s.shippedChars[key][id]; shipped {
			s.tombstones[tombKey{"character", string(key), string(id)}] = true
		}
	}
	for _, p := range change.SavedPersonas {
		s.personas[p.Key] = p
		delete(s.tombstones, tombKey{"persona", "", string(p.Key)})
	}
	for _, pk := range change.DeletedPersonas {
		delete(s.personas, pk)
		if _, shipped := s.shippedPersonas[pk]; shipped {
			s.tombstones[tombKey{"persona", "", string(pk)}] = true
		}
	}
	s.worldsBytes += worldAdd
	s.charsBytes += charsAdd
	s.personasBytes += personasAdd
	s.applyLocked(f, nil, before.UploadedImageRefs())
	return nil
}

// forgetHistoryLocked makes room for the delta of a new World with key, and forgets the history
// that a World with that key left behind.
func (s *memStore) forgetHistoryLocked(key ident.WorldKey, delta int64, written ...string) error {
	histories := maps.Clone(s.histories)
	delete(histories, key)
	f, err := s.fitLocked(delta, histories, s.liveImageRefsLocked(""), written)
	if err != nil {
		return err
	}
	s.applyLocked(f, written, nil)
	return nil
}

func (s *memStore) ImportWorld(_ context.Context, imp ports.WorldImport) error {
	if err := importcheck.ValidateWorldImport(imp); err != nil {
		return err
	}
	wCopy := imp.World.Clone()
	wCopy.Characters = nil
	charsCopy := make([]world.Character, 0, len(imp.Characters))
	for _, ch := range imp.Characters {
		charsCopy = append(charsCopy, ch.Clone())
	}
	persCopy := make([]world.Persona, 0, len(imp.Personas))
	for _, p := range imp.Personas {
		persCopy = append(persCopy, p.Clone())
	}
	imgsCopy := make([]world.Image, 0, len(imp.Images))
	for _, img := range imp.Images {
		cp := world.Image{
			Hash:     img.Hash,
			MIMEType: img.MIMEType,
			Data:     slices.Clone(img.Data),
		}
		imgsCopy = append(imgsCopy, cp)
	}
	return s.write(func() (bool, error) {
		if s.tombstones[tombKey{"world", "", string(wCopy.Key)}] {
			return false, &ports.ImportCollisionError{Record: failure.RecordWorld, Key: string(wCopy.Key), Err: errtext.ErrKeyReserved}
		}
		if s.worldVisibleLocked(wCopy.Key) {
			return false, &ports.ImportCollisionError{Record: failure.RecordWorld, Key: string(wCopy.Key), Err: errtext.ErrDuplicateName}
		}
		for _, p := range persCopy {
			if err := s.checkPersonaFreeLocked(p.Key); err != nil {
				return false, err
			}
		}
		if err := s.checkImageRefsLocked(imgsCopy, world.UploadedImageRefs(wCopy)); err != nil {
			return false, err
		}
		for _, ch := range charsCopy {
			if err := s.checkImageRefsLocked(imgsCopy, ch.UploadedImageRefs()); err != nil {
				return false, err
			}
		}
		for _, p := range persCopy {
			if err := s.checkImageRefsLocked(imgsCopy, p.UploadedImageRefs()); err != nil {
				return false, err
			}
		}
		addBytes := wCopy.Bytes()
		for _, ch := range charsCopy {
			addBytes += charBytes(ch)
		}
		for _, p := range persCopy {
			addBytes += personaBytes(p)
		}
		for _, img := range imgsCopy {
			if _, exists := s.images[img.Hash]; !exists {
				addBytes += imageBytes(img)
			}
		}
		if err := s.forgetHistoryLocked(wCopy.Key, addBytes, importedRefs(imgsCopy)...); err != nil {
			return false, err
		}
		s.putImagesLocked(imgsCopy)
		s.worlds[wCopy.Key] = wCopy
		s.worldsBytes += wCopy.Bytes()
		for _, ch := range charsCopy {
			s.chars[charKey{wCopy.Key, ch.ID}] = ch
			s.charsBytes += charBytes(ch)
		}
		for _, p := range persCopy {
			s.personas[p.Key] = p
			s.personasBytes += personaBytes(p)
		}
		return true, nil
	})
}

func (s *memStore) DeleteWorld(_ context.Context, key ident.WorldKey) error {
	return s.write(func() (bool, error) {
		if s.games.UsesWorld(key) {
			return false, fmt.Errorf("%w: world %q has games", errtext.ErrInUse, key)
		}
		if !s.worldVisibleLocked(key) {
			return false, fmt.Errorf("%w: world %q", errtext.ErrNotFound, key)
		}
		var refs []string
		if w, ok := s.worlds[key]; ok {
			refs = append(refs, world.UploadedImageRefs(w)...)
			s.worldsBytes -= w.Bytes()
		}
		for ck, ch := range s.chars {
			if ck.world == key {
				refs = append(refs, ch.UploadedImageRefs()...)
				s.charsBytes -= charBytes(ch)
				delete(s.chars, ck)
			}
		}
		for pk, p := range s.personas {
			if p.WorldKey == key {
				refs = append(refs, p.UploadedImageRefs()...)
				s.personasBytes -= personaBytes(p)
				delete(s.personas, pk)
			}
		}
		delete(s.worlds, key)
		histories := maps.Clone(s.histories)
		delete(histories, key)
		if _, shipped := s.shippedWorlds[key]; shipped {
			s.tombstones[tombKey{"world", "", string(key)}] = true
		}
		for id := range s.shippedChars[key] {
			s.tombstones[tombKey{"character", string(key), string(id)}] = true
		}
		for pk, p := range s.shippedPersonas {
			if p.WorldKey == key {
				s.tombstones[tombKey{"persona", "", string(pk)}] = true
			}
		}
		s.applyLocked(fit{histories: histories, meters: s.metersFor(histories)}, nil, refs)
		return true, nil
	})
}

func (s *memStore) charactersLocked(wk ident.WorldKey) []world.Character {
	byID := map[ident.CharacterID]world.Character{}
	for id, ch := range s.shippedChars[wk] {
		if !s.tombstones[tombKey{"character", string(wk), string(id)}] {
			byID[id] = ch.Clone()
		}
	}
	for ck, ch := range s.chars {
		if ck.world == wk {
			byID[ck.id] = ch.Clone()
		}
	}
	out := make([]world.Character, 0, len(byID))
	for _, ch := range byID {
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *memStore) Characters(_ context.Context, wk ident.WorldKey) ([]world.Character, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.worldVisibleLocked(wk) {
		return nil, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
	}
	return s.charactersLocked(wk), nil
}

func (s *memStore) Character(_ context.Context, wk ident.WorldKey, id ident.CharacterID) (world.Character, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ch, ok := s.chars[charKey{wk, id}]; ok {
		return ch.Clone(), nil
	}
	if sc, shipped := s.shippedChars[wk][id]; shipped && !s.tombstones[tombKey{"character", string(wk), string(id)}] {
		return sc.Clone(), nil
	}
	return world.Character{}, &ports.ReadError{Record: failure.RecordCharacter, Err: errtext.ErrNotFound}
}

func (s *memStore) personaLocked(key ident.PersonaKey) (world.Persona, error) {
	if p, ok := s.personas[key]; ok {
		return p.Clone(), nil
	}
	if sp0, shipped := s.shippedPersonas[key]; shipped && !s.tombstones[tombKey{"persona", "", string(key)}] {
		return sp0.Clone(), nil
	}
	return world.Persona{}, &ports.ReadError{Record: failure.RecordPersona, Err: errtext.ErrNotFound}
}

func (s *memStore) Personas(context.Context) ([]world.Persona, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return visible(s.shippedPersonas, s.personas, func(k ident.PersonaKey) bool { return s.tombstones[tombKey{"persona", "", string(k)}] }), nil
}

func (s *memStore) Persona(_ context.Context, key ident.PersonaKey) (world.Persona, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.personaLocked(key)
}

func (s *memStore) SavePersona(_ context.Context, p world.Persona, images ...world.Image) error {
	return s.writeStory(func() (bool, error) {
		var had *world.Persona
		if visible, err := s.personaLocked(p.Key); err == nil {
			had = &visible
		}
		w, err := world.NewPersonaWrite(had, p, images)
		if err != nil {
			return false, err
		}
		cp := w.Persona
		if s.tombstones[tombKey{"persona", "", string(cp.Key)}] {
			return false, fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, cp.Key)
		}
		if err := s.checkImageRefsLocked(w.Images, w.NeedImages); err != nil {
			return false, err
		}
		old, stored := s.personas[cp.Key]
		var oldBytes int64
		if stored {
			oldBytes = personaBytes(old)
		}
		newBytes := personaBytes(cp)
		added := s.newImagesLocked(w.Images)
		var imagesAdd int64
		for _, img := range added {
			imagesAdd += imageBytes(img)
		}
		if err := s.checkLimitLocked(newBytes-oldBytes+imagesAdd, cp.UploadedImageRefs()...); err != nil {
			return false, err
		}
		s.putImagesLocked(added)
		s.personas[cp.Key] = cp
		s.personasBytes += newBytes - oldBytes
		if stored {
			s.gcImagesLocked(old.UploadedImageRefs())
		}
		return true, nil
	})
}

func (s *memStore) DeletePersona(_ context.Context, key ident.PersonaKey) error {
	return s.write(func() (bool, error) {
		if p, err := s.personaLocked(key); err == nil && !p.IsFree() {
			return false, bad("a World Persona is deleted with an edit of its World")
		}
		if s.games.UsesPersona(key) {
			return false, fmt.Errorf("%w: persona %q has games", errtext.ErrInUse, key)
		}
		old, had := s.personas[key]
		_, shipped := s.shippedPersonas[key]
		visible := had || (shipped && !s.tombstones[tombKey{"persona", "", string(key)}])
		if !visible {
			return false, fmt.Errorf("%w: persona %q", errtext.ErrNotFound, key)
		}
		delete(s.personas, key)
		if shipped {
			s.tombstones[tombKey{"persona", "", string(key)}] = true
		}
		if had {
			s.personasBytes -= personaBytes(old)
			s.gcImagesLocked(old.UploadedImageRefs())
		}
		return true, nil
	})
}

func (s *memStore) presetLocked(id ident.PresetID) (preset.Preset, error) {
	if p, ok := s.shippedPresets[id]; ok {
		return p.Clone(), nil
	}
	if p, ok := s.presets[id]; ok {
		return p.Clone(), nil
	}
	return preset.Preset{}, &ports.ReadError{Record: failure.RecordPreset, Err: errtext.ErrNotFound}
}

func (s *memStore) Presets(context.Context) ([]preset.Preset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]preset.Preset, 0, len(s.shippedPresets)+len(s.presets))
	for _, p := range s.shippedPresets {
		out = append(out, p.Clone())
	}
	for _, p := range s.presets {
		out = append(out, p.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *memStore) Preset(_ context.Context, id ident.PresetID) (preset.Preset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.presetLocked(id)
}

func (s *memStore) checkPersonaFreeLocked(key ident.PersonaKey) error {
	if s.tombstones[tombKey{"persona", "", string(key)}] {
		return &ports.ImportCollisionError{Record: failure.RecordPersona, Key: string(key), Err: errtext.ErrKeyReserved}
	}
	_, stored := s.personas[key]
	_, shipped := s.shippedPersonas[key]
	if stored || shipped {
		return &ports.ImportCollisionError{Record: failure.RecordPersona, Key: string(key), Err: errtext.ErrDuplicateName}
	}
	return nil
}

// checkImageRefsLocked refuses a reference whose image is neither stored nor one of coming.
func (s *memStore) checkImageRefsLocked(coming []world.Image, refs []string) error {
	for _, ref := range refs {
		hash := strings.TrimPrefix(ref, world.UploadedImagePrefix)
		if _, ok := s.images[hash]; ok {
			continue
		}
		if slices.ContainsFunc(coming, func(img world.Image) bool { return img.Hash == hash }) {
			continue
		}
		return fmt.Errorf("%w: %s", ports.ErrUnknownImage, ref)
	}
	return nil
}

// newImagesLocked gives those of imgs that are not stored.
func (s *memStore) newImagesLocked(imgs []world.Image) []world.Image {
	var out []world.Image
	for _, img := range imgs {
		if _, ok := s.images[img.Hash]; !ok {
			out = append(out, img)
		}
	}
	return out
}

func importedRefs(imgs []world.Image) []string {
	refs := make([]string, len(imgs))
	for i, img := range imgs {
		refs[i] = world.UploadedImagePrefix + img.Hash
	}
	return refs
}

func (s *memStore) putImagesLocked(imgs []world.Image) {
	for _, img := range imgs {
		if _, ok := s.images[img.Hash]; !ok {
			s.images[img.Hash] = cloneImage(img)
			s.imageOrder = append(s.imageOrder, img.Hash)
			s.imagesBytes += imageBytes(img)
		}
	}
}

func (s *memStore) presetLookup(extra map[ident.PresetID]preset.Preset) func(ident.PresetID) (preset.Preset, error) {
	return func(id ident.PresetID) (preset.Preset, error) {
		if pr, ok := extra[id]; ok {
			return pr, nil
		}
		p, err := s.presetLocked(id)
		if err != nil {
			if errors.Is(err, errtext.ErrNotFound) {
				return preset.Preset{}, fmt.Errorf("%w: preset %q", errtext.ErrNotFound, id)
			}
			return preset.Preset{}, err
		}
		return p, nil
	}
}

func (s *memStore) ensurePresetNameAvailableLocked(p preset.Preset) error {
	siblings := make([]preset.Preset, 0, len(s.shippedPresets)+len(s.presets))
	for _, sp := range s.shippedPresets {
		if sp.Type == p.Type {
			siblings = append(siblings, sp)
		}
	}
	for _, sp := range s.presets {
		if sp.Type == p.Type {
			siblings = append(siblings, sp)
		}
	}
	return preset.CheckNameAvailable(siblings, p.Type, p.Name, p.ID)
}

func (s *memStore) ensurePresetModesInUseAllowedLocked(p, previous preset.Preset) error {
	for mode, b := range s.settings.ModeDefaults {
		if b.UsesPreset(p.ID) {
			if err := p.CheckUsedInMode(mode); err != nil {
				return err
			}
		}
	}
	for _, w := range s.worlds {
		if w.SystemPreset == p.ID {
			if err := p.CheckUsedInModeAfterEdit(previous, w.NarratorMode); err != nil {
				return err
			}
		}
	}
	for _, g := range s.games.Games {
		if g.Game.Settings.Presets.UsesPreset(p.ID) {
			if err := p.CheckUsedInMode(g.Game.Settings.NarratorMode); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *memStore) SavePreset(_ context.Context, p preset.Preset) error {
	_, shipped := s.shippedPresets[p.ID]
	if err := p.CheckSavable(shipped); err != nil {
		return err
	}
	cp := p.Clone()
	cp.IsDefault = false
	return s.write(func() (bool, error) {
		var oldBytes int64
		if existing, ok := s.presets[cp.ID]; ok {
			if err := cp.CheckTypeUnchanged(existing.Type); err != nil {
				return false, err
			}
			if err := s.ensurePresetModesInUseAllowedLocked(cp, existing); err != nil {
				return false, err
			}
			oldBytes = presetBytes(existing)
		}
		if err := s.ensurePresetNameAvailableLocked(cp); err != nil {
			return false, err
		}
		newBytes := presetBytes(cp)
		if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
			return false, err
		}
		s.presets[cp.ID] = cp
		s.presetsBytes += newBytes - oldBytes
		return true, nil
	})
}

func (s *memStore) DeletePreset(_ context.Context, id ident.PresetID) error {
	if _, shipped := s.shippedPresets[id]; shipped {
		return fmt.Errorf("%w: Cannot delete default presets", errtext.ErrReadOnly)
	}
	return s.write(func() (bool, error) {
		existing, ok := s.presets[id]
		if !ok {
			return false, fmt.Errorf("%w: preset %q", errtext.ErrNotFound, id)
		}
		if s.settings.UsesPreset(id) {
			return false, &ports.PresetInUseError{ModeDefault: true}
		}
		worldCount := 0
		for _, w := range s.worlds {
			if w.SystemPreset == id {
				worldCount++
			}
		}
		if worldCount > 0 {
			return false, &ports.PresetInUseError{WorldCount: worldCount}
		}
		if count := s.games.CountGamesUsingPreset(id); count > 0 {
			return false, &ports.PresetInUseError{GameCount: count}
		}
		s.presetsBytes -= presetBytes(existing)
		delete(s.presets, id)
		return true, nil
	})
}

func (s *memStore) Settings(context.Context) (settings.Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.hasSettings {
		return settings.Settings{}, &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
	}
	return cloneSettings(s.settings), nil
}

func (s *memStore) SaveSettings(_ context.Context, in settings.Settings) error {
	if err := in.Check(); err != nil {
		return bad("%v", err)
	}
	cp := normalizedSettings(in)
	return s.write(func() (bool, error) {
		if err := cp.CheckModeDefaults(s.presetLookup(nil)); err != nil {
			return false, err
		}
		newBytes := settingsBytes(cp)
		if err := s.checkLimitLocked(newBytes - s.settingsBytes); err != nil {
			return false, err
		}
		s.settings = cp
		s.hasSettings = true
		s.settingsBytes = newBytes
		return true, nil
	})
}

func (s *memStore) DeleteConnection(_ context.Context, id ident.ConnectionID) error {
	return s.write(func() (bool, error) {
		if !s.hasSettings {
			return false, &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
		}
		next, err := s.settings.DeleteConnection(id)
		if err != nil {
			return false, err
		}
		s.settings = next
		s.settingsBytes = settingsBytes(s.settings)
		return true, nil
	})
}

func (s *memStore) SetModeDefault(_ context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	return s.write(func() (bool, error) {
		if !s.hasSettings {
			return false, &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
		}
		p, err := s.presetLocked(presetID)
		if err != nil {
			return false, err
		}
		next, err := s.settings.WithModeDefault(mode, p)
		if err != nil {
			return false, err
		}
		newBytes := settingsBytes(next)
		if err := s.checkLimitLocked(newBytes - s.settingsBytes); err != nil {
			return false, err
		}
		s.settings = next
		s.settingsBytes = newBytes
		return true, nil
	})
}

func (s *memStore) gcImagesLocked(refs []string) {
	if len(refs) == 0 {
		return
	}
	held := s.heldImageRefsLocked()
	for _, ref := range refs {
		if !strings.HasPrefix(ref, world.UploadedImagePrefix) || held[ref] {
			continue
		}
		s.removeImageLocked(strings.TrimPrefix(ref, world.UploadedImagePrefix))
	}
}

// heldImageRefsLocked gives the uploaded images that a record or the history of a World names.
func (s *memStore) heldImageRefsLocked() map[string]bool {
	return refSet(s.meters, s.liveImageRefsLocked(""))
}

func (s *memStore) removeImageLocked(hash string) bool {
	old, ok := s.images[hash]
	if !ok {
		return false
	}
	s.imagesBytes -= imageBytes(old)
	delete(s.images, hash)
	if i := slices.Index(s.imageOrder, hash); i >= 0 {
		s.imageOrder = slices.Delete(s.imageOrder, i, i+1)
	}
	return true
}

func (s *memStore) Image(_ context.Context, hash string) (world.Image, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	img, ok := s.images[hash]
	if !ok {
		return world.Image{}, fmt.Errorf("%w: image %q", errtext.ErrNotFound, hash)
	}
	return cloneImage(img), nil
}

func (s *memStore) ListImageHashes(_ context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.imageOrder) == 0 {
		return nil, nil
	}
	return slices.Clone(s.imageOrder), nil
}
