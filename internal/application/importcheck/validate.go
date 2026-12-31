// Package importcheck validates WorldImport and GameImport payloads before storage writes.
package importcheck

import (
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func ValidateWorldImport(imp ports.WorldImport) error {
	if imp.World.Key == "" {
		return fmt.Errorf("%w: world key is empty", errtext.ErrInvalidInput)
	}
	seenChars := make(map[ident.CharacterID]bool, len(imp.Characters))
	for _, ch := range imp.Characters {
		if ch.ID == "" || ch.WorldKey != imp.World.Key {
			return fmt.Errorf("%w: character needs the imported world key and an id", errtext.ErrInvalidInput)
		}
		if seenChars[ch.ID] {
			return fmt.Errorf("%w: duplicate character %q", errtext.ErrInvalidInput, ch.ID)
		}
		seenChars[ch.ID] = true
	}
	seenPers := make(map[ident.PersonaKey]bool, len(imp.Personas))
	for _, p := range imp.Personas {
		if p.Key == "" || p.WorldKey != imp.World.Key {
			return fmt.Errorf("%w: persona needs the imported world key and a key", errtext.ErrInvalidInput)
		}
		if seenPers[p.Key] {
			return fmt.Errorf("%w: duplicate persona %q", errtext.ErrInvalidInput, p.Key)
		}
		seenPers[p.Key] = true
	}
	for _, img := range imp.Images {
		if err := img.Validate(); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
	}
	return nil
}

func ValidateGameImport(imp ports.GameImport) error {
	if imp.Game.WorldKey == "" {
		return fmt.Errorf("%w: game world key is empty", errtext.ErrInvalidInput)
	}
	if imp.Game.PersonaKey == "" {
		return fmt.Errorf("%w: game persona key is empty", errtext.ErrInvalidInput)
	}
	if strings.TrimSpace(imp.Game.Name) == "" || strings.TrimSpace(imp.Game.DisplayName) == "" {
		return fmt.Errorf("%w: game name and display name must not be empty", errtext.ErrInvalidInput)
	}
	if _, err := story.ParseNarratorMode(string(imp.Game.Settings.NarratorMode)); err != nil {
		return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
	}
	if _, err := story.ParsePerspective(string(imp.Game.Settings.Perspective)); err != nil {
		return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
	}
	if _, err := story.ParseTense(string(imp.Game.Settings.Tense)); err != nil {
		return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
	}
	if imp.Game.Settings.Nudges != "" {
		if _, err := story.ParseNudgesMode(string(imp.Game.Settings.Nudges)); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
	}
	if imp.Game.Settings.Events != "" {
		if _, err := story.ParseEventsMode(string(imp.Game.Settings.Events)); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
	}
	if !imp.ReuseWorld {
		if err := ValidateWorldImport(imp.World); err != nil {
			return err
		}
		if imp.World.World.Key != imp.Game.WorldKey {
			return fmt.Errorf("%w: imported world key %q does not match game world key %q", errtext.ErrInvalidInput, imp.World.World.Key, imp.Game.WorldKey)
		}
	} else {
		for _, img := range imp.World.Images {
			if err := img.Validate(); err != nil {
				return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
			}
		}
	}
	if imp.FreePersona != nil {
		if imp.FreePersona.Key == "" || imp.FreePersona.WorldKey != "" {
			return fmt.Errorf("%w: free persona requires a key and empty world key", errtext.ErrInvalidInput)
		}
		if imp.FreePersona.Key != imp.Game.PersonaKey {
			return fmt.Errorf("%w: free persona key %q does not match game persona key %q", errtext.ErrInvalidInput, imp.FreePersona.Key, imp.Game.PersonaKey)
		}
	}
	seenPresets := make(map[ident.PresetID]bool, len(imp.Presets))
	for _, p := range imp.Presets {
		if p.IsDefault {
			return fmt.Errorf("%w: imported preset %q cannot be marked default", errtext.ErrInvalidInput, p.ID)
		}
		if p.ID == "" || strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("%w: imported preset requires id and name", errtext.ErrInvalidInput)
		}
		if seenPresets[p.ID] {
			return fmt.Errorf("%w: duplicate imported preset %q", errtext.ErrInvalidInput, p.ID)
		}
		seenPresets[p.ID] = true
		if err := p.Validate(); err != nil {
			return fmt.Errorf("%w: preset %q: %w", errtext.ErrInvalidInput, p.ID, err)
		}
	}
	if len(imp.Messages) == 0 {
		return fmt.Errorf("%w: game must contain at least one message", errtext.ErrInvalidInput)
	}
	msgIDs := make(map[ident.MessageID]bool, len(imp.Messages))
	for _, m := range imp.Messages {
		if m.SourceID <= 0 {
			return fmt.Errorf("%w: message source id must be positive", errtext.ErrInvalidInput)
		}
		if msgIDs[m.SourceID] {
			return fmt.Errorf("%w: duplicate message source id %d", errtext.ErrInvalidInput, m.SourceID)
		}
		msgIDs[m.SourceID] = true
	}
	for _, m := range imp.Messages {
		if !story.ValidMessageKind(m.Kind) {
			return fmt.Errorf("%w: invalid message kind %q", errtext.ErrInvalidInput, m.Kind)
		}
		if len(m.Swipes) == 0 {
			return fmt.Errorf("%w: message %d has no swipes", errtext.ErrInvalidInput, m.SourceID)
		}
		if m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
			return fmt.Errorf("%w: message %d active swipe index %d out of range", errtext.ErrInvalidInput, m.SourceID, m.ActiveSwipeIndex)
		}
		for si, sw := range m.Swipes {
			if err := validateSwipeRefs(m.SourceID, si, sw, msgIDs); err != nil {
				return err
			}
		}
	}
	type playerSlot struct {
		targetKind  story.CardTargetKind
		targetID    ident.CharacterID
		field       story.CardField
		partnerKind story.CardTargetKind
		partnerID   ident.CharacterID
	}
	seenPlayerSlots := make(map[playerSlot]bool, len(imp.PlayerChanges))
	for _, pc := range imp.PlayerChanges {
		if err := pc.Validate(); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
		slot := playerSlot{
			targetKind:  pc.TargetKind,
			targetID:    pc.TargetID,
			field:       pc.Field,
			partnerKind: pc.PartnerKind,
			partnerID:   pc.PartnerID,
		}
		if seenPlayerSlots[slot] {
			return fmt.Errorf("%w: duplicate player change for %s/%q/%s", errtext.ErrInvalidInput, pc.TargetKind, pc.TargetID, pc.Field)
		}
		seenPlayerSlots[slot] = true
	}
	return nil
}

