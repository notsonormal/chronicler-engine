# Task: measure the browser worker count again

Type: task
Status: resolved
Blocked by: 29, 04, 05, 06, 07, 08, 09, 10

## Question

After the kept browser changes are on `speed/integration`, which Playwright worker count (2, 3 or 4) gives the fastest browser step and gate with no flakes and within the memory cap?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Go-port ticket 21 measured 3 workers at 159 s and 3.2 GiB, with one connection reset; 2 workers at 164 s and 2.2 GiB [K, `tests/browser/playwright.config.ts` comment]. The kept changes cut Chromium's work and memory, so the answer may differ now.
- Step 5 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md) gives the bar: raise the count only if peak memory stays well under the cap, the time improves beyond the spread, and the flake rule of the map holds. Measure the full gate too, not only the browser step, because the Go steps share the CPUs.
- Label: same coverage.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per worker count.

## Answer

**Keep 2 workers (coordinator, 2026-12-23). Label: same coverage.** The browser step is bound by the CPU, so a third worker adds cost and no speed. Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/worker-count/`; the variant is the last commit of the branch `speed/worker-count`, which is not merged.

| workers | wall | CPU-seconds | peak tree memory | CPUs used by others |
|---|---|---|---|---|
| 2 | 84.1 s | 175 | 2157 MB | 0.56 |
| 3 | 85.7 s | 202 | 2933 MB | 0.51 |
| 3 | 83.0 s | 196 | 2927 MB | 0.48 |
| 2, on a busy machine | 111.7 s | 196 | 2120 MB | 1.19 |

All runs passed 219 of 219 [K]. Few runs, but the direction is clear: CPU-seconds go up by about 24. 4 workers were not tried.
