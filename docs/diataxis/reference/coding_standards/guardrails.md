---
diataxis: reference
title: Architecture Guardrails
---

## Overview

The Chronicler Engine enforces coding standards through five complementary layers. Clippy lints work at compile time. Declarative `arch-lint` rules work at test time. Custom `syn`-based convention walkers also work at test time. A duplicate-code gate in `build.py` fails on a new production clone. A coverage exclusion policy (`cargo-llvm-cov` with `--ignore-filename-regex`) keeps the wiring/lifecycle code from being unit-tested separately from its integration tests.

Mutation testing is not one of the five layers. It is a check that never fails a build (see [Mutation Testing](#mutation-testing-never-a-gate)).

## 1. Clippy (Compile-Time)

Clippy lints are denied at the crate root in `src/lib.rs` via `#![deny(...)]`. Tests are exempt via `#![cfg_attr(test, allow(...))]`. Lint thresholds live in `clippy.toml`.

`clippy.toml` also lists `std::thread::spawn` and `std::thread::sleep` under `disallowed-methods`, so async code uses the Tokio equivalents. The test exemption above does not cover this ban, because `build.py clippy` runs `--all-targets`. Each test site that needs a real thread carries `#[allow(clippy::disallowed_methods)]` and a comment that gives the reason.

## 2. arch-lint (Test-Time)

`arch-lint.toml` holds the declarative layer rules. Only these rules run. It switches off each built-in rule of the arch-lint `recommended` preset. Clippy's `unwrap_used` and `expect_used` lints cover `no-unwrap-expect`, and the other preset rules only warned, so they could not fail a build.

## 3. Custom syn-Based Convention Tests

`tests/infrastructure/guardrails/` holds the AST walkers and the registered convention set (see `tests/infrastructure/guardrails/mod.rs` for the current rule count and per-rule registration). Per-rule details (which patterns are checked, which scopes apply, which exemptions exist) live in the individual rule files alongside the walker code. The walker code is the source for each rule's standard and severity — this section is a navigation pointer, not a content restatement.

Four table-driven walkers enforce the design rules of the game-state lifecycle: banned name in a scope, call-site allowlist, type check, and call count. Their rows live in `tests/infrastructure/guardrails/walker_rows.rs`, one row per rule. Each row carries its rule number and its reason as typed fields, so the compiler requires both. A violation prints the reason of its row.

## 4. Coverage Exclusion Policy

Coverage is measured via `cargo-llvm-cov` with file-level exclusions configured through the `--ignore-filename-regex` flag in `build.py`. The flag is used in preference to `#[coverage(off)]` attributes because the latter requires nightly Rust (feature `coverage_attribute`) and stable Rust compatibility is required. The excluded files and the reason for each are in `_generate_coverage_report` in `build.py`.

## 5. Duplicate-Code Gate (Build-Time)

The `duplicates` step of the full gate runs jscpd on the Rust files of the repository. It fails the build on a new production clone, on a broken accept mark, or when jscpd cannot run.

**The rule.** A clone fails the step when it is long enough, it has a production side, and that side is new. A side is new when it overlaps a line that the branch adds against `main`. Old clones do not fail the step, but an edit inside the span of an old clone makes it new. The length floor is `NEW_CLONE_MIN_LINES` in `scripts/healthcheck.py`.

Test code is the integration tests, the test-support modules and the unit-test sibling files. Everything else is production code. A clone with one production side is a production clone. A new clone on the test side alone does not fail the step.

**The accept mark.** An intended duplicate is marked with jscpd's own comments, with the reason on the first one:

```rust
// jscpd:ignore-start the two agents get different retry rules next
...
// jscpd:ignore-end
```

jscpd then leaves the marked lines out of its report. A broken mark in a changed Rust file also fails the step. A mark is broken when the start has no reason or no end, or an end has no start.

`--all` widens the printed list and does not change the rule. When the step finds no base to compare the branch with, it skips the rule and passes.

## Mutation Testing (Never a Gate)

`python build.py mutants` runs cargo-mutants (`scripts/mutation.py`). It changes the production code one small step at a time, and runs the tests against each change, which is a mutant. A mutant that no test catches is a survivor. The command is never part of the full gate or of any other build step, and a survivor never fails a build.

Each run tests a snapshot commit of the caller's working tree as it was at `start`. The snapshot commit holds every file that git does not ignore, so an uncommitted test or data file is in the run. With `--all`, `--commit <sha>` tests that commit instead.

- `mutants start` tests the functions that the uncommitted and untracked changes touch, in `src/` only. For committed work on a branch, `--base <ref>` counts from the merge-base with that ref. The changed form tests every mutant of each function that a changed line touches, not only the mutants on the changed lines. A change that touches no production function gets no run.
- `mutants start --all` with no `--file` and no `--function` tests all production code. This unlimited run takes about a day. Run it only when the owner asks.
- `mutants start --all --file <glob>` and `mutants start --all --function <name>` limit the full form. Each flag is optional and repeatable. `--function` alone selects the named functions in every file, and `--file` alone selects every function of the matching files. Both together select the named functions of the matching files. A run limited this way is short. It proves a test written for a survivor, because a change that adds only tests touches no function. The owner need not ask for it.
- `mutants` keeps the newest 10 short runs (changed runs and limited full runs together) and the newest 3 unlimited full runs.
- `mutants status` prints the progress. Once the run ends, it lists each survivor with its file and line, function and mutation.
- `mutants stop` ends the run.

`start` returns at once, and only one run is live at a time. `mutants start --list` prints the mutants and starts nothing, and it works while a run is live. It lists in its own worktree (`mutants-listing`), so it never touches the run, its lock or its folders. It does not compile, and it does not take the build slot. Two `--list` calls at the same moment are not allowed: the second one is refused. The build environment doc (see Document References) says where a run keeps its worktree and its results.

**When a run ends.** `mutants status` names the end state of the run.

- Only a run that ends `finished` gives a full survivor list.
- For any other end state (`stopped`, `baseline failed`, `failed`, `died`), read `run.log`, fix the cause and start the run again. `baseline failed` means that the tree fails its tests without a mutant.
- Run each listed timeout again with `python build.py mutants start --file <its file>`, or with `python build.py mutants start --all --file <its file>` after a full run. Handle its result the same way.
- Each survivor and each timeout gets a test that catches it or an `[[accepted]]` entry. The effort can be committed before the run ends. The tests and entries then go in a follow-up commit.

**The config.** `.config/mutation.toml` holds the standing exclusions and the accepted survivors. Each entry carries a reason, and the command refuses an entry without one.

- An `[[exclude]]` entry keeps the mutants of a file (`file`, a glob), a function (`function`, its exact name) or a set of functions (`function_pattern`, a regex) out of every listing and run. `.config/mutation.toml` lists the standing ones.
- An `[[accepted]]` entry names one survivor by its file, function and mutation, without a line. The run still tests it, and `status` leaves it out of the survivor list. Accept a survivor when no test can tell it apart (an equivalent mutant), or when a test of it costs more than it protects. Say which in the reason.

## Document References

- [`../../explanation/architecture.md`](../../explanation/architecture.md) — [§Architectural commitments](../../explanation/architecture.md#architectural-commitments) lists the guarantees the static guardrails enforce.
- [`../../../../ENVIRONMENT.md`](../../../../ENVIRONMENT.md) — where a mutation run keeps its worktree and its results, and why its timeout is long.
- [`../game_flow.md#trigger-evaluation`](../game_flow.md#trigger-evaluation) — the order in which the game rules apply a Quantifier result, which the game-rules tests observe.
- `work/_closed/turn-state-model/assets/sketch-25-new-design.md` §6.2 — the design rule numbers the four table-driven walkers enforce.
