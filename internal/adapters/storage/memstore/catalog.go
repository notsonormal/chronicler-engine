package memstore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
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
		add := worldBytes(newW)
		if err := s.checkLimitLocked(add); err != nil {
			return false, err
		}
		s.worlds[cp.Key] = newW
		s.worldsBytes += add
		return true, nil
	})
}

func (s *memStore) SaveWorld(_ context.Context, meta world.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	cp := meta.Clone()
	return s.writeStory(func() (bool, error) {
		if s.tombstones[tombKey{"world", "", string(cp.Key)}] {
			return false, fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, cp.Key)
		}
		if cur, ok := s.worlds[cp.Key]; ok {
			oldBytes := worldBytes(cur)
			oldRefs := world.UploadedImageRefs(cur)
			cur.WorldMeta = cp
			newBytes := worldBytes(cur)
			if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
				return false, err
			}
			s.worlds[cp.Key] = cur
			s.worldsBytes += newBytes - oldBytes
			s.gcImagesLocked(oldRefs)
			return true, nil
		}
		var base world.World
		if sw, shipped := s.shippedWorlds[cp.Key]; shipped {
			base = sw.Clone()
		} else {
			base = world.World{
				Triggers:   []world.Trigger{},
				Lorebook:   world.Lorebook{CharacterModes: []world.CharacterLoadRule{}, Entries: []world.LoreEntry{}},
				Objectives: []world.Objective{},
			}
		}
		base.WorldMeta = cp
		add := worldBytes(base)
		if err := s.checkLimitLocked(add); err != nil {
			return false, err
		}
		s.worlds[cp.Key] = base
		s.worldsBytes += add
		return true, nil
	})
}

func (s *memStore) SaveTriggers(_ context.Context, key ident.WorldKey, triggers []world.Trigger) error {
	cp := make([]world.Trigger, len(triggers))
	for i, tr := range triggers {
		cp[i] = tr.Clone()
	}
	return s.write(func() (bool, error) {
		if s.tombstones[tombKey{"world", "", string(key)}] {
			return false, fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, key)
		}
		cur, ok := s.worlds[key]
		var oldBytes int64
		if ok {
			oldBytes = worldBytes(cur)
		} else {
			shipped, has := s.shippedWorlds[key]
			if !has {
				return false, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
			}
			cur = shipped.Clone()
		}
		cur.Triggers = cp
		newBytes := worldBytes(cur)
		if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
			return false, err
		}
		s.worlds[key] = cur
		s.worldsBytes += newBytes - oldBytes
		return true, nil
	})
}

