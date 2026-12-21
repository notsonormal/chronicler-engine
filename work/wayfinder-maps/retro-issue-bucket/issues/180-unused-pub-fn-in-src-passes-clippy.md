# Unused `pub fn` items and un-gated test-only wrappers in `src/` pass `clippy` silently

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Because `src/lib.rs:37-42` exports every top-level module as `pub mod`, `rustc` and `cargo clippy -- -D warnings` never warn on unused `pub fn` methods or un-gated test-only wrappers in `src/`. Three slices in one effort left dead or test-only `pub fn` items in production `src/`. Should an automated check catch unused `pub fn` items in production `src/`?

## Context

Source: `/retro` 2026-12-14 of the `turn-flow` batch build (`df86d919`), ticket 10 (`ecbe4897`, reviewer `dad540ad`), tickets 05+07 (`b79d50ad`, reviewer `a82c5c52`), and final Standards review (`03c36ff5`).

- **known** `Busy::writes_ahead` (`src/application/generation/gate.rs:493-495`) had zero callers after `is_send_free()` landed and survived to the final Standards review (`03c36ff5`).
- **known** `ecbe4897` left unmarked test-only wrappers `GameViewQuery::list_latest_llm_messages` and `Storage::list_latest_llm_messages` in `src/`, passing `--no-browser` until `dad540ad` flagged them against `tests/STRATEGY.md`.
- **known** `b79d50ad` left `GameViewQuery::status` with zero production HTTP callers until `a82c5c52` caught that `GET /screen?parts=status-display` still had the B1 two-step read.

## Options to decide

- **A.** Add a guardrail or `scripts/` check that flags `pub fn` items in `src/` (outside `#[cfg(any(test, feature = "testing"))]` and trait impls) with zero references from non-test `src/` code, with a small explicit allowlist for crate entry points.
- **B.** Narrow visibility inside `src/lib.rs` / internal modules (`pub(crate)` where integration tests do not need `pub`) so `rustc`'s built-in `dead_code` lint fires when compiling the binary target.
- **C.** Leave as-is and rely on Standards review.

## More evidence (2026-12-21, session `9c2dc486`, reviewers `56a5be49` and `cfb34935`)

- **known** Unused `pub enum` variant `Step::CheckingObjectives` (`src/domain/model/state/generation_status.rs:250`, pre-commit `74b6533e`) had zero constructors anywhere in `src/` or `tests/` and passed `clippy` silently for the same `src/lib.rs:37-42` `pub mod` reason. Any check chosen here should cover unused `pub enum` variants as well as `pub fn`.
