# Commits merged to `origin/main` with Vale `SentenceLength` errors, blocking downstream `python build.py`

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Three commits (`10496d9c`, `420bd768`, `3e8f467d`) landed on `origin/main` on 2026-12-16 with Vale `SentenceLength` errors (`ENVIRONMENT.md:104`, `docs/diataxis/reference/frontend/dashboard.md:63`, `docs/specs/dashboard.md:342`), breaking `python build.py` on downstream branches. Should the repo add an automated pre-push/CI prose check or tighten the `wsl` workflow?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`, Spec review `b6741748`).

- **Known:** `10496d9c`, `420bd768`, and `3e8f467d` merged to `origin/main` on 2026-12-16 with >25-word sentences flagged by `scripts/vale_lint.py`.
- **Known:** There is no `.github/` CI workflow in the repo, so a branch merged without running `vale` on that machine passes silently until another branch runs `python build.py` on `minipc`.
- **Known (2026-12-17):** a second set reached `main` by `56fd01dd` (`docs/specs/games.md:610`, `docs/diataxis/reference/frontend/dashboard.md:20`, `tests/STRATEGY.md:128`); the retro 216 branch fixed it in `aee8d2bd`. The breakage recurs.

## Options

- **A.** Add a fast GitHub Actions workflow (or local `pre-push` hook) running `vale_lint.py`, `validate_docs.py`, and `validate_work_records.py` on `main` and PRs.
- **B.** Install and verify `vale` on `wsl` and require `python build.py clippy` / `python build.py` before every merge (also related to [197](197-build-prerequisites-text-disagrees-with-the-gate.md)).
- **C.** Do nothing and let the next `minipc` branch catch and fix upstream Vale breaks.