func validateSwipeRefs(msgID ident.MessageID, swipeIdx int, sw ports.ImportedSwipe, msgIDs map[ident.MessageID]bool) error {
	if err := story.ValidateSwipeStateMessageRefs(msgID, swipeIdx, sw.Swipe.State, msgIDs); err != nil {
		return err
	}
	for ri, req := range sw.RewriteChat {
		if req.ShownDraft < -1 || req.ShownDraft >= len(req.Drafts) {
			return fmt.Errorf("%w: message %d swipe %d request %d shown_draft %d out of range", errtext.ErrInvalidInput, msgID, swipeIdx, ri, req.ShownDraft)
		}
	}
	for _, me := range sw.MemoryEntries {
		if me.FirstMessageID != 0 && !msgIDs[me.FirstMessageID] {
			return fmt.Errorf("%w: message %d swipe %d memory entry references unknown first_message_id %d", errtext.ErrInvalidInput, msgID, swipeIdx, me.FirstMessageID)
		}
		if me.LastMessageID != 0 && !msgIDs[me.LastMessageID] {
			return fmt.Errorf("%w: message %d swipe %d memory entry references unknown last_message_id %d", errtext.ErrInvalidInput, msgID, swipeIdx, me.LastMessageID)
		}
	}
	for _, cc := range sw.CardChanges {
		if _, err := cc.Change.Checked(story.OriginMemoryWriter); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
		if cc.Change.SourceMessageID != 0 && !msgIDs[cc.Change.SourceMessageID] {
			return fmt.Errorf("%w: message %d swipe %d card change references unknown source_message_id %d", errtext.ErrInvalidInput, msgID, swipeIdx, cc.Change.SourceMessageID)
		}
	}
	for _, hc := range sw.HistoryCuts {
		if err := hc.Cut.Validate(); err != nil {
			return fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
		if !msgIDs[hc.Cut.FirstLeftMessageID] {
			return fmt.Errorf("%w: message %d swipe %d history cut references unknown first_left_message_id %d", errtext.ErrInvalidInput, msgID, swipeIdx, hc.Cut.FirstLeftMessageID)
		}
		if !msgIDs[hc.Cut.LastLeftMessageID] {
			return fmt.Errorf("%w: message %d swipe %d history cut references unknown last_left_message_id %d", errtext.ErrInvalidInput, msgID, swipeIdx, hc.Cut.LastLeftMessageID)
		}
	}
	return nil
}
