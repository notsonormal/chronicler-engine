# A late scroll can close an error detail that the player just opened

Source: [ticket 08](../../wayfinder-maps/go-gate-speed/issues/08-task-replace-mock-delays-with-hold-gates.md) of the `go-gate-speed` map (2026-12-22). One run of the browser tests with every engine answer 300 ms late found it.

## The defect

- **Known:** in that run, "a start that the busy Game refuses reports in the notice" (`tests/browser/autoplay.spec.ts:258` in the Go repo) clicked Details on the notice, and the detail stayed hidden for 5 s. The test passes when the answers are not delayed. It ran once with the delay.
- **Known:** `assets/dashboard-errors.js` closes every error detail on any scroll of any element: `window.addEventListener("scroll", closeAllErrorPopovers, true)`.
- **Guessed:** the story log scrolls to its bottom when a late screen load arrives, and that scroll closes the detail that the player just opened. Nobody has reproduced this on its own.
- **Known:** a second test failed in the same way once in 657 test runs on another browser (Lightpanda): "a status error after confirming a preview shows in the status display" (`tests/browser/dashboard_part1.spec.ts:56`). It also opens an error detail while a load can still arrive.
- **Inferred:** both have the same cause. If so, this defect makes the browser tests fail at random now and then.

Evidence: `~/.local/share/chronicler-evidence/issues/113/slow-300.log`.

## Done when

- The cause is reproduced. If the guess holds, a scroll that the player did not make leaves an open error detail open, and a browser test shows it.
- If the test is at fault, this issue closes with the reason, and the test is fixed.
