# Task: try other browser tools on real tests

Type: task
Status: open
Blocked by: 01, 02

## Question

Is any tool on the shortlist of ticket 02 clearly faster than Playwright with Chromium on a slice of the real tests, with the same checks?

## Context

- Read the map's [Notes](../map.md#notes) first, then the shortlist and the report of [ticket 02](02-research-survey-other-browser-engines-and-drivers.md).
- Pick one slice of about 20 tests that covers the hard features: routing, the fake clock, layout and scroll reads, keyboard input, Idiomorph morphs, and a test with more than one engine. `screen_more.spec.ts` plus a few image and scroll tests of `story_log.spec.ts` is a starting point.
- Port the slice to each shortlisted tool on its own branch. Run it, and compare with the same slice on Playwright with Chromium: wall time, CPU time, peak memory, and each check that the tool cannot make.
- A tool without layout can still win for part of the suite. If so, say which tests it could run.
- Ticket 02 shortlisted Lightpanda first and Obscura second, both behind the existing Playwright tests through `chromium.connectOverCDP`, so the port is a fixture change, not a rewrite. Then run all 219 tests on each engine, not only a slice, and list which pass, which fail and why. Its probe scripts and binaries are in `/tmp/research/browser-survey/`. It did not run the 24 layout tests on any engine; run them here. Two engines in one suite (Lightpanda for most tests, Chromium for layout) is a valid result.
- Record each tool's licence and how the gate would install it. Lightpanda is AGPL-3.0; the owner rules on a test-only dependency in [ticket 19](19-grilling-choose-what-goes-into-go-main.md).

## Done when

Each port is on a pushed branch, and the Answer follows the map's Answer rules, with one row per tool, and the work a full port of the 219 tests would take.
