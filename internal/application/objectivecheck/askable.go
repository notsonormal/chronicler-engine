// Package objectivecheck holds the Objective check Agent: which Objectives it asks about, the
// question, and the reader of the answer.
package objectivecheck

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Askable are the Objectives to ask about, in World order: each current one with a done_when and
// no done_by, and each such waiting one whose needs have all ended or are asked in the same
// question as current ones.
func Askable(objectives []world.Objective, progress story.ObjectiveProgress) []world.Objective {
	byKey := make(map[ident.ObjectiveKey]world.Objective, len(objectives))
	for _, o := range objectives {
		byKey[o.Key] = o
	}
	ready := func(need ident.ObjectiveKey) bool {
		needed, known := byKey[need]
		if !known {
			return false
		}
		state := progress[need]
		return state.Ended() || (state.Status == story.ObjectiveCurrent && askedByWords(needed))
	}
	var out []world.Objective
	for _, o := range objectives {
		if !askedByWords(o) {
			continue
		}
		switch progress[o.Key].Status {
		case story.ObjectiveCurrent:
			out = append(out, o)
		case story.ObjectiveWaiting:
			if len(o.Needs) > 0 && !slices.ContainsFunc(o.Needs, func(need ident.ObjectiveKey) bool { return !ready(need) }) {
				out = append(out, o)
			}
		case story.ObjectiveDone, story.ObjectiveSkipped:
		}
	}
	return out
}

// askedByWords reports whether the story can show that o has happened: it has a done_when, and
// no Trigger ends it.
func askedByWords(o world.Objective) bool {
	return o.DoneBy == "" && strings.TrimSpace(o.DoneWhen) != ""
}
