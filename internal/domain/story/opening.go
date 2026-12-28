package story

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const defaultStartRoom ident.RoomID = "start"

// DefaultStartingRoomID is the fallback starting Room ID when a Scenario leaves it empty.
func DefaultStartingRoomID() ident.RoomID { return defaultStartRoom }

// NewOpening builds the Swipes of the opening Narration of a Game: one for each Scenario of the
// World, or an empty one when it has none. It also returns the index of the active Swipe: the
// Scenario that the World names, else the first. The World must carry its Characters.
func NewOpening(w world.World, personaName string) (swipes []NewSwipe, active int) {
	if len(w.Scenarios) == 0 {
		state := StartingState(nil, w, DefaultStartingRoomID())
		recordObjectiveStartLoads(&state, w)
		return []NewSwipe{{Authored: true, State: state}}, 0
	}
	vars := preset.NewVars(strings.TrimSpace(personaName))
	for i := range w.Scenarios {
		scenario := &w.Scenarios[i]
		text := vars.Render(scenario.Text)
		startPremise := vars.Render(scenario.StartPremise)
		state := StartingState(scenario, w, scenario.StartingRoomID)
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, text, 0)
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, startPremise, 0)
		recordObjectiveStartLoads(&state, w)
		swipes = append(swipes, NewSwipe{Text: text, StartPremise: startPremise, Authored: true, State: state})
	}
	if chosen, ok := w.DefaultScenario(); ok {
		active = slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == chosen.ID })
	}
	return swipes, active
}

// StartingState is the state before the first Action: the Room, the Characters that the Scenario
// names (each met once, and loaded at Message 0 when keyed), any pre-fired Triggers, and the
// state of each Objective. It skips a Character or a Trigger that the World does not have.
func StartingState(scenario *world.Scenario, w world.World, room ident.RoomID) SwipeState {
	if room == "" {
		room = DefaultStartingRoomID()
	}
	state := SwipeState{
		CurrentRoomID:     room,
		AddedRooms:        map[ident.RoomID]AddedRoom{},
		CharactersPresent: []ident.CharacterID{},
		Encounters:        map[ident.CharacterID]Encounter{},
		FiredTriggers:     []ident.TriggerKey{},
		LoadedEntries: LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{},
			Lore:       map[ident.LoreKey]ident.MessageID{},
		},
		NudgeFirstShown: map[ident.TriggerKey]int{},
	}
	if scenario == nil {
		state.Objectives = StartingObjectives(w.Objectives, nil)
		return state
	}
	for _, id := range scenario.Characters {
		if _, known := w.Character(id); !known {
			continue
		}
		state.Encounters[id] = Encounter{TimesMet: 1, CurrentlyMeeting: true}
		if !slices.Contains(state.CharactersPresent, id) {
			state.CharactersPresent = append(state.CharactersPresent, id)
		}
		if w.Lorebook.IsCharacterKeyed(id) {
			state.LoadedEntries.RecordIfAbsent(world.CharacterEntryKey(id), 0)
		}
	}
	for _, key := range scenario.FiredTriggers {
		known := slices.ContainsFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == key })
		if known && !slices.Contains(state.FiredTriggers, key) {
			state.FiredTriggers = append(state.FiredTriggers, key)
		}
	}
	state.Objectives = StartingObjectives(w.Objectives, scenario.Objectives)
	return state
}

// recordObjectiveStartLoads anchors at Message 0 what each starting Objective loads.
func recordObjectiveStartLoads(state *SwipeState, w world.World) {
	for _, objective := range state.Objectives.Current(w.Objectives) {
		for _, key := range ObjectiveStartLoads(objective, w) {
			state.LoadedEntries.RecordIfAbsent(key, 0)
		}
	}
}

// ShownWorldDescription is the World description above the opening Narration, with
// its variables filled; empty when the World has none.
func ShownWorldDescription(w world.World, personaName string) string {
	description := preset.NewVars(personaName).Render(w.Description)
	if strings.TrimSpace(description) == "" {
		return ""
	}
	return description
}
