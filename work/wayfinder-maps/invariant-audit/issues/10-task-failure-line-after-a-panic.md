# Write a failure line when a Job panics

Type: task (AFK, decide and do)
Status: resolved
Blocked by: 03

## Question

Make a Job that ends with no records always write a failure line (gate-05), with the text that [ticket 03](03-grilling-small-product-rules.md) (rule 5) decides. Choose the mechanism under the enforcement order of the map Notes.

Today only the `Result` error paths of `Job::run` write the line, through `Job::end` (`src/application/pipeline/job.rs:142-175,385-412`). A panic in the blocking task releases the hold through `Drop for JobWriter`, but writes no line. The accept already cleared the old line, so the status says Ready. The same holds inside an Autoplay run (`Drop for AutoplayRun`).

The candidate mechanisms: a guard in `Job::run` whose `Drop` writes the failure line when the Job did not finish; or `catch_unwind` around the blocking task, which turns the panic into a normal Job failure.

## Context

- Finding in full: gate-05 in [the gate report](../assets/gate.md). The coordinator did not read it in the code.
- [Cut provider text by characters, not by bytes](06-task-cut-provider-text-by-characters.md) removes the one known panic. This task covers every other panic.
- `job.rs` and `driver.rs` are covered by `verify-gate`, so the task runs `/verify-gate` (map Notes).
- The test needs a seam that panics inside a Job, for example through `ScriptedModel`. If no seam exists, say so (map Notes).
- The six end conditions of the map Notes apply.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. Each Step runs in a guard that writes the internal-error line and ends the Job. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.

## Comments

- 2026-12-12 (coordinator, charting [the turn-flow map](../../turn-flow/map.md)): the text of the panic failure line, and whether it names the lost Action, also depends on [Decide the turn lifecycle: atomic save, Stop and early Send](../../turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) (an atomic save gives the Action back). Coordinate the wording with that ticket before building. The panic failure line is listed in the fog of that map; this ticket stays the place where it is built unless that map takes it over.
- 2026-12-13 (coordinator, [turn-flow ticket 02](../../turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) resolved): the turn-flow map takes this build over. [Split the failure wording and recover from a Job panic](../../turn-flow/issues/08-task-failure-wording-and-panic-recovery.md) catches the panic in `Job::run_accepted` and writes `GenerationFailureKind::Other` ("The engine failed with an internal error.") with the panic message in `raw`; the client gives the Action back, so the line does not name it. Close this ticket when that one resolves; status unchanged.
