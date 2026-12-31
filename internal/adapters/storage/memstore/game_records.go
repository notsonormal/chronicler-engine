package memstore

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *memStore) GameRecords(_ context.Context, id ident.GameID) (rec ports.GameRecords, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, err := s.games.GameRecord(id)
	if err != nil {
		return rec, err
	}
	rec.Game = cloneGame(g.Game)
	if rec.World, err = s.worldLocked(g.Game.WorldKey); err != nil {
		return rec, err
	}
	if rec.Persona, err = s.personaLocked(g.Game.PersonaKey); err != nil {
		return rec, err
	}
	rec.Characters = s.charactersLocked(g.Game.WorldKey)
	if !s.hasSettings {
		return rec, &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
	}
	rec.Settings = cloneSettings(s.settings)
	rec.Story = g.StoryCopy()
	rec.MemoryEntries = []story.MemoryEntry{}
	for _, e := range g.Memories {
		rec.MemoryEntries = append(rec.MemoryEntries, cloneMemoryEntry(e))
	}
	sortMemories(rec.MemoryEntries)
	rec.CardChanges = []story.CardChange{}
	for _, c := range g.Cards {
		rec.CardChanges = append(rec.CardChanges, cloneCardChange(c))
	}
	sortCards(rec.CardChanges)
	rec.HistoryCuts = []story.HistoryCutRecord{}
	for _, h := range g.HistoryCuts {
		rec.HistoryCuts = append(rec.HistoryCuts, cloneHistoryCutRecord(h))
	}
	sortHistoryCuts(rec.HistoryCuts, false)
	rec.PlayerChanges = []story.PlayerChange{}
	for _, p := range g.PlayerChanges {
		rec.PlayerChanges = append(rec.PlayerChanges, clonePlayerChange(p))
	}
	sortPlayerChanges(rec.PlayerChanges)
	rec.LLMMessages = []story.LLMMessage{}
	for _, m := range s.llmMessages {
		if m.GameID != nil && *m.GameID == id {
			rec.LLMMessages = append(rec.LLMMessages, cloneLLMMessage(m))
		}
	}
	for _, slot := range rec.Game.Settings.Presets.Slots() {
		p, err := s.presetLocked(slot.ID)
		if errors.Is(err, errtext.ErrNotFound) {
			continue
		}
		if err != nil {
			return rec, err
		}
		rec.Presets = append(rec.Presets, p)
	}
	return rec, nil
}

