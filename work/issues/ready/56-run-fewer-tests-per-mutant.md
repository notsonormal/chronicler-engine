# Run fewer tests per mutant

Type: research
Blocked by: —

## Question

Can each mutant run only the test binaries that can catch it, chosen by where the mutant is, without missing mutants that the full set catches? How much time would that save?

## Context

- [Issue 53](../closed/53-measure-build-memory-before-reshaping-the-build-slot.md), 2026-12-06: a mutant rebuild takes about 11 s, and the test run of the five binaries (`lib`, `storage`, `bootstrap`, `http`, `llm`) takes about 28 s when no test fails early. The linker cannot shorten it (mold saves nothing over lld). So the test run is the larger lever.
- As of `cd2d40e3`, every mutant runs all five binaries (`scripts/mutation.py`, the cargo-mutants command). cargo-mutants has no per-mutant test choice built in. Read its docs for what exists (for example `--test-package`, per-file config, or running several invocations with different `--file` and test arguments).
- Since 2026-12-05, spec tests are the main test layer (unclebob ticket 29). Which binaries hold the spec tests decides what a mutant in each layer needs.
- The kill matrix of unclebob ticket 20 (`work/wayfinder-maps/unclebob-quality-tools/assets/20-redundant-tests.md`, and its run data in `assets/20-run/`) records which tests catch which mutant at `2c629fe0`. It can show, per source folder, which binaries catch its mutants. The 919 tests deleted after it change the picture; say how.

## Answer wanted

- Per source folder (or layer), the binaries that caught its mutants in the kill matrix, and the mutants that only a binary outside the proposed set caught.
- A proposed mapping, how `scripts/mutation.py` would apply it, and the time it saves on a full run (estimate from the run logs under `~/.local/state/chronicler-mutants/runs/`).
- Known, inferred or guessed on each claim.
