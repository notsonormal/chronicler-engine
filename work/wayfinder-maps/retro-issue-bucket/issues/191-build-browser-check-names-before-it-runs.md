# Build: a browser check prints its name before it runs

Type: build (AFK)
Status: open
Blocked by: —

## Question

Build the fix the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group e) for [a timed-out browser batch names no check](174-a-timed-out-browser-batch-names-no-check.md).

## Done when

1. `CheckReports::record` (`tests/test_utils/check_reports.rs`) prints the check's name to stderr before the check runs.
2. When a browser batch hits its nextest timeout, the build log shows the name of the check that was running. Prove it once with a check you make hang on purpose (do not commit it). If nextest does not keep the output of a timed-out test, change `.config/nextest.toml` so it does, and say so.
3. A passing browser run does not print more than one line per check.
