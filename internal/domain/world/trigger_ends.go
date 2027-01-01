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
	switch {
	case ends == (at >= 0):
		return AlsoChanged{}, nil
	case !ends:
		return w.EditObjective(w.Objectives[at].Key, ObjectiveEdit{DoneBy: new(ident.TriggerKey(""))})
	case w.Triggers[i].Objective == "":
		return AlsoChanged{}, errtext.New("Choose the current Objective that it belongs to first.")
	}
	return w.EditObjective(w.Triggers[i].Objective, ObjectiveEdit{DoneBy: &key})
}
