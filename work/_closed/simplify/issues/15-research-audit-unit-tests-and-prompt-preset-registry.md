# Research: audit unit tests and Prompt Preset registry for dead weight

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Which Rust unit tests under `src/**/*_tests.rs` duplicate `tests/http/` without adding mutant coverage, and what genuine dead complexity sits inside the Prompt Preset and Mode registry stack?

## Context

- `src/**/*_tests.rs` holds roughly 12,000 lines of unit tests alongside ~26,000 lines of `tests/http/` spec tests.
- `tests/STRATEGY.md` limits unit tests to three cases. A unit test must cover a mutant no spec test catches, a mutant-proof fact, or one of the 9 exception functions.
- The December audit also flagged the `PromptPreset`, `ModePresetRegistry`, and `PresetSelection` stack (~4,700 lines across production code, tests, and specs) as heavy. Mode-switching rules also repeat between Rust and JavaScript. Deduplicating the text of `system/default.json` and `if_default.json` is already tracked in [prompt-evals ticket 14](../../../wayfinder-maps/prompt-evals/issues/14-options-preset-and-system-deduplication.md).

## Scope

Write a concrete report at `work/wayfinder-maps/simplify/assets/unit-tests-and-presets-audit.md` covering both areas:

1. **Unit-test audit (`src/**/*_tests.rs`):** inventory test files by size and module, and classify each group against `tests/STRATEGY.md` (exception function, unique unit coverage, or duplicated by `tests/http/`). Estimate real line and compile-time savings.
2. **Prompt Preset / Mode registry audit:** measure exact current line counts across `src/`, `assets/`, `tests/`, and `docs/specs/`. List duplicated Rust/JS mode-switching logic and asymmetric `Options` vs per-mode slots, and separate clean cuts from real trade-offs.
3. Group every proposed cut into Bucket A (clear win), Bucket B (real trade-off), and Bucket C (skip), with pros, cons, and a clear verdict for each.
4. Make no code or test deletions in this ticket.

## Done when

- `work/wayfinder-maps/simplify/assets/unit-tests-and-presets-audit.md` is written and linked from [map.md](../map.md).
- Every line count and duplication claim is verified directly from the current tree.

## Answer

Report written at [unit-tests-and-presets-audit.md](../assets/unit-tests-and-presets-audit.md). The report measures all 418 unit tests across 71 files (11,158 lines) and the Prompt Preset / Mode registry stack. Proposed cuts are grouped into Buckets A, B, and C.
