# `scripts/close_map.py` and `scripts/validate_work_records.py` ignore `work/wayfinder-maps/` paths in `scripts/`

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `scripts/close_map.py` rewrite `work/wayfinder-maps/<closed-map>` path tokens inside `scripts/` (skipping synthetic test fixtures), and can `scripts/validate_work_records.py` flag stale `work/wayfinder-maps/` / `work/_closed/` paths in `scripts/`?

## Context

Source: `/retro` 2026-12-15 of the `retro-192-193` batch run (sessions `e15a8df2` and `6a31e443`).

- **Known:** `citing_files(root)` (`scripts/work_records.py:269-284`), `scripts/close_map.py:7-9,77`, and `scripts/validate_work_records.py:17-22,62-71` scan only root `*.md`, `docs/**/*.md`, `.agents/skills/**/*`, and live `work/**/*.md`. Neither script scans `scripts/`.
- **Known:** Commit `fcfb7922` closed `prompt-evals` and rewrote 59 markdown files, leaving `scripts/eval/scoring.py:93` (`work/wayfinder-maps/prompt-evals/assets/judges.md`) and `scripts/tests/test_eval_checkers.py:573` (`work/wayfinder-maps/prompt-evals/assets/criteria.md`) pointing at the moved folder. `scripts/eval/cases/quantifier-jev-second/set.json:7` also cites a `work/wayfinder-maps/jev-quantifier/` path.
- **Known:** That stale path broke `py-tests` (`test_the_option_texts_are_the_ones_criteria_md_agreed`, `FileNotFoundError`) on `main` until `retro-192-193/integration` fixed both lines in `a93c0be7`.

## Done when

1. `scripts/close_map.py` rewrites `work/wayfinder-maps/<closed-map>` path tokens in non-fixture files under `scripts/` (while skipping synthetic test fixtures like `"work/wayfinder-maps/alpha/..."` in `scripts/tests/`).
2. `scripts/validate_work_records.py` checks `work/wayfinder-maps/` and `work/_closed/` path tokens in non-fixture files under `scripts/` and reports stale paths.
3. Unit tests in `scripts/tests/` cover both the rewrite and the stale-path check.
