# Task: tune the Chromium build and launch flags

Type: task
Status: open
Blocked by: 01, 12

## Question

Do other Chromium builds or launch flags make the browser step faster with the same tests?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Playwright `^1.66.1` runs `chromium_headless_shell` today [K, `~/.cache/ms-playwright` at 2026-12-21]. Compare it with the new headless mode (`channel: "chromium"`), and measure flags such as `--disable-gpu`, `--disable-extensions`, `--disable-background-networking`, `--disable-renderer-backgrounding`, a site-isolation off switch, and a renderer process limit. Step 4 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md) lists the first flags.
- Measure each flag group on its own, and keep only the flags that save time beyond the spread.
- Label: same coverage, unless a flag changes what the page does. Say which.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per build or flag group.
