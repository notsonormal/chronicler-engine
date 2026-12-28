package rules

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// MarkEventFired records a one-shot event Trigger as fired on state when its event Narration is
// committed. Repeating Triggers and nil records leave FiredTriggers unchanged.
func MarkEventFired(state *story.SwipeState, record *story.EventRecord) {
	if record == nil || record.Repeat {
		return
	}
	if !slices.Contains(state.FiredTriggers, record.TriggerKey) {
		state.FiredTriggers = append(state.FiredTriggers, record.TriggerKey)
	}
}

// DueNudges returns the nudge Triggers due for a Narration that starts from state, in World
// Trigger order. It shares the condition match of evaluateTriggers.
func DueNudges(state story.SwipeState, w world.World) []world.Trigger {
	var due []world.Trigger
	for _, tr := range w.Triggers {
		if nudgeIsDue(tr, state, w) {
			due = append(due, tr)
		}
	}
	return due
}

// NudgesNeverDue returns the keys of the nudge Triggers of w whose every is below 1.
func NudgesNeverDue(w world.World) []ident.TriggerKey {
	var keys []ident.TriggerKey
	for _, tr := range w.Triggers {
		if strings.TrimSpace(tr.Nudge) != "" && tr.Every != nil && *tr.Every < 1 {
			keys = append(keys, tr.Key)
		}
	}
	return keys
}

// nudgeCount is the count that a nudge Trigger compares with its interval: the Narrations of its
// Objective when it names one, else those of the Game.
func nudgeCount(tr world.Trigger, state story.SwipeState) int {
	if tr.Objective != "" {
		return state.Objectives[tr.Objective].Narrations
	}
	return state.NarrationCount
}

func nudgeIsDue(tr world.Trigger, state story.SwipeState, w world.World) bool {
	if strings.TrimSpace(tr.Nudge) == "" || !triggerConditionMatches(tr, state, w) {
		return false
	}
	if tr.Every == nil {
		return !slices.Contains(state.FiredTriggers, tr.Key)
	}
	if *tr.Every < 1 {
		return false
	}
	count := nudgeCount(tr, state)
	first, shown := state.NudgeFirstShown[tr.Key]
	return !shown || count >= first && (count-first)%*tr.Every == 0
}

// markNudgesShown records that due are shown at the counts of state: a nudge with every keeps the
// count of the first time, another has fired.
func markNudgesShown(state *story.SwipeState, due []world.Trigger) {
	for _, tr := range due {
		if tr.Every == nil {
			if !slices.Contains(state.FiredTriggers, tr.Key) {
				state.FiredTriggers = append(state.FiredTriggers, tr.Key)
			}
		} else if _, shown := state.NudgeFirstShown[tr.Key]; !shown {
			if state.NudgeFirstShown == nil {
				state.NudgeFirstShown = map[ident.TriggerKey]int{}
			}
			state.NudgeFirstShown[tr.Key] = nudgeCount(tr, *state)
		}
	}
}

// doneBy lists the current Objectives that the Trigger of an event Narration ends.
func doneBy(state story.SwipeState, trigger ident.TriggerKey, w world.World) []story.CompletedObjective {
	var done []story.CompletedObjective
	for _, objective := range state.Objectives.Current(w.Objectives) {
		if trigger != "" && objective.DoneBy == trigger {
			done = append(done, story.CompletedObjective{Key: objective.Key})
		}
	}
	return done
}

// doneByMatched lists the current Objectives that a matched Trigger without an event Narration
// ends now. A Trigger with one ends its Objective in the event Narration, so that a failed event
// call ends nothing.
func doneByMatched(state story.SwipeState, matching []world.Trigger, w world.World) []story.CompletedObjective {
	var done []story.CompletedObjective
	for _, objective := range state.Objectives.Current(w.Objectives) {
		for _, tr := range matching {
			if tr.Key == objective.DoneBy && tr.Narration == nil {
				done = append(done, story.CompletedObjective{Key: objective.Key})
				break
			}
		}
	}
	return done
}

// advanceObjectives ends the Objectives of done and loads what each new current Objective names.
// It returns the done_by Triggers of those, which wait for the next apply.
func advanceObjectives(
	state *story.SwipeState,
	done []story.CompletedObjective,
	w world.World,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) map[ident.TriggerKey]bool {
	heldBack := map[ident.TriggerKey]bool{}
	for _, next := range state.Objectives.MarkDoneAndPromote(w.Objectives, done, currentMessage) {
		recordTriggerLoads(state, story.ObjectiveStartLoads(next, w), false, nil, nil, currentMessage, keptHistoryFloor)
		if next.DoneBy != "" {
			heldBack[next.DoneBy] = true
		}
	}
	return heldBack
}

func evaluateTriggers(state story.SwipeState, w world.World, heldBackDoneBy map[ident.TriggerKey]bool) []world.Trigger {
	var matching []world.Trigger
	for _, tr := range w.Triggers {
		if tr.Nudge != "" {
			continue
		}
		if heldBackDoneBy[tr.Key] {
			continue
		}
		if !tr.Repeat && slices.Contains(state.FiredTriggers, tr.Key) {
			continue
		}
		if triggerConditionMatches(tr, state, w) {
			matching = append(matching, tr)
		}
	}
	return matching
}

