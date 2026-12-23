# Task: start browser tests from prepared state

Type: task
Status: resolved
Blocked by: 01, 03, 06, 22

## Question

How much of the test bodies is setup that builds state through the UI (create a Game, play turns, edit a World), and how much browser time does it save to start those tests from a prepared SQLite file or data folder instead?

## Context

- Read the map's [Notes](../map.md#notes) first. The test bodies took about 109 s of wall time against about 50 s of fixed cost per test [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md), at Go `dfdd654`]. Most other tickets of this map cut the fixed cost (second opinion, TRIZ, 2026-12-21).
- Use the per-test times of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md) and the classes of [ticket 03](03-task-classify-the-browser-tests.md). A test whose scenario is the setup itself keeps it.
- Prepared state must come from the engine's own code path (for example a seed made once by the real engine in `globalSetup`, then copied per test), so a schema or format change cannot leave stale fixtures. `prepareData` in `tests/browser/support/engine.ts` already lets a test change the data folder.
- A reading of the test bodies (2026-12-21, [setup-share-estimate.md](../assets/setup-share-estimate.md)) expects a small win: 12–28 of the 292 test-seconds, so 6–14 s of wall time [I, about ±50 %]. Most of the real setup is played turns that wait for the 1 s refresh timer. [Ticket 06](06-task-cut-the-waits-in-the-browser-tests.md) shortens that wait, and [ticket 22](22-task-fold-browser-tests-that-share-setup.md) folds some of the same tests, so size the rest again after both. If less than about 5 s of wall time is left, record that and stop.
- Build the two best states first: one played turn (16 tests), and 50 saved Games (4 tests).
- Label: same coverage if the setup steps stay tested elsewhere; name the tests where they do not.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the setup share of the slowest tests.

## Answer

**Drop (coordinator, 2026-12-23).** The upper bound is 5.5 s of wall time, before the cost to make and copy the states, and 3.4 s for the two best states [I, sizing in the Comments]. Most of the old saving is gone since the pages refresh every 50 ms in the tests ([ticket 06](06-task-cut-the-waits-in-the-browser-tests.md)). No branch.

## Comments

### Sizing (not piloted, the ticket stays open)

Per-test times: median of the 5 runs of `d1a3fbd` in `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/final-merged/`. 219 tests on 2 workers, about 82 s and 173 CPU-s [K].

- **Upper bound: 5.5 s of wall.** A hand count of the removable setup steps in 48 tests gives 11.0 test-s, / 2 workers [I]. 1.4 test-s of it is one test, `story_log.spec.ts:281`. It does not count the cost to make and copy the states.
- A gross count of every step that builds state, also when that step is what the test checks: 22.0 test-s, 11.0 s. No conversion can take that without removing checks.
- The two states to build first (one played turn, 50 saved Games): 6.9 test-s → **3.4 s**.
- **Overlap with [ticket 22](22-task-fold-browser-tests-that-share-setup.md): 6.3 of the 11.0 test-s (57 %)** are in tests that share a setup group.

My recommendation: drop. The bound is barely over 5 s, and the first step of the ticket gives under it [I].
