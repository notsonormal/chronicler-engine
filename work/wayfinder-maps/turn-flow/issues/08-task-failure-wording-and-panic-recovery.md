# Split the failure wording and recover from a Job panic

Type: task
Status: resolved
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

## Answer

1. **Job panic recovery (`src/application/pipeline/job.rs`)**:
   - `Job::run` catches panics inside `JobPlan::Story` and `JobPlan::Draft` with `std::panic::catch_unwind`, extracts the payload via `Job::panic_message`, logs it, and calls `self.end(Some(JobFailure::Line(GenerationFailure::new(GenerationFailureKind::Other, message))))`. Both single Jobs (`Job::start`) and Autoplay Jobs (`Job::run_accepted`) run through `Job::run`, so single Jobs save the `Other` failure line and free the Game on `Drop for JobWriter`, and Autoplay Jobs return `JobEnd::Failed` (or `JobEnd::EntryMoved` if stopped) so `AutoplayRun::run_jobs` stops cleanly and `Drop for AutoplayRun` frees the Game.
   - Inside `Job::run_story`, post-narration tail work (`Job::run_tail_steps`: `options_step` and `write_ahead` once `saved.last.is_some()`) catches panics locally, logs `tracing::error!`, and lets the Job end cleanly without writing `games.failure`, preserving `VerifyGate.tla`'s `SendFreeNoFailure` invariant and the already-saved turn.
2. **Split failure causes (`src/domain/model/state/generation_status.rs`)**:
   - Split `AuthRefused` (`401`/`403`: `"The API key was refused. Check it in Settings."`), `NoCredit` (`402`: `"The provider reports no credit left."`), and `RateLimited` (`429`: `"Too many requests. Wait a moment and try again."`) out of `Unreachable` in `GenerationFailureKind` and `GenerationFailure::from_engine_error`.
3. **`ScriptedModel` test seams (`src/test_support/scripted_model.rs`)**:
   - Added `Reply::Panic(String)` (`ScriptedModel::fail_with_panic`) and `Reply::HttpFailure { status, body }` (`ScriptedModel::http_failure`).
4. **Specs and tests**:
   - `docs/specs/failure_display.md`: Scenarios `38.22` (Job and Autoplay panic recovery) and `38.23` (`401`, `403`, `402`, `429` failure lines).
   - `tests/http/failure_display.rs`: `test_job_panic_writes_other_failure_line_frees_game_and_stores_nothing`, `test_autoplay_job_panic_ends_run_writes_other_failure_line_and_frees_game`, and `test_http_status_failures_show_their_own_sentences`.
   - `src/domain/model/state/generation_status_tests.rs`: `test_other_http_status_codes_map_to_unreachable`.
   - `tests/browser/stub/failure_display.rs`: `check_every_failure_sentence_reads_in_full` (`Scenario 16.43` in `run_stub_batch_4`) enforces the two-line status-line budget across `GenerationFailureKind::ALL`, and `tests/browser/stub/job_lifecycle.rs` (`check_a_failed_job_gives_the_action_back` in `run_job_lifecycle_checks`) covers restoring `#command-input` on `GenerationFailureKind::Other`.
5. **`verify-gate` judgement**:
   - Updated `.agents/skills/verify-gate/SKILL.md` §"The model leaves out" to document Job panic recovery and re-recorded `Job::run` and `Job::run_story` in `.agents/skills/verify-gate/coverage.toml` (`python scripts/verify_coverage.py check` exits `0` with zero warnings). Panics before text save route into the already-modelled `TheFailureLineIsSaved -> TheJobEnds` path, and panics in post-narration tail work log without writing a failure line, so no modelled step in `VerifyGate.tla` changed.
6. **Full gate**:
   - `python build.py` (`logs/build_20261214_193017_914040.log`) exited `0`: `validate-docs` OK, guardrails 261 passed / 0 failed, integration 1047 passed / 0 failed (2 ignored LLM tests), browser 47 passed / 0 failed.
