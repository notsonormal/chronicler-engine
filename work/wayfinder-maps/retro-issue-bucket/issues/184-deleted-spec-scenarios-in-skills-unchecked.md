# Deleted spec scenario IDs cited in .agents/skills/ go unchecked by validators

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `scripts/validate_feature_spec.py` (or `scripts/validate_docs.py`) fail when `.agents/skills/**/SKILL.md` cites a spec scenario ID that no longer exists in `docs/specs/`, or stay review-only?

## Context

Source: `/retro` 2026-12-14 of `test-suite-lean` batch (`86fd8f89`, Slice 09 `e313eb0f`, Document Review `27261190`).

- **known** `scripts/validate_feature_spec.py:285-298` (`read_reference_texts()`) scans only `tests/` and `docs/specs/`, not `.agents/skills/`.
- **known** `scripts/validate_docs.py:61-72` checks `.agents/skills/**/SKILL.md` only for `UNKNOWN_ROUTE`, not scenario IDs.
- **known** Deleting `docs/specs/rewrite.md` `47.32` in `b860b1e8` passed `validate_feature_spec.py` while leaving stale `rewrite.md 47.32` citations in `.agents/skills/verify-gate/SKILL.md:17,129` (verified at `b860b1e8`, now the sole canonical rule-to-scenario index under Decision `105 and 156` in `work/wayfinder-maps/retro-issue-bucket/map.md`; a later `turn-flow` merge replaced `47.32` with `47.42` and `47.43`).

## Options to decide

- **A.** Extend `scripts/validate_feature_spec.py` (or `scripts/validate_docs.py`) to check `.agents/skills/**/SKILL.md` for `docs/specs/` scenario ID citations that no longer exist in `docs/specs/`, skipping wildcard forms such as `N.x` and property IDs such as `I.N`.
- **B.** Print a warning (or check only exact `<spec>.md <N>.<M>` pairs) in `scripts/validate_feature_spec.py` without failing on wildcard ranges.
- **C.** Keep skill scenario citations review-only via `/document-review`.
