# Release Send early and lock Game settings mid-Job

Type: task
Status: open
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
