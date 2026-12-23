# Task: start browser tests from prepared state

Type: task
Status: claimed
Blocked by: 01, 03, 06, 22

## Question

How much of the test bodies is setup that builds state through the UI (create a Game, play turns, edit a World), and how much browser time does it save to start those tests from a prepared SQLite file or data folder instead?

## Context

- Read the map's [Notes](../map.md#notes) first. The test bodies took about 109 s of wall time against about 50 s of fixed cost per test [K, [browser speed research](../../go-port/assets/browser-speed-research.md), at Go `dfdd654`]. Most other tickets of this map cut the fixed cost (second opinion, TRIZ, 2026-12-21).
- Use the per-test times of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md) and the classes of [ticket 03](03-task-classify-the-browser-tests.md). A test whose scenario is the setup itself keeps it.
- Prepared state must come from the engine's own code path (for example a seed made once by the real engine in `globalSetup`, then copied per test), so a schema or format change cannot leave stale fixtures. `prepareData` in `tests/browser/support/engine.ts` already lets a test change the data folder.
- A reading of the test bodies (2026-12-21, [setup-share-estimate.md](../assets/setup-share-estimate.md)) expects a small win: 12–28 of the 292 test-seconds, so 6–14 s of wall time [I, about ±50 %]. Most of the real setup is played turns that wait for the 1 s refresh timer. [Ticket 06](06-task-cut-the-waits-in-the-browser-tests.md) shortens that wait, and [ticket 22](22-task-fold-browser-tests-that-share-setup.md) folds some of the same tests, so size the rest again after both. If less than about 5 s of wall time is left, record that and stop.
- Build the two best states first: one played turn (16 tests), and 50 saved Games (4 tests).
- Label: same coverage if the setup steps stay tested elsewhere; name the tests where they do not.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the setup share of the slowest tests.
