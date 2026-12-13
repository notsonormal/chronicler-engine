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

`tests/infrastructure/guardrails/` holds the AST walkers and the registered convention set (see `tests/infrastructure/guardrails/mod.rs` for the current rule count and per-rule registration). Per-rule details (which patterns are checked, which scopes apply, which exemptions exist) live in the individual rule files alongside the walker code. The walker code is the source for each rule's standard. Every violation fails the build: no guardrail only warns.

The sweep parses each tree once and gives each rule the files that its `Scope` selects. A scope prefix that selects no file fails the rule, so a stale scope cannot pass by checking nothing.

Two table-driven walkers enforce design rules of the game-state lifecycle: banned name in a scope, and call-site allowlist. Their rows live in `tests/infrastructure/guardrails/walker_rows.rs`, one row per rule. Each row carries its rule number and its reason as typed fields, so the compiler requires both. A violation prints the reason of its row. Design rules 7 (a Job step passes ids, not records) and 18 (the writer holds the guard once) have one rule each, so each is a plain `check_*` function in `walkers.rs` with its reason in its doc comment.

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

`python build.py mutants` runs cargo-mutants. It is never part of the full gate or of any other build step, and a survivor never fails a build. The docstring of `scripts/mutation.py` says how to run it and how to handle its survivors.

`.config/mutation.toml` holds the standing exclusions and the accepted survivors, each with a reason.

## Document References

- [`../../explanation/architecture.md`](../../explanation/architecture.md) — [§Concurrency](../../explanation/architecture.md#concurrency) gives the reason for the ban on `std::thread`.
