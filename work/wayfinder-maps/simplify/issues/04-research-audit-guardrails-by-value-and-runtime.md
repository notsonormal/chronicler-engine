# Audit guardrails by value and runtime

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Which checks in `tests/infrastructure/guardrails/` earn their maintenance cost and runtime, and which ones should be simplified or removed?

## Context

- `tests/infrastructure/guardrails/` has grown to 8,586 lines across 28 files and takes roughly 10 to 16 seconds per run.
- Each guardrail started from a real coding mistake, and several tiny ones clearly pull their weight (for example `free_fn.rs` at 72 lines and `inherent_impl.rs` at 213 lines).
- Other parts grew very large: `screen.rs` plus `screen_tests.rs` is 1,755 lines, and the custom AST walker layer (`walkers.rs`, `walker_tests.rs`, `walker_rows.rs`, `registry_tests.rs`) is 1,720 lines.
- No value-versus-cost audit has been run since [issue 44](../../../issues/closed/44-task-guardrail-value-audit.md), and the guardrails kept growing after it.

## Scope

1. Inventory every check in `tests/infrastructure/guardrails/` with its line count, test line count, measured runtime, and the exact failure it prevents.
2. Treat proven high-value checks (`free_fn`, `inherent_impl`, `layers`, `core_boundaries`, `nesting`, and `architecture`) as keep-by-default unless a smaller implementation gives the same protection.
3. Scrutinize the largest and smallest-payoff areas: `screen.rs`, the custom walker framework, `mod.rs`, `structure.rs`, `answer_words.rs`, `style.rs`, `sources.rs`, `enums.rs`, and `sweep.rs`.
4. Check which rules overlap with Clippy, `arch-lint.toml`, or existing HTTP/browser tests.
5. Write the findings and a ranked keep, simplify, or drop recommendation to `work/wayfinder-maps/simplify/assets/guardrails-audit.md` for owner review before deleting anything.

## Done when

- `work/wayfinder-maps/simplify/assets/guardrails-audit.md` lists every guardrail check with line count, runtime, bug class prevented, overlap, and a concrete recommendation.
- No production code or guardrail is deleted yet. The owner reviews the recommendations first, then follow-up task tickets execute the approved cuts.

## Answer

Resolved 2026-12-12 in `f854aa4d`. The full inventory and ranked cut list are in [guardrails-audit.md](../assets/guardrails-audit.md) (29 modules, 8,878 lines, 269 tests, 9.65 s wall / 28.55 s CPU). Follow-up task tickets wait on owner selection from the ranked cuts.
