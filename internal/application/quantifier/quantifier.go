// Package quantifier asks a model which Characters are in the Room after a Narration and
// where the player went. It ports the Quantifier Role: the prompt, the reader of the
// answer, and the rule that an unreadable answer keeps the Room and the Characters.
package quantifier

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

func (r Result) ForRules() rules.QuantifierResult {
	return rules.QuantifierResult{
		Destination: r.Destination, NewRoomDescription: r.NewRoom, NewRoomRegion: r.Region,
		NewRoomJoins: r.Joins, NewRoomDirection: r.Direction, Present: r.Characters,
	}
}
