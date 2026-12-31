package sqlite

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (l *ledgerStore) GameRecords(ctx context.Context, id ident.GameID) (ports.GameRecords, error) {
	return view(ctx, l.db, func(q queryer) (rec ports.GameRecords, err error) {
		if rec.Game, err = loadGame(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.World, err = l.cat.worldQ(ctx, q, rec.Game.WorldKey); err != nil {
			return rec, err
		}
		if rec.Persona, err = l.cat.personaQ(ctx, q, rec.Game.PersonaKey); err != nil {
			return rec, err
		}
		if rec.Characters, err = l.cat.charactersQ(ctx, q, rec.Game.WorldKey); err != nil {
			return rec, &ports.ReadError{Record: failure.RecordCharacter, Err: err}
		}
		if rec.Settings, err = loadSettings(ctx, q, l.db.sealer, l.db.skipAPIKeys); err != nil {
			return rec, err
		}
		if rec.Story, err = loadStory(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.MemoryEntries, err = loadMemory(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.CardChanges, err = loadCards(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.HistoryCuts, err = loadHistoryCuts(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.PlayerChanges, err = loadPlayerChanges(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.LLMMessages, err = loadCalls(ctx, q, "WHERE game_id=?", []any{id}, "ORDER BY id ASC"); err != nil {
			return rec, err
		}
		for _, slot := range rec.Game.Settings.Presets.Slots() {
			p, err := l.cat.presetQ(ctx, q, slot.ID)
			if errors.Is(err, errtext.ErrNotFound) {
				continue
			}
			if err != nil {
				return rec, err
			}
			rec.Presets = append(rec.Presets, p)
		}
		return rec, nil
	})
}

func (l *ledgerStore) GameFileRecords(ctx context.Context, id ident.GameID) (ports.GameFileRecords, error) {
	return view(ctx, l.db, func(q queryer) (rec ports.GameFileRecords, err error) {
		if rec.Game, err = loadGame(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.World, err = l.cat.worldQ(ctx, q, rec.Game.WorldKey); err != nil {
			return rec, err
		}
		persona, err := l.cat.personaQ(ctx, q, rec.Game.PersonaKey)
		if err != nil {
			return rec, err
		}
		if rec.Characters, err = l.cat.charactersQ(ctx, q, rec.Game.WorldKey); err != nil {
			return rec, &ports.ReadError{Record: failure.RecordCharacter, Err: err}
		}
		allPersonas, err := l.cat.personasQ(ctx, q)
		if err != nil {
			return rec, &ports.ReadError{Record: failure.RecordPersona, Err: err}
		}
		for _, p := range allPersonas {
			if p.WorldKey == rec.Game.WorldKey {
				rec.WorldPersonas = append(rec.WorldPersonas, p)
			}
		}
		if persona.WorldKey == "" || persona.WorldKey != rec.Game.WorldKey {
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
				img, err := loadImage(ctx, q, hash)
				if err != nil {
					return err
				}
				rec.Images[hash] = img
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
		if rec.Dock, err = loadDock(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.Story, err = loadStory(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.RewriteChats, err = loadAllChats(ctx, q, id); err != nil {
			return rec, err
		}
		if rec.MemoryEntries, err = loadMemory(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.CardChanges, err = loadCards(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.HistoryCuts, err = loadHistoryCuts(ctx, q, id, false); err != nil {
			return rec, err
		}
		if rec.PlayerChanges, err = loadPlayerChanges(ctx, q, id); err != nil {
			return rec, err
		}
		seenPresets := map[ident.PresetID]bool{}
		for _, slot := range rec.Game.Settings.Presets.Slots() {
			if slot.ID == "" || seenPresets[slot.ID] {
				continue
			}
			seenPresets[slot.ID] = true
			p, err := l.cat.presetQ(ctx, q, slot.ID)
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
	})
}
