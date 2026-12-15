# The gate-model hash changes when only a comment changes

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`verify_coverage.py` hashes the raw source of each listed function, so a comment edit raises the verify-gate warning. Must the hash leave out comments?

## Context

Source: `/retro` 2026-11-22 of [Build the scene entries](../../../_closed/long-term-memory-and-state/issues/17-build-scene-entries.md), retro session `e91f4262`.

- **known** `scripts/verify_coverage.py:210` hashes the raw text. Comments are blanked only to count braces (docstring :25-27).
- **known** A comment-only edit in `Job::options_step` made the coordinator run `check.py` again (about 40 s), undo a line wrap and record new hashes.
- Related to 121 (closed 2026-12-06: the warning gained a short path), which is a different fix.
- **known** Again on 2026-11-28, issue 28 section 10 (`fc0a1f00`, session `a4b29b4a`): only a comment of `GameWriter::accept_for_autoplay` changed, and the implementer ran the whole verify-gate check (`check.py`, `--mutants`, `record`) to record one new hash.
- **known** Again on 2026-12-05, invariant-audit ticket 05: a comment pass (`01a2483a-4c57`) deleted comments in `GameWriter::stop`, `GameCatalogue::create_game` and `GameCatalogue::reset` and ran `record`. The fix pass (`01a2483d`) restored them and ran `check`, `record` and `check` again. No code changed in either pass. The briefs had to explain the hash rule each time.

## Options to decide

- **A.** Hash the text with comments blanked, with a test in the script's Python tests.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `verify_coverage.py` hashes a function without its comments](190-build-coverage-hash-ignores-comments.md) builds it.
