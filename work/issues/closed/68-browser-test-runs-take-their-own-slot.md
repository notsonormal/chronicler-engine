# Browser test runs take their own machine-wide slot

Type: task
Blocked by: —

## Goal

A test run of the browser binary takes a machine-wide browser slot, apart from the build slot. Browser runs from all checkouts queue for it, and a compile can still run beside one browser run. The slot holds 1 run by default, and a setting raises it to N.

## Context

- [Issue 54](../closed/54-test-runs-leave-the-build-slot.md) took every test run out of the build slot on 2026-12-06 (`e312467a`). The reason was the measurement of [issue 53](../closed/53-measure-build-memory-before-reshaping-the-build-slot.md): a test run adds 0.07–0.24 GiB. That figure is for the five binaries of a mutant run (lib, storage, bootstrap, http, llm). The browser binary was not measured. Issue 54 checked it only as "passed, 44 tests".
- A browser test starts an engine server and a Chromium, and `.config/nextest.toml` runs 3 browser tests at once (`test-threads = 3`, `threads-required = 1`). On 2026-12-07 one browser run showed 46–47 Chrome processes with 3.0–4.1 GB of summed RSS. Summed RSS counts pages that Chrome's zygote shares more than once, so the real cost is lower, by an unknown amount.
- On 2026-12-07 the `ai-dev` container's cgroup showed `memory.peak` at the 8 GiB cap and `memory.events max` at 4,169,573. One browser run also uses all 3 CPUs, so two at once push tests toward the 60 s `slow-timeout`. The incident page is [Host load investigation, 2026-12-07](../../wiki/reports/host-load-2026-12-07.md).
- Nothing keeps two browser runs from different checkouts apart. The checkout lock (`scripts/checkout_lock.py`) only serializes the cargo steps of one checkout.

Decided by the owner on 2026-12-07:

- A separate slot, not the build slot. A browser run lasts 3–8 minutes, and it must not block the compiles of other checkouts.
- Build it now. Do not measure browser memory first.
- Capacity 1 by default, with support for N, so it can be raised once a measurement shows that more runs fit.
- The same wait limit as the build slot: 1800 s, after which the step warns and runs without the slot (fail open).

## Points the build must settle

- **One slot module with named slots.** As of `e312467a`, `scripts/build_slot.py` takes its lock path from `lock_path()` (`<tmp>/chronicler-engine-build-slot-<uid>.lock`), and `scripts/build_slot_line.py` keeps the waiters in order. Generalize these to named slots (`build`, `browser`), each with its own lock file, holder record and waiting line. Do not copy the module. Keep each slot's environment variables apart, so the build slot's `CHRONICLER_BUILD_SLOT*` variables keep their meaning.
- **Capacity N.** A slot holds up to N holders. The waiters must still get the slot in the order in which they asked, and a holder's death must still free its place (the kernel releases a `flock`). One way is N lock files that a waiter tries in turn. Choose the mechanism and say why. The default is 1, and one setting changes it (an environment variable, like the slot's other settings).
- **Which runs take it.** Any `build.py` test run that includes the browser binary: the browser tier of the full gate, the `browser` step, and `test-pattern ... --test-target browser`. The run takes the browser slot after its build has released the build slot. It never holds both at once. Decide this from what the run will execute, for example from the binaries metadata that `nextest_reuse.py` writes, not from the step's name.
- **Coverage.** The coverage step (`cargo llvm-cov nextest`) holds the build slot for its whole run. If it runs the browser binary, it also takes the browser slot, always after the build slot. Show that this order cannot deadlock with a browser run that holds only the browser slot.
- **Out of scope.** The dev server (`build.py run`), the Chrome of the `chronicler-ui-investigator` skill, and mutation runs, which start no browser test (`scripts/mutation.py`).
- **Status and logs.** `python scripts/build_slot.py --status` (or its successor) reports both slots, with holders and waiters. A step that waits logs a line in the form of the build slot's line (`Waiting for the browser slot (N ahead in line; ...). Held by ...`), and the line that starts the run says which slot it holds.
- **Docs.** Update `ENVIRONMENT.md` (the build slot reasons and the "Diagnose a slow build" table), the docstrings of the slot module and of `build.py`, the comment on browser concurrency in `.config/nextest.toml`, and the wiki page [Build and test speed](../../wiki/work-streams/build-and-test-speed.md).

## Done when

- Two browser runs from two checkouts queue: the log of the second one shows the wait line with the first one as holder, and the second run starts only after the first ends.
- A compile in another checkout runs while a browser run holds the browser slot (proof: the build slot's holder record or log lines with matching times).
- With the capacity set to 2, two browser runs from two checkouts run at once.
- The Python tests of the slot module cover named slots, capacity N, waiting order and fail open, and pass under `python build.py py-tests`.
- `python build.py` passes.

## Answer

- `scripts/build_slot.py` and `scripts/build_slot_line.py` became `scripts/machine_slot.py` and `scripts/machine_slot_line.py`. One `Slot` type has two instances, `build` and `browser`, each with its own lock files, holder records, waiting line and settings (`CHRONICLER_BUILD_SLOT*`, `CHRONICLER_BROWSER_SLOT*`). The build slot keeps its old lock path, so a checkout on an older commit still shares it.
- Capacity N: a slot has N lock files, its places, each with its own `flock`. Only the waiter at the head of the line tries the places, takes the first free one and leaves the line, so the order comes from the line alone, and the kernel frees a dead holder's place. A counter file was rejected (a dead holder's count stays), POSIX byte-range locks too (closing any descriptor of the file drops them), and SysV semaphores too (no file to inspect, no standard-library binding).
- Which runs take it: after the build frees the build slot, `build.py` checks the binaries metadata for a `browser` binary, then lists the run's selected tests with `cargo nextest list --binaries-metadata`. A run with a selected browser test takes the browser slot. A failed listing takes it too. The coverage browser tier declares itself a browser run (`Step.browser_run_declared`), because `cargo llvm-cov` cannot list its tests before its build.
- Deadlock: every process takes the locks in the order checkout lock, build slot, browser slot. A browser holder never waits for anything else, so coverage, which holds the build slot and waits for the browser slot, closes no cycle. The argument is a comment above `_run_whole` in `build.py`. The cost: while the coverage browser tier runs, it holds both slots and blocks other compiles.
- Fail open: after the wait limit, or on any error from opening or locking a place, the step warns and runs without the slot.

Proof, 2026-12-08 (worktree `browser-slot` and a throwaway second worktree):

- Queue: the second checkout's log shows `Waiting for the browser slot (0 ahead in line; waited 0s). Held by 'Running browser tests...' in /workspace/worktrees/chronicler-engine/browser-slot (pid 3520272, running 17s).`, then `Browser slot acquired after 134s.` and its run at 01:32:43, after the first released the slot at 01:32:42.
- Compile beside a browser run: `--status` at 01:24:06 and 01:26:55 showed the build slot held by the second checkout's cold build and the browser slot held by the first checkout's run.
- Capacity 2: with `CHRONICLER_BROWSER_SLOT_CAPACITY=2`, both runs started at 01:35:30 and 01:35:47, and `--status` at 01:36:00 showed `Browser slot: 2 of 2 places held.` Both passed 44 tests. Each took about 290 s, against about 150 s for one run alone, so a second place gave no gain on 3 CPUs.
- `python build.py py-tests` passed 876 tests, and `python build.py` passed (`logs/build_20261208_020342_3608499.log` in the worktree).
