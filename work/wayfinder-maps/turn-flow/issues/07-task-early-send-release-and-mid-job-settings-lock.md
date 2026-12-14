# Release Send early and lock Game settings mid-Job

Type: task
Status: resolved
Blocked by: 06

## Question

Build decisions 3 and 5 of [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) (owner, 2026-12-13), on top of [Build the atomic turn save, the pending row and single-Job Stop](06-task-atomic-turn-save-pending-row-and-single-job-stop.md).

1. **Early Send release** (decision 3, [issue 39](../../../issues/closed/39-question-release-send-when-the-narration-is-saved.md), LTM-21, option A). A `send_free` phase on `JobEntry` frees Send as soon as the Quantifier and any fired Trigger event finish. Send stays usable during the Options and the 11–20 s story-memory write-ahead.
2. **The Options dock tail fence.** Late Options of the previous turn never overwrite the dock of a newer turn. A write-ahead entry in flight still lands on its saved Swipe.
3. **Mid-Job Game settings lock** (decision 5, rule 1 of [Decide the small product rules](../../invariant-audit/issues/03-grilling-small-product-rules.md), gate-06). `save_config` (Narrator Mode, Perspective, Tense, presets, Author's Note) is refused while any Job is in its active phase, not only during Autoplay. In the `send_free` phase and after the Job ends, Game settings save normally. Update Scenario 41.12 of `docs/specs/autoplay.md` and the held notice of the Game settings form (`src/adapters/driving/http/games/templates/game_settings.rs`), whose words name only Autoplay today.

## Context

- **`/verify-gate`, pass 2, together with [Extend `verify-gate` with the status read, the preset check and the draft Game](05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md)** (B1, B12, G5), so `VerifyGate.tla` and its diagrams change once more, not twice. Model the `send_free` phase, the tail fence and the mid-Job lock, with an invariant for each: a Send in `send_free` never meets a Narration in flight; late Options never land on a newer turn's dock; a `save_config` during the active phase is refused.
- Tier-1 tests with a held `ScriptedModel`: a Send accepted while the Options of the previous turn are still running; late Options dropped by the fence; a write-ahead entry that lands on its saved Swipe; a refused `save_config` during the active phase and an accepted one in `send_free`.
- Spec scenarios in `docs/specs/` (`dashboard.md`, `options.md`, `story_memory.md`, `autoplay.md`) before the tests. Update `docs/diataxis/reference/game_flow.md`.

## Done when

1. Each item above is built, with its spec scenario and its test.
2. `VerifyGate.tla` holds the additions of this ticket and of ticket 05, and `/verify-gate` passes; the diagrams are regenerated.
3. `python build.py test-pattern` for each new test, `python build.py integration`, `python build.py browser` and `python build.py validate-docs` pass, and the answer lists them.

## Answer

Built on branch `turn-flow/05-07-early-send-verify-gate` paired with [Extend `verify-gate` with the status read, the preset check and the draft Game](05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md):

1. **Early Send release (`send_free` on `JobEntry`, option A).** `Job::run_story` (`src/application/pipeline/job.rs`) calls `JobWriter::release_send()` (`src/application/generation/gate.rs`) after the Quantifier and any fired Trigger event finish with `failure.is_none()`. Send stays unlocked across Options and story-memory write-ahead, moving any `send_free` Job into `tail` (`JobHolder` + `NonEmptyTail`) when Send accepts Action, Guide, Impersonate, or Options. Preserved `options_step` execution after event/state failures per `docs/specs/options.md` Scenarios 24.22–24.24 while keeping Send locked so the failure line is never dropped into `tail` (`SendFreeNoFailure`, Scenario 24.33).
2. **Options dock tail fence & write-ahead safety.** `JobWriter::save_options` (`gate.rs`) refuses late Options if `!can_write_options` or `tail.current_at() != target_at`. `JobWriter::save_memory_entries` (`hold_any`) allows delayed write-ahead entries to land on their saved Swipe while filtering out message ranges already covered across active Swipes (`Scenario 46.34`).
3. **Mid-Job Game settings lock.** `Busy::locks_game_settings` / `Holder::locks_game_settings` (`gate.rs`) refuse `GameWriter::save_game_settings` while Autoplay, a Draft Job, or a plain Job's non-`send_free` active phase holds the Game, unlocking once `send_free` opens or idle returns. Updated `src/adapters/driving/http/games/templates/game_settings.rs`, `src/adapters/driving/http/games/templates/games.rs`, and `src/adapters/driving/http/games/handlers/games.rs` (`data-settings-held`), `assets/dashboard-game-settings.js` (checking `data-settings-held` directly, `?v=5`), `assets/dashboard-action-area.js` (`?v=19`), and `docs/diataxis/reference/game_flow.md` (plus affected `docs/specs/`, `docs/diataxis/`, and `tests/`).

Verification:

- **Specs & tests:** `docs/specs/actions.md` Scenario 6.5, `docs/specs/dashboard.md` Scenario 39.26, `docs/specs/options.md` Scenarios 24.31, 24.32, 24.33 (`tests/http/races.rs`), `docs/specs/story_memory.md` Scenarios 46.33, 46.34 (`tests/http/story_memory/write_ahead.rs`), and `docs/specs/autoplay.md` Scenarios 41.12, 41.18 (`tests/http/autoplay/run.rs`, `tests/http/autoplay/fragments.rs`, `tests/browser/autoplay.rs`, `tests/browser/stub/autoplay.rs`).
- **`/verify-gate`:** all 8 configs hold (`delete-race`, `drafts`, `games-run`, `games`, `jobs`, `run-and-jobs`, `runs`, `two-runs`), 46/46 mutants caught (including `release-send-too-early`, `options-without-tail-fence`, `options-without-canopt-check`, `write-ahead-dropped-when-send-accepts`, `settings-write-during-active-job`, and `release-send-after-event-failure`), all 21 diagrams regenerated in `docs/diataxis/reference/diagrams/` (with `sequence.view.mjs` attributing `TheTextIsSaved(2)` to `J2->>G` in `send_accepted_during_options_tail_fence.md`), and `python3 scripts/verify_coverage.py check` exited 0 with zero warnings.
- **Full `python3 build.py` gate** (`logs/build_20261214_184728_759620.log`, exit code 0): `260/260` guardrails, `1033/1033` integration tests (2 LLM tests skipped), `47/47` browser tests, formatting, `http_routes.md`, clippy, spec-coverage, docstrings, validate-docs, validate-work-records, Vale, and duplicates all passed.
