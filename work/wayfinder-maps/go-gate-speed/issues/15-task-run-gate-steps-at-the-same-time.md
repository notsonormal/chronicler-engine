# Task: run gate steps at the same time

Type: task
Status: claimed
Blocked by: 01, 14

## Question

Does the gate finish sooner if steps run at the same time, for example the browser step beside `go test -race`, or `golangci-lint` beside the tests, within the 3-CPU quota and the 8 GiB memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- `scripts/gate.sh` runs every step one after another, and the browser step comes last. The browser step used about 1.9 of the 3 CPUs on a quiet machine, so it waits more than it computes [K, [browser speed research](../../go-port/assets/browser-speed-research.md)]. The browser step builds its own engine binary in `tests/browser/support/global-setup.ts`.
- Try several orders and overlaps, and measure the gate's wall time, the CPU throttling, the peak memory, and the browser flakes (3 full runs in a row with no failure for the kept order).
- [Ticket 14](14-task-profile-and-cut-the-go-steps.md) changed the starting point (`speed/integration` `b083bc5`). Look at three things again when steps overlap:
  - **Memory.** The Go steps now peak at about 2.9 GB, highest seen 3.5 GB, because of `GOGC=400`. The browser step peaks at about 2.2 GB [K, tickets 01 and 14]. Together that is up to about 6 GB of the 8 GiB cap [I], and other agents use the same cap. Compare with a lower `GOGC`.
  - **`go test -p`.** The gate runs 8 test binaries at once, which was measured with nothing else running. Beside the browser tests, try the default too, and watch the browser flakes.
  - **`GOGC` must not reach the browser tests.** `gate.sh` unsets it before that step, which works only while the steps run one after another.
- `speed/integration` (`f9cea20`) also skips a slow step that passed before with the same inputs ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)). A pass is stored only if no input file changed while the step ran, so a step that writes into the checkout beside it would block that.
- Bash ignores `set -e` inside a function that runs under `if`. A step that is a function must return at each failure itself (`|| return`), or the gate passes with a failed command.
- The split browser suite of [ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md) will change the browser step: about half the CPU. Build now, and do the final measurement on that suite.
- Overlap changes what fails first. If it costs nothing, let the cheap checks (guardrails, format, public check) report first, because they catch many real failures ([ticket 20](20-research-find-what-each-gate-step-has-caught.md)).
- Keep what the gate tells the user on a failure: the failing step's name and output. The browser slot is taken inside the gate slot, never the other way round.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per order.
