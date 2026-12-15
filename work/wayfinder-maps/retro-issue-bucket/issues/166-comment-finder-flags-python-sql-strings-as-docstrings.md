# The comment finder reports Python triple-quoted SQL strings as docstrings

Type: grilling (HITL)
Status: open
Blocked by: —

## Context

During the comment pass of [issue 81](../../../issues/closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md) (2026-12-12, session `01a26c49-99eb-76a3-8581-0c8aefa0b66b`), `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --uncommitted` reported 14 triple-quoted SQL string literals passed to `conn.execute(...)` / `rows(...)` in `scripts/trial.py` and `scripts/tests/test_trial.py` as Python docstrings.

The fixer had to inspect and manually exclude all 14 entries from its classification list so it would not delete or rewrite executable SQL queries. This happens because `comment_finder.py` scans triple-quoted strings lexically instead of using Python's `ast` (where only an `Expr(Constant(str))` at the first statement of a module, class, or function is a docstring).

## Question

Should `comment_finder.py` distinguish real Python docstrings from ordinary triple-quoted string literals?

## Options

- **A (recommended):** Parse Python files with `ast` (for real docstrings only: first statement of module, class, or function) alongside `tokenize` for `#` comments, with a unit test covering a triple-quoted SQL literal inside a call.
- **B:** Leave `comment_finder.py` as-is and rely on the comment fixer to skip non-docstring triple-quoted strings.

## Additional evidence (2026-12-13, session `01a26f72`, comment fixer `01a26fa1-8d69`)

- **known** `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py:324-329` scans `.py` files with `line.strip().startswith(("#", '"""', "'''"))`.
- **known** That prefix scan missed a trailing inline `#` comment on `scripts/remove_worktrees.py:345` (`live = LiveUse.read()  # one snapshot per tree, as the module docstring promises`, a task/docstring reference); the fixer found it only by reading the full file, outside the finder's 27-comment count.
- **known** It also reported the opening `"""` (line 1) and closing `"""` (line 59) of the module docstring as two separate matches while skipping all 57 interior lines. Option A (`ast` + `tokenize`) fixes all three Python scanner defects at once.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- The integration comment pass: 29 of 1,050 lines the finder reported were string-literal content, not comments (`scripts/tests/test_validate_feature_spec.py` 16, `tests/browser/stub/layout.rs` 8, `tests/infrastructure/guardrails/structure_tests.rs` 4). Parallel comment-fixer sub-agents counted them differently (9 excluded against 2 kept), so the totals needed reconciling.

## Comments

- 2026-12-15: the owner chose a fix; [Build: the comment finder reads Python, spec tags and `.mjs` correctly](189-build-comment-finder-fixes.md) builds it.
