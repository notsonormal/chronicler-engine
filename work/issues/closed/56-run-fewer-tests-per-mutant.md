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

## Answer

Researched on 2026-12-06 at `b1ff14dd` by a scout, from existing data only. Full answer, scripts and tables: `~/.local/share/chronicler-evidence/issues/56/answer.md` (index in its `README.md`).

Verdict: not worth building. Dropping the `llm` binary from each mutant is the only part worth doing.

- Known: cargo-mutants 27.1.0 has no test choice per mutant or per file. A mapping needs several invocations, one per group of files. The kill matrix of ticket 20 collapses to 5 groups with no lost catch.
- Known: the 919 tests deleted by ticket 29 lose no caught mutant. The `http` binary is now the only catcher for 705 mutants. But 323 `src/` files changed since `2c629fe0`, so any mapping would first need a new matrix at HEAD.
- Known, from ten run logs: a test run that fails early has a median of 13.4 s (787 runs); one that passes, 53.9 s (38 runs). A rebuild takes 12–19 s. So in a real run the rebuild, not the test run, is the larger part of a mutant. This corrects the expectation of issue 53.
- Inferred: the 5-group mapping cuts test time by about 18 %: 40–80 minutes (4–6 %) of a 20-hour full run, and 2–4 minutes of a typical changed-form run.
- Known risk: a wrong or stale mapping makes false survivors, and nothing notices. The mapping is a cache of the matrix and goes stale with each test or `src/` change.
- Known: the `llm` binary caught no mutant. Its tests are `#[ignore]`d, so nextest runs none of them, but each mutant still builds and links the binary. Removing `--test=llm` from the mutation run costs nothing. It is left for after [issue 54](../in-progress/54-test-runs-leave-the-build-slot.md), which changes the same code in `scripts/mutation.py`.
