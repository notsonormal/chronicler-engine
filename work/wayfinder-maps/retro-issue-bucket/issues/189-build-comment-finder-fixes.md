# Build: the comment finder reads Python, spec tags and `.mjs` correctly

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the fixes the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group c) for these tickets: ticket 166 (Python SQL strings reported as docstrings), ticket 170 (`SCENARIO:` carve-outs printed by default), ticket 112 (`.mjs` and `.ts` not read) and ticket 169 (carve-outs miss the `sleep` and deny reasons). Each source ticket held its evidence; it was re-checked against the tree before changing code.

The script is `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py`; the skill is `.agents/skills/chronicler-comment-fixer/SKILL.md`.

## Done when

1. **Python.** The finder lists a Python docstring only when it is a real docstring (first statement of a module, class or function, found with `ast`), and lists every `#` comment, inline ones too (found with `tokenize`). A triple-quoted SQL string is not listed. Rust string-literal content stays out of scope.
2. **Spec tags.** Lines of the form `// [docs/specs/<spec>.md] SCENARIO: N.N` are not listed. The header prints how many were skipped (`Skipped SCENARIO: N`).
3. **`.mjs` and `.ts`.** Every mode reads `.mjs` and `.ts` files through the JavaScript branch.
4. **Carve-outs.** The SKILL.md list "Five comment classes are machine-enforced" names every comment class a guardrail requires: add the `sleep` reason rule and the `src/lib.rs` deny-rationale rule (see `tests/infrastructure/guardrails/mod.rs`, the checks near lines 267, 408 and 420), say that enum-variant docs are required in `src/` only (`check_enum_variant_docs`, `tests/infrastructure/guardrails/enums.rs`), and fix the count.
5. Each finder behaviour has a test that fails on the old code.

## Answer

Landed in commit `retro-fixes-1215/slice-c`:

- `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py`: Python comments use `ast` for real docstrings and `tokenize` for every `#` comment, including inline ones; triple-quoted SQL literals are not listed. `// [docs/specs/<spec>.md] SCENARIO: N.N` lines are omitted and counted as `# Skipped SCENARIO: N` in the header. `.mjs` and `.ts` files are read through `_js_comment_lines` in every mode, and `--all` discovers them under `scripts/`, `assets/`, `.agents/`, `.pi/` and the repo root.
- `.agents/skills/chronicler-comment-fixer/SKILL.md`: carve-outs now say “Eight comment classes are machine-enforced”, name both `sleep has a reason` rules and the `src/lib.rs` deny-rationale rule, and scope enum-variant docs to `src/` only. Step 3 adds the `.mjs`/`.ts` finder-only check.
- `scripts/tests/test_comment_finder.py`: regression tests for each finder behaviour.

Tests per Done-when item:

1. Python: `PythonCommentTests.test_a_multiline_docstring_lists_every_line_including_the_body`, `test_class_and_function_docstrings_are_listed`, `test_a_triple_quoted_sql_argument_is_not_a_docstring`, `test_a_string_expression_after_the_first_statement_is_not_a_docstring`, `test_inline_hash_comments_are_listed`, `test_a_hash_inside_a_string_is_not_a_comment`.
2. Spec tags: `ScenarioTagTests.test_scenario_tag_lines_are_not_listed_and_are_counted_in_the_header`.
3. `.mjs` and `.ts`: `FileSelectionTests.test_mjs_and_ts_are_source`, `test_mjs_and_ts_use_the_javascript_comment_branch`, `test_pattern_mode_reads_mjs_and_ts`, `test_all_mode_covers_python_and_javascript`, `BranchFilesTests.test_uncommitted_mjs_and_ts_files_are_listed`.
4. Carve-outs: SKILL.md prose verified against `tests/infrastructure/guardrails/mod.rs:267,408,424`, `tests/infrastructure/guardrails/enums.rs:116`, `tests/infrastructure/guardrails/sources.rs:13` and `tests/infrastructure/guardrails/test_hygiene.rs:13`.
5. Each finder test failed on the old code: `python -m unittest scripts.tests.test_comment_finder` gave 10 failures before the fix and 26 passes after.

`python build.py` passed including browser tests.

Owner note: `--all` now also scans `.agents/**/*.{mjs,ts}` and `.pi/**/*.{mjs,ts}`; scenario filtering happens at the `print_results` boundary, while `find_comments_in_file` returns raw matches.
