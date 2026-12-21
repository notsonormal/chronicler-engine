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

## Done when

Each port is on a pushed branch, and the Answer follows the map's Answer rules, with one row per tool, and the work a full port of the 219 tests would take.
