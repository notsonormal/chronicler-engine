# Task: run gate steps at the same time

Type: task
Status: open
Blocked by: 01, 14

## Question

Does the gate finish sooner if steps run at the same time, for example the browser step beside `go test -race`, or `golangci-lint` beside the tests, within the 3-CPU quota and the 8 GiB memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- `scripts/gate.sh` runs every step one after another, and the browser step comes last. The browser step used about 1.9 of the 3 CPUs on a quiet machine, so it waits more than it computes [K, [browser speed research](../../go-port/assets/browser-speed-research.md)]. The browser step builds its own engine binary in `tests/browser/support/global-setup.ts`.
- Try several orders and overlaps, and measure the gate's wall time, the CPU throttling, the peak memory, and the browser flakes (3 full runs in a row with no failure for the kept order).
- Keep what the gate tells the user on a failure: the failing step's name and output. The browser slot is taken inside the gate slot, never the other way round.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per order.
