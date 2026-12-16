# `scripts/prepare_review_bundle.py` rejects `--branch`, breaking `/simple-after-plan`'s single-scope workflow

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `scripts/prepare_review_bundle.py` accept `--branch` as an alias for `--ref` so its scope flag matches `comment_finder.py` and `.agents/skills/simple-after-plan/SKILL.md`?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`).

- **Known:** `.agents/skills/simple-after-plan/SKILL.md:8` instructs callers to use one scope flag across every step, citing `--uncommitted`, `--branch <parent>`, or `--files …`.
- **Known:** `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py:423` accepts `--branch BASE`, whereas `scripts/prepare_review_bundle.py:275` accepts only `--ref REF` and fails with exit code 2 on `--branch`.

## Done when

1. `scripts/prepare_review_bundle.py` accepts `--branch` as an alias for `--ref` (mutually exclusive with `--uncommitted`).
2. `scripts/tests/test_prepare_review_bundle.py` verifies `--branch` produces the same bundle as `--ref`, and `python build.py py-tests` passes.
