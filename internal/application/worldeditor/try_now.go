package worldeditor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/objectivecheck"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// now is the panel "Now". What it says of why an Event or a Nudge waits comes from the rules.
func (t tryWorld) now(state story.SwipeState) TryNow {
	w := t.w
	now := TryNow{
		Room:    TryNamed{Part: world.PartRef{Kind: world.PartRoom, Key: string(state.CurrentRoomID)}, Name: w.PlaceName(string(state.CurrentRoomID))},
		Loaded:  t.loaded(story.LoadedEntries{}, state.LoadedEntries),
		Present: state.CharactersPresent,
	}
	progress := state.Objectives.Clone()
	progress.Join(w.Objectives)
	vars := preset.VarsFor(t.persona, w.Perspective, w.Tense)
	current := func(o world.Objective) TryCurrent {
		return TryCurrent{
			TryNamed:   TryNamed{Part: world.PartRef{Kind: world.PartObjective, Key: string(o.Key)}, Name: o.DisplayName()},
			Narrations: progress[o.Key].Narrations, DoneWhen: vars.Render(o.DoneWhen),
		}
	}
	for _, o := range progress.Current(w.Objectives) {
		now.Objectives = append(now.Objectives, current(o))
	}
	for _, o := range objectivecheck.Askable(w.Objectives, progress) {
		now.Ends = append(now.Ends, current(o))
	}
	now.AllEnded = len(w.Objectives) > 0 && !slices.ContainsFunc(w.Objectives, func(o world.Objective) bool { return !progress[o.Key].Ended() })
	var ranked [3][]TryWaiting
	for _, next := range rules.Next(state, w, story.NudgesNormal, story.EventsNormal) {
		tr := t.trigger(next.Key)
		switch {
		case tr.Nudge == "" && tr.Narration == nil:
			// It only brings in lore, which shows under what is loaded.
		case slices.ContainsFunc(next.Reasons, func(r rules.Reason) bool { return r.Kind == rules.ReasonOnce && !r.Met }):
			now.Happened = append(now.Happened, t.happened(tr))
		case t.over(next.Reasons, progress, story.ObjectiveWaiting):
			now.Later++
		case t.over(next.Reasons, progress, ""):
		default:
			waiting := TryWaiting{TryHappened: t.happened(tr), Ready: rules.AllMet(next.Reasons)}
			for _, reason := range next.Reasons {
				if text := t.reason(tr, reason); text != "" {
					waiting.Reasons = append(waiting.Reasons, TryReason{Met: reason.Met, Text: text})
				}
			}
			rank := 2
			switch {
			case waiting.Ready:
				rank = 0
			case tr.Objective != "":
				rank = 1
			}
			ranked[rank] = append(ranked[rank], waiting)
		}
	}
	now.Waiting = slices.Concat(ranked[:]...)
	return now
}

// over says that the Objective of a Trigger is not current. With a status, it says that one of its
// Objectives still has it.
func (t tryWorld) over(reasons []rules.Reason, progress story.ObjectiveProgress, status story.ObjectiveStatus) bool {
	i := slices.IndexFunc(reasons, func(r rules.Reason) bool { return r.Kind == rules.ReasonObjective && !r.Met })
	if i < 0 {
		return false
	}
	return status == "" || slices.ContainsFunc(reasons[i].Objectives, func(key ident.ObjectiveKey) bool { return progress[key].Status == status })
}

// reason words one condition. It is "" for one that needs no words while it is met.
func (t tryWorld) reason(tr world.Trigger, r rules.Reason) string {
	w := t.w
	switch r.Kind {
	case rules.ReasonObjective:
		var names []string
		for _, key := range r.Objectives {
			if o, ok := w.Objective(key); ok {
				names = append(names, "“"+o.DisplayName()+"”")
			}
		}
		return "The current Objective is " + strings.Join(names, " or ")
	case rules.ReasonCount:
		since := "the start"
		if _, loose := rules.CountedBy(w, tr); !loose {
			since = "the Objective started"
		}
		text := "At least " + Narrations(r.Want) + " since " + since
		if !r.Met {
			text += " (" + strconv.Itoa(r.Have) + " so far)"
		}
		return text
	case rules.ReasonMeeting:
		name := string(r.Character)
		if card, ok := w.Character(r.Character); ok {
			name = card.Name
		}
		return meeting(name, r.Requirement) + " (met " + strconv.Itoa(r.Have) + " so far)"
	case rules.ReasonPlace:
		return "The player is in " + w.PlaceName(r.Place)
	case rules.ReasonEvery:
		if r.Met {
			return ""
		}
		return "It came before, and comes again every " + Narrations(r.Want)
	case rules.ReasonBehind:
		return "“" + t.trigger(r.Other).DisplayName() + "” comes first"
	case rules.ReasonBroken:
		return "A condition of it is broken: see Check this World"
	case rules.ReasonOnce, rules.ReasonByHand, rules.ReasonSwitchedOff, rules.ReasonNewObjective:
		// Once it has happened it is listed as that. The others cannot hold in a new Game
		// before its next Narration.
	}
	return ""
}

func Narrations(n int) string {
	if n == 1 {
		return "1 Narration"
	}
	return strconv.Itoa(n) + " Narrations"
}

func meeting(name string, req world.TriggerRequirement) string {
	times := strconv.Itoa(req.Threshold) + " times"
	if req.Threshold == 1 {
		times = "once"
	}
	switch {
	case req.Operator == world.OperatorEq && req.Threshold == 0:
		return "The player has not met " + name
	case req.Operator == world.OperatorGte && req.Threshold <= 1, req.Operator == world.OperatorGt && req.Threshold == 0:
		return "The player has met " + name
	case req.Operator == world.OperatorEq:
		return "The player has met " + name + " " + times
	case req.Operator == world.OperatorGte:
		return "The player has met " + name + " at least " + times
	case req.Operator == world.OperatorGt:
		return "The player has met " + name + " more than " + times
	case req.Operator == world.OperatorLte:
		return "The player has met " + name + " at most " + times
	default:
		return "The player has met " + name + " fewer than " + times
	}
}
