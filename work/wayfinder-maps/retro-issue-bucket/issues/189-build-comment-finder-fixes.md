# Build: the comment finder reads Python, spec tags and `.mjs` correctly

Type: build (AFK)
Status: open
Blocked by: —

## Question

Build the fixes the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group c) for these tickets: [Python SQL strings reported as docstrings](166-comment-finder-flags-python-sql-strings-as-docstrings.md), [`SCENARIO:` carve-outs printed by default](170-comment-finder-prints-scenario-carve-outs-by-default.md), [`.mjs` and `.ts` not read](112-comment-finder-skips-mjs.md) and [carve-outs miss the `sleep` and deny reasons](169-comment-fixer-carve-outs-miss-sleep-reason-and-deny-rationales.md). Each source ticket holds its evidence; re-check it against the tree before you change code.

The script is `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py`; the skill is `.agents/skills/chronicler-comment-fixer/SKILL.md`.

## Done when

1. **Python.** The finder lists a Python docstring only when it is a real docstring (first statement of a module, class or function, found with `ast`), and lists every `#` comment, inline ones too (found with `tokenize`). A triple-quoted SQL string is not listed. Rust string-literal content stays out of scope.
2. **Spec tags.** Lines of the form `// [docs/specs/<spec>.md] SCENARIO: N.N` are not listed. The header prints how many were skipped (`Skipped SCENARIO: N`).
3. **`.mjs` and `.ts`.** Every mode reads `.mjs` and `.ts` files through the JavaScript branch.
4. **Carve-outs.** The SKILL.md list "Five comment classes are machine-enforced" names every comment class a guardrail requires: add the `sleep` reason rule and the `src/lib.rs` deny-rationale rule (see `tests/infrastructure/guardrails/mod.rs`, the checks near lines 267, 408 and 420), say that enum-variant docs are required in `src/` only (`check_enum_variant_docs`, `tests/infrastructure/guardrails/enums.rs`), and fix the count.
5. Each finder behaviour has a test that fails on the old code.
