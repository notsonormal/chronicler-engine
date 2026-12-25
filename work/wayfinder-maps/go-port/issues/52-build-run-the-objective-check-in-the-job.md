# Build: run the Objective check in the Job

Type: build
Status: resolved
Blocked by: 51

## Question

After each Narration, does Go ask the model which Objectives happened, beside the Quantifier, as in Rust `bb8e6d56`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** the call of B4, rules R1 to R4, and the end of R5. Scenarios: `objectives` 9, 10 and 11 (new), and 1, 2 and 8 (changed again). Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Sync:** none, the shared files are at `bb8e6d56` already. **Size:** about 500 lines of production Go (inferred).
- **This is the riskiest ticket of the catch-up:** two model calls run at the same time in one step of the Job. Use a `strong-implementer`.
- After it, an Objective with `done_when` can end again, and Go `main` may take the branch.

## Plan

1. A new package `internal/application/objectivecheck` with the prompt, the choice of the Objectives to ask, and the reader of the answer. The Rust side is `src/application/agents/objective_check/`.
2. `Engine.stepQuantify` runs both calls under the context of the Job, and saves one result.
3. The new Role in `models/d1/JobBusy.tla`, in `models/d1/spec.md` (R39 says "five Roles") and in `Roles` of `internal/testkit/jobsuite/model.go`. The status line stays "Quantifying…".
4. The kind `objective_check` in `mock.KindOf`. Today the mock model takes such a request for a Narration.
5. An Objective check request among the prompt recordings, recorded at `bb8e6d56`.
6. The Go docs that say the check is not called yet, and a test of `callKindOf` for the new Role. Ticket 51 left both for this ticket.

## Failure modes

| Case | What must happen |
|---|---|
| The check fails, is cut off or answers with unusable text | One retry, then no Objective is done. The Job goes on, and the Role is Degraded (R2) |
| The Quantifier fails and the check succeeds, or the other way round | Neither answer is lost (R1) |
| Stop while both calls run | Both end, and nothing is written |
| The two calls finish in either order | The same saved state. No test depends on the order of their stored records |
| No Objective to ask about, or the Agent is off | No call (R3), and the health of the Role does not move |
| The prompt leaves no room for an answer, or a record cannot be read before the call | No call and no Objective is done. The Job goes on |
| The text is an Impersonate | No check. The Quantifier runs alone |

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds, each row of the table has a test, `scripts/tla_verify.sh` passes with the new Role, and `skips.go` is empty.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `6a6e120`. The full gate passed with 219 browser tests, and every configuration of the model check passed on the final model.

- **Proof:** the running Go program sends all 71 recorded requests byte for byte as Rust `bb8e6d56` does. 12 are new. An independent review stopped, reset and closed the program at four moments while both calls ran, 20 times each with the race detector: nothing was saved and no goroutine was left.
- **The two calls:** `Engine.analyse` (`internal/application/jobs/steps.go`) runs both and waits for both. The Trigger decision and the save get the same list of done Objectives.
- **Changed besides the check:** a record that cannot be read before the Quantifier's call now fails the Job with its line, as in Rust. Ticket 45 had kept the silent end. The log of a panic holds its stack.
- **Differs from Rust:** the records and the health of both Roles are written when both calls have ended. A panic in the check loses the record of the finished Quantifier call.
- **Later cleanup:** the Game rules still run twice, once for the Trigger decision and once for the save.
