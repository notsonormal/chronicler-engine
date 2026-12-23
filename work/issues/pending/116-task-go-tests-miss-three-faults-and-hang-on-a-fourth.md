# Go tests miss three planted faults and hang on a fourth

Source: tickets [16](../../_closed/go-gate-speed/issues/16-task-run-only-the-browser-tests-a-change-can-reach.md) and [26](../../_closed/go-gate-speed/issues/26-task-skip-browser-tests-when-the-engines-replies-are-unchanged.md) of the `go-gate-speed` map (2026-12-23). They planted faults in the Go repo to test which browser tests can be skipped.

## The gaps

- **Known:** no test fails when `internal/application/views/worlds.go` uses the singular for a count of 0 in the Worlds tree and not for a count of 1 (fault `g02`).
- **Known:** no test fails when `settings.html` shows another text for a Connection test that passed (fault `t02`).
- **Known:** no test of behaviour fails when `styles.css` hides the close control of the Rewrite panel (fault `c01`). Only the lock of the shared files fails, and it fails for any edit of that file.
- **Known:** when the engine reads no Memory Entry (fault `g16`), `internal/application/jobsteps` and `internal/scenarios` do not fail at once. They hang until the limit of 10 minutes.

Evidence: `~/.local/share/chronicler-evidence/go-gate-speed/reachable-tests/faults.md` and the `faults/` folder beside it.

## Done when

- A test fails for each of the first three faults, or this issue says why the text or the control is not worth a test. A test for the close control reads `docs/specs/browser_*.md`, so it waits for the switch.
- With fault `g16`, the two packages fail in seconds and name what they waited for.

## Comments

- 2026-12-23: a related gap. 18 smaller controls are clicked only by tests that run on Lightpanda, where a click does not prove that nothing covers the control. Examples: Test in the Connection dialog, Show changes in the Rewrite panel, Add Preset. The ideal fix is a run that records the clicked controls and fails when no Chromium test clicks one. Until then, `scripts/gate.sh --release` clicks them on Chromium before a release. The count is from Go `d1a3fbd`.
