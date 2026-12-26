# Task: move browser tests that need no browser into Go tests

Type: task
Status: open
Blocked by: 19

## Question

After the switch, which browser tests do not need a browser, and how much shorter does the gate get when a cheaper test makes their checks?

## Context

- The owner asked for this ticket on 2026-12-23, when he accepted the speed of the gate for now ([our stance](../../../_closed/go-gate-speed/assets/gate-speed-stance.md)). It takes over tickets [13](../../../_closed/go-gate-speed/issues/13-task-move-server-only-browser-tests-out-of-the-browser.md) (move tests) and [27](../../../_closed/go-gate-speed/issues/27-task-find-the-browser-tests-that-catch-nothing-of-their-own.md) (find tests that catch nothing of their own) of the gate-speed map. Their Context sections hold the details.
- **Why it waits for the switch [K].** `internal/guardrails/speccov.go` lets only `tests/browser/` cover a `browser_*.md` scenario. So a moved test needs an edit in `docs/specs/`, which is frozen until Go owns it.
- **What the gate pays now [K].** The browser step is 83 s of a 181 s gate: 219 tests on 2 workers.
- **What can move.** [The table of all 219 tests](../../../_closed/go-gate-speed/assets/browser-test-classes.md) was made at Go `346d68d`. Tests that the catch-up with Rust ([ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md)) adds have no row in it.
  - 3 tests can leave the browser whole, and 20 more are mostly server HTML behind a click path [K, by reading].
  - About 24 to 38 tests check a server half that a Go test already covers, and one small thing in the browser [I, from a sample of 25].
- **The saving is not sure.** The upper bound is 25 s, if every one of these tests left the browser whole [I]. But a trial that merged 11 browser tests into 2 saved only about 0.5 s ([ticket 22](../../../_closed/go-gate-speed/issues/22-task-fold-browser-tests-that-share-setup.md)) [K]. A test that keeps one small browser check may save little too.

## Steps

1. **Trial first.** Take the five tests that the review in [ticket 03](../../../_closed/go-gate-speed/issues/03-task-classify-the-browser-tests.md) named: `dashboard_part2:928`, `options:64`, `prompt_presets:68`, `triggers:12` and `worlds:18` (lines at `346d68d`). Leave the server half to its Go test, put the small browser check into a sibling test, and measure the browser step. Scale the result to the whole group. Under 5 s, drop the shrinking and go on with whole tests only.
2. **Find the tests that repeat others.** Plant faults as ticket 27 describes, and put real fixed bugs back as its outside check. This holds the browser slot for up to about 5 hours (200 faults at 83 s [I]), so run it at night and make it able to continue after a stop.
3. **Show the owner the list** of tests to move, shrink or remove, with the time each group saves and each check that no browser makes any more. He rules on it before a test changes.
4. **Move them.** A moved scenario goes to the matching spec that is not a `browser_*.md` file, in the same words.
5. **Prove each move.** Plant one fault that made the old browser test fail. The new test must fail on it too.

## What already exists

- The benchmark `scripts/gate_bench.py` is not on Go `main`. Take it from the branch `speed/integration` at `a1c17af`.
- `scripts/gate_reach.py` on the branch `speed/reachable-tests` (`af017b0`) records which test reaches which Go function, so that a fault runs only the tests that can see it. Page scripts are not in its record: a fault there runs all tests.
- `gremlins` in `mise.toml` plants faults in Go code.
- The evidence of the gate-speed map expires 30 days after that map closes. Measure again and do not depend on it.

## Failure modes

- **A Go test sees the HTML and not the page.** It passes when a page script is broken. Keep a browser test for each path that a page script takes part in.
- **A removed test took its clicks along.** The tests with `needsRealClicks` in `tests/browser/support/chromium.ts` prove that nothing covers the main controls. Keep each of those controls clicked on Chromium.
- **A test that noticed nothing can still be needed.** The faults may have missed its subject. Plant at least 3 faults aimed at its scenario before you name it.

## Not in scope

- `jsdom` or `happy-dom` for HTMX or Idiomorph: they miss real browser bugs.
- A second, quicker gate (owner, 2026-12-23).

## Done when

The Answer has the list that the owner approved, the browser step and the full gate before and after, and the fault that proves each moved check. If steps 1 and 2 find under 5 s together, the Answer says so and nothing moves.
