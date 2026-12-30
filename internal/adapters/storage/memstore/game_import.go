package memstore

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *memStore) ImportGame(_ context.Context, imp ports.GameImport) (ident.GameID, error) {
	if err := imp.Validate(); err != nil {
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
	newImgHashes := make(map[string]bool, len(imp.World.Images))
	for _, img := range imp.World.Images {
		cp := world.Image{
			Hash:     img.Hash,
			MIMEType: img.MIMEType,
			Data:     slices.Clone(img.Data),
		}
		imgsCopy = append(imgsCopy, cp)
		newImgHashes[cp.Hash] = true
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
		} else if !s.worldVisibleLocked(imp.Game.WorldKey) {
			return false, &ports.ReadError{Record: failure.RecordWorld, Err: errtext.ErrNotFound}
		}

		if freePersonaCopy != nil {
			if err := s.checkPersonaFreeLocked(freePersonaCopy.Key); err != nil {
				return false, err
			}
			if err := s.checkImageRefsLocked(newImgHashes, cardRefs(freePersonaCopy.CardSheet)); err != nil {
				return false, err
			}
		}

		// Verify Persona exists (after applying World/FreePersona in-batch) and fits World.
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
		if !resolvedPersona.FitsWorld(imp.Game.WorldKey) {
			return false, fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, imp.Game.PersonaKey, imp.Game.WorldKey)
		}

		// Check preset IDs, names, and Game settings preset bundle before any mutation.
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
		if err := s.checkBundleWithBatchLocked(imp.Game.Settings.Presets, imp.Game.Settings.NarratorMode, batchPresetsByID); err != nil {
			return false, err
		}

		// Validate all card changes before mutating state.
		for _, m := range imp.Messages {
			for _, sw := range m.Swipes {
				for _, cc := range sw.CardChanges {
					if _, err := cc.Change.Checked(story.OriginMemoryWriter); err != nil {
						return false, bad("%v", err)
					}
				}
			}
		}
		for _, cc := range imp.ManualChanges {
			if _, err := cc.Change.Checked(story.OriginPlayer); err != nil {
				return false, bad("%v", err)
			}
		}

		// All checks passed; build the gameRec and enforce the storage limit before mutating state.
		nextSeqs := s.games.Seqs
		nextSeqs.Game++
		gid = nextSeqs.Game
		g := cloneGame(imp.Game)
		g.ID = gid
		g.DisplayName = strings.TrimSpace(imp.Game.DisplayName)
		if imp.Game.CreatedAt.IsZero() {
			g.CreatedAt = now
		} else {
			g.CreatedAt = normTime(imp.Game.CreatedAt)
		}
		if imp.Game.UpdatedAt.IsZero() {
			g.UpdatedAt = g.CreatedAt
		} else {
			g.UpdatedAt = normTime(imp.Game.UpdatedAt)
		}

		msgIDMap := make(map[ident.MessageID]ident.MessageID, len(imp.Messages))
		newMsgIDs := make([]ident.MessageID, len(imp.Messages))
		for i, m := range imp.Messages {
			nextSeqs.Msg++
			newMsgIDs[i] = nextSeqs.Msg
			msgIDMap[m.SourceID] = newMsgIDs[i]
		}

		msgs := make([]story.Message, len(imp.Messages))
		chats := map[chatKey]story.RewriteChat{}
		var mems []story.MemoryEntry
		var cards []story.CardChange

		for i, m := range imp.Messages {
			newMsgID := newMsgIDs[i]
			ts := now
			if !m.Timestamp.IsZero() {
				ts = normTime(m.Timestamp)
			}
			swipes := make([]story.Swipe, len(m.Swipes))
			for swIdx, sw := range m.Swipes {
				ns := sw.Swipe
				ns.State = ports.RemapSwipeState(sw.Swipe.State, msgIDMap)
				swipes[swIdx] = storedSwipe(swIdx, ns)

				if len(sw.RewriteChat) > 0 {
					reqs := make([]story.RewriteRequest, len(sw.RewriteChat))
					for ri, req := range sw.RewriteChat {
						nextSeqs.Req++
						reqID := nextSeqs.Req
						drafts := make([]story.Draft, len(req.Drafts))
						for di, d := range req.Drafts {
							nextSeqs.Draft++
							dt := now
							if !d.CreatedAt.IsZero() {
								dt = normTime(d.CreatedAt)
							}
							drafts[di] = story.Draft{
								ID:        nextSeqs.Draft,
								Text:      d.Text,
								Used:      d.Used,
								CreatedAt: dt,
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

				for _, rawMem := range sw.MemoryEntries {
					me := ports.RemapMemoryEntry(rawMem, msgIDMap)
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
					checked, _ := ports.RemapCardChange(cc.Change, msgIDMap).Checked(story.OriginMemoryWriter)
					nextSeqs.Card++
					ct := now
					if !cc.CreatedAt.IsZero() {
						ct = normTime(cc.CreatedAt)
					}
					mid := newMsgID
					si := swIdx
					cards = append(cards, cloneCardChange(story.CardChange{
						ID:               nextSeqs.Card,
						GameID:           gid,
						OwningMessageID:  &mid,
						OwningSwipeIndex: &si,
						Origin:           checked.Origin,
						SourceMessageID:  checked.SourceMessageID,
						TargetKind:       checked.TargetKind,
						TargetID:         checked.TargetID,
						TargetName:       checked.TargetName,
						Field:            checked.Field,
						PartnerKind:      checked.PartnerKind,
						PartnerID:        checked.PartnerID,
						PartnerName:      checked.PartnerName,
						ReplacedText:     checked.ReplacedText,
						NewText:          checked.NewText,
						CreatedAt:        ct,
					}))
				}
			}
			msgs[i] = story.Message{
				ID:               newMsgID,
				GameID:           gid,
				Kind:             m.Kind,
				Timestamp:        ts,
				ActiveSwipeIndex: m.ActiveSwipeIndex,
				Swipes:           swipes,
			}
		}

		for _, cc := range imp.ManualChanges {
			checked, _ := ports.RemapCardChange(cc.Change, msgIDMap).Checked(story.OriginPlayer)
			nextSeqs.Card++
			ct := now
			if !cc.CreatedAt.IsZero() {
				ct = normTime(cc.CreatedAt)
			}
			cards = append(cards, cloneCardChange(story.CardChange{
				ID:              nextSeqs.Card,
				GameID:          gid,
				Origin:          checked.Origin,
				SourceMessageID: checked.SourceMessageID,
				TargetKind:      checked.TargetKind,
				TargetID:        checked.TargetID,
				TargetName:      checked.TargetName,
				Field:           checked.Field,
				PartnerKind:     checked.PartnerKind,
				PartnerID:       checked.PartnerID,
				PartnerName:     checked.PartnerName,
				ReplacedText:    checked.ReplacedText,
				NewText:         checked.NewText,
				CreatedAt:       ct,
			}))
		}

		rec := &gameRec{
			Game:     g,
			Dock:     cloneDock(imp.Dock),
			Messages: msgs,
			Chats:    chats,
			Memories: mems,
			Cards:    cards,
		}
		rec.bytes = gameRecBytes(rec)
		addBytes := rec.bytes
		for _, img := range imgsCopy {
			if _, exists := s.images[img.Hash]; !exists {
				addBytes += imageBytes(img)
			}
		}
		if !imp.ReuseWorld {
			addBytes += worldBytes(wCopy)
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
		if err := s.checkLimitLocked(addBytes); err != nil {
			return false, err
		}

		s.games.Seqs = nextSeqs
		s.putImportedImagesLocked(imgsCopy)
		if !imp.ReuseWorld {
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
		s.games.ActiveID = gid
		s.games.HasActive = true
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return gid, nil
}
