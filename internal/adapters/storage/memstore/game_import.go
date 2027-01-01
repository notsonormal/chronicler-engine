package memstore

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *memStore) ImportGame(_ context.Context, imp ports.GameImport) (ident.GameID, error) {
	if err := importcheck.ValidateGameImport(imp); err != nil {
		return 0, err
	}

	var wCopy world.World
	var charsCopy []world.Character
	var persCopy []world.Persona
	if !imp.ReuseWorld {
		wCopy = imp.World.World.Clone()
		wCopy.Characters = nil
		charsCopy = make([]world.Character, 0, len(imp.World.Characters))
		for _, ch := range imp.World.Characters {
			charsCopy = append(charsCopy, ch.Clone())
		}
		persCopy = make([]world.Persona, 0, len(imp.World.Personas))
		for _, p := range imp.World.Personas {
			persCopy = append(persCopy, p.Clone())
		}
	}
	imgsCopy := make([]world.Image, 0, len(imp.World.Images))
	for _, img := range imp.World.Images {
		cp := world.Image{
			Hash:     img.Hash,
			MIMEType: img.MIMEType,
			Data:     slices.Clone(img.Data),
		}
		imgsCopy = append(imgsCopy, cp)
	}

	var freePersonaCopy *world.Persona
	if imp.FreePersona != nil {
		cp := imp.FreePersona.Clone()
		freePersonaCopy = &cp
	}

	presetsCopy := make([]preset.Preset, len(imp.Presets))
	for i, pr := range imp.Presets {
		presetsCopy[i] = pr.Clone()
		presetsCopy[i].IsDefault = false
	}

	var gid ident.GameID
	err := s.write(func() (bool, error) {
		now := s.now()
		for _, existing := range s.games.Games {
			if existing.Game.Name == imp.Game.Name {
				return false, &ports.ImportCollisionError{Record: failure.RecordGame, Key: imp.Game.Name, Err: errtext.ErrDuplicateName}
			}
		}

		if !imp.ReuseWorld {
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
		} else if !s.worldVisibleLocked(imp.Game.WorldKey) {
			return false, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
		}

		if freePersonaCopy != nil {
			if err := s.checkPersonaFreeLocked(freePersonaCopy.Key); err != nil {
				return false, err
			}
			if err := s.checkImageRefsLocked(imgsCopy, freePersonaCopy.UploadedImageRefs()); err != nil {
				return false, err
			}
		}

		var resolvedPersona world.Persona
		foundPersona := false
		if freePersonaCopy != nil && freePersonaCopy.Key == imp.Game.PersonaKey {
			resolvedPersona = *freePersonaCopy
			foundPersona = true
		}
		if !foundPersona && !imp.ReuseWorld {
			for _, p := range persCopy {
				if p.Key == imp.Game.PersonaKey {
					resolvedPersona = p
					foundPersona = true
					break
				}
			}
		}
		if !foundPersona {
			var perErr error
			resolvedPersona, perErr = s.personaLocked(imp.Game.PersonaKey)
			if perErr != nil {
				return false, perErr
			}
		}
		if err := importcheck.CheckPersonaWorld(resolvedPersona, imp.Game.WorldKey); err != nil {
			return false, err
		}

		batchPresetNames := make(map[preset.Type][]preset.Preset)
		batchPresetsByID := make(map[ident.PresetID]preset.Preset, len(presetsCopy))
		for _, pr := range presetsCopy {
			if _, shipped := s.shippedPresets[pr.ID]; shipped {
				return false, &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(pr.ID), Err: errtext.ErrDuplicateName}
			}
			if _, dup := s.presets[pr.ID]; dup {
				return false, &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(pr.ID), Err: errtext.ErrDuplicateName}
			}
			if err := s.ensurePresetNameAvailableLocked(pr); err != nil {
				return false, &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(pr.ID), Err: errtext.ErrDuplicateName}
			}
			if !preset.NameAvailable(batchPresetNames[pr.Type], pr.Type, pr.Name, "") {
				return false, &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(pr.ID), Err: errtext.ErrDuplicateName}
			}
			batchPresetNames[pr.Type] = append(batchPresetNames[pr.Type], pr)
			batchPresetsByID[pr.ID] = pr
		}
		if err := imp.Game.Settings.Presets.Check(imp.Game.Settings.NarratorMode, s.presetLookup(batchPresetsByID)); err != nil {
			return false, err
		}

		nextSeqs := s.games.Seqs
		nextSeqs.Game++
		gid = nextSeqs.Game

		newMsgIDs := make([]ident.MessageID, len(imp.Messages))
		for i := range imp.Messages {
			nextSeqs.Msg++
			newMsgIDs[i] = nextSeqs.Msg
		}
		prep, err := importcheck.PrepareGameRecords(imp, newMsgIDs, now)
		if err != nil {
			return false, err
		}

		g := cloneGame(prep.Game)
		g.ID = gid

		msgs := make([]story.Message, len(prep.Messages))
		chats := map[chatKey]story.RewriteChat{}
		var mems []story.MemoryEntry
		var cards []story.CardChange
		var cuts []story.HistoryCutRecord

		for i, m := range prep.Messages {
			newMsgID := newMsgIDs[i]
			swipes := make([]story.Swipe, len(m.Swipes))
			for swIdx, sw := range m.Swipes {
				stored := storedSwipe(swIdx, sw.Swipe)
				stored.Edited = sw.Edited
				swipes[swIdx] = stored

				if len(sw.RewriteChat) > 0 {
					reqs := make([]story.RewriteRequest, len(sw.RewriteChat))
					for ri, req := range sw.RewriteChat {
						nextSeqs.Req++
						reqID := nextSeqs.Req
						drafts := make([]story.Draft, len(req.Drafts))
						for di, d := range req.Drafts {
							nextSeqs.Draft++
							drafts[di] = story.Draft{
								ID:        nextSeqs.Draft,
								Text:      d.Text,
								Used:      d.Used,
								CreatedAt: d.CreatedAt,
							}
						}
						reqs[ri] = story.RewriteRequest{
							ID:         reqID,
							Text:       req.Text,
							ShownDraft: req.ShownDraft,
							Drafts:     drafts,
						}
					}
					chats[chatKey{newMsgID, swIdx}] = story.RewriteChat{
						MessageID: newMsgID,
						Requests:  reqs,
					}
				}

				for _, me := range sw.MemoryEntries {
					nextSeqs.Mem++
					mems = append(mems, cloneMemoryEntry(story.MemoryEntry{
						ID:               nextSeqs.Mem,
						OwningMessageID:  newMsgID,
						OwningSwipeIndex: swIdx,
						FirstMessageID:   me.FirstMessageID,
						LastMessageID:    me.LastMessageID,
						StoryTime:        me.StoryTime,
						Place:            me.Place,
						TookPart:         me.TookPart,
						Others:           me.Others,
						WhatHappened:     me.WhatHappened,
						Position:         me.Position,
					}))
				}

				for _, cc := range sw.CardChanges {
					nextSeqs.Card++
					mid := newMsgID
					si := swIdx
					c := cc.Change
					cards = append(cards, cloneCardChange(story.CardChange{
						ID:               nextSeqs.Card,
						GameID:           gid,
						OwningMessageID:  &mid,
						OwningSwipeIndex: &si,
						Origin:           c.Origin,
						SourceMessageID:  c.SourceMessageID,
						TargetKind:       c.TargetKind,
						TargetID:         c.TargetID,
						TargetName:       c.TargetName,
						Field:            c.Field,
						PartnerKind:      c.PartnerKind,
						PartnerID:        c.PartnerID,
						PartnerName:      c.PartnerName,
						ReplacedText:     c.ReplacedText,
						NewText:          c.NewText,
						Undone:           cc.Undone,
						CreatedAt:        cc.CreatedAt,
					}))
				}

				for _, hc := range sw.HistoryCuts {
					nextSeqs.HistoryCut++
					c := hc.Cut
					cuts = append(cuts, cloneHistoryCutRecord(story.HistoryCutRecord{
						ID:                  nextSeqs.HistoryCut,
						GameID:              gid,
						OwningMessageID:     newMsgID,
						OwningSwipeIndex:    swIdx,
						FirstLeftMessageID:  c.FirstLeftMessageID,
						LastLeftMessageID:   c.LastLeftMessageID,
						DroppedLoreIDs:      c.DroppedLoreIDs,
						DroppedCharacterIDs: c.DroppedCharacterIDs,
						CreatedAt:           hc.CreatedAt,
					}))
				}
			}
			msgs[i] = story.Message{
				ID:               newMsgID,
				GameID:           gid,
				Kind:             m.Kind,
				Timestamp:        m.Timestamp,
				ActiveSwipeIndex: m.ActiveSwipeIndex,
				Swipes:           swipes,
			}
		}

		var playerChanges []story.PlayerChange
		if len(prep.PlayerChanges) > 0 {
			playerChanges = make([]story.PlayerChange, 0, len(prep.PlayerChanges))
			for _, pc := range prep.PlayerChanges {
				nextSeqs.PlayerCard++
				cp := clonePlayerChange(pc)
				cp.ID = nextSeqs.PlayerCard
				cp.GameID = gid
				playerChanges = append(playerChanges, cp)
			}
		}

		rec := &gameRec{
			Game:          g,
			Dock:          cloneDock(imp.Dock),
			Messages:      msgs,
			Chats:         chats,
			Memories:      mems,
			Cards:         cards,
			HistoryCuts:   cuts,
			PlayerChanges: playerChanges,
		}
		rec.bytes = gameRecBytes(rec)
		addBytes := rec.bytes
		for _, img := range imgsCopy {
			if _, exists := s.images[img.Hash]; !exists {
				addBytes += imageBytes(img)
			}
		}
		if !imp.ReuseWorld {
			addBytes += wCopy.Bytes()
			for _, ch := range charsCopy {
				addBytes += charBytes(ch)
			}
			for _, p := range persCopy {
				addBytes += personaBytes(p)
			}
		}
		if freePersonaCopy != nil {
			addBytes += personaBytes(*freePersonaCopy)
		}
		for _, pr := range presetsCopy {
			addBytes += presetBytes(pr)
		}
		takeRoom := s.checkLimitLocked
		if !imp.ReuseWorld {
			takeRoom = func(delta int64, written ...string) error {
				return s.forgetHistoryLocked(wCopy.Key, delta, written...)
			}
		}
		if err := takeRoom(addBytes, importedRefs(imgsCopy)...); err != nil {
			return false, err
		}

		s.games.Seqs = nextSeqs
		s.putImagesLocked(imgsCopy)
		if !imp.ReuseWorld {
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
		}
		if freePersonaCopy != nil {
			s.personas[freePersonaCopy.Key] = *freePersonaCopy
			s.personasBytes += personaBytes(*freePersonaCopy)
		}
		for _, pr := range presetsCopy {
			s.presets[pr.ID] = pr
			s.presetsBytes += presetBytes(pr)
		}
		s.games.Games[gid] = rec
		s.gamesBytes += rec.bytes
		s.games.InitialGameID = gid
		s.games.HasInitial = true
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return gid, nil
}
