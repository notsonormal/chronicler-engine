package ports

import (
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type SwipeRewriteChat struct {
	MessageID  ident.MessageID
	SwipeIndex int
	Requests   []story.RewriteRequest
}

type GameFileRecords struct {
	Game          story.Game
	World         world.World
	Characters    []world.Character
	WorldPersonas []world.Persona
	FreePersona   *world.Persona
	Presets       []preset.Preset
	Dock          story.Dock
	Story         []story.Message
	RewriteChats  []SwipeRewriteChat
	MemoryEntries []story.MemoryEntry
	CardChanges   []story.CardChange
	HistoryCuts   []story.HistoryCutRecord
	PlayerChanges []story.PlayerChange
}

type ImportedCardChange struct {
	Change    story.NewCardChange
	Undone    bool
	CreatedAt time.Time
}

type ImportedHistoryCut struct {
	Cut       story.NewHistoryCutRecord
	CreatedAt time.Time
}

type ImportedSwipe struct {
	Swipe         story.NewSwipe
	Edited        bool
	RewriteChat   []story.RewriteRequest
	MemoryEntries []story.NewMemoryEntry
	CardChanges   []ImportedCardChange
	HistoryCuts   []ImportedHistoryCut
}

type ImportedMessage struct {
	SourceID         ident.MessageID
	Kind             story.MessageKind
	Timestamp        time.Time
	ActiveSwipeIndex int
	Swipes           []ImportedSwipe
}

type GameImport struct {
	ReuseWorld    bool
	World         WorldImport
	FreePersona   *world.Persona
	Presets       []preset.Preset
	Game          story.Game
	Dock          story.Dock
	Messages      []ImportedMessage
	PlayerChanges []story.PlayerChange
}

func (imp GameImport) Validate() error {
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
	if !imp.ReuseWorld {
		if err := imp.World.Validate(); err != nil {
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

func ValidateSwipeStateMessageRefs(msgID ident.MessageID, swipeIdx int, st story.SwipeState, msgIDs map[ident.MessageID]bool) error {
	for id, ref := range st.LoadedEntries.Characters {
		if ref != 0 && !msgIDs[ref] {
			return fmt.Errorf("%w: message %d swipe %d loaded character %q references unknown message %d", errtext.ErrInvalidInput, msgID, swipeIdx, id, ref)
		}
	}
	for k, ref := range st.LoadedEntries.Lore {
		if ref != 0 && !msgIDs[ref] {
			return fmt.Errorf("%w: message %d swipe %d loaded lore %q references unknown message %d", errtext.ErrInvalidInput, msgID, swipeIdx, k, ref)
		}
	}
	for k, obj := range st.Objectives {
		if obj.StartedAt != nil && *obj.StartedAt != 0 && !msgIDs[*obj.StartedAt] {
			return fmt.Errorf("%w: message %d swipe %d objective %q started_at references unknown message %d", errtext.ErrInvalidInput, msgID, swipeIdx, k, *obj.StartedAt)
		}
		if obj.EndedAt != nil && *obj.EndedAt != 0 && !msgIDs[*obj.EndedAt] {
			return fmt.Errorf("%w: message %d swipe %d objective %q ended_at references unknown message %d", errtext.ErrInvalidInput, msgID, swipeIdx, k, *obj.EndedAt)
		}
	}
	return nil
}

func validateSwipeRefs(msgID ident.MessageID, swipeIdx int, sw ImportedSwipe, msgIDs map[ident.MessageID]bool) error {
	if err := ValidateSwipeStateMessageRefs(msgID, swipeIdx, sw.Swipe.State, msgIDs); err != nil {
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

func RemapSwipeState(st story.SwipeState, idMap map[ident.MessageID]ident.MessageID) story.SwipeState {
	out := story.CloneSwipeState(st)
	for id, oldRef := range out.LoadedEntries.Characters {
		if oldRef != 0 {
			out.LoadedEntries.Characters[id] = idMap[oldRef]
		}
	}
	for k, oldRef := range out.LoadedEntries.Lore {
		if oldRef != 0 {
			out.LoadedEntries.Lore[k] = idMap[oldRef]
		}
	}
	for k, obj := range out.Objectives {
		if obj.StartedAt != nil {
			v := *obj.StartedAt
			if v != 0 {
				v = idMap[v]
			}
			obj.StartedAt = &v
		}
		if obj.EndedAt != nil {
			v := *obj.EndedAt
			if v != 0 {
				v = idMap[v]
			}
			obj.EndedAt = &v
		}
		out.Objectives[k] = obj
	}
	return out
}

func RemapMemoryEntry(e story.NewMemoryEntry, idMap map[ident.MessageID]ident.MessageID) story.NewMemoryEntry {
	out := e
	out.TookPart = append([]string(nil), e.TookPart...)
	out.Others = append([]string(nil), e.Others...)
	if out.FirstMessageID != 0 {
		out.FirstMessageID = idMap[out.FirstMessageID]
	}
	if out.LastMessageID != 0 {
		out.LastMessageID = idMap[out.LastMessageID]
	}
	return out
}

func RemapCardChange(c story.NewCardChange, idMap map[ident.MessageID]ident.MessageID) story.NewCardChange {
	out := c
	if out.SourceMessageID != 0 {
		if mapped, ok := idMap[out.SourceMessageID]; ok {
			out.SourceMessageID = mapped
		} else {
			out.SourceMessageID = 0
		}
	}
	return out
}

func RemapHistoryCut(c story.NewHistoryCutRecord, idMap map[ident.MessageID]ident.MessageID) story.NewHistoryCutRecord {
	out := c
	if len(c.DroppedLoreIDs) > 0 {
		out.DroppedLoreIDs = append([]ident.LoreKey(nil), c.DroppedLoreIDs...)
	} else {
		out.DroppedLoreIDs = nil
	}
	if len(c.DroppedCharacterIDs) > 0 {
		out.DroppedCharacterIDs = append([]ident.CharacterID(nil), c.DroppedCharacterIDs...)
	} else {
		out.DroppedCharacterIDs = nil
	}
	if mapped, ok := idMap[out.FirstLeftMessageID]; ok {
		out.FirstLeftMessageID = mapped
	}
	if mapped, ok := idMap[out.LastLeftMessageID]; ok {
		out.LastLeftMessageID = mapped
	}
	return out
}
