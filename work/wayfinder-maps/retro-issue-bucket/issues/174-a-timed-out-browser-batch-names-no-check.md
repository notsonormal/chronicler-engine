# A timed-out browser batch names the batch, not the check that hung

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should the browser runners print each check's name before it runs, so a nextest timeout of a batch shows which check hung?

## Context

- **Source:** Retro of the `test-suite-lean` coordinator session `01a27189` (2026-12-13 to 2026-12-14) and its sub-agent sessions.
- Ticket 12 build: nextest printed `TIMEOUT [180.083s] … stub::runners::run_stub_batch_1` and the epilogue `FAIL … run_stub_batch_1 / test timeout`; a direct `--nocapture` run hit the tool timeout showing only `running 1 test`. The agent patched `eprintln!("DBG start {name}")` into `tests/browser/stub/support.rs` to find it. Cost: about 25 minutes and two 180 s timeouts.
- Since ticket 12 every browser test is a batch of 6–30 checks, so each timeout now hides the check. `CheckReports::record` in `tests/test_utils/check_reports.rs` is the one place both runners pass through.

## Comments

- 2026-12-15: the owner chose a fix; [Build: a browser check prints its name before it runs](191-build-browser-check-names-before-it-runs.md) builds it.
