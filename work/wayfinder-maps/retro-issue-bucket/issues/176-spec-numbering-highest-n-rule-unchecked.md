# `validate_feature_spec.py` does not check the highest-`N` scenario numbering rule

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `scripts/validate_feature_spec.py` check that newly added scenarios in a spec file use the next free `M` under the file's highest `N` (as `tests/STRATEGY.md` requires), and should existing drift such as `1.19–1.20` after `6.4` in `docs/specs/actions.md` be grandfathered or renumbered?

## Context

- **Source:** Retro of issue 91 (`68614873`, 2026-12-14) and its sub-agent sessions (`e0b4e8e8`, `defbef6d`).
- `tests/STRATEGY.md` (§Numbering, lines 215–219) requires each new scenario to take the next free `M` under the highest `N` of its file, while `scripts/validate_feature_spec.py` checks only duplicate IDs, bare references, surface, and coverage.
- Commit `7d97b472` added `Scenario 1.19` and `Scenario 1.20` to `docs/specs/actions.md` even though `Scenario 6.4` already existed (`85bc9f38`). The issue 91 implementer saw `1.20` at the end of the file, added `1.21–1.23`, and passed `spec-coverage`; only the document review caught the rule breach and forced a renumber to `6.5–6.7`.
