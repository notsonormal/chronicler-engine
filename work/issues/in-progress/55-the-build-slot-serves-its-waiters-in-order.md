# The build slot serves its waiters in order

Type: task
Blocked by: —

## Goal

The machine-wide build slot (`scripts/build_slot.py`) goes to the build that has waited longest. A run of many short steps, such as a mutation run, can no longer take the slot again ahead of a build that already waits.

## Context

- Decided by the owner on 2026-12-06: fair order, option A of [retro 129](../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md). That retro holds the evidence: waits of up to 1,171 s during a mutation run.
- As of `cd2d40e3`, a waiter polls `flock(LOCK_EX | LOCK_NB)` every 0.5 s, and the first poll after a release wins.
- [Issue 53](../closed/53-measure-build-memory-before-reshaping-the-build-slot.md) measured that two small rebuilds at once take as long as two in a row on 3 CPUs. So one holder stays; only the order changes.
- [Issue 54](../in-progress/54-test-runs-leave-the-build-slot.md) removes test runs from the slot. The two issues are independent.

## Points the build must settle

- A waiter that dies leaves no ticket that blocks the line (the flock is released by the kernel today; a queue must keep that property).
- The slot still fails open on a lock error and after `CHRONICLER_BUILD_SLOT_WAIT`, and `python scripts/build_slot.py --status` reports the line.
- The mutation run's per-call slot (`cargo_shim` in `scripts/mutation.py`) takes its turn like any other waiter.

## Done when

- A test in `scripts/tests/` shows three waiters getting the slot in the order they asked, and a dead waiter skipped.
- `ENVIRONMENT.md` ("Build slot") says the slot serves waiters in order.