func triggerConditionMatches(tr world.Trigger, state story.SwipeState, w world.World) bool {
	if tr.RoomID != "" && tr.RegionID != "" {
		return false
	}
	if !matchesObjective(tr, state, w) {
		return false
	}
	if !matchesCharacterRequirement(tr, state, w) {
		return false
	}
	if !matchesRoom(tr, state, w) {
		return false
	}
	if !matchesRegion(tr, currentRegion(state, w.Map), w) {
		return false
	}
	return true
}

func matchesObjective(tr world.Trigger, state story.SwipeState, w world.World) bool {
	if tr.Objective == "" {
		return tr.After == nil
	}
	if _, exists := w.Objective(tr.Objective); !exists {
		return false
	}
	after := 0
	if tr.After != nil {
		after = *tr.After
	}
	objective := state.Objectives[tr.Objective]
	return objective.Status == story.ObjectiveCurrent && objective.Narrations >= after
}

func matchesCharacterRequirement(tr world.Trigger, state story.SwipeState, w world.World) bool {
	switch {
	case tr.CharacterID == "" && tr.Requirement == nil:
		return true
	case tr.CharacterID != "" && tr.Requirement != nil:
		if _, ok := w.Character(tr.CharacterID); !ok {
			return false
		}
		return checkRequirement(state.Encounters[tr.CharacterID].TimesMet, *tr.Requirement)
	default:
		return false
	}
}

func checkRequirement(timesMet int, req world.TriggerRequirement) bool {
	switch req.Operator {
	case world.OperatorEq:
		return timesMet == req.Threshold
	case world.OperatorLt:
		return timesMet < req.Threshold
	case world.OperatorGte:
		return timesMet >= req.Threshold
	case world.OperatorLte:
		return timesMet <= req.Threshold
	case world.OperatorGt:
		return timesMet > req.Threshold
	default:
		return false
	}
}

func matchesRoom(tr world.Trigger, state story.SwipeState, w world.World) bool {
	if tr.RoomID == "" {
		return true
	}
	if _, ok := w.Map.Room(tr.RoomID); !ok {
		return false
	}
	return tr.RoomID == state.CurrentRoomID
}

func matchesRegion(tr world.Trigger, currentRegion ident.RegionID, w world.World) bool {
	if tr.RegionID == "" {
		return true
	}
	if !w.Map.HasRegion(tr.RegionID) {
		return false
	}
	return currentRegion == tr.RegionID
}

func applyMatchingTriggers(
	state *story.SwipeState,
	w world.World,
	personaName string,
	dueOnStart []world.Trigger,
	matching []world.Trigger,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) *story.EventRecord {
	previouslyHeld := make(map[world.LoadedEntryKey]bool, len(state.HeldByRepeatingTriggers))
	for _, k := range state.HeldByRepeatingTriggers {
		previouslyHeld[k] = true
	}
	newHeld := map[world.LoadedEntryKey]bool{}
	var firedEvent *story.EventRecord

	vars := preset.NewVars(personaName)
	for _, tr := range dueOnStart {
		recordTriggerLoads(state, resolvedTriggerLoads(tr, w), tr.Every != nil, previouslyHeld, newHeld, currentMessage, keptHistoryFloor)
	}
	for _, tr := range matching {
		loaded := resolvedTriggerLoads(tr, w)
		recordTriggerLoads(state, loaded, tr.Repeat, previouslyHeld, newHeld, currentMessage, keptHistoryFloor)
		if tr.Narration != nil {
			if firedEvent == nil {
				firedEvent = &story.EventRecord{
					TriggerKey: tr.Key,
					Repeat:     tr.Repeat,
					Name:       tr.Narration.Name,
					Direction:  vars.Render(tr.Narration.Direction),
				}
			}
		} else if !tr.Repeat {
			if !slices.Contains(state.FiredTriggers, tr.Key) {
				state.FiredTriggers = append(state.FiredTriggers, tr.Key)
			}
		}
	}

	if len(newHeld) == 0 {
		state.HeldByRepeatingTriggers = nil
	} else {
		held := make([]world.LoadedEntryKey, 0, len(newHeld))
		for k := range newHeld {
			held = append(held, k)
		}
		slices.SortFunc(held, world.LoadedEntryKey.Compare)
		state.HeldByRepeatingTriggers = held
	}
	return firedEvent
}

func resolvedTriggerLoads(tr world.Trigger, w world.World) []world.LoadedEntryKey {
	var keys []world.LoadedEntryKey
	for _, charID := range tr.Loads.Characters {
		if _, ok := w.Character(charID); !ok {
			continue
		}
		if w.Lorebook.IsCharacterKeyed(charID) {
			keys = append(keys, world.CharacterEntryKey(charID))
		}
	}
	for _, loreKey := range tr.Loads.Lore {
		entry, ok := w.Lorebook.Entry(loreKey)
		if !ok {
			continue
		}
		if entry.Mode == world.LoadKeyed {
			keys = append(keys, world.LoreEntryKey(loreKey))
		}
	}
	return keys
}

func recordTriggerLoads(
	state *story.SwipeState,
	entries []world.LoadedEntryKey,
	repeat bool,
	previouslyHeld map[world.LoadedEntryKey]bool,
	newHeld map[world.LoadedEntryKey]bool,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) {
	for _, key := range entries {
		at, exists := state.LoadedEntries.Get(key)
		shouldReanchor := !exists || (at < keptHistoryFloor && (!repeat || !previouslyHeld[key]))
		if shouldReanchor {
			state.LoadedEntries.SetAnchor(key, currentMessage)
		}
		if repeat {
			newHeld[key] = true
		}
	}
}
