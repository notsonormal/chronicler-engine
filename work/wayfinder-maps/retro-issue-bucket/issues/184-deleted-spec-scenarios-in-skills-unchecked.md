# Deleted spec scenario IDs cited in .agents/skills/ go unchecked by validators

Type: grilling (HITL)
Status: resolved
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


## Recurrence (2026-12-16, `test-suite-lean` ticket 14)

- **known** Deleting `browser_dashboard.md` `16.55` in `c3d0e7a9` passed `scripts/validate_feature_spec.py` (`711 declared, 711 covered`) and escaped the builder (`f26d96b4`), document reviewer (`db1c05cb`), and spec reviewer (`d8c1e563`), leaving `.agents/skills/verify-gate/SKILL.md:17,153` citing the range `browser_dashboard.md 16.55-16.57` (caught only by the retro scout `9c64ef96` and fixed before merge). Any validator under Option A/B should also parse `N.M-N.K` ranges, not only single `N.M` IDs.
- **known** Document review (`db1c05cb`) also surfaced a pre-existing stale citation `(browser_worlds.md 29.2)` in `docs/diataxis/reference/coding_standards/integration_test_standards.md:111` (missed by `scripts/validate_docs.py:140` because the word `Scenario` was omitted, and skipped by `scripts/validate_feature_spec.py:291`). Option A/B should decide whether `docs/diataxis/` `<spec>.md N.M` citations are checked alongside `.agents/skills/**/SKILL.md`.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. 2 incidents. All 73 citations are in `verify-gate`, a skill about the Rust gate files. Go has its own models and diagrams. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
