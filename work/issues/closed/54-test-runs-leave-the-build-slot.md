# Test runs leave the build slot

Type: task
Blocked by: —

## Goal

Only compile and link steps take the machine-wide build slot (`scripts/build_slot.py`). The run of already built test binaries takes no slot. This applies to the test steps of `python build.py` and to the test run of each mutant in `python build.py mutants`.

## Context

- Decided by the owner on 2026-12-06, after [issue 53](../closed/53-measure-build-memory-before-reshaping-the-build-slot.md) measured that a test run adds 0.07–0.24 GiB of memory, against 1.0 GiB for a mutant rebuild and an 8 GiB limit.
- As of `cd2d40e3`, `build.py` holds the slot for a whole step (`_run_step` → `_cargo_slot`), and a nextest step builds and runs in one `cargo nextest run` call. The mutation run's `cargo` shim (`scripts/mutation.py`, `cargo_shim`) takes the slot for each cargo call, both the `--no-run` build and the test run.
- Each mutant spends about 28 s in its test run when no test fails early. That time stops blocking other agents' builds.

## Points the build must settle

- Split each nextest step into a build under the slot and a test run outside it, with no chance that the test run compiles outside the slot. nextest's reuse-build options (`--binaries-metadata`, `--cargo-metadata`, or an archive) are one way; a second `cargo nextest run` after `--no-run` is not safe, because it rebuilds when a source file changed in between.
- The JUnit report: `build.py` (comment above `_NEXTEST_DIR`) relies on the slot to keep nextest reports of one checkout apart. Give each run its own report path, or keep the reason working another way.
- CPU: a test run uses 3 threads (`.config/nextest.toml`) on a 3-CPU quota, so it slows a compile that overlaps it. Inferred to be acceptable, because it no longer blocks; say in `ENVIRONMENT.md` if a measurement shows otherwise.
- Update `ENVIRONMENT.md` ("Build slot"), the docstrings of `scripts/build_slot.py` and `scripts/mutation.py`, and the wiki page [Mutation testing](../../wiki/reports/mutation-testing.md).

## Done when

- A test run of `build.py integration` and of a mutant runs while another checkout holds the slot (proof: a log or `cargo.log` line with the slot held elsewhere and the test run going on).
- `python build.py --no-browser` passes, and a small `python build.py mutants start --all --function <name>` run ends with its normal results.

## Answer

Done on branch `test-runs-leave-slot`, commit `e312467a` (2026-12-06).

Design:

- A nextest step of `build.py` and a mutant's build run `cargo nextest list --list-type binaries-only --message-format json` under the build slot. The command compiles the test binaries and prints their binaries metadata. The test run is `cargo nextest run --binaries-metadata <file>` outside the slot. Known from a probe and from `--help` of nextest 0.9.146: with that option nextest calls no cargo build, even after a source edit, and it refuses the cargo options. `scripts/nextest_reuse.py` sends the cargo options to the build and the other arguments to the run. An archive was not chosen, because it copies every binary for each run.
- The mutation run's `cargo` shim turns `nextest run --no-run` into the build above and writes the metadata to `nextest-binaries.json` in the run folder. It turns `nextest run` into the reuse run. A build removes the old file first. A test run with no file refuses to start and logs an `ERROR` line.
- JUnit report: nextest 0.9.146 has no option or variable that moves its store per run (known: `--help` and the strings of the binary). So the report path stays, and a new checkout lock (`scripts/checkout_lock.py`, one `flock` per target dir) keeps the cargo steps of one checkout apart until each test run ends. The lock is needed for a second reason: a build of the same checkout would relink the binaries that a running test starts. Two worktrees do not wait on each other. A coverage step stays whole under the slot, because `cargo llvm-cov` couples its build and run.
- CPU: not measured. `ENVIRONMENT.md` says the slowdown of an overlapping compile is inferred and accepted.

Proof, 2026-12-06:

- `build.py integration` (log `logs/build_20261206_123757_1237660.log` in the worktree): a helper took the slot at 12:38:49, right after the line `$ cargo nextest run --binaries-metadata ...`. While `--status` reported `held by 'proof-holder (issue 54)'`, the run ended at 12:39:22 with `920 tests run: 920 passed, 3 skipped`.
- Mutation run `20261206-124202-all` (`--all --file src/domain/model/memory_entry.rs --function MemoryEntries::shown_before`): the helper held the slot from each `test run starts outside the slot` line of `cargo.log` to the `slot=outside` line (12:42:57–12:43:33, 12:43:54–12:44:01, 12:44:19–12:44:27). The run ended `finished`: 4 caught, 0 missed.
- `python build.py --no-browser` passed (`logs/build_20261206_124004_1246827.log`), and `python build.py browser` passed, 44 tests.

