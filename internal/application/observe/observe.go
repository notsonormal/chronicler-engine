// Package observe reports steps for TLA+ trace checking (internal/testkit/tlc,
// scripts/tlc_check.py); step names and field keys must match the model specs.
package observe

type Fields map[string]any

// Observer receives steps while the caller holds the engine lock after commit, so report
// order matches run order. Implementations must not block or call back into the engine.
type Observer interface {
	Step(name string, fields Fields)
}

type Nop struct{}

func (Nop) Step(string, Fields) {}

// Shared step names and field keys used by both Model 2 (screen) and Model 3 (game_life).
const (
	// ActStart marks the initial state of a recorded trace run.
	ActStart = "Start"

	FieldGames  = "games"
	FieldActive = "active"
	FieldExists = "exists"
	FieldBusy   = "busy"
	FieldGame   = "game"
	FieldInto   = "into"
	FieldRev    = "rev"
)
