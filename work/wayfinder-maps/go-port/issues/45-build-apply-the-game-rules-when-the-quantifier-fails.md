# Build: apply the game rules when the Quantifier fails

Type: build
Status: resolved
Blocked by: 43

## Question

When the Quantifier fails or is switched off, do Triggers still fire in Go, as in Rust?

## Context

- **The fault [K, reproduced 2026-12-24].** With a Quantifier that fails or is switched off, no Trigger fires in Go, and the Narration does not count for the current Objective. Rust applies the rules with a fallback reading: the same Characters present, no movement. Rust did so at `0ca44729` too, so the port lost it.
- **Where.** `Engine.stepQuantify` (`internal/application/jobs/steps.go`) skips the Trigger step and `tx.SaveQuantifierResult` when `degraded` is true. Rust: `after_narration` in `src/application/agents/runner.rs`, `QuantifierResult::keeping_present`.
- **Why no check found it.** The Go test of `actions.md` Scenario 22 checks only the Characters present. The TLA+ model `models/d1` allows both behaviours.
- This is rule R1 of the [report](../assets/rust-catch-up.md), section 4, without the Objective check. [Ticket 52](52-build-run-the-objective-check-in-the-job.md) adds that part.

## Plan

1. Write the failing test: a Trigger that needs only a Region. Run it with a Quantifier that fails, and with the Quantifier switched off. Do the same for the Narration count of the Objective.
2. Build the fallback reading in one place: `modelAdapter.Quantifier` (`internal/application/jobsteps/model.go`) returns it together with the error, and with no error when the Agent is off. Then let the Job go on with it, for each kind of text that the Quantifier reads. Say in `internal/application/jobspec/ports.go` that a result can come with an error. The Quantifier Role stays Degraded after a failure, and stays as it is when the Quantifier is off.
3. Add a reachability check to `models/d1` in the style of `NR_OpeningRetryFires`: a Trigger fires after a failed Quantifier.

## Failure modes

| Case | What must happen |
|---|---|
| The call fails, is cut off or cannot be read | The fallback reading, and the Role is Degraded |
| The Agent is off | The fallback reading, no call, and the health of the Role does not move |
| The World cannot be read before the call | As today: no reading, no Trigger |
| Stop, or the end of the process, during the call | As today: nothing is written |
| The fallback contradicts the World | The failure line of a contradiction, as today for a reading |

## Not in scope

A change to what a successful Quantifier does.

## Done when

The new tests fail without the fix and pass with it, the model check passes, and the full gate is green. This ticket changes no shared file and no stored data, so it can merge into Go `main` on its own.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `0d1ac62`. The full gate passed there with 219 browser tests, and all 11 configs of the model check passed.

- **One place:** `modelAdapter.Quantifier` reads the records, and `askQuantifier` makes the call. A failed read gives no reading. Each failure after that gives the fallback reading.
- **A case that this ticket missed:** a prompt with no room for an answer. It gives the fallback reading too, as in Rust, and the health of the Role does not move.
- **Left as it is:** Rust ends the Job with a failure line when the Quantifier slot names no Connection. Go goes on with no reading. The Settings check refuses such a slot, so only damaged data gets there.
