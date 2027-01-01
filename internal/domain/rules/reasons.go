package rules

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// The rules bring an Event or a Nudge exactly when all its reasons are met, so what a screen says
// of why one waits is what the engine does.

type ReasonKind int

const (
	// ReasonBroken is a condition that can never be met: a Room and a Region at once, half a
	// condition on a Character, or a Nudge without words.
	ReasonBroken ReasonKind = iota + 1
	// ReasonObjective asks that one of Objectives is current.
	ReasonObjective
	// ReasonCount asks for Want Narrations, of which there are Have.
	ReasonCount
	// ReasonMeeting asks about Character, whom the player has met Have times.
	ReasonMeeting
	// ReasonPlace asks that the player is in Place.
	ReasonPlace
	// ReasonOnce is unmet when it has happened and does not repeat.
	ReasonOnce
	// ReasonEvery is the repeat of a Nudge: it comes every Want Narrations, and Have have passed.
	ReasonEvery
	// ReasonByHand is unmet while the player starts Events by hand.
	ReasonByHand
	// ReasonSwitchedOff is unmet while Nudges are off.
	ReasonSwitchedOff
	// ReasonNewObjective is unmet when the Objective that it ends only began with this Narration.
	ReasonNewObjective
	// ReasonBehind is unmet when Other, which stands before it, got the scene of this Narration.
	ReasonBehind
)

type Reason struct {
	Kind        ReasonKind
	Met         bool
	Have, Want  int
	Objectives  []ident.ObjectiveKey
	Character   ident.CharacterID
	Requirement world.TriggerRequirement
	Place       string
	Other       ident.TriggerKey
}

// Evaluated is a Trigger with its reasons, as a Narration found them.
type Evaluated struct {
	Key     ident.TriggerKey
	Reasons []Reason
}

// AllMet says that nothing holds the Trigger back.
func AllMet(reasons []Reason) bool {
	return !slices.ContainsFunc(reasons, func(r Reason) bool { return !r.Met })
}

// EventReasons are the reasons of a Trigger that is no Nudge. heldBack are the Events that end an
// Objective which only began with this Narration.
func EventReasons(
	tr world.Trigger,
	state story.SwipeState,
	w world.World,
	heldBack map[ident.TriggerKey]bool,
	events story.EventsMode,
) []Reason {
	events = events.OrDefault()
	var reasons []Reason
	if tr.Narration != nil && events == story.EventsManual {
		reasons = append(reasons, Reason{Kind: ReasonByHand})
	}
	if heldBack[tr.Key] {
		reasons = append(reasons, Reason{Kind: ReasonNewObjective})
	}
	if !tr.Repeat {
		reasons = append(reasons, onceReason(tr, state))
	}
	ignoreAfter := tr.Narration != nil && events == story.EventsInstant
	return append(reasons, conditions(tr, state, w, ignoreAfter)...)
}

// NudgeReasons are the reasons of a Nudge for the next Narration.
func NudgeReasons(tr world.Trigger, state story.SwipeState, w world.World, mode story.NudgesMode) []Reason {
	mode = mode.OrDefault()
	var reasons []Reason
	if mode == story.NudgesOff {
		reasons = append(reasons, Reason{Kind: ReasonSwitchedOff})
	}
	if strings.TrimSpace(tr.Nudge) == "" {
		reasons = append(reasons, Reason{Kind: ReasonBroken})
	}
	reasons = append(reasons, conditions(tr, state, w, mode == story.NudgesInstant)...)
	switch {
	case tr.Every == nil:
		reasons = append(reasons, onceReason(tr, state))
	case *tr.Every < 1:
		reasons = append(reasons, Reason{Kind: ReasonEvery, Want: *tr.Every})
	default:
		first, fresh := nudgeStart(tr, state)
		passed := 0
		if !fresh {
			passed = (nudgeCount(tr, state) - first) % *tr.Every
		}
		reasons = append(reasons, Reason{Kind: ReasonEvery, Met: passed == 0, Have: passed, Want: *tr.Every})
	}
	return reasons
}

func onceReason(tr world.Trigger, state story.SwipeState) Reason {
	return Reason{Kind: ReasonOnce, Met: !slices.Contains(state.FiredTriggers, tr.Key)}
}

// Next are the reasons of every Trigger as the next Narration would find them, if the player stays
// and no Objective ends with it. Have of a count is what has passed so far.
func Next(state story.SwipeState, w world.World, nudges story.NudgesMode, events story.EventsMode) []Evaluated {
	s := story.CloneSwipeState(state)
	s.Objectives.Join(w.Objectives)
	var out []Evaluated
	for _, tr := range w.Triggers {
		if tr.Nudge != "" {
			out = append(out, Evaluated{Key: tr.Key, Reasons: NudgeReasons(tr, s, w, nudges)})
		}
	}
	s.NarrationCount++
	s.Objectives.CountNarration()
	_, evaluated := evaluateTriggers(s, w, nil, events)
	for _, e := range evaluated {
		for i := range e.Reasons {
			if e.Reasons[i].Kind == ReasonCount && e.Reasons[i].Have > 0 {
				e.Reasons[i].Have--
			}
		}
	}
	return append(out, evaluated...)
}

// conditions are what the author wrote on the Trigger. ignoreAfter leaves the count out, as the
// setting "instant" does.
func conditions(tr world.Trigger, state story.SwipeState, w world.World, ignoreAfter bool) []Reason {
	var reasons []Reason
	after := 0
	if !ignoreAfter && tr.After != nil {
		after = *tr.After
	}
	objectives, loose := CountedBy(w, tr)
	count, counted := state.NarrationCount, loose
	if !loose {
		current := Reason{Kind: ReasonObjective}
		count = 0
		for _, o := range objectives {
			current.Objectives = append(current.Objectives, o.Key)
			if stored := state.Objectives[o.Key]; stored.Status == story.ObjectiveCurrent {
				current.Met, counted = true, true
				count = max(count, stored.Narrations)
			}
		}
		reasons = append(reasons, current)
	}
	if after > 0 {
		reasons = append(reasons, Reason{Kind: ReasonCount, Met: counted && count >= after, Have: count, Want: after})
	}
	switch {
	case tr.CharacterID == "" && tr.Requirement == nil:
	case tr.CharacterID != "" && tr.Requirement != nil:
		met := state.Encounters[tr.CharacterID].TimesMet
		_, known := w.Character(tr.CharacterID)
		reasons = append(reasons, Reason{Kind: ReasonMeeting, Met: known && checkRequirement(met, *tr.Requirement),
			Have: met, Character: tr.CharacterID, Requirement: *tr.Requirement})
	default:
		reasons = append(reasons, Reason{Kind: ReasonBroken})
	}
	if tr.RoomID != "" && tr.RegionID != "" {
		return append(reasons, Reason{Kind: ReasonBroken})
	}
	if tr.RoomID != "" {
		_, known := w.Map.Room(tr.RoomID)
		reasons = append(reasons, Reason{Kind: ReasonPlace, Met: known && tr.RoomID == state.CurrentRoomID, Place: string(tr.RoomID)})
	}
	if tr.RegionID != "" {
		met := w.Map.HasRegion(tr.RegionID) && currentRegion(state, w.Map) == tr.RegionID
		reasons = append(reasons, Reason{Kind: ReasonPlace, Met: met, Place: string(tr.RegionID)})
	}
	return reasons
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
