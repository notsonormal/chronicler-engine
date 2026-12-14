# Retired scenario numbers can be reused silently because validate_feature_spec.py checks only live specs

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How should the "never reuse a deleted scenario number" rule be enforced — via a retired-numbers record per spec, a git-history check in `validate_feature_spec.py`, or staying review-only alongside ticket 176?

## Context

Source: `/retro` 2026-12-14 of `test-suite-lean` batch (`86fd8f89`, Slice 09 `e313eb0f`, Slice 09 Review `fa94d25d`).

- **known** `tests/STRATEGY.md:217-221` forbids changing or reusing deleted scenario numbers, while `scripts/validate_feature_spec.py:318-327` only parses and checks live declarations in `docs/specs/*.md`.
- **known** Slice 09 (`e313eb0f`) added `Scenario 45.27` in `docs/specs/screen.md` (where `45.26` was the highest live number) and passed `validate_feature_spec.py`; only manual `git log -S` during review (`fa94d25d`) caught that `45.27` had been deleted in `aa623b09`.
- **known** This gap is distinct from ticket `172` (parallel branches claiming the same new scenario number) and ticket `176` (checking the highest-`N` live prefix rule).

## Options to decide

- **A.** Keep a retired-numbers record per spec file (for example a comment or footer list in `docs/specs/*.md`) and have `scripts/validate_feature_spec.py` reject declarations of retired numbers.
- **B.** Have `scripts/validate_feature_spec.py` check git history for previously declared scenario numbers in `docs/specs/*.md` and fail when a newly added declaration reuses a previously deleted number.
- **C.** Keep retired scenario number reuse review-only alongside ticket `176`.
