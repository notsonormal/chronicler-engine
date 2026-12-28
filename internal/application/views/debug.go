package views

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// DebugFailure mirrors the JSON shape of a failed generation status on GET /debug/state.
type DebugFailure struct {
	Kind  string `json:"kind"`
	Named string `json:"named"`
	Raw   string `json:"raw"`
}

// DebugStatus serializes as "Idle", "Busy", or {"Failed": {...}}.
type DebugStatus struct {
	State   string
	Failure *DebugFailure
}

func (s DebugStatus) MarshalJSON() ([]byte, error) {
	if s.Failure != nil {
		return json.Marshal(struct {
			Failed DebugFailure `json:"Failed"`
		}{Failed: *s.Failure})
	}
	return json.Marshal(s.State)
}

// DebugLoadedEntries mirrors the JSON shape of loaded entries on GET /debug/state.
type DebugLoadedEntries struct {
	Characters map[string]int64 `json:"characters"`
	Lore       map[string]int64 `json:"lore"`
}

// DebugStoryRow summarizes one trailing Message on GET /debug/state.
type DebugStoryRow struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// DebugLoadedEntryKey serializes a LoadedEntryKey as {"character": id} or {"lore": key}.
type DebugLoadedEntryKey struct {
	Key world.LoadedEntryKey
}

func (k DebugLoadedEntryKey) MarshalJSON() ([]byte, error) {
	if k.Key.Kind == world.EntryCharacter {
		return json.Marshal(struct {
			Character string `json:"character"`
		}{Character: string(k.Key.CharacterID)})
	}
	return json.Marshal(struct {
		Lore string `json:"lore"`
	}{Lore: string(k.Key.LoreKey)})
}

// DebugObjective is one Objective on GET /debug/state. Narrations is set on a current one.
type DebugObjective struct {
	Key        string `json:"key"`
	State      string `json:"state"`
	Narrations *int   `json:"narrations,omitempty"`
	// Quote is the sentence that the Objective check quoted for a done Objective.
	Quote string `json:"quote,omitempty"`
}

// debugObjectives lists an Objective that the Swipe state does not hold as waiting.
func debugObjectives(objectives []world.Objective, progress story.ObjectiveProgress) []DebugObjective {
	out := make([]DebugObjective, len(objectives))
	for i, o := range objectives {
		s, ok := progress[o.Key]
		if !ok {
			s.Status = story.ObjectiveWaiting
		}
		out[i] = DebugObjective{Key: string(o.Key), State: string(s.Status), Quote: s.Quote}
		if s.Status == story.ObjectiveCurrent {
			out[i].Narrations = &s.Narrations
		}
	}
	return out
}

// DebugState is the inspection JSON returned by GET /debug/state.
type DebugState struct {
	CurrentRoomID           string                     `json:"current_room_id"`
	CharactersPresent       []string                   `json:"characters_present"`
	GenerationStatus        DebugStatus                `json:"generation_status"`
	Step                    *string                    `json:"step"`
	Encounters              map[string]story.Encounter `json:"encounters"`
	FiredTriggers           []string                   `json:"fired_triggers"`
	LoadedEntries           DebugLoadedEntries         `json:"loaded_entries"`
	HeldByRepeatingTriggers []DebugLoadedEntryKey      `json:"held_by_repeating_triggers"`
	// Objectives are all Objectives of the World, in the order of its list.
	Objectives             []DebugObjective `json:"objectives"`
	NarrationHistoryTail   []DebugStoryRow  `json:"narration_history_tail"`
	NarrationHistoryLength int              `json:"narration_history_length"`
	AddedRooms             []string         `json:"added_rooms"`
	AddedRoomCount         int              `json:"added_room_count"`
	LastError              *string          `json:"last_error"`
	BackendName            *string          `json:"backend_name"`
	ModelName              *string          `json:"model_name"`
	CurrentOptions         []string         `json:"current_options"`
}

const debugHistoryTailLimit = 5

