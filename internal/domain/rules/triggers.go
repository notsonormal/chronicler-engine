package rules

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Call when the event Narration commits.
func MarkEventFired(state *story.SwipeState, record *story.EventRecord) {
	if record == nil || record.Repeat {
		return
	}
	if !slices.Contains(state.FiredTriggers, record.TriggerKey) {
		state.FiredTriggers = append(state.FiredTriggers, record.TriggerKey)
	}
}

func DueNudges(state story.SwipeState, w world.World, mode story.NudgesMode) []world.Trigger {
	mode = mode.OrDefault()
	if mode == story.NudgesOff {
		return nil
	}
	ignoreAfter := mode == story.NudgesInstant
	var due []world.Trigger
	for _, tr := range w.Triggers {
		if nudgeIsDue(tr, state, w, ignoreAfter) {
			due = append(due, tr)
		}
	}
	return due
}

// ReadyEvents returns the event Triggers that the player can trigger right now when Events is
// manual. Every condition except after must hold, and non-repeating Triggers already fired are
// excluded.
func ReadyEvents(state story.SwipeState, w world.World, settings story.GameSettings) []world.Trigger {
	if settings.Events.OrDefault() != story.EventsManual {
		return nil
	}
	var ready []world.Trigger
	for _, tr := range w.Triggers {
		if tr.Narration == nil || tr.Nudge != "" {
			continue
		}
		if !tr.Repeat && slices.Contains(state.FiredTriggers, tr.Key) {
			continue
		}
		if triggerConditionMatches(tr, state, w, true) {
			ready = append(ready, tr)
		}
	}
	return ready
}

func NudgesNeverDue(w world.World) []ident.TriggerKey {
	var keys []ident.TriggerKey
	for _, tr := range w.Triggers {
		if strings.TrimSpace(tr.Nudge) != "" && tr.Every != nil && *tr.Every < 1 {
			keys = append(keys, tr.Key)
		}
	}
	return keys
}

func nudgeCount(tr world.Trigger, state story.SwipeState) int {
	if tr.Objective != "" {
		return state.Objectives[tr.Objective].Narrations
	}
	return state.NarrationCount
}

func nudgeIsDue(tr world.Trigger, state story.SwipeState, w world.World, ignoreAfter bool) bool {
	if strings.TrimSpace(tr.Nudge) == "" || !triggerConditionMatches(tr, state, w, ignoreAfter) {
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

func doneBy(state story.SwipeState, trigger ident.TriggerKey, w world.World) []story.CompletedObjective {
	var done []story.CompletedObjective
	for _, objective := range state.Objectives.Current(w.Objectives) {
		if trigger != "" && objective.DoneBy == trigger {
			done = append(done, story.CompletedObjective{Key: objective.Key})
		}
	}
	return done
}

// A Trigger with a Narration ends its Objective in the event Narration, so a failed event call
// ends nothing.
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

func evaluateTriggers(state story.SwipeState, w world.World, heldBackDoneBy map[ident.TriggerKey]bool, events story.EventsMode) []world.Trigger {
	events = events.OrDefault()
	var matching []world.Trigger
	for _, tr := range w.Triggers {
		if tr.Nudge != "" {
			continue
		}
		if tr.Narration != nil && events == story.EventsManual {
			continue
		}
		if heldBackDoneBy[tr.Key] {
			continue
		}
		if !tr.Repeat && slices.Contains(state.FiredTriggers, tr.Key) {
			continue
		}
		ignoreAfter := tr.Narration != nil && events == story.EventsInstant
		if triggerConditionMatches(tr, state, w, ignoreAfter) {
			matching = append(matching, tr)
		}
	}
	return matching
}

func triggerConditionMatches(tr world.Trigger, state story.SwipeState, w world.World, ignoreAfter bool) bool {
	if tr.RoomID != "" && tr.RegionID != "" {
		return false
	}
	if !matchesObjective(tr, state, w, ignoreAfter) {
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

func matchesObjective(tr world.Trigger, state story.SwipeState, w world.World, ignoreAfter bool) bool {
	if tr.Objective != "" {
		if _, exists := w.Objective(tr.Objective); !exists {
			return false
		}
		after := 0
		if !ignoreAfter && tr.After != nil {
			after = *tr.After
		}
		objective := state.Objectives[tr.Objective]
		return objective.Status == story.ObjectiveCurrent && objective.Narrations >= after
	}
	var doneByObjectives []world.Objective
	for _, o := range w.Objectives {
		if o.DoneBy == tr.Key {
			doneByObjectives = append(doneByObjectives, o)
		}
	}
	if len(doneByObjectives) == 0 {
		return tr.After == nil
	}
	after := 0
	if !ignoreAfter && tr.After != nil {
		after = *tr.After
	}
	for _, o := range doneByObjectives {
		objective := state.Objectives[o.Key]
		if objective.Status == story.ObjectiveCurrent && objective.Narrations >= after {
			return true
		}
	}
	return false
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
	persona world.Persona,
	perspective world.Perspective,
	tense world.Tense,
	dueOnStart []world.Trigger,
	matching []world.Trigger,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) *story.EventRecord {
	previouslyHeld := heldKeySet(state.HeldByRepeatingTriggers)
	newHeld := map[world.LoadedEntryKey]bool{}
	var firedEvent *story.EventRecord

	vars := preset.VarsFor(persona, perspective, tense)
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

	setHeldByRepeatingTriggers(state, newHeld)
	return firedEvent
}

// ApplyEventLoads records entries loaded by an event onto state while keeping any entries already
// held by repeating Triggers. It reports whether state changed.
func ApplyEventLoads(
	state *story.SwipeState,
	tr world.Trigger,
	w world.World,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) bool {
	entries := resolvedTriggerLoads(tr, w)
	if len(entries) == 0 {
		return false
	}
	previouslyHeld := heldKeySet(state.HeldByRepeatingTriggers)
	newHeld := heldKeySet(state.HeldByRepeatingTriggers)
	changed := recordTriggerLoads(state, entries, tr.Repeat, previouslyHeld, newHeld, currentMessage, keptHistoryFloor)
	if tr.Repeat && setHeldByRepeatingTriggers(state, newHeld) {
		changed = true
	}
	return changed
}

func heldKeySet(held []world.LoadedEntryKey) map[world.LoadedEntryKey]bool {
	set := make(map[world.LoadedEntryKey]bool, len(held))
	for _, k := range held {
		set[k] = true
	}
	return set
}

func setHeldByRepeatingTriggers(state *story.SwipeState, newHeld map[world.LoadedEntryKey]bool) bool {
	if len(newHeld) == 0 {
		changed := len(state.HeldByRepeatingTriggers) > 0
		state.HeldByRepeatingTriggers = nil
		return changed
	}
	held := make([]world.LoadedEntryKey, 0, len(newHeld))
	for k := range newHeld {
		held = append(held, k)
	}
	slices.SortFunc(held, world.LoadedEntryKey.Compare)
	changed := !slices.Equal(state.HeldByRepeatingTriggers, held)
	state.HeldByRepeatingTriggers = held
	return changed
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
) bool {
	changed := false
	for _, key := range entries {
		at, exists := state.LoadedEntries.Get(key)
		shouldReanchor := !exists || (at < keptHistoryFloor && (!repeat || !previouslyHeld[key]))
		if shouldReanchor {
			state.LoadedEntries.SetAnchor(key, currentMessage)
			changed = true
		}
		if repeat {
			newHeld[key] = true
		}
	}
	return changed
}
