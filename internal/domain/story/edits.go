package story

import (
	"errors"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// ErrEmptyMessageText reports an attempt to save empty or whitespace-only Message text on Edit.
var ErrEmptyMessageText = errors.New("message text cannot be empty")

// ValidateEditText rejects empty or whitespace-only text for a Message edit.
func ValidateEditText(text string) error {
	if strings.TrimSpace(text) == "" {
		return ErrEmptyMessageText
	}
	return nil
}

// IsNarrationKind reports whether k is an opening, main or event Narration.
func IsNarrationKind(k MessageKind) bool {
	return k == MessageOpeningNarration || k == MessageNarration || k == MessageEventNarration
}

// HasRetry reports whether a Message of kind k may be retried (only model-written Messages).
func HasRetry(k MessageKind) bool {
	return k == MessageOpeningNarration || k == MessageNarration || k == MessageEventNarration || k == MessageImpersonateInput
}

// HasRetrigger reports whether a Message of kind k may offer Retrigger when its active Swipe
// state holds an event record.
func HasRetrigger(k MessageKind) bool {
	return k == MessageOpeningNarration || k == MessageNarration || k == MessageImpersonateInput
}

// CanDeleteLast reports whether deleting the last Message leaves at least one Message.
func CanDeleteLast(count int) bool { return count > 1 }

// openingStart is the Scenario Swipe that a Retry of the opening starts from: the authored one at
// or before the active Swipe.
func openingStart(m Message) Swipe {
	for i := m.ActiveSwipeIndex; i > 0; i-- {
		if m.Swipes[i].Authored {
			return m.Swipes[i]
		}
	}
	return m.Swipes[0]
}

// CloneEventRecord returns a copy of r, or nil when r is nil.
func CloneEventRecord(r *EventRecord) *EventRecord {
	if r == nil {
		return nil
	}
	cp := *r
	return &cp
}

// CloneSwipeState returns a deep copy of s.
func CloneSwipeState(s SwipeState) SwipeState {
	out := s
	out.AddedRooms = make(map[ident.RoomID]AddedRoom, len(s.AddedRooms))
	for id, room := range s.AddedRooms {
		out.AddedRooms[id] = room
	}
	out.CharactersPresent = slices.Clone(s.CharactersPresent)
	out.Encounters = make(map[ident.CharacterID]Encounter, len(s.Encounters))
	for id, e := range s.Encounters {
		out.Encounters[id] = e
	}
	out.FiredTriggers = slices.Clone(s.FiredTriggers)
	out.EventRecord = CloneEventRecord(s.EventRecord)
	out.Objectives = s.Objectives.Clone()
	out.NudgeFirstShown = make(map[ident.TriggerKey]int, len(s.NudgeFirstShown))
	for k, v := range s.NudgeFirstShown {
		out.NudgeFirstShown[k] = v
	}
	out.HeldByRepeatingTriggers = slices.Clone(s.HeldByRepeatingTriggers)
	out.LoadedEntries = LoadedEntries{
		Characters: make(map[ident.CharacterID]ident.MessageID, len(s.LoadedEntries.Characters)),
		Lore:       make(map[ident.LoreKey]ident.MessageID, len(s.LoadedEntries.Lore)),
	}
	for id, mid := range s.LoadedEntries.Characters {
		out.LoadedEntries.Characters[id] = mid
	}
	for k, mid := range s.LoadedEntries.Lore {
		out.LoadedEntries.Lore[k] = mid
	}
	return out
}

// StartStateOf returns the SwipeState that the last Message of msgs was written from, preserving
// any player-chosen Room set on the last Message's active Swipe so Retries stay in that Room.
func StartStateOf(msgs []Message) (SwipeState, bool) {
	if len(msgs) == 0 {
		return SwipeState{}, false
	}
	last := msgs[len(msgs)-1]
	if last.ActiveSwipeIndex < 0 || last.ActiveSwipeIndex >= len(last.Swipes) {
		return SwipeState{}, false
	}
	lastActive := last.Swipes[last.ActiveSwipeIndex].State
	var base SwipeState
	if len(msgs) == 1 {
		base = CloneSwipeState(openingStart(last).State)
	} else {
		prev := msgs[len(msgs)-2]
		if prev.ActiveSwipeIndex < 0 || prev.ActiveSwipeIndex >= len(prev.Swipes) {
			return SwipeState{}, false
		}
		base = CloneSwipeState(prev.Swipes[prev.ActiveSwipeIndex].State)
	}
	if lastActive.PlayerChosenRoom {
		base.CurrentRoomID = lastActive.CurrentRoomID
		base.PlayerChosenRoom = true
		if added, ok := lastActive.AddedRooms[lastActive.CurrentRoomID]; ok {
			base.AddedRooms[lastActive.CurrentRoomID] = added
		}
	}
	return base, true
}
