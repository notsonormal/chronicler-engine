package story

import (
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type MessageKind string

const (
	MessageOpeningNarration MessageKind = "opening_narration"
	MessageTypedInput       MessageKind = "typed_input"
	MessageImpersonateInput MessageKind = "impersonate_input"
	MessageNarration        MessageKind = "narration"
	MessageEventNarration   MessageKind = "event_narration"
)

// CountsAsNarration reports whether a Swipe of a Message adds one to the Game's
// Narration count: an ordinary Narration always, a Retry of the opening (an opening Swipe
// that the model wrote), and never an authored opening, an event Narration or an Impersonate.
func CountsAsNarration(kind MessageKind, authored bool) bool {
	switch kind {
	case MessageNarration:
		return true
	case MessageOpeningNarration:
		return !authored
	case MessageEventNarration, MessageImpersonateInput, MessageTypedInput:
		return false
	}
	return false
}

func ValidMessageKind(k MessageKind) bool {
	switch k {
	case MessageOpeningNarration, MessageTypedInput, MessageImpersonateInput, MessageNarration, MessageEventNarration:
		return true
	default:
		return false
	}
}

type Dock struct {
	Offered []string
	Failure *failure.Failure
}

type EventRecord struct {
	TriggerKey ident.TriggerKey `json:"trigger_key"`
	Repeat     bool             `json:"repeat,omitempty"`
	Name       string           `json:"name"`
	Direction  string           `json:"direction"`
}

type AddedRoom struct {
	ID          ident.RoomID   `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	RegionID    ident.RegionID `json:"region_id,omitempty"`
	// Joins is the Room that one can walk to this one from; empty for a Room that stands on its own.
	Joins ident.RoomID `json:"joins,omitempty"`
	// Direction is the side of the joined Room where this one lies, in the words of the Quantifier.
	Direction string `json:"direction,omitempty"`
}

// OnTheRoad is the added Room of a Persona who is still travelling when a Narration ends. It
// lies outside every Region, so that no Region Trigger fires during the ride.
func OnTheRoad() AddedRoom {
	return AddedRoom{ID: "added_on_the_road", Name: "On the Road", Description: "The way between two places."}
}

type Encounter struct {
	TimesMet         int  `json:"times_met"`
	CurrentlyMeeting bool `json:"currently_meeting"`
}

type LoadedEntries struct {
	Characters map[ident.CharacterID]ident.MessageID `json:"characters"`
	Lore       map[ident.LoreKey]ident.MessageID     `json:"lore"`
}

type SwipeState struct {
	CurrentRoomID           ident.RoomID                    `json:"current_room_id"`
	AddedRooms              map[ident.RoomID]AddedRoom      `json:"added_rooms"`
	PlayerChosenRoom        bool                            `json:"player_chosen_room,omitempty"`
	CharactersPresent       []ident.CharacterID             `json:"characters_present"`
	Encounters              map[ident.CharacterID]Encounter `json:"encounters"`
	FiredTriggers           []ident.TriggerKey              `json:"fired_triggers"`
	EventRecord             *EventRecord                    `json:"event_record,omitempty"`
	LoadedEntries           LoadedEntries                   `json:"loaded_entries"`
	HeldByRepeatingTriggers []world.LoadedEntryKey          `json:"held_by_repeating_triggers,omitempty"`
	Objectives              ObjectiveProgress               `json:"objectives"`
	NarrationCount          int                             `json:"narration_count,omitempty"`
	NudgeFirstShown         map[ident.TriggerKey]int        `json:"nudge_first_shown,omitempty"`
}

func (s SwipeState) Room(m world.Map) (world.Room, bool) {
	if room, ok := m.Room(s.CurrentRoomID); ok {
		return room, true
	}
	added, ok := s.AddedRooms[s.CurrentRoomID]
	if !ok {
		return world.Room{}, false
	}
	return world.Room{ID: added.ID, Name: added.Name, Description: added.Description, RegionID: added.RegionID}, true
}

type Swipe struct {
	Index                int
	Text                 string
	StartPremise         string
	Authored             bool // the World's author wrote the text: it is the opening of a Scenario
	EventRecord          *EventRecord
	GuideDirection       string
	ImpersonateDirection string
	State                SwipeState
}

type NewSwipe struct {
	Text                 string
	StartPremise         string
	Authored             bool
	EventRecord          *EventRecord
	GuideDirection       string
	ImpersonateDirection string
	State                SwipeState
}

// Swipes are indexed contiguously 0..len(Swipes)-1, and ActiveSwipeIndex is always within that range.
type Message struct {
	ID               ident.MessageID
	GameID           ident.GameID
	Kind             MessageKind
	Timestamp        time.Time
	ActiveSwipeIndex int
	Swipes           []Swipe
}

type NewMessage struct {
	Kind      MessageKind
	Timestamp time.Time
	Swipe     NewSwipe
}

type Row struct {
	ID               ident.MessageID
	Kind             MessageKind
	Timestamp        time.Time
	Text             string
	EventHeader      string
	State            SwipeState
	SwipeCount       int
	ActiveSwipeIndex int
}

func Rows(msgs []Message) []Row {
	rows := make([]Row, len(msgs))
	for i, m := range msgs {
		var sw Swipe
		if m.ActiveSwipeIndex >= 0 && m.ActiveSwipeIndex < len(m.Swipes) {
			sw = m.Swipes[m.ActiveSwipeIndex]
		}
		var eventHeader string
		if m.Kind == MessageEventNarration && sw.EventRecord != nil {
			eventHeader = sw.EventRecord.Name
		}
		rows[i] = Row{
			ID: m.ID, Kind: m.Kind, Timestamp: m.Timestamp,
			Text: sw.Text, EventHeader: eventHeader, State: sw.State,
			SwipeCount: len(m.Swipes), ActiveSwipeIndex: m.ActiveSwipeIndex,
		}
	}
	return rows
}