// DebugState reads the active Game's diagnostic snapshot for GET /debug/state.
func (r *Reader) DebugState(ctx context.Context, id ident.GameID) (DebugState, error) {
	msgs, err := r.store.Story(ctx, id)
	if err != nil {
		return DebugState{}, err
	}
	if len(msgs) == 0 {
		return DebugState{}, errors.New("stories_tail: the current state is missing")
	}
	game, err := r.store.Game(ctx, id)
	if err != nil {
		return DebugState{}, err
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return DebugState{}, err
	}
	dock, err := r.store.Dock(ctx, id)
	if err != nil {
		return DebugState{}, err
	}
	state := activeSwipe(msgs[len(msgs)-1]).State
	st := r.status(ctx, id)

	var genStatus DebugStatus
	var stepPtr *string
	var lastError *string
	switch st.State {
	case jobspec.StatusThinking, jobspec.StatusAutoplay:
		genStatus = DebugStatus{State: "Busy"}
		if name := debugStepName(st); name != "" {
			stepPtr = &name
		}
	case jobspec.StatusFailed:
		line, raw := st.Label, st.Label
		if fl, ok := r.failureLine(ctx, id); ok {
			line, raw = fl.Line, fl.Raw
		}
		kind, named := failure.ClassifyLine(line)
		genStatus = DebugStatus{State: "Failed", Failure: &DebugFailure{Kind: kind, Named: named, Raw: raw}}
		lastError = &raw
	case jobspec.StatusIdle:
		genStatus = DebugStatus{State: "Idle"}
	default:
		genStatus = DebugStatus{State: "Idle"}
	}

	chars := make([]string, len(state.CharactersPresent))
	for i, c := range state.CharactersPresent {
		chars[i] = string(c)
	}
	encounters := make(map[string]story.Encounter, len(state.Encounters))
	for k, v := range state.Encounters {
		encounters[string(k)] = v
	}
	fired := make([]string, len(state.FiredTriggers))
	for i, k := range state.FiredTriggers {
		fired[i] = string(k)
	}
	sort.Strings(fired)

	loadedChars := make(map[string]int64, len(state.LoadedEntries.Characters))
	for k, v := range state.LoadedEntries.Characters {
		loadedChars[string(k)] = int64(v)
	}
	loadedLore := make(map[string]int64, len(state.LoadedEntries.Lore))
	for k, v := range state.LoadedEntries.Lore {
		loadedLore[string(k)] = int64(v)
	}

	addedRooms := make([]string, 0, len(state.AddedRooms))
	for k := range state.AddedRooms {
		addedRooms = append(addedRooms, string(k))
	}
	sort.Strings(addedRooms)

	tailStart := max(0, len(msgs)-debugHistoryTailLimit)
	tail := make([]DebugStoryRow, 0, len(msgs)-tailStart)
	for _, m := range msgs[tailStart:] {
		tail = append(tail, DebugStoryRow{
			ID:   int64(m.ID),
			Kind: string(m.Kind),
			Text: activeSwipe(m).Text,
		})
	}

	options := append([]string{}, dock.Offered...)
	if options == nil {
		options = []string{}
	}
	backendName, modelName := r.narratorBackend(ctx)

	held := make([]DebugLoadedEntryKey, len(state.HeldByRepeatingTriggers))
	for i, k := range state.HeldByRepeatingTriggers {
		held[i] = DebugLoadedEntryKey{Key: k}
	}

	return DebugState{
		CurrentRoomID:           string(state.CurrentRoomID),
		CharactersPresent:       chars,
		GenerationStatus:        genStatus,
		Step:                    stepPtr,
		Encounters:              encounters,
		FiredTriggers:           fired,
		LoadedEntries:           DebugLoadedEntries{Characters: loadedChars, Lore: loadedLore},
		HeldByRepeatingTriggers: held,
		Objectives:              debugObjectives(w.Objectives, state.Objectives),
		NarrationHistoryTail:    tail,
		NarrationHistoryLength:  len(msgs),
		AddedRooms:              addedRooms,
		AddedRoomCount:          len(addedRooms),
		LastError:               lastError,
		BackendName:             &backendName,
		ModelName:               &modelName,
		CurrentOptions:          options,
	}, nil
}

// NarratorBackend reports the current Narration Connection's provider and model name.
func (r *Reader) NarratorBackend(ctx context.Context) (string, string) {
	return r.narratorBackend(ctx)
}

func (r *Reader) narratorBackend(ctx context.Context) (string, string) {
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return fmt.Sprintf("<unresolved: %v>", err), "<unresolved>"
	}
	conn, ok := cfg.Connection(cfg.Slots.Narration)
	if !ok {
		return fmt.Sprintf("<unresolved: connection %q not found>", cfg.Slots.Narration), "<unresolved>"
	}
	return conn.Provider, conn.Model
}

func debugStepName(st jobspec.Status) string {
	switch {
	case strings.HasSuffix(st.Label, jobspec.LabelNarration):
		return "Narrating"
	case strings.HasSuffix(st.Label, jobspec.LabelImpersonate):
		return "WritingImpersonateInput"
	case strings.HasSuffix(st.Label, jobspec.LabelDraft):
		return "WritingDraft"
	case strings.HasSuffix(st.Label, jobspec.LabelQuantifier):
		return "Quantifying"
	case strings.HasSuffix(st.Label, jobspec.LabelEvent):
		return "GeneratingEvent"
	case strings.HasSuffix(st.Label, jobspec.LabelOptions):
		return "Options"
	case strings.HasSuffix(st.Label, jobspec.LabelMemory):
		if st.Step == jobspec.StepWriteAhead {
			return "WritingAhead"
		}
		return "WritingStoryMemory"
	default:
		return string(st.Step)
	}
}
