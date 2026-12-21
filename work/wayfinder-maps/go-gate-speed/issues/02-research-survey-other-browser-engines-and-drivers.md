# Research: survey other browser engines and test drivers

Type: research
Status: claimed

## Question

Which browser engines and test drivers, as of December 2026, could run the 219 browser tests faster than Playwright with Chromium, and keep what the tests check? Which two or three are worth trying on real tests?

## Context

- The owner does not want the suite held to Playwright and Chromium only because the Rust version used them. He asked for newer and AI-oriented tools too (2026-12-21).
- Today [K, Go `346d68d`]: Playwright `^1.66.1` in `tests/browser/package.json`, which runs `chromium_headless_shell`. Chromium used 73 % of the CPU of the browser step, the Playwright Node workers 16 %, and the Go engines 11 % ([browser speed research](../../go-port/assets/browser-speed-research.md)).
- The dashboard is server-rendered HTML with HTMX 2 and Idiomorph (`assets/`). The research for go-port ticket 38 ruled out `jsdom` and `happy-dom` for HTMX and Idiomorph: they lack layout, `XPathEvaluator`, `scrollHeight` and `getSelection`.

## Steps

1. Count which browser features the tests use (grep `tests/browser/`): request routing (`page.route`, `route.fetch`), the fake clock (`page.clock`), layout and scroll reads, keyboard input, several pages or engines per test, and anything else a tool must support. Rough counts at `346d68d`: 75 route calls, 19 clock calls, 63 layout or scroll reads, 22 keyboard calls.
2. Survey the candidates from primary sources (project docs, release notes, benchmarks with a method). At least: Playwright on WebKit and Firefox; Puppeteer; WebdriverIO with WebDriver BiDi; Vitest browser mode; Go drivers that speak the Chrome DevTools Protocol (`chromedp`, `go-rod`), which could start the engine inside the test process; Lightpanda and other headless browsers built for automation and AI agents; AI browser agents (for example Stagehand, browser-use, Vercel `agent-browser`), to judge if any fits regression tests; and any newer tool the search finds.
3. For each candidate give: the engine and whether it does layout; support for each feature of step 1; the cost per test of a new page or context, if published or measurable in a minute; maturity and maintenance; the language; and what a port of the 219 tests would cost.
4. Recommend at most three candidates for [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), with the reason for each, and name the candidates you ruled out and why.

Follow `.agents/skills/research/SKILL.md`. Mark each claim known (with a URL and the date read), inferred or guessed.

## Done when

The report is in `../assets/browser-tool-survey.md`, and the Answer gives the shortlist in a few lines.
