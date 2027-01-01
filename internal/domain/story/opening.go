package story

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const defaultStartRoom ident.RoomID = "start"

func DefaultStartingRoomID() ident.RoomID { return defaultStartRoom }

// NewOpening expects w.Characters to be loaded.
func NewOpening(w world.World, persona world.Persona, perspective world.Perspective, tense world.Tense) (swipes []NewSwipe, active int) {
	if len(w.Scenarios) == 0 {
		state := StartingState(nil, w, DefaultStartingRoomID())
		RecordObjectiveStartLoads(&state, w)
		return []NewSwipe{{Authored: true, State: state}}, 0
	}
	vars := preset.VarsFor(persona, perspective, tense)
	vars.User = strings.TrimSpace(vars.User)
	for i := range w.Scenarios {
		scenario := &w.Scenarios[i]
		text := vars.Render(scenario.Text)
		startPremise := vars.Render(scenario.StartPremise)
		state := StartingState(scenario, w, scenario.StartingRoomID)
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, text, 0)
		state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, startPremise, 0)
		RecordObjectiveStartLoads(&state, w)
		swipes = append(swipes, NewSwipe{Text: text, StartPremise: startPremise, Authored: true, State: state})
	}
	if chosen, ok := w.DefaultScenario(); ok {
		active = slices.IndexFunc(w.Scenarios, func(s world.Scenario) bool { return s.ID == chosen.ID })
	}
	return swipes, active
}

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
		state.Encounters[id] = Encounter{TimesMet: 1}
		if !slices.Contains(state.CharactersPresent, id) {
			state.CharactersPresent = append(state.CharactersPresent, id)
		}
		if w.Lorebook.IsCharacterKeyed(id) {
			state.LoadedEntries.RecordIfAbsent(world.CharacterEntryKey(id), 0)
		}
	}
	state.Objectives = StartingObjectives(w.Objectives, scenario.Objectives)
	for _, key := range scenario.FiredTriggers {
		known := slices.ContainsFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == key })
		// A Trigger that still has an Objective to end has not fired, or that Objective could never end.
		toEnd := slices.ContainsFunc(w.Objectives, func(o world.Objective) bool {
			return o.DoneBy == key && state.Objectives[o.Key].Status != ObjectiveDone
		})
		if known && !toEnd && !slices.Contains(state.FiredTriggers, key) {
			state.FiredTriggers = append(state.FiredTriggers, key)
		}
	}
	return state
}

// RecordObjectiveStartLoads loads what the current Objectives of a new state name.
func RecordObjectiveStartLoads(state *SwipeState, w world.World) {
	for _, objective := range state.Objectives.Current(w.Objectives) {
		for _, key := range ObjectiveStartLoads(objective, w) {
			state.LoadedEntries.RecordIfAbsent(key, 0)
		}
	}
}

func ShownWorldDescription(w world.World, persona world.Persona, perspective world.Perspective, tense world.Tense) string {
	description := preset.VarsFor(persona, perspective, tense).Render(w.Description)
	if strings.TrimSpace(description) == "" {
		return ""
	}
	return description
}
