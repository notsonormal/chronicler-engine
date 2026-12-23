# Research: survey other browser engines and test drivers

Type: research
Status: resolved

## Question

Which browser engines and test drivers, as of December 2026, could run the 219 browser tests faster than Playwright with Chromium, and keep what the tests check? Which two or three are worth trying on real tests?

## Context

- The owner does not want the suite held to Playwright and Chromium only because the Rust version used them. He asked for newer and AI-oriented tools too (2026-12-21).
- Today [K, Go `346d68d`]: Playwright `^1.66.1` in `tests/browser/package.json`, which runs `chromium_headless_shell`. Chromium used 73 % of the CPU of the browser step, the Playwright Node workers 16 %, and the Go engines 11 % ([browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md)).
- The dashboard is server-rendered HTML with HTMX 2 and Idiomorph (`assets/`). The research for go-port ticket 38 ruled out `jsdom` and `happy-dom` for HTMX and Idiomorph: they lack layout, `XPathEvaluator`, `scrollHeight` and `getSelection`.

## Steps

1. Count which browser features the tests use (grep `tests/browser/`): request routing (`page.route`, `route.fetch`), the fake clock (`page.clock`), layout and scroll reads, keyboard input, several pages or engines per test, and anything else a tool must support. Rough counts at `346d68d`: 75 route calls, 19 clock calls, 63 layout or scroll reads, 22 keyboard calls.
2. Survey the candidates from primary sources (project docs, release notes, benchmarks with a method). At least: Playwright on WebKit and Firefox; Puppeteer; WebdriverIO with WebDriver BiDi; Vitest browser mode; Go drivers that speak the Chrome DevTools Protocol (`chromedp`, `go-rod`), which could start the engine inside the test process; Lightpanda and other headless browsers built for automation and AI agents; AI browser agents (for example Stagehand, browser-use, Vercel `agent-browser`), to judge if any fits regression tests; and any newer tool the search finds.
3. For each candidate give: the engine and whether it does layout; support for each feature of step 1; the cost per test of a new page or context, if published or measurable in a minute; maturity and maintenance; the language; and what a port of the 219 tests would cost.
4. Recommend at most three candidates for [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), with the reason for each, and name the candidates you ruled out and why.

Follow `.agents/skills/research/SKILL.md`. Mark each claim known (with a URL and the date read), inferred or guessed.

## Done when

The report is in `../assets/browser-tool-survey.md`, and the Answer gives the shortlist in a few lines.

## Answer

Report: [browser-tool-survey.md](../assets/browser-tool-survey.md) (read 2026-12-21; two one-minute probes under `/tmp/research/`, no Go suite run).

Shortlist for [ticket 12](12-task-try-other-browser-tools-on-real-tests.md):

1. **Lightpanda 1.0.10, driven by the existing Playwright tests through `chromium.connectOverCDP`.** The only candidate with a measured gain. New context plus page 8 ms against 39 ms for Chromium. The real dashboard reached "Ready" 1.3 to 3.2 times faster in three noisy runs. A 30 MB process instead of a renderer that peaked at 367 MiB. Routing with `route.fetch` on the main document, the fake clock, keys, selection, HTMX and Idiomorph all passed the probes. Its layout is approximate (no border or body margin in `getBoundingClientRect`, glyphs measured at 0.6 em), so the 24 tests that read layout or scroll geometry may need to stay on Chromium. That would be a coverage trade. Licence is AGPL-3.0.
2. **Obscura 0.2.9 through the same fixture, only if the first fixture works.** Its layout matched Chromium in the probe, so it may take the layout tests. Not clearly faster on the dashboard, `page.clock` fails, and its documented status is experimental. Drop it if it is not faster.
3. **No third engine.** Nothing else has a sourced or measured path to faster tests with the same checks. An optional one-line try for the Chromium tickets: run the runner under Bun (Playwright 1.65) [guessed gain].

Ruled out: Playwright on Firefox (measured 8 times slower per context, 323 ms against 39 ms); WebKit (does not start here, and nothing says it is faster); Puppeteer, WebdriverIO, Selenium, `chromedp` and `go-rod` (same Chromium, which is 73 % of the CPU, so they save at most the Node 16 %, for a rewrite of about 10 500 lines without auto-retrying `expect`, `clock` or `route.fetch`); Vitest browser mode (component-test shape); agent-browser, Stagehand, browser-use and Lightpanda agent mode (they use an LLM or one process per step, and have no assertions or held routes); Servo and Ladybird (prototype and alpha).

Feature use in `tests/browser/` at Go `346d68d` (219 tests): `.route(` 75 calls in 39 tests, plus `slowTheTimer` (a route with `route.fetch` on the main document) 151 calls in about 138 tests, so about 150 tests route; `page.clock` 19 calls in 8 tests; layout or scroll reads 66 calls in 13 tests (24 tests with `getComputedStyle`, `scrollIntoView` and viewport changes); keyboard 22 `keyboard.press` and 26 `.press(` calls in 11 and 27 tests; `getSelection` 4 calls in 2 tests; `page.evaluate` 220 calls in 88 tests; `expect.poll` and `toPass` 93 calls in 53 tests; `page.request` 72 calls in 63 tests; several contexts, pages or engines per test: 0.
