# Fix pre-existing Vale FutureTense warning on AGENTS.md:46

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `AGENTS.md:46` replace `"will load"` with `"loads"` so `scripts/vale_lint.py` reports zero warnings across the repository?

## Context

Source: `/retro` 2026-12-16 of `test-suite-lean` ticket 14 (`f26d96b4` steps 612, 628, 675, 888).

- **known** `scripts/vale_lint.py:68` includes `AGENTS.md` in `ROOT_DOCS`. Running `python3 scripts/vale_lint.py --quiet` reports `0 errors, 1 warning and 0 suggestions in 64 files`, where the sole warning is `AGENTS.md:46:208` (`"lists the keys the server will load"` triggering `styles/Chronicler/FutureTense.yml`).

## Done when

1. `AGENTS.md:46` uses declarative present (`"loads"`).
2. `python3 scripts/vale_lint.py --quiet` reports `0 errors, 0 warnings and 0 suggestions` and `python build.py clippy` passes.
