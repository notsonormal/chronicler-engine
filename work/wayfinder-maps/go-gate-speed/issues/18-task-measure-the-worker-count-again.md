# Task: measure the browser worker count again

Type: task
Status: claimed
Blocked by: 29, 04, 05, 06, 07, 08, 09, 10

## Question

After the kept browser changes are on `speed/integration`, which Playwright worker count (2, 3 or 4) gives the fastest browser step and gate with no flakes and within the memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Go-port ticket 21 measured 3 workers at 159 s and 3.2 GiB, with one connection reset; 2 workers at 164 s and 2.2 GiB [K, `tests/browser/playwright.config.ts` comment]. The kept changes cut Chromium's work and memory, so the answer may differ now.
- Step 5 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md) gives the bar: raise the count only if peak memory stays well under the cap, the time improves beyond the spread, and the flake rule of the map holds. Measure the full gate too, not only the browser step, because the Go steps share the CPUs.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per worker count.
