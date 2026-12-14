# A day-long mutation run keeps the build slot, and a build loop waits up to 20 minutes for each step

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

The build slot has no queue. A waiting build polls the lock, and a run of many short steps (the mutation run) takes the slot again between its steps. Must the slot serve its waiters in order, or give a build loop priority over a long background run?

## Context

Source: `/retro` 2026-11-29 of [issue 28](../../../issues/closed/28-chore-fix-the-long-term-memory-2-review-findings.md), coordinator session (this retro) and the implementer sessions phase C `a4b29b4a` and code-review fixes `cc269fb1`.

- **known** `scripts/build_slot.py:157-182`: `_acquire` polls `fcntl.flock(.., LOCK_EX | LOCK_NB)` every `POLL_SECS` (0.5 s). The first poll after a release wins, so a waiter has no place in a line.
- **known** The mutation run of [unclebob ticket 11](../../../_closed/unclebob-quality-tools/issues/11-research-full-mutation-run.md) takes the slot for each mutant and releases it between mutants, by design. Its own estimate is 22 to 24 hours.
- **known** Between 2026-11-28 22:00 and 2026-11-29 02:30, 39 build logs name `cargo-mutants ticket-11` as the holder. The longest waits: `logs/build_20261129_005403_1927628.log` 1171 s, `logs/build_20261129_012814_1943927.log` 1050 s, `logs/build_20261128_232203_1834591.log` 510 s.
- **known** Phase C (sections 9 and 10, about 2 commits of tests and small fixes) took 125 minutes. Its first `--no-browser` hit the 1200 s bash timeout while it waited for the slot.
- **known** The code-review fix agent (83 minutes) did not run clippy and the tests before each commit, as its brief asked. Its reason: the slot was held for about 15 minutes at a time. It checked the combined tree once and split the commits afterwards, so the middle commits were never built.
- **inferred** The cost falls on every agent of the machine for the whole day of the run, and agents answer it by skipping checks.

## Options to decide

- **A.** A queue: a waiter writes a ticket file, and the slot goes to the oldest ticket (fair order).
- **B.** A priority: a step that runs with a background label (`CHRONICLER_BUILD_SLOT_BACKGROUND=1`) yields while any other build waits.
- **C.** No code: a long background run starts only when the owner says no agent works, and `ENVIRONMENT.md` says so.

## Answer

On 2026-12-06 the owner chose option A, a fair order. It is built in [issue 55](../../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md). The same day, [issue 54](../../../issues/closed/54-test-runs-leave-the-build-slot.md) took test runs out of the slot, which shortens each hold of a mutation run.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- Waits after the answer: `Build slot acquired after 311s` (ticket 08 after-plan `clippy`), `Build slot acquired after 211s` for a 0.07 s test (ticket 06 `test-pattern`), `waited 180s` for the browser slot (ticket 12). This ticket is `Status: resolved` but still listed under Open tickets in the map; the next grilling decides whether these waits reopen it.
