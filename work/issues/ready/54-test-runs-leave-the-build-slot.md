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
- Update `ENVIRONMENT.md` ("Build slot"), the docstrings of `scripts/build_slot.py` and `scripts/mutation.py`, and the wiki page [Mutation testing](../../wiki/mutation-testing.md).

## Done when

- A test run of `build.py integration` and of a mutant runs while another checkout holds the slot (proof: a log or `cargo.log` line with the slot held elsewhere and the test run going on).
- `python build.py --no-browser` passes, and a small `python build.py mutants start --all --function <name>` run ends with its normal results.