func (s *memStore) GameFileRecords(_ context.Context, id ident.GameID) (rec ports.GameFileRecords, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, err := s.games.GameRecord(id)
	if err != nil {
		return rec, err
	}
	rec.Game = cloneGame(g.Game)
	if rec.World, err = s.worldLocked(g.Game.WorldKey); err != nil {
		return rec, err
	}
	persona, err := s.personaLocked(g.Game.PersonaKey)
	if err != nil {
		return rec, err
	}
	rec.Characters = s.charactersLocked(g.Game.WorldKey)
	allPersonas := visible(s.shippedPersonas, s.personas, func(k ident.PersonaKey) bool {
		return s.tombstones[tombKey{"persona", "", string(k)}]
	})
	for _, p := range allPersonas {
		if p.WorldKey == g.Game.WorldKey {
			rec.WorldPersonas = append(rec.WorldPersonas, p)
		}
	}
	if persona.WorldKey == "" || persona.WorldKey != g.Game.WorldKey {
		rec.FreePersona = &persona
	}
	rec.Images = map[string]world.Image{}
	addRefs := func(refs []string) error {
		for _, ref := range refs {
			hash, ok := strings.CutPrefix(ref, world.UploadedImagePrefix)
			if !ok || hash == "" {
				continue
			}
			if _, seen := rec.Images[hash]; seen {
				continue
			}
			img, ok := s.images[hash]
			if !ok {
				return fmt.Errorf("%w: image %q", errtext.ErrNotFound, hash)
			}
			rec.Images[hash] = cloneImage(img)
		}
		return nil
	}
	if err := addRefs(world.UploadedImageRefs(rec.World)); err != nil {
		return rec, err
	}
	for _, ch := range rec.Characters {
		if err := addRefs(cardRefs(ch.CardSheet)); err != nil {
			return rec, err
		}
	}
	for _, p := range rec.WorldPersonas {
		if err := addRefs(cardRefs(p.CardSheet)); err != nil {
			return rec, err
		}
	}
	if rec.FreePersona != nil {
		if err := addRefs(cardRefs(rec.FreePersona.CardSheet)); err != nil {
			return rec, err
		}
	}
	rec.Dock = cloneDock(g.Dock)
	rec.Story = g.StoryCopy()
	rec.RewriteChats = make([]ports.SwipeRewriteChat, 0, len(g.Chats))
	for k, c := range g.Chats {
		cloned := cloneRewriteChat(c)
		rec.RewriteChats = append(rec.RewriteChats, ports.SwipeRewriteChat{
			MessageID:  k.message,
			SwipeIndex: k.swipe,
			Requests:   cloned.Requests,
		})
	}
	sort.Slice(rec.RewriteChats, func(i, j int) bool {
		if rec.RewriteChats[i].MessageID != rec.RewriteChats[j].MessageID {
			return rec.RewriteChats[i].MessageID < rec.RewriteChats[j].MessageID
		}
		return rec.RewriteChats[i].SwipeIndex < rec.RewriteChats[j].SwipeIndex
	})
	rec.MemoryEntries = []story.MemoryEntry{}
	for _, e := range g.Memories {
		rec.MemoryEntries = append(rec.MemoryEntries, cloneMemoryEntry(e))
	}
	sortMemories(rec.MemoryEntries)
	rec.CardChanges = []story.CardChange{}
	for _, c := range g.Cards {
		rec.CardChanges = append(rec.CardChanges, cloneCardChange(c))
	}
	sortCards(rec.CardChanges)
	rec.HistoryCuts = []story.HistoryCutRecord{}
	for _, h := range g.HistoryCuts {
		rec.HistoryCuts = append(rec.HistoryCuts, cloneHistoryCutRecord(h))
	}
	sortHistoryCuts(rec.HistoryCuts, false)
	rec.PlayerChanges = []story.PlayerChange{}
	for _, p := range g.PlayerChanges {
		rec.PlayerChanges = append(rec.PlayerChanges, clonePlayerChange(p))
	}
	sortPlayerChanges(rec.PlayerChanges)
	seenPresets := map[ident.PresetID]bool{}
	for _, slot := range rec.Game.Settings.Presets.Slots() {
		if slot.ID == "" || seenPresets[slot.ID] {
			continue
		}
		seenPresets[slot.ID] = true
		p, err := s.presetLocked(slot.ID)
		if errors.Is(err, errtext.ErrNotFound) {
			continue
		}
		if err != nil {
			return rec, err
		}
		rec.Presets = append(rec.Presets, p)
	}
	sort.Slice(rec.Presets, func(i, j int) bool { return rec.Presets[i].ID < rec.Presets[j].ID })
	return rec, nil
}

func sortMemories(entries []story.MemoryEntry) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.OwningMessageID != b.OwningMessageID {
			return a.OwningMessageID < b.OwningMessageID
		}
		if a.OwningSwipeIndex != b.OwningSwipeIndex {
			return a.OwningSwipeIndex < b.OwningSwipeIndex
		}
		if a.Position != b.Position {
			return a.Position < b.Position
		}
		return a.ID < b.ID
	})
}

func sortCards(cards []story.CardChange) {
	sort.Slice(cards, func(i, j int) bool {
		a, b := cards[i], cards[j]
		if cmp := a.CreatedAt.UTC().Compare(b.CreatedAt.UTC()); cmp != 0 {
			return cmp < 0
		}
		return a.ID < b.ID
	})
}

func sortHistoryCuts(cuts []story.HistoryCutRecord, activeOnly bool) {
	sort.Slice(cuts, func(i, j int) bool {
		a, b := cuts[i], cuts[j]
		if a.OwningMessageID != b.OwningMessageID {
			return a.OwningMessageID < b.OwningMessageID
		}
		if !activeOnly && a.OwningSwipeIndex != b.OwningSwipeIndex {
			return a.OwningSwipeIndex < b.OwningSwipeIndex
		}
		return a.ID < b.ID
	})
}

func sortPlayerChanges(changes []story.PlayerChange) {
	sort.Slice(changes, func(i, j int) bool {
		a, b := changes[i], changes[j]
		if cmp := a.CreatedAt.UTC().Compare(b.CreatedAt.UTC()); cmp != 0 {
			return cmp < 0
		}
		return a.ID < b.ID
	})
}
