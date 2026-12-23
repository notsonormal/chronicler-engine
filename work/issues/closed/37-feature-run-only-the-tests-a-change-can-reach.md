# Run only the tests that a change can reach

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), "What 100× would take", item 2)

## The idea

Every gate runs all 1,754 integration tests and all 206 browser checks, whatever changed. A map from each module to the tests that can reach it would let most gates run a few dozen tests. The audit found that this is the only change that could make the test run about 100 times faster (inferred). The rest of the gate (compile, clippy, guardrails) would stay.

## What is open

- Nobody keeps such a map today. It could come from coverage data per test (`cargo-llvm-cov` already runs in this repo), or from the module tree.
- A selection can miss a test. A full gate must still run before a merge, or on a schedule.
- An earlier study declined change detection in `build.py` for changes to docs only. It would have saved only 3.6 % of gate time ([hex-comparison ticket 14](../../_closed/hex-comparison/issues/14-research-docs-only-gate-cost.md)). This idea is about code changes, so that verdict does not decide it.

## Done when

- A design that names where the map comes from, how it stays current, and when the full gate still runs.
- The saving measured on a week of real changes from `logs/build_history.txt`.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. It is about `build.py`. The Go form was measured and dropped in go-gate-speed ticket 16.
