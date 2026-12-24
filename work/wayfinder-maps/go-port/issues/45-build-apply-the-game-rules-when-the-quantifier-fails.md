# Build: apply the game rules when the Quantifier fails

Type: build
Status: open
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
2. Build the fallback reading in one place, and let the Job go on with it. The Quantifier Role stays Degraded after a failure, and stays as it is when the Quantifier is off.
3. Add a reachability check to `models/d1` in the style of `NR_OpeningRetryFires`: a Trigger fires after a failed Quantifier.

## Not in scope

A change to what a successful Quantifier does.

## Done when

The new tests fail without the fix and pass with it, the model check passes, and the full gate is green. This ticket changes no shared file and no stored data, so it can merge into Go `main` on its own.
