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
