# Build: Objectives with `needs` and `material`

Type: build
Status: resolved
Blocked by: 48

## Question

Can several Objectives be current at once in Go, each waiting for the ones it needs, as in Rust `2481a08c`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** B2, rules R5 to R8, and the Objective half of R11. Scenarios: `objectives` 1 to 8 (changed) and `worlds` 25 (changed). Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Sync:** `2481a08c`. **Size:** 700 to 900 lines of production Go (inferred).
- **Go today is the opposite in shape [K]:** one current Objective at a time, in list order (`story.ObjectiveProgress`).
- **`done_when` stops working here, until [ticket 52](52-build-run-the-objective-check-in-the-job.md).** Rust took the question out of the Quantifier in this commit and gave it to the Objective check later. So Go `main` must not take the branch between this ticket and ticket 52. Do not extend `modelAdapter.Quantifier`.

## Plan

1. Sync, record the prompts, and rewrite the tests of the changed scenarios.
2. Domain first: the states waiting, current, done and skipped, with the order done, then skip, then promote (R5). Copy the cases of `objective_progress` and `objective_rules` from the Rust unit tests.
3. Take the Objective question out of the Quantifier: `ObjectiveDoneWhen` in its prompt, `objective_done` in its answer, and `advanceOnQuantifierReading`.
4. The prompt: `<Objective>` with all current directions, and the history blocks `<ObjectiveStarted>` and `<ObjectiveEnded>`. Extend `lorePlacer.renderPerKeptBlocks`.
5. `/debug/state` lists every Objective. The export raises `export.SchemaVersion` to 2. Change `scripts/game_export.py::normalize_swipe_state` on this repo's branch `go-port/18-trial-export` too.
6. **Convert what is stored (migration 8)**, with the domain functions of step 2:

| Stored today | Becomes |
|---|---|
| The Objectives of a stored World, a list played in order | Each one needs the one before it. So the World plays as before |
| A Scenario that names one Objective | A list with that one |
| A Swipe state with current Objective X and its count | The state of a Game that starts at X: X is current with its count, everything that X needs is done, and the rest waits |
| A Swipe state whose Objectives are all done | Every Objective is done |
| X is `the_card_in_the_plaza` or `the_cafe`, and the World is the shipped The PK Girl | `the_plaza`. These two keys are gone from the data |
| X is `the_evening_at_monikas`, in the same World | `home_for_dinner` |
| X is another key that the World does not have | No Objective is current, as today |
| A Game of a World without Objectives | An empty state |

   Convert every Swipe and not only the active one, because a Retry starts from an older state. An Objective started at the first Message whose active Swipe names it.

## Main risk

The place of the Objective blocks around the history cut (R8), byte for byte.

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds. The old database of [ticket 47](47-build-open-a-database-of-an-older-version.md) shows the right Objective state in each of its Games: at `the_cafe`, all done, and in list order for the edited copy.

**Corrected on 2026-12-24:** this ticket said `the_plaza`. The shipped data still has the old keys at `2481a08c`. The new keys come with `8c4dbd92`, in [ticket 53](53-build-event-narrations-move-the-player-and-the-last-sync.md). So the conversion replaces a key only when the World lacks it and has the new one. Migration 8 runs once in each database, so no real database may meet it before that sync. The rule that Go `main` takes the branch only when all slices are done covers this.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `fbfd4ea`. The full gate passed with 219 browser tests.

- **Proof:** the running Go program sends all 51 recorded requests byte for byte as Rust `2481a08c` does. 16 are new. They cover the Objective blocks around the history cut, Retry, Options, Impersonate and Rewrite. An independent review compared the rules with Rust line by line and found no serious fault.
- **Old databases:** migration 8 (`convert_objectives.go`) converts stored Worlds and every Swipe. It runs once. A Game whose World folder is missing at that start stays unreadable, and the log names the Game and the reason (coordinator, 2026-12-24).
- **Until ticket [52](52-build-run-the-objective-check-in-the-job.md):** a `done_when` sentence ends no Objective.
- **The export is at version 2.** `scripts/game_export.py` still reads version 1. The change goes on the Rust branch `go-port/18-trial-export`, before a trial uses the Go program again.
- **An older fault fixed on the way** (`32b7802`, its own commit, also in Go `main` until the merge): closing the database did not always release its lock, so an immediate reopening could fail.
- **Passed on:** the Stop during the Quantifier of an event Narration is in ticket [33](33-task-rule-the-inherited-defect-questions.md). The missing warnings about Objective references are in [invariant-audit 02](../../invariant-audit/issues/02-grilling-runtime-world-validation.md).
