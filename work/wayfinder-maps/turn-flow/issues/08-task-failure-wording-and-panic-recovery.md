# Split the failure wording and recover from a Job panic

Type: task
Status: open
Blocked by: 06

## Question

Build decisions 8 and 10 of [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) (owner, 2026-12-13), on top of the Action restore of [Build the atomic turn save, the pending row and single-Job Stop](06-task-atomic-turn-save-pending-row-and-single-job-stop.md).

1. **The panic failure line** (decision 8, rule 5 of [Decide the small product rules](../../invariant-audit/issues/03-grilling-small-product-rules.md); this ticket builds [Write a failure line when a Job panics](../../invariant-audit/issues/10-task-failure-line-after-a-panic.md)). `Job::run_accepted` (`src/application/pipeline/job.rs`) catches a panic and writes a real failure line: `GenerationFailureKind::Other` ("The engine failed with an internal error."), with the panic message in `raw` behind Details. The Game leaves busy, nothing is stored, and the client gives the Action back as after any other failure. The line does not name the lost Action.
2. **Split failure causes** (decision 10, change 12, C12, of [Engine fixes, second group](../../fable-audit/issues/06-task-engine-fixes-second-group.md)). New `GenerationFailureKind` variants (`src/domain/model/state/generation_status.rs`) split out of `Unreachable`:
   - HTTP `401`/`403`: `AuthRefused`, "The API key was refused. Check it in Settings."
   - HTTP `402`: `NoCredit`, "The provider reports no credit left."
   - HTTP `429`: `RateLimited`, "Too many requests. Wait a moment and try again."

   Each sentence names its cause and a remedy, and fits the two-line, 240 px status line. The line does not say "not sent": the Action back in `#command-input` and the vanished pending row say it.

## Context

- `MissingApiKey` already landed with [Fix keyless first-run UX, README defaults, and Test Realm seed](../../../_closed/simplify/issues/07-task-fix-keyless-first-run-ux-and-seed-defaults.md) (`f81d8980`). [The overflow guard asks for a one-token answer](../../../issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md) keeps its fix, which feeds `PromptTooLong`.
- The panic test needs a seam that panics inside a Job, for example through `ScriptedModel`. If none exists, say so before adding one.
- `job.rs` is covered by `verify-gate`: run `/verify-gate` if a covered function changes.
- Spec scenarios in `docs/specs/failure_display.md` before the tests. `tests/browser/stub/failure_display.rs` enforces the 240 px, two-line budget for each new sentence.
- The Role health words of the Settings tab stay with [Decide the boundary between Role health and failure feedback](03-grilling-role-health-and-failure-feedback-boundary.md).

## Done when

1. A Job panic writes the `Other` failure line with the panic message in `raw`, frees the Game, and the Action goes back to `#command-input`.
2. `401`/`403`, `402` and `429` answers show their own sentences, each with a spec scenario and a test, inside the status-line budget.
3. `python build.py test-pattern` for each new test, `python build.py integration`, `python build.py browser` and `python build.py validate-docs` pass, and the answer lists them.
