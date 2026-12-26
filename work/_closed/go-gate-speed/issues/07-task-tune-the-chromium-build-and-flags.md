# Task: tune the Chromium build and launch flags

Type: task
Status: resolved
Blocked by: 01, 12

## Question

Do other Chromium builds or launch flags make the browser step faster with the same tests?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Playwright `^1.66.1` runs `chromium_headless_shell` today [K, `~/.cache/ms-playwright` at 2026-12-21]. Compare it with the new headless mode (`channel: "chromium"`), and measure flags such as `--disable-gpu`, `--disable-extensions`, `--disable-background-networking`, `--disable-renderer-backgrounding`, a site-isolation off switch, and a renderer process limit. Step 4 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md) lists the first flags.
- Measure each flag group on its own, and keep only the flags that save time beyond the spread.
- Label: same coverage, unless a flag changes what the page does. Say which.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per build or flag group.

## Answer

**Drop (coordinator, 2026-12-23).** Only 47 of the 219 tests still run on Chromium. Launch flags that turn off the GPU process, GPU compositing, the software rasterizer and smooth scrolling left Chromium at 65.9 CPU-seconds, against 67.2 and 68.8 without them (one run and two runs) [K, `~/.local/share/chronicler-evidence/go-gate-speed/chromium-spike/`]. The small headless build was in use before this map. No other build was tried. No branch.

## Comments

- 2026-12-22 (coordinator): parked until the owner rules on Lightpanda. With the split suite of [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), Chromium uses about 39 CPU-seconds of the browser step in place of 257 [K], and only the tests that stay on Chromium would gain [I]. If he accepts it, close this ticket without work, unless a small trial looks worth it. If he refuses it, this ticket is open again.
