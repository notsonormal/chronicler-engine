# Missing `?v=` cache-bust bumps in `assets/index.html` rely on review

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`assets/index.html` uses manual integer query strings (`?v=19`, `?v=31`) to bust browser caches for `/assets/*.js` and `/assets/*.css`, and no guardrail or script checks them. When an agent edits a JS or CSS file and forgets the bump, returning browsers serve stale code. Should cache-bust query strings become automated content hashes verified by a guardrail?

## Context

Source: `/retro` 2026-12-14 of the `turn-flow` batch build (`df86d919`), tickets 05+07 (`b79d50ad`, slice review `a82c5c52`) and ticket 04 (`a043e583`).

- **known** `assets/index.html:7-11,270-279` carries manual `?v=N` integers; `rg "\?v=|index\.html" tests/infrastructure/guardrails/ scripts/` finds zero checks on `?v=`.
- **known** `b79d50ad` edited `assets/dashboard-action-area.js` and `assets/dashboard-game-settings.js` without bumping `?v=` in `assets/index.html`; slice reviewer `a82c5c52` caught it as a shipped-asset bug.
- **known** Parallel branches (`turn-flow/04-action-area` and `turn-flow/05-07-early-send-verify-gate`) also collided on `assets/index.html` `?v=` integers at merge time.

## Options to decide

- **A.** Stamp short content hashes (`?v=<sha256-8>`) in `assets/index.html` via `scripts/precommit_regenerate.py` (or `build.py`), and add a guardrail in `tests/infrastructure/guardrails/screen.rs` verifying each `?v=` hash matches its on-disk asset.
- **B.** Compute and inject asset hashes at server startup when serving `index.html` (no tracked `?v=` churn or merge conflicts).
- **C.** Keep manual integers and rely on review.

## Comments

- 2026-12-15: the owner chose a fix; [The browser checks each asset for changes, so `index.html` needs no version numbers](../../../issues/in-progress/92-feature-assets-revalidate-instead-of-version-numbers.md) builds it.
