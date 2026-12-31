package story

import (
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func ValidateSwipeStateMessageRefs(msgID ident.MessageID, swipeIdx int, st SwipeState, msgIDs map[ident.MessageID]bool) error {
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

func RemapSwipeState(st SwipeState, idMap map[ident.MessageID]ident.MessageID) SwipeState {
	out := CloneSwipeState(st)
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

func RemapMemoryEntry(e NewMemoryEntry, idMap map[ident.MessageID]ident.MessageID) NewMemoryEntry {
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

func RemapCardChange(c NewCardChange, idMap map[ident.MessageID]ident.MessageID) NewCardChange {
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

func RemapHistoryCut(c NewHistoryCutRecord, idMap map[ident.MessageID]ident.MessageID) NewHistoryCutRecord {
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