func (s *memStore) ImportWorld(_ context.Context, imp ports.WorldImport) error {
	if err := imp.Validate(); err != nil {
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
	newImgHashes := make(map[string]bool, len(imp.Images))
	for _, img := range imp.Images {
		cp := world.Image{
			Hash:     img.Hash,
			MIMEType: img.MIMEType,
			Data:     slices.Clone(img.Data),
		}
		imgsCopy = append(imgsCopy, cp)
		newImgHashes[cp.Hash] = true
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
		if err := s.checkImageRefsLocked(newImgHashes, world.UploadedImageRefs(wCopy)); err != nil {
			return false, err
		}
		for _, ch := range charsCopy {
			if err := s.checkImageRefsLocked(newImgHashes, cardRefs(ch.CardSheet)); err != nil {
				return false, err
			}
		}
		for _, p := range persCopy {
			if err := s.checkImageRefsLocked(newImgHashes, cardRefs(p.CardSheet)); err != nil {
				return false, err
			}
		}
		addBytes := worldBytes(wCopy)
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
		if err := s.checkLimitLocked(addBytes); err != nil {
			return false, err
		}
		s.putImportedImagesLocked(imgsCopy)
		s.worlds[wCopy.Key] = wCopy
		s.worldsBytes += worldBytes(wCopy)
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
			s.worldsBytes -= worldBytes(w)
		}
		for ck, ch := range s.chars {
			if ck.world == key {
				refs = append(refs, cardRefs(ch.CardSheet)...)
				s.charsBytes -= charBytes(ch)
				delete(s.chars, ck)
			}
		}
		for pk, p := range s.personas {
			if p.WorldKey == key {
				refs = append(refs, cardRefs(p.CardSheet)...)
				s.personasBytes -= personaBytes(p)
				delete(s.personas, pk)
			}
		}
		delete(s.worlds, key)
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
		s.gcImagesLocked(refs)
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

func (s *memStore) SaveCharacter(_ context.Context, ch world.Character) error {
	if ch.WorldKey == "" || ch.ID == "" {
		return bad("character needs a world key and an id")
	}
	cp := ch.Clone()
	return s.write(func() (bool, error) {
		if err := s.requireWorldLocked(cp.WorldKey); err != nil {
			return false, err
		}
		if s.tombstones[tombKey{"character", string(cp.WorldKey), string(cp.ID)}] {
			return false, fmt.Errorf("%w: character %q in world %q", errtext.ErrKeyReserved, cp.ID, cp.WorldKey)
		}
		if err := s.checkImagesLocked(cp.CardSheet); err != nil {
			return false, err
		}
		ck := charKey{cp.WorldKey, cp.ID}
		old, had := s.chars[ck]
		var oldBytes int64
		if had {
			oldBytes = charBytes(old)
		}
		newBytes := charBytes(cp)
		if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
			return false, err
		}
		s.chars[ck] = cp
		s.charsBytes += newBytes - oldBytes
		if had {
			s.gcImagesLocked(cardRefs(old.CardSheet))
		}
		return true, nil
	})
}

func (s *memStore) DeleteCharacter(_ context.Context, wk ident.WorldKey, id ident.CharacterID) error {
	return s.write(func() (bool, error) {
		ck := charKey{wk, id}
		old, had := s.chars[ck]
		_, shipped := s.shippedChars[wk][id]
		visible := had || (shipped && !s.tombstones[tombKey{"character", string(wk), string(id)}])
		if !visible {
			return false, fmt.Errorf("%w: character %q in world %q", errtext.ErrNotFound, id, wk)
		}
		delete(s.chars, ck)
		if shipped {
			s.tombstones[tombKey{"character", string(wk), string(id)}] = true
		}
		if had {
			s.charsBytes -= charBytes(old)
			s.gcImagesLocked(cardRefs(old.CardSheet))
		}
		return true, nil
	})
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

func (s *memStore) SavePersona(_ context.Context, p world.Persona) error {
	if p.Key == "" {
		return bad("persona key is empty")
	}
	cp := p.Clone()
	return s.writeStory(func() (bool, error) {
		if cp.WorldKey != "" {
			if err := s.requireWorldLocked(cp.WorldKey); err != nil {
				return false, err
			}
		}
		if s.tombstones[tombKey{"persona", "", string(cp.Key)}] {
			return false, fmt.Errorf("%w: persona %q", errtext.ErrKeyReserved, cp.Key)
		}
		if err := s.checkImagesLocked(cp.CardSheet); err != nil {
			return false, err
		}
		old, had := s.personas[cp.Key]
		var oldBytes int64
		if had {
			oldBytes = personaBytes(old)
		}
		newBytes := personaBytes(cp)
		if err := s.checkLimitLocked(newBytes - oldBytes); err != nil {
			return false, err
		}
		s.personas[cp.Key] = cp
		s.personasBytes += newBytes - oldBytes
		if had {
			s.gcImagesLocked(cardRefs(old.CardSheet))
		}
		return true, nil
	})
}

func (s *memStore) DeletePersona(_ context.Context, key ident.PersonaKey) error {
	return s.write(func() (bool, error) {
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
			s.gcImagesLocked(cardRefs(old.CardSheet))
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

func (s *memStore) checkImageRefsLocked(newImgHashes map[string]bool, refs []string) error {
	for _, ref := range refs {
		hash := strings.TrimPrefix(ref, world.UploadedImagePrefix)
		if _, ok := s.images[hash]; ok {
			continue
		}
		if newImgHashes[hash] {
			continue
		}
		return fmt.Errorf("%w: %s", ports.ErrUnknownImage, ref)
	}
	return nil
}

func (s *memStore) putImportedImagesLocked(imgs []world.Image) {
	for _, img := range imgs {
		if _, ok := s.images[img.Hash]; !ok {
			s.images[img.Hash] = img
			s.imageOrder = append(s.imageOrder, img.Hash)
			s.imagesBytes += imageBytes(img)
		}
	}
}

func (s *memStore) checkPresetSlotLocked(id ident.PresetID, slotType preset.Type, mode world.NarratorMode) error {
	return s.checkPresetSlotWithBatchLocked(id, slotType, mode, nil)
}

func (s *memStore) checkPresetSlotWithBatchLocked(id ident.PresetID, slotType preset.Type, mode world.NarratorMode, extra map[ident.PresetID]preset.Preset) error {
	var (
		p   preset.Preset
		err error
	)
	if pr, ok := extra[id]; ok {
		p = pr
	} else {
		p, err = s.presetLocked(id)
	}
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return fmt.Errorf("%w: preset %q", errtext.ErrNotFound, id)
		}
		return err
	}
	if p.Type != slotType {
		return bad("preset %q is type %s, want %s", id, p.Type, slotType)
	}
	if mode != "" && !p.Allows(mode) {
		return fmt.Errorf("%w: Preset not allowed for %s mode: %s", errtext.ErrPresetModeNotAllowed, mode, p.Name)
	}
	return nil
}

func (s *memStore) checkBundleLocked(bundle settings.ModePresetBundle, mode world.NarratorMode) error {
	return s.checkBundleWithBatchLocked(bundle, mode, nil)
}

func (s *memStore) checkBundleWithBatchLocked(bundle settings.ModePresetBundle, mode world.NarratorMode, extra map[ident.PresetID]preset.Preset) error {
	for _, slot := range bundle.Slots() {
		if slot.ID == "" {
			continue
		}
		if err := s.checkPresetSlotWithBatchLocked(slot.ID, slot.Type, mode, extra); err != nil {
			return err
		}
	}
	return nil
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
	if !preset.NameAvailable(siblings, p.Type, p.Name, p.ID) {
		return fmt.Errorf("%w: A %s preset named '%s' already exists", errtext.ErrDuplicateName, p.Type.WireName(), strings.TrimSpace(p.Name))
	}
	return nil
}

func (s *memStore) ensurePresetModesInUseAllowedLocked(p preset.Preset) error {
	for mode, b := range s.settings.ModeDefaults {
		if bundleUsesPreset(b, p.ID) && mode != "" && !p.Allows(mode) {
			return fmt.Errorf("%w: preset %q is in use for %s mode", errtext.ErrInUse, p.ID, mode)
		}
	}
	for _, g := range s.games.Games {
		if bundleUsesPreset(g.Game.Settings.Presets, p.ID) && g.Game.Settings.NarratorMode != "" && !p.Allows(g.Game.Settings.NarratorMode) {
			return fmt.Errorf("%w: preset %q is in use for %s mode", errtext.ErrInUse, p.ID, g.Game.Settings.NarratorMode)
		}
	}
	return nil
}

func (s *memStore) SavePreset(_ context.Context, p preset.Preset) error {
	if _, shipped := s.shippedPresets[p.ID]; shipped || p.IsDefault {
		return fmt.Errorf("%w: Cannot edit default presets", errtext.ErrReadOnly)
	}
	if p.ID == "" {
		return bad("preset id is empty")
	}
	if err := p.Validate(); err != nil {
		return bad("%v", err)
	}
	cp := p.Clone()
	cp.IsDefault = false
	return s.write(func() (bool, error) {
		var oldBytes int64
		if existing, ok := s.presets[cp.ID]; ok {
			if existing.Type != cp.Type {
				return false, bad("cannot change preset type of %q from %s to %s", cp.ID, existing.Type, cp.Type)
			}
			if err := s.ensurePresetModesInUseAllowedLocked(cp); err != nil {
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

func bundleUsesPreset(b settings.ModePresetBundle, id ident.PresetID) bool {
	return slices.ContainsFunc(b.Slots(), func(slot settings.PresetSlot) bool { return slot.ID == id })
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
		for _, b := range s.settings.ModeDefaults {
			if bundleUsesPreset(b, id) {
				return false, &ports.PresetInUseError{ModeDefault: true}
			}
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
		for mode, bundle := range cp.ModeDefaults {
			if err := s.checkBundleLocked(bundle, mode); err != nil {
				return false, err
			}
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
		idx := -1
		for i, cn := range s.settings.Connections {
			if cn.ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return false, fmt.Errorf("%w: connection %q", errtext.ErrNotFound, id)
		}
		if len(s.settings.Connections) == 1 {
			return false, fmt.Errorf("%w: last connection", errtext.ErrInUse)
		}
		if s.settings.Slots.Narration == id || s.settings.Slots.Quantifier == id {
			return false, fmt.Errorf("%w: connection %q is a required slot", errtext.ErrInUse, id)
		}
		if s.settings.Slots.ObjectiveCheck == id {
			s.settings.Slots.ObjectiveCheck = ""
		}
		if s.settings.Slots.Impersonate == id {
			s.settings.Slots.Impersonate = ""
		}
		if s.settings.Slots.Options == id {
			s.settings.Slots.Options = ""
		}
		s.settings.Connections = append(s.settings.Connections[:idx], s.settings.Connections[idx+1:]...)
		s.settingsBytes = settingsBytes(s.settings)
		return true, nil
	})
}

func (s *memStore) SetModeDefault(_ context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	return s.write(func() (bool, error) {
		if !s.hasSettings {
			return false, &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
		}
		if !mode.Valid() {
			return false, bad("unknown narrator mode %q", mode)
		}
		p, err := s.presetLocked(presetID)
		if err != nil {
			return false, err
		}
		if !p.Allows(mode) {
			return false, fmt.Errorf("%w: preset %q, mode %q", errtext.ErrPresetModeNotAllowed, presetID, mode)
		}
		b := s.settings.ModeDefaults[mode]
		switch p.Type {
		case preset.System:
			b.System = presetID
		case preset.Quantifier:
			b.Quantifier = presetID
		case preset.ObjectiveCheck:
			b.ObjectiveCheck = presetID
		case preset.Impersonate:
			b.Impersonate = presetID
		case preset.Options:
			b.Options = presetID
		default:
			return false, bad("preset %q has unknown kind %q", presetID, p.Type)
		}
		prevBundle, hadPrev := s.settings.ModeDefaults[mode]
		if s.settings.ModeDefaults == nil {
			s.settings.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{}
		}
		s.settings.ModeDefaults[mode] = b
		newBytes := settingsBytes(s.settings)
		if err := s.checkLimitLocked(newBytes - s.settingsBytes); err != nil {
			if hadPrev {
				s.settings.ModeDefaults[mode] = prevBundle
			} else {
				delete(s.settings.ModeDefaults, mode)
			}
			return false, err
		}
		s.settingsBytes = newBytes
		return true, nil
	})
}

func cardRefs(cs world.CardSheet) []string {
	var out []string
	for _, r := range []string{cs.ProfileImage, cs.HeadshotImage} {
		if strings.HasPrefix(r, world.UploadedImagePrefix) {
			out = append(out, r)
		}
	}
	return out
}

func (s *memStore) checkImagesLocked(cs world.CardSheet) error {
	for _, ref := range cardRefs(cs) {
		if _, ok := s.images[strings.TrimPrefix(ref, world.UploadedImagePrefix)]; !ok {
			return fmt.Errorf("%w: %s", ports.ErrUnknownImage, ref)
		}
	}
	return nil
}

func (s *memStore) gcImagesLocked(refs []string) {
	seen := map[string]bool{}
	for _, ref := range refs {
		if !strings.HasPrefix(ref, world.UploadedImagePrefix) || seen[ref] {
			continue
		}
		seen[ref] = true
		if !s.imageReferencedLocked(ref) {
			hash := strings.TrimPrefix(ref, world.UploadedImagePrefix)
			if old, ok := s.images[hash]; ok {
				s.imagesBytes -= imageBytes(old)
			}
			delete(s.images, hash)
			if i := slices.Index(s.imageOrder, hash); i >= 0 {
				s.imageOrder = slices.Delete(s.imageOrder, i, i+1)
			}
		}
	}
}

func (s *memStore) imageReferencedLocked(ref string) bool {
	for _, w := range s.worlds {
		if slices.Contains(world.UploadedImageRefs(w), ref) {
			return true
		}
	}
	for _, ch := range s.chars {
		if ch.ProfileImage == ref || ch.HeadshotImage == ref {
			return true
		}
	}
	for _, p := range s.personas {
		if p.ProfileImage == ref || p.HeadshotImage == ref {
			return true
		}
	}
	return false
}

func (s *memStore) PutImage(_ context.Context, img world.Image) error {
	if err := img.Validate(); err != nil {
		return bad("%v", err)
	}
	cp := cloneImage(img)
	return s.write(func() (bool, error) {
		if _, exists := s.images[cp.Hash]; exists {
			return false, nil
		}
		add := imageBytes(cp)
		if err := s.checkLimitLocked(add); err != nil {
			return false, err
		}
		s.images[cp.Hash] = cp
		s.imageOrder = append(s.imageOrder, cp.Hash)
		s.imagesBytes += add
		return true, nil
	})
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

func (s *memStore) DeleteImage(_ context.Context, hash string) error {
	return s.write(func() (bool, error) {
		if s.imageReferencedLocked(world.UploadedImagePrefix + hash) {
			return false, nil
		}
		old, exists := s.images[hash]
		if !exists {
			return false, nil
		}
		s.imagesBytes -= imageBytes(old)
		delete(s.images, hash)
		if i := slices.Index(s.imageOrder, hash); i >= 0 {
			s.imageOrder = slices.Delete(s.imageOrder, i, i+1)
		}
		return true, nil
	})
}

func (s *memStore) ListImageHashes(_ context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.imageOrder) == 0 {
		return nil, nil
	}
	return slices.Clone(s.imageOrder), nil
}
