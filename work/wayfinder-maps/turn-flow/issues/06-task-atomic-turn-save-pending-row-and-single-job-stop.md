# Build the atomic turn save, the pending row and single-Job Stop

Type: task
Status: resolved
Blocked by: —

## Question

Build decisions 1, 2, 4, 6, 7 and 9 of [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) (owner, 2026-12-13). Read its `## Answer` first; this ticket repeats only what the build needs.

1. **Atomic turn save** (decision 1, [issue 58](../../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md), B2/N1). The typed Action and its Narration are saved in one brief transaction after the Narrator LLM returns. No SQLite transaction is open during the LLM call. The pending Input row travels in memory through `NarrationValues.history` (`src/application/narration/narrator.rs`), and a test proves the assembled prompt is byte-identical to today's. On a failure, a Job panic or a Stop, nothing is stored. The previous scene's Options stay valid.
2. **Client Action restore** (decisions 1 and 4). After a failure or a Stop, the client puts `lastSubmittedAction` back into `#command-input`, unless the input already holds new text.
3. **The in-flight pending row** (decision 2). An in-memory `PendingTurn { step, kind, text }` inside `Busy` (option P1 of [the research asset](../assets/01-generation-facts.md)), never written to SQLite. Any running Job shows it as a row at the bottom of `#story-log`, replaced whole when the committed Message lands, so [streaming](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md) can plug in later. Use neutral placeholder words; the look and the words of each step stay with [Decide how a generation shows on the Game tab](../../dashboard-design/issues/06-show-a-generation.md).
4. **Single-Job Stop** (decision 4). A Stop button beside Send for a single Job; `#command-input` stays usable while it generates. The Autoplay layout CSS (`assets/styles.css`) keys on `data-state="autoplay"` instead of `.action-area:has(#stop-btn)`. The `/status/reset-busy` route words (`src/adapters/driving/http/utils/answer_words.rs:160`) say `"Generation"` instead of `"Autoplay run"`. A Stop drops the pending row, gives the unsent Action back, and sets the status to `"Ready"` with no failure line (`StopLeavesIdle`, Scenario 39.17 of `docs/specs/dashboard.md`, fable-audit D8 b).
5. **Retry only for model-written Messages** (decision 6). `POST /swipe/new` applies to Narrations and Impersonate Inputs only. Remove `Generation::InputRetry` (`src/domain/model/generation.rs`) and `Kind::InputRetry` (`src/domain/model/agent.rs`) and their arms in `narrator.rs`. Update Scenario 22.2 of `docs/specs/swipe_new.md` and the **Retry** entry of `CONTEXT.md`. Do not touch the Rewrite panel ([Build Drafts and the use of a Draft](../../rewrite/issues/02-task-build-drafts-and-the-use-of-a-draft.md)), and add no pre-send rewrite button.
6. **`/impersonate` and Autoplay** (decision 7). A failed or stopped `/impersonate` stores nothing and puts `/impersonate ...` back into `#command-input` (unless new text was typed). Autoplay keeps its two-Job Cycle; a failure of either Job stops the run with its failure line and stores nothing for the failed Job. An Impersonate Input that already succeeded stays, so resuming Autoplay or pressing Continue narrates it.
7. **Empty Send label** (decision 9). The Send button reads `"Continue"` while `#command-input` is empty, and `"Send"` as soon as it holds text.

## Context

- The research facts, timings and options are in [the research asset](../assets/01-generation-facts.md).
- Specs first: each visible change gets a scenario in `docs/specs/` (`dashboard.md`, `browser_dashboard.md`, `failure_display.md`, `swipe_new.md`, `autoplay.md`) before its test. Update `docs/diataxis/reference/game_flow.md` and `docs/diataxis/reference/frontend/dashboard.md`.
- **`/verify-gate`, pass 1.** The save moves from `AJobStartsAGeneration` to `TheTextIsSaved` in `VerifyGate.tla`. Add a mutant that saves the Action at the start of the Job and check that TLC catches it. Regenerate the diagrams in `docs/diataxis/reference/diagrams/`.
- Browser tests in the stub tier (`tests/browser/stub/`) with `ScriptedModel`: a failed turn gives the Action back; new text typed during the Job is kept; the pending row shows and is replaced; a single-Job Stop leaves `"Ready"`, no failure line, no stored Input; a failed `/impersonate` gives the command back; the empty-Send label.
- [Harden the action-area state and the failure-line writes](04-task-harden-action-area-state-and-failure-writes.md) waits for this ticket; leave its items to it.

## Done when

1. Each item above is built, with its spec scenario and its test.
2. `VerifyGate.tla` saves the turn at `TheTextIsSaved`, the mutant fails TLC, and `/verify-gate` passes.
3. `CONTEXT.md` **Retry** matches item 5.
4. `python build.py test-pattern` for each new test, `python build.py integration`, `python build.py browser` and `python build.py validate-docs` pass, and the answer lists them.

## Answer

Merged into `main` at `d5caea49` (2026-12-13), including reconciliation with `rewrite-02` and `rewrite-03-panel` (`Generation::TypedInputDraft` for trailing-Input Drafts while keeping `POST /swipe/new` restricted to model-written Messages; `JobProgress` + `PendingRow` beside `Busy::Draft`; single-Job Stop beside Send including Draft Jobs; `.rewrite-btn` preserved on trailing typed Inputs).

Verification on the merged branch before merging to `main`:

- `/verify-gate`: all 8 TLC configs hold (`delete-race`, `drafts`, `games-run`, `games`, `jobs`, `run-and-jobs`, `runs`, `two-runs`), all 36 mutants caught (including `action-saved-at-the-start` breaking `ActionSavedWhole`), all 18 diagrams regenerated, and `python scripts/verify_coverage.py check` OK.
- Full `python build.py` gate (`RC=0`): formatting, `http_routes.md`, JSON data, clippy, test structure, spec coverage, Python docstrings, Python tests, pi extension tests, markdown docs, work-record links, Vale, duplicate code, 260/260 guardrail tests, 1,023/1,023 integration tests, and 47/47 browser tests (including `tests/browser/stub/job_lifecycle.rs` and updated `tests/browser/rewrite.rs`).
