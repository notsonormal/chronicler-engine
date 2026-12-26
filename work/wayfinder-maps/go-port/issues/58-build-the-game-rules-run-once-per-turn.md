# Build: the Game rules run once per turn

Type: build
Status: open
Blocked by: 28

## Question

Can one Step decide the event Trigger and save the result of the Quantifier, so that the Game rules run once after a Narration?

## Context

- **Why.** After a Narration, Go runs `rules.Apply` twice on the same input. The first run (`Model.Trigger`, `internal/application/jobsteps/model.go`) decides whether a Trigger fires. The second (`SaveQuantifierResult`, `internal/application/jobsteps/store.go`) saves the state. Each new input of the rules must reach both runs; the Objectives that the Objective check found done were the latest.
- **The cost of a mistake.** If one run gets an input that the other lacks, the Job plays an event that the saved state does not know, or the reverse. No such case is known.
- **What shows that it can be one run.** `SaveQuantifierResult` already ignores its `fired` parameter.
- **Rust** runs the rules once per saved reading (`src/application/pipeline/job.rs`, one call of `game_rules::apply`) [K, Rust `8c4dbd92`].
- **Why after 28.** It changes the port of the engine and the scenarios of the Job, and the catch-up edits the same files. Nothing here holds up the switch.

## Plan

1. `SaveQuantifierResult` returns the event that fired, or none. The engine goes on with that answer.
2. `Model.Trigger`, `TriggerResult`, `CallTrigger`, and the fields `Call.Reading` and `Call.CutFloor` go if nothing else uses them.
3. In `jobsuite`, the fake store decides which event fires, not the fake model. Scenarios that hold or fail the Trigger call are rewritten for the save, or dropped when they test only the removed call.
4. Update `models/d1/spec.md` and the trace check if they name the Trigger decision as an action of its own, and `docs/reference/game-flow.md`.

The review of the catch-up estimated about 25 lines added and 110 removed in production code.

## Not in scope

- A change of what a player sees, of a model request, or of a stored state.

## Failure modes

- The save succeeds and the program stops before the event Narration. Today the same can happen between the two Steps. The state must stay as it is today: the Trigger counts as fired only where the present code records it.
- A Stop between the save and the event Narration.

## Done when

- `rules.Apply` has one caller for a finished Quantifier.
- The recorded requests are unchanged, the model check passes, and the long comparison Game of ticket 28 passes.
- Production code is shorter.
