# `build.py` `--- Failures ---` epilogue hides `duplicates` causes behind trailing test clones

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `build.py` and `scripts/build_report.py` extract the `[FAIL] duplicates:` summary line and the `## New production clones` / broken accept-mark lines for the `--- Failures ---` epilogue instead of printing the last three lines of `## Test clones`?

## Context

Source: `/retro` 2026-12-15 of the Issue 88 build session (coordinator `3fc73e16`, implementer `9ffa4522`).

- **Known:** `build.py:328-336` configures `StepSpec("duplicates", "Checking for duplicate code...", "python scripts/healthcheck.py duplicates")` with default `output=OUTPUT_PLAIN`. On failure, `build.py:1104-1122` falls through to `build_report.tail(run.text)` (the last 3 output lines).
- **Known:** `scripts/healthcheck.py:463-494, 554-559` prints `[FAIL] duplicates: ...` and `## New production clones of 8+ lines` near the top of the output, followed by `## Production clones` and up to 10 `## Test clones` at the bottom.
- **Known:** In Issue 88, `duplicates` failed three times (`9ffa4522` steps 212 and 237; `3fc73e16` step 80). Each time, the `--- Failures ---` epilogue and `tail` printed only the bottom lines of `## Test clones` (for example `})`, `.expect("update_settings should succeed") ... [truncated]`, and `` ``` ``), hiding `[FAIL] duplicates: 1 new production clone(s) of 8+ lines against main` (`logs/build_20261215_231233_140416.log:103-130`) and forcing the agent to read the build log.

## Done when

1. `build.py` gives the `duplicates` step a dedicated output mode (mirroring `OUTPUT_VALE`) whose extractor in `scripts/build_report.py` surfaces the `[FAIL] duplicates:` summary line and the new production clone headers or broken accept-mark errors in `--- Failures ---` (falling back to `tail` when none match, such as when `npx` or `jscpd` fails to run).
2. Unit tests in `scripts/tests/test_build_report.py` cover both a failed `duplicates` run with trailing test clones and a tool-launch failure, and fail on the old code.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. About `build.py` and `jscpd`. Go has no such step. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
