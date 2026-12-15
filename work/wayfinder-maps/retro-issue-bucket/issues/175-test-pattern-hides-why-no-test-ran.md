# `test-pattern` with no matching test fails without saying why

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `python build.py test-pattern` print nextest's `error:` line when the step fails with no failed test, and reject a pattern holding whitespace?

## Context

- **Source:** Retro of the `test-suite-lean` coordinator session `01a27189` (2026-12-13 to 2026-12-14) and its sub-agent sessions.
- Ticket 06 build: `python build.py test-pattern "worlds::test_a … worlds::test_b" --test-target http` ended `Failed steps: Running test-pattern step...` and `nextest: 0 passed, 0 failed, 593 skipped`, with no Failures block. `error: no tests to run` was only at line 22 of the log; the agent needed two greps and two more runs.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
