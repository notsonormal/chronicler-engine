# Build: a browser check prints its name before it runs

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the fix the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group e) for source ticket 174, a timed-out browser batch names no check.

## Done when

1. `CheckReports::record` (`tests/test_utils/check_reports.rs`) prints the check's name to stderr before the check runs.
2. When a browser batch hits its nextest timeout, the build log shows the name of the check that was running. Prove it once with a check you make hang on purpose (do not commit it). If nextest does not keep the output of a timed-out test, change `.config/nextest.toml` so it does, and say so.
3. A passing browser run does not print more than one line per check.

## Answer

Landed on branch `retro-fixes-1215/slice-e`.

- **Done-when 1:** `CheckReports::record` prints `start <check>` to stderr before the check future runs. The `start` line has no automated test: capturing global stderr in parallel tests is unsafe, and an injected writer would not prove stderr output.
- **Done-when 2:** A throwaway check (`check_e_hang_probe`, not committed) hung under a temporary 20 s timeout override (reverted). Nextest already keeps a timed-out test's captured stderr in the build log, so `.config/nextest.toml` needed no output setting. Proof log `logs/build_20261215_211855_2182179.log`:

```text
 TERMINATING [> 20.000s] (─────) chronicler_engine::browser stub::runners::run_stub_batch_2
     TIMEOUT [  20.233s] ( 7/13) chronicler_engine::browser stub::runners::run_stub_batch_2
  stdout ───

    running 1 test
  stderr ───
      start check_e_hang_probe

    (test timed out)
```

- **Done-when 3 judgement call:** Read literally, a passing check cannot have both the pre-run `start` line and a per-check summary line. The old per-check summary lines fed `build.py --test-timings`, so they became one `timings:` line per batch. Each entry carries its name, time and status, for example `timings: check_x 0.902 OK check_y 0.500 FAIL`. `format_timings_line` in `tests/test_utils/check_reports.rs` is a pure function; `tests/test_utils/check_reports_tests.rs::timings_line_prints_each_check_name_duration_and_status` pins the exact line used by the Python fixture. `scripts/build_report.py` reads names and times from that one line.
- **Full gate:** `python build.py` passed, including browser tests: guardrails 261 passed, integration 990 passed, browser 14 passed.

Source ticket 174 was deleted after this build.
