package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// SetEnds makes the Event key the ending of its Objective, or takes that ending away.
func (w *World) SetEnds(key ident.TriggerKey, ends bool) (AlsoChanged, error) {
	i := w.triggerIndex(key)
	if i < 0 {
		return AlsoChanged{}, triggerMissing(key)
	}
	at := slices.IndexFunc(w.Objectives, func(o Objective) bool { return o.DoneBy == key })
	var objective ident.ObjectiveKey
	var after ident.TriggerKey
	switch {
	case ends == (at >= 0):
		return AlsoChanged{}, nil
	case !ends:
		objective = w.Objectives[at].Key
	case w.Triggers[i].Objective == "":
		return AlsoChanged{}, errtext.New("Choose the current Objective that it belongs to first.")
	default:
		objective, after = w.Triggers[i].Objective, key
	}
	o, _ := w.Objective(objective)
	before := o.DoneBy
	changes, err := w.EditObjective(objective, ObjectiveEdit{DoneBy: &after})
	if err != nil {
		return AlsoChanged{}, err
	}
	changes.Ending = &EndingChange{Objective: objective, Before: before, After: after}
	return changes, nil
}
