# Build: `verify_coverage.py` hashes a function without its comments

Type: build (AFK)
Status: open
Blocked by: —

## Question

Build the fix the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group d) for [the gate-model hash changes when only a comment changes](127-gate-hash-changes-on-a-comment.md): option A, hash the function text with its comments blanked.

## Done when

1. `scripts/verify_coverage.py` hashes each listed function (and trait impl block) with its comments blanked. Strings and code count as today. The module docstring says so.
2. **No stale model gets a fresh stamp.** Migrate `.agents/skills/verify-gate/coverage.toml` this way: an entry whose old hash matches the function today gets its new hash. An entry that warns today keeps a warning after the migration. Report both lists.
3. `python scripts/verify_coverage.py check` prints no new warning on today's tree.
4. A test in `scripts/tests/test_verify_coverage.py` shows that a comment-only edit keeps the hash and a code edit changes it. It fails on the old code.
