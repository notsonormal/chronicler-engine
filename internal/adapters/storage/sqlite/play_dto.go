package sqlite

import (
	"encoding/json"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type storedEventRecord struct {
	TriggerKey string `json:"trigger_key"`
	Repeat     bool   `json:"repeat,omitempty"`
	Name       string `json:"name"`
	Direction  string `json:"direction"`
}

type storedLoadedEntryKey struct {
	Kind        string `json:"kind"`
	CharacterID string `json:"character_id,omitempty"`
	LoreKey     string `json:"lore_key,omitempty"`
}

type storedSwipeState struct {
	CurrentRoomID           string                     `json:"current_room_id"`
	AddedRooms              map[string]storedAddedRoom `json:"added_rooms"`
	PlayerChosenRoom        bool                       `json:"player_chosen_room"`
	CharactersPresent       []string                   `json:"characters_present"`
	Encounters              map[string]storedEncounter `json:"encounters"`
	FiredTriggers           []string                   `json:"fired_triggers"`
	EventRecord             *storedEventRecord         `json:"event_record,omitempty"`
	LoadedEntries           storedLoadedEntries        `json:"loaded_entries"`
	HeldByRepeatingTriggers []storedLoadedEntryKey     `json:"held_by_repeating_triggers,omitempty"`
	Objectives              storedObjectives           `json:"objectives"`
	NarrationCount          int                        `json:"narration_count,omitempty"`
	NudgeFirstShown         map[string]int             `json:"nudge_first_shown,omitempty"`
	// Unconverted is what migration 8 could not read and left as it was.
	Unconverted json.RawMessage `json:"objective_progress,omitempty"`
}

type storedAddedRoom struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	RegionID    string `json:"region_id"`
	Joins       string `json:"joins,omitempty"`
	Direction   string `json:"direction,omitempty"`
}

type storedEncounter struct {
	TimesMet         int  `json:"times_met"`
	CurrentlyMeeting bool `json:"currently_meeting"`
}

type storedLoadedEntries struct {
	Characters map[string]int64 `json:"characters"`
	Lore       map[string]int64 `json:"lore"`
}

type storedObjectives map[string]storedObjectiveState

type storedObjectiveState struct {
	State      string `json:"state"`
	Narrations int    `json:"narrations,omitempty"`
	StartedAt  *int64 `json:"started_at,omitempty"`
	EndedAt    *int64 `json:"ended_at,omitempty"`
	Quote      string `json:"quote,omitempty"`
}

func storeObjectives(in story.ObjectiveProgress) storedObjectives {
	out := make(storedObjectives, len(in))
	for k, v := range in {
		out[string(k)] = storedObjectiveState{
			State: string(v.Status), Narrations: v.Narrations,
			StartedAt: (*int64)(v.StartedAt), EndedAt: (*int64)(v.EndedAt), Quote: v.Quote,
		}
	}
	return out
}

func loadObjectiveProgress(in storedObjectives) story.ObjectiveProgress {
	out := make(story.ObjectiveProgress, len(in))
	for k, v := range in {
		out[ident.ObjectiveKey(k)] = story.ObjectiveState{
			Status: story.ObjectiveStatus(v.State), Narrations: v.Narrations,
			StartedAt: (*ident.MessageID)(v.StartedAt), EndedAt: (*ident.MessageID)(v.EndedAt), Quote: v.Quote,
		}
	}
	return out
}

