# `scripts/vale_lint.py --fix` passes `--mode=auto`, which the installed Vale rejects

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `--fix` of `scripts/vale_lint.py` work with the installed Vale, or should it go?

## Context

Source: `/retro` 2026-12-15 of the `retro-fixes-1215` batch run (coordinator session and its sub-agents). Found by the slice-a implementer while it changed `vale_lint.py`; no ticket covered it.

- **Known:** `scripts/vale_lint.py:141-142` appends `--mode=auto` when `auto_fix` is set. `vale --mode=auto tmp/v.md` (Vale 3.25.1, the version `build.py` tells the agent to install) prints `unknown flag: --mode` and the usage text.
- **Known:** the `--fix` help text (`vale_lint.py`, "Run Vale in auto-fix mode (--mode=auto). RISKY on spec docs") promises a mode that cannot run.

## Done when

1. `python scripts/vale_lint.py --fix <file>` either runs Vale's fixer with a flag that Vale 3.25.1 accepts, or the `--fix` option and its help text are gone.
2. A test in `scripts/tests/test_vale_lint.py` fails on the old code.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has no Vale step, and none is planned. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
