# Build: `verify_coverage.py` hashes a function without its comments

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the fix the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group d) for the gate-model hash changes when only a comment changes (ticket 127): option A, hash the function text with its comments blanked.

## Done when

1. `scripts/verify_coverage.py` hashes each listed function (and trait impl block) with its comments blanked. Strings and code count as today. The module docstring says so.
2. **No stale model gets a fresh stamp.** Migrate `.agents/skills/verify-gate/coverage.toml` this way: an entry whose old hash matches the function today gets its new hash. An entry that warns today keeps a warning after the migration. Report both lists.
3. `python scripts/verify_coverage.py check` prints no new warning on today's tree.
4. A test in `scripts/tests/test_verify_coverage.py` shows that a comment-only edit keeps the hash and a code edit changes it. It fails on the old code.

## Answer

Landed: `scripts/verify_coverage.py` hashes each listed function and trait impl block with comments blanked and whitespace outside string and char literals collapsed to one space; the module docstring says so. `.agents/skills/verify-gate/SKILL.md` states the hash ignores comments and whitespace outside literals, so a comment-only edit gives no warning. `.agents/skills/verify-gate/coverage.toml` migrated all 88 entries to the new hash; none warned before the migration, so no stale model got a fresh stamp. `python scripts/verify_coverage.py check` printed no warning before and prints none after.

Tests: `scripts/tests/test_verify_coverage.py::CheckTests.test_a_comment_only_edit_keeps_the_hash_and_a_code_edit_changes_it` fails on the old code with `['Gate::release', 'Drop for Gate'] != []` after comment edits, and passes now; a comment-only edit keeps the hash and a char-literal code edit changes only `Gate::release`. Full gate `python build.py` passed (261 guardrails, 987 integration, 13 browser, exit 0).