func encodeSwipeState(s story.SwipeState) (string, error) {
	st := storedSwipeState{
		CurrentRoomID:     string(s.CurrentRoomID),
		AddedRooms:        make(map[string]storedAddedRoom, len(s.AddedRooms)),
		PlayerChosenRoom:  s.PlayerChosenRoom,
		CharactersPresent: toStrings(s.CharactersPresent),
		Encounters:        make(map[string]storedEncounter, len(s.Encounters)),
		FiredTriggers:     toStrings(s.FiredTriggers),
		LoadedEntries: storedLoadedEntries{
			Characters: make(map[string]int64, len(s.LoadedEntries.Characters)),
			Lore:       make(map[string]int64, len(s.LoadedEntries.Lore)),
		},
		Objectives:      storeObjectives(s.Objectives),
		NarrationCount:  s.NarrationCount,
		NudgeFirstShown: make(map[string]int, len(s.NudgeFirstShown)),
	}
	for k, v := range s.NudgeFirstShown {
		st.NudgeFirstShown[string(k)] = v
	}
	if s.EventRecord != nil {
		st.EventRecord = &storedEventRecord{
			TriggerKey: string(s.EventRecord.TriggerKey),
			Repeat:     s.EventRecord.Repeat,
			Name:       s.EventRecord.Name,
			Direction:  s.EventRecord.Direction,
		}
	}
	for _, k := range s.HeldByRepeatingTriggers {
		st.HeldByRepeatingTriggers = append(st.HeldByRepeatingTriggers, storedLoadedEntryKey{
			Kind:        string(k.Kind),
			CharacterID: string(k.CharacterID),
			LoreKey:     string(k.LoreKey),
		})
	}
	for k, v := range s.AddedRooms {
		st.AddedRooms[string(k)] = storedAddedRoom{
			ID:          string(v.ID),
			Name:        v.Name,
			Description: v.Description,
			RegionID:    string(v.RegionID),
			Joins:       string(v.Joins),
			Direction:   v.Direction,
		}
	}
	for k, v := range s.Encounters {
		st.Encounters[string(k)] = storedEncounter(v)
	}
	for k, v := range s.LoadedEntries.Characters {
		st.LoadedEntries.Characters[string(k)] = int64(v)
	}
	for k, v := range s.LoadedEntries.Lore {
		st.LoadedEntries.Lore[string(k)] = int64(v)
	}
	return encodeJSON(st)
}

func decodeSwipeState(raw string) (story.SwipeState, error) {
	var st storedSwipeState
	if err := decodeJSON(raw, &st); err != nil {
		return story.SwipeState{}, err
	}
	if st.Unconverted != nil {
		return story.SwipeState{}, errors.New("the stored Objective progress could not be converted")
	}
	out := story.SwipeState{
		CurrentRoomID:     ident.RoomID(st.CurrentRoomID),
		AddedRooms:        make(map[ident.RoomID]story.AddedRoom, len(st.AddedRooms)),
		PlayerChosenRoom:  st.PlayerChosenRoom,
		CharactersPresent: fromStrings[ident.CharacterID](st.CharactersPresent),
		Encounters:        make(map[ident.CharacterID]story.Encounter, len(st.Encounters)),
		FiredTriggers:     fromStrings[ident.TriggerKey](st.FiredTriggers),
		LoadedEntries: story.LoadedEntries{
			Characters: make(map[ident.CharacterID]ident.MessageID, len(st.LoadedEntries.Characters)),
			Lore:       make(map[ident.LoreKey]ident.MessageID, len(st.LoadedEntries.Lore)),
		},
		Objectives:      loadObjectiveProgress(st.Objectives),
		NarrationCount:  st.NarrationCount,
		NudgeFirstShown: make(map[ident.TriggerKey]int, len(st.NudgeFirstShown)),
	}
	for k, v := range st.NudgeFirstShown {
		out.NudgeFirstShown[ident.TriggerKey(k)] = v
	}
	if st.EventRecord != nil {
		out.EventRecord = &story.EventRecord{
			TriggerKey: ident.TriggerKey(st.EventRecord.TriggerKey),
			Repeat:     st.EventRecord.Repeat,
			Name:       st.EventRecord.Name,
			Direction:  st.EventRecord.Direction,
		}
	}
	if len(st.HeldByRepeatingTriggers) > 0 {
		out.HeldByRepeatingTriggers = make([]world.LoadedEntryKey, len(st.HeldByRepeatingTriggers))
		for i, k := range st.HeldByRepeatingTriggers {
			out.HeldByRepeatingTriggers[i] = world.LoadedEntryKey{
				Kind:        world.EntryKind(k.Kind),
				CharacterID: ident.CharacterID(k.CharacterID),
				LoreKey:     ident.LoreKey(k.LoreKey),
			}
		}
	}
	for k, v := range st.AddedRooms {
		out.AddedRooms[ident.RoomID(k)] = story.AddedRoom{
			ID:          ident.RoomID(v.ID),
			Name:        v.Name,
			Description: v.Description,
			RegionID:    ident.RegionID(v.RegionID),
			Joins:       ident.RoomID(v.Joins),
			Direction:   v.Direction,
		}
	}
	for k, v := range st.Encounters {
		out.Encounters[ident.CharacterID(k)] = story.Encounter(v)
	}
	for k, v := range st.LoadedEntries.Characters {
		out.LoadedEntries.Characters[ident.CharacterID(k)] = ident.MessageID(v)
	}
	for k, v := range st.LoadedEntries.Lore {
		out.LoadedEntries.Lore[ident.LoreKey(k)] = ident.MessageID(v)
	}
	return out, nil
}
