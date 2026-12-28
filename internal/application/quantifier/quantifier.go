// Package quantifier asks a model which Characters are in the Room after a Narration and
// where the player went. It ports the Quantifier Role: the prompt, the reader of the
// answer, and the rule that an unreadable answer keeps the Room and the Characters.
package quantifier

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

func (r Result) Apply(keeping rules.QuantifierResult, known []ident.CharacterID) rules.QuantifierResult {
	out := rules.QuantifierResult{
		Destination: r.Destination, NewRoomDescription: r.NewRoom, NewRoomRegion: r.Region,
		NewRoomJoins: r.Joins, NewRoomDirection: r.Direction, Present: keeping.Present,
	}
	if r.Confidence != low {
		out.Present = nil
		for _, id := range r.Characters {
			if slices.Contains(known, id) {
				out.Present = append(out.Present, id)
			}
		}
	}
	return out
}
