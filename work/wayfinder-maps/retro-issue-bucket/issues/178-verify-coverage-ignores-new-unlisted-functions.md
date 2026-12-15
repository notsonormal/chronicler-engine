# `verify_coverage.py check` ignores new unlisted functions in covered files

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`scripts/verify_coverage.py` checks hashes only for functions already listed in `.agents/skills/verify-gate/coverage.toml`. A new function in `gate.rs`, `job.rs`, `driver.rs`, `catalogue.rs`, or `active.rs` that reads or writes `BusyRegistry` or `Holder` passes `verify_coverage.py check` and the full gate with zero warnings. Should `verify_coverage.py check` require every function in covered files to appear in either `functions` or an explicit `ignored` list?

## Context

Source: `/retro` 2026-12-14 of the `turn-flow` batch build (`df86d919`), ticket 09 build `e43d7d46`, slice review `5cf07482`.

- **known** `scripts/verify_coverage.py:270-281` (`check_skill`) loops only over entries already listed in `coverage.toml`.
- **known** In `e43d7d46` (ticket 09), adding `NonEmptyTail::contains`, `Holder::has_job`, `GameWriter::is_job_live`, and `GameWriter::record_if_job_live` to `src/application/generation/gate.rs` left `python scripts/verify_coverage.py check` exiting `0` with zero warnings.
- **known** Only slice reviewer `5cf07482` caught the omission against `.agents/skills/verify-gate/SKILL.md:16`, forcing a fix round to register those four functions in `coverage.toml` and document them in `SKILL.md`.

## Options to decide

- **A.** Extend `verify_coverage.py check` (using its existing `find_functions()` scanner at `scripts/verify_coverage.py:203-239`) to fail on any function in a `coverage.toml` file that is in neither `functions` nor an explicit `unmodeled` list.
- **B.** Fail only when an unlisted function in `gate.rs` / `job.rs` / `driver.rs` / `catalogue.rs` / `active.rs` mentions `BusyRegistry`, `Holder`, `JobEntry`, or `TailEntry`.
- **C.** Leave as-is and rely on code review.
