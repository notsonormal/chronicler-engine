# Survey: other browser engines and test drivers for the Go browser tests

Status: research complete. Read on **2026-12-21** (every "read" date below is that day). Read-only on the Go repo (`/workspace/chronicler-engine-go`, `346d68d`). Probes ran only under `/tmp/research/browser-survey/` (scripts there: `probe-engine.mjs`, `cap.mjs`, `dash.mjs`, `nav.mjs`; the folder is scratch and may be gone).

Claims are marked **[K]** known (source URL, or a measurement named here), **[I]** inferred, **[G]** guessed.

## Answer in short

Try **Lightpanda 1.0.10 driven by the existing Playwright tests over CDP** first, and **Obscura 0.2.9 through the same fixture** second (it costs one endpoint change once the Lightpanda fixture exists). No engine other than these two has a path to a clear speed-up with the same checks. The drivers that keep Chromium (Puppeteer, WebdriverIO, chromedp, go-rod) can save at most the Node share of the browser step (about 16 % of its CPU [K, measured at `dfdd654`]) and cost a rewrite of about 10 500 lines. Details and the ruled-out list follow.

## 1. What the 219 tests use (Go `346d68d`, `tests/browser/`)

Counted with grep over `*.spec.ts` and `support/*.ts`. "Tests" counts the 219 `test(` blocks that contain the pattern in their own body; helper calls are counted separately because `support/screen.ts` hides routes behind helpers. [K, measured 2026-12-21]

| Feature | Raw calls | Tests (own body) | Note |
|---|---:|---:|---|
| `.route(` (page/context routes) | 75 | 39 | `route.fulfill` 52, `route.abort` 12, `route.fetch` 8, `route.continue` 3, `route.request` 7 |
| `slowTheTimer()` helper (route + `route.fetch` + rewrite of the HTML shell) | 151 | 138 incl. direct `route.fetch` | the one helper in the setup of most tests: it routes `/$/` and edits `data-poll-ms` in the document |
| Routing, direct or through any helper (`slowTheTimer`, `holdRoutes`, `holdScreenLoads`, `installTextCheckPreview`) | — | about 150 [I: regex over-matches `hold*`] | so a tool without `route.fetch` on the main document cannot run most of the suite |
| `holdRoutes` / `holdScreenLoads` (held responses) | 25 / 24 | — | async handler that waits, then fulfils |
| `page.on("request*")`, `requestfinished`, `waitForRequest/Response` | 45 | 59 incl. `recordScreenLoads` | reads response bodies |
| `page.request.*` (node-side HTTP, not the browser) | 72 (incl. `bumpRevision`) | 63 | does not touch the browser engine |
| `page.clock` | 19 (`install` 8, `runFor` 11) | 8 | |
| Layout and scroll reads (`scrollHeight`, `scrollTop`, `clientHeight`, `getBoundingClientRect`, `boundingBox`, `offsetHeight`, `offsetTop`) | 66 | 13 | wider set with `getComputedStyle` (20 calls, 10 tests), `scrollIntoView`, `toBeInViewport` (1), `setViewportSize` (3): 24 tests |
| Keyboard: `keyboard.press` / `locator.press` / `pressSequentially` | 22 / 26 / 2 | 11 / 27 | keys: Enter, Escape, Arrow*, Tab, Home, End, Control+Enter |
| `getSelection` (`window.getSelection()`) | 4 | 2 | no XPath |
| `page.evaluate` / `locator.evaluate` | 220 | 88 | |
| `expect.poll` / `toPass` | 93 | 53 | |
| Focus: `toBeFocused` 40, `.focus()` 26 | 66 | 32 | |
| `selectOption` | 62 | 27 | |
| `reload` / `goBack` / `goForward` | 12 | 12 | |
| `setInputFiles` | 2 | 1 | |
| Assertions: `toBeVisible` 348, `toHaveText` 230, `toBeHidden` 158, `toHaveCount` 149, `toHaveAttribute` 146, `toHaveValue` 139, `toContainText` 120, `toBeFocused` 40 | | | auto-retrying `expect`; the other tools lack it |
| `getBy*` locators | 4 | — | all other locators are CSS (1 988 `locator(`; one `:has-text(...)`) |
| Several contexts, pages, engines or browsers per test | 0 | 0 | `launch()` is called once in each of the 219 tests |
| Screenshots, traces, video, downloads, cookies, storage state, WebSocket, SSE, iframes, shadow DOM, `addInitScript`, `exposeFunction` | 0 | 0 | |
| `test.describe`, `beforeAll`, `afterAll`, `beforeEach`, `afterEach` | 0 | 0 | |

Dashboard side [K, `grep` of `assets/dashboard-*.js`, 2026-12-21]: no `IntersectionObserver`, `ResizeObserver`, `MutationObserver`, `matchMedia`, `getSelection`, XPath, `EventSource`, or `contenteditable`; `requestAnimationFrame` 2, `showModal` 1, `scrollIntoView` 1, `scrollTop`/`scrollTo` 14 each, `getBoundingClientRect` 4. HTMX 2 (`htmx.min.js` 47.8 kB) and the Idiomorph extension (11 kB).

Today's costs [K, `browser-speed-research.md` at `dfdd654`]: Chromium 73 % of the CPU of the browser step (renderers 125 s of 245 s), Playwright Node workers 14 % (+2 % runner), Go engines 11 %. Fixed overhead per test 460 ms mean (`openDashboard` 284 ms, server launch 135 ms). A Chromium renderer reached 367 MiB RSS.

## 2. Probes (one minute each, in `/tmp/research/browser-survey/`)

Machine: `minipc`, other agents running (load average 2.6 at the start, 6.1 at the end), so **absolute times are noisy; read ratios, and read the spread between the runs**. Playwright 1.66.1 (`playwright-core`) drove all four engines; the Chromium is the repo's `chromium_headless_shell-1260` (reports 161.0.8219.4).

### 2a. Per-context cost on a small HTMX + Idiomorph page [K, measured]

Page: `htmx.min.js` and `idiomorph-ext.min.js` copied from the Go `assets/`, one `hx-get` morph (`hx-swap="morph:outerHTML"`) on load, served by `python3 -m http.server` on loopback. Loop: new context (1280×720) → new page → `goto` → wait for the morphed element → close context. 2 warm-ups, then 15 samples, median. Script `probe-engine.mjs`.

| Engine (version) | Connect / launch | New context + page | `goto` + morph ready | Close context | Memory (idle process after probe) |
|---|---:|---:|---:|---:|---|
| Chromium headless shell 161 (Playwright launch) | 76–82 ms | **38–39 ms** | 65–69 ms | 5 ms | not measured |
| Firefox 162.0.1 (Playwright, Juggler) | 595–837 ms | **323–326 ms** | 134–141 ms | 11–12 ms | not measured |
| Lightpanda 1.0.10 (`serve`, CDP) | 47–49 ms | **8 ms** | 44–46 ms | 3–4 ms | 30 MB RSS |
| Obscura 0.2.9 (`serve`, CDP) | 43 ms | **17 ms** | 74 ms | 3 ms | 50 MB RSS |

Two runs each for Chromium, Firefox and Lightpanda (ranges above); one run for Obscura.

### 2b. The real dashboard [K, measured, noisy]

Script `dash.mjs`: one real Go engine (`tmp/chronicler-browser`, mock provider, temporary copy of `data/` as in `support/engine.ts`), then for each engine 6 times: new context → `goto` → wait for `#status-display` to say "Ready"; median of 6. On the 6th page it also sends an Action through `#command-form` (waits for the mock narration text), then clicks the settings tab and waits for `#role-select-quantifier`. This is not the test suite and not 219 tests. It ran three times:

| Run | Chromium | Lightpanda | Obscura |
|---|---:|---:|---:|
| 1 | 571 ms | 235 ms | — |
| 2 | 337 ms | 263 ms | 730 ms |
| 3 (load average 6) | 584 ms | 181 ms | 567 ms |

All three engines reached Ready, took the Action, showed the narration and opened the settings tab [K]. Lightpanda was faster in all three runs (by 1.3× to 3.2×); Obscura was slower in run 2 and level with Chromium in run 3 (567 vs 584 ms), so not clearly faster [K]. The spread between runs is as large as the gap in run 2, so this is a hint to test, not a saving [I].

### 2c. Feature probe through Playwright (`cap.mjs`, `nav.mjs`) [K, measured]

A page with a scroll box, 50 %-width padded wrapping text, input, textarea, select, a 1 s ticker, a keydown logger and an `hx-get` button.

| Check | Chromium | Lightpanda 1.0.10 | Obscura 0.2.9 |
|---|---|---|---|
| `scrollHeight` / `clientHeight` of a 100 px box with 150 px content | 150 / 100 | 150 / 100 | 150 / 100 |
| set and read `scrollTop` (clamped) | 50 | 50 | 50 |
| `getBoundingClientRect` / `boundingBox` of that box (1 px border, 8 px body margin) | 302×102 at (8, 8) | **300×100 at (0, 0)** (border and body margin not counted) | 302×102 at (8, 8) |
| width of a 50 % box with 40 px padding | 672 | **680** | 672 |
| `fill`, `press("Enter")`, `keyboard.press` ArrowDown and Escape; `focus`; `selectOption`; Range + `getSelection().toString()` | pass | pass | pass |
| click an `hx-get` button, HTMX swaps the fragment | pass | pass | pass |
| `page.clock.install()` + `runFor(3000)` moves a `setTimeout` ticker | pass (3) | pass (3) | **fail**: `TypeError: Cannot read properties of undefined (reading 'bind')` |
| `route.fulfill`, `route.fetch` + `fulfill({response, body})`, `route.abort` | pass | pass | pass |
| `page.route(/\/$/)` with `route.fetch` on the main document (what `slowTheTimer` does), and `requestfinished` events | pass | pass | not probed |
| `setViewportSize` and a `@media (max-width)` rule | pass | pass | pass |
| `getComputedStyle().paddingLeft` | 20px | 20px | 20px |

Reading: both Lightpanda and Obscura are driven by Playwright over CDP and pass the features the suite uses most. Lightpanda's layout is **approximate** (see 3a), so the 24 tests that read layout or scroll geometry may differ. Obscura reproduced Chromium's numbers in this one probe [K for the probe, G for the general case], but its `page.clock` fails and it was not faster on the dashboard.

## 3. Candidates

For each: engine and layout; the features of section 1; cost per context; maturity; language; cost of porting the 219 tests.

### 3a. Lightpanda 1.0.10 (headless browser for agents and automation)

- **Engine** [K]: written from scratch in Zig, V8 for JS, html5ever for HTML, libcurl for HTTP; "Not a Chromium fork"; layout "built for agents (still improving)". README read 2026-12-21: <https://github.com/lightpanda-io/browser>. Its `scripts/layout_boxes.js` header says text is measured with "every glyph 0.6em, a space 0.33em", so its layout is a model, not Blink's [K, same repo at `c33fca7`]. My probe confirmed the difference (2c).
- **Protocols** [K]: CDP and WebDriver BiDi servers (`lightpanda serve`, `--protocol webdriver`); the README lists Network interception, Click, Input form, CORS, Fetch/XHR. The 1.0.10 release notes (<https://github.com/lightpanda-io/browser/releases/tag/1.0.10>, read 2026-12-21; released 2026-12-18 by the GitHub API) name Playwright's `page.setViewportSize`, `consoleMessage.timestamp()`, `waitForEvent('filechooser')`, `context.setOffline()` as fixed or added, so Playwright is a tested client. Domains in source: `Fetch` (`fulfillRequest`, `continueRequest`, `failRequest`), `Input` (`dispatchKeyEvent`, `insertText`), `Emulation` (`setDeviceMetricsOverride`), `Page` (`reload`, `addScriptToEvaluate`) [K, `src/server/cdp/domains/`].
- **Features of section 1** [K measured in 2c unless noted]: routing incl. `route.fetch` on the main document: yes; keyboard: yes; selection: yes; `page.clock` (Playwright injects JS): yes; viewport + media query: yes; scroll reads: yes but geometry approximate; `page.request` is node-side: unaffected [I]. Not probed: `requestfinished` response bodies of held routes under load, `toBeInViewport`, `dialog.showModal` focus (1.0.10 notes say focus moves into the dialog [K]), `dispatchEvent`, `setInputFiles`.
- **Cost per context** [K, 2a]: 8 ms vs 39 ms for Chromium; page load of the HTMX morph page 45 ms vs 67 ms; process 30 MB RSS vs a Chromium renderer whose peak was 367 MiB in the repo's baseline [K]. Vendor claim: 9× faster and 16× less memory than headless Chrome over 100 pages on an AWS m5.large; method at <https://github.com/lightpanda-io/demo/blob/main/BENCHMARKS.md#crawler-benchmark> (live-site crawl, not a local-page test; I did not read that page) [vendor claim, not applicable to this suite].
- **Maturity**: 43.6 k stars, last push 2026-12-21, 1.0.10 (GitHub API, 2026-12-21). Licence **AGPL-3.0** [K, API]: we would run its binary and not link it; this is a question for the owner if the binary is ever redistributed [I]. Telemetry on by default; `LIGHTPANDA_DISABLE_TELEMETRY=true` turns it off [K, README]. Linux x86_64 release binary 78 MB [K].
- **Language**: Zig engine; drive it from any CDP client, including Playwright.
- **Port cost** [I]: small for the first slice. Playwright's own runner stays. Change: a `browser` fixture override that calls `chromium.connectOverCDP(endpoint)`, one `lightpanda serve` per worker, one new context per test. The Playwright docs warn that `connectOverCDP` "is significantly lower fidelity than the Playwright protocol connection" and that launch arguments are not reproduced (<https://playwright.dev/docs/api/class-browsertype#browser-type-connect-over-cdp>, read 2026-12-21). Expect the 24 layout-reading tests, and some assertions on visibility and focus, to need changes or to stay on Chromium. The gate would then run two browser projects. `max_browser_connections=16` (server log) is enough for 2–3 workers [K].
- **Risks**: faux layout; AGPL; young protocol coverage (the release note list shows features added every release); Playwright over CDP is lower fidelity.

### 3b. Obscura 0.2.9 (Rust headless browser for scraping and agents)

- **Engine** [K]: Rust, V8, CDP server; "CSS layout and paint, viewport and full-page screenshots" in the release archives (README at `h4ckf0r0day/obscura`, read 2026-12-21: <https://github.com/h4ckf0r0day/obscura>). Release v0.2.9, 2026-12-10 [K, API].
- **agent-browser's own page** calls it **experimental**: "Obscura v0.2.2 has known accessibility naming, hidden-element, iframe and screenshot fidelity gaps; successful CDP connection does not establish Chrome parity" (<https://agent-browser.dev/engines/obscura>, read 2026-12-21).
- **Probes** [K]: layout numbers equal to Chromium in 2c; per-context 17 ms; `goto` 74 ms (slower than Chromium's 67); dashboard Ready not clearly faster than Chromium (567–730 ms vs 337–584 ms); `page.clock` fails with a `bind` TypeError. Needs `OBSCURA_ALLOW_PRIVATE_NETWORK=1` for loopback pages [K, same page].
- **Port cost** [I]: the Lightpanda fixture with another endpoint. 8 tests use `page.clock`; they would stay on Chromium.
- **Why it is on the list**: it is the only candidate whose layout matched Chromium in my probe, so it could cover the layout-reading tests that Lightpanda cannot. It has no measured speed gain on the dashboard, so it is **second and conditional** [I].

### 3c. Playwright with Firefox 162 and WebKit 27.2

- Versions: Playwright 1.66 ships Chromium 160, Firefox 162.0, WebKit 27.2 (<https://playwright.dev/docs/release-notes>, read 2026-12-21). `playwright.config.ts` projects switch the browser with no test change [K, <https://playwright.dev/docs/browsers>].
- **Firefox** [K, measured 2a]: new context + page costs 323–326 ms, about 8× Chromium's 39 ms; load 134–141 ms vs 65–69 ms. At 219 tests that is about +60 s of test time (+30 s wall on 2 workers) before any other difference [I]. **Slower, so out.** Playwright's Firefox is a patched build ("doesn't work with the branded version", Browsers page).
- **WebKit** [K]: could not start here: `playwright install webkit` reports about 27 missing system libraries (GTK 4, GStreamer, ICU 76 and others) and the user is not root. Cost per context not measured. No source states WebKit is faster than Chromium for tests [K: none found]; it is also the engine with the least Linux support [I]. **Out for speed;** a cross-engine check is a different goal.

### 3d. Puppeteer 26.3.0 (CDP and WebDriver BiDi)

- Chromium or Firefox (BiDi); CDP default for Chrome; BiDi leaves out `HTTPResponse.buffer/text`, `Page.emulate*`, tracing, accessibility (<https://pptr.dev/webdriver-bidi>, read 2026-12-21; release 2026-12-17 per the API). Same Chromium process cost as today.
- No test runner, no auto-retrying `expect`, no `page.clock` [I: from API knowledge, not read today]. The ~1 800 `expect(...)` lines and 138 `route.fetch` uses would need an equivalent layer.
- **Out**: saves only the Node share (about 16 %) [I] for a rewrite of ~10 500 lines.

### 3e. WebdriverIO (WebDriver Classic + BiDi), Selenium

- WebDriver BiDi support in WebdriverIO is documented as "Use with Caution! Browser support is not guaranteed and interfaces can change" (<https://webdriver.io/docs/api/webdriverBidi>, read 2026-12-21). They add a chromedriver or geckodriver process in front of the same engines [I]. Request mocking exists (<https://webdriver.io/docs/mocksandspies>, read) but has no `route.fetch`-style fetch-and-edit on the document [I: not verified].
- **Out**: same engine, extra hop, full rewrite.

### 3f. Vitest browser mode

- Runs tests inside the browser page, in an iframe next to the Vite dev server; providers `playwright`, `webdriverio`, `preview` (<https://vitest.dev/guide/browser/>, read 2026-12-21). It is built for component tests ("run your tests in the browser natively, providing access to browser globals"). The tests here need to start a Go engine per test and drive a full page from outside [I]. A cross-origin page cannot be driven from the test iframe [I].
- **Out**: wrong shape, and it still uses Playwright and Chromium underneath.

### 3g. Go CDP drivers: `chromedp` v0.24.8 and `go-rod` v0.116.2

- `chromedp`: latest release 2026-12-08, 13.4 k stars. `go-rod`: latest release **2024-07-12**, last push 2026-08-11, 7.2 k stars (GitHub API, read 2026-12-21). Rod has a Hijack API for requests [K, `hijack.go`, repo read]; I did not verify `route.fetch`-equivalent behaviour for either.
- They can start the engine in the test process (saves the 135 ms server launch per test, about 7 s wall [I]) and drop the Node workers (16 % of CPU [K]). Chromium stays, so Chromium's 73 % stays.
- Port: 10 470 lines of TypeScript to Go, with no auto-retrying `expect`, no `page.clock` and no `route.fetch`; every polling wait becomes hand-written [I]. High flake risk given retries are 0.
- **Out** as a full port. A one-test spike could still check the in-process engine idea, but ticket 11 (share one engine per worker) and ticket 09 (start the next engine early) reach the same saving without a driver change [I].

### 3h. AI-oriented tools: agent-browser, Stagehand, browser-use, Playwright CLI/MCP, Lightpanda agent mode

- **agent-browser v0.45.1** (Vercel Labs, Rust, Apache-2.0, released 2026-12-15): "Rust CLI that gives an AI agent a browser it can drive one command at a time"; talks CDP to Chrome for Testing, can use Lightpanda or Obscura with `--engine`, and Firefox over BiDi (<https://github.com/vercel-labs/agent-browser>, read 2026-12-21). It is a command-line tool for agents. Its own benchmark (<https://github.com/vercel-labs/agent-browser/blob/db29d5fe/benchmarks/README.md>, read 2026-12-21) measures command latency per scenario in a Vercel Sandbox, not test throughput. No fake clock, no held routes in the documented command groups (`network` command only) [I]. One process spawn per step [K, README: "The CLI sends each command to a background daemon"].
- **Stagehand 4.5.0** (Browserbase, TypeScript/Python/Go, MIT, 2026-12-16): `act`, `observe`, `extract` call an LLM (`model: { modelName: ... }` in the README) and "`act()` self-heals when the site redesigns its form"; caching of repeated actions needs Browserbase (<https://github.com/browserbase/stagehand>, read 2026-12-21). Self-healing is the opposite of a regression check, and an LLM call per step costs seconds against a 5 s `expect` timeout [I].
- **browser-use 1.0.12** (Python, MIT): "The open-source browser agent. Give it a task and the model does it in a real browser by writing Python" (README, read 2026-12-21: <https://github.com/browser-use/browser-use>). Non-deterministic by design [I].
- **Lightpanda agent mode / PandaScript**: `lightpanda agent` records a session to a PandaScript that "replays token-free" (README). A replay script has no `expect`, no held routes, and would be a new test format [I].
- **Out, all of them**: they speed up agents by cutting tokens and round trips, not by running a fixed assertion list faster. Where they use a browser, it is Chrome, Lightpanda or Obscura through the same CDP, which is already covered by 3a and 3b.

### 3i. Servo 0.9.0 and Ladybird (new engines)

- Servo: "a prototype web browser engine" (README, read 2026-12-21), release v0.9.0 on 2026-12-11; has a `webdriver_server` component (GitHub API). WebDriver Classic only, no CDP, so no `route`, no `clock`, no Playwright [I]. Linux build needs GStreamer and libunwind (<https://servo.org/download/>).
- Ladybird: "alpha software, so some websites won't work, and it will crash sometimes" (README, read 2026-12-21).
- **Out**: not fit for 219 tests with 0 retries.

### 3j. Chromium-side options (not an engine change)

These do not belong to this survey but came up: Playwright 1.65 can run the test runner under Bun (`bunx --bun playwright test`), which "does not use Babel or its compilation cache" (<https://playwright.dev/docs/release-notes>, read 2026-12-21). It could cut some of the 16 % Node CPU [G]; it is a one-line experiment for the Chromium-tuning ticket (07) or the worker-count ticket (18). Playwright already uses `chrome-headless-shell` in headless mode since 1.57 [K, same page], which is the lightest Chromium mode.

## 4. Recommendation for ticket 12 (at most three)

1. **Lightpanda 1.0.10 through Playwright `connectOverCDP`** [I that it can run most of the suite; K for the probes]. Reason: it is the only candidate with a measured gain: 8 ms vs 39 ms per context, the dashboard Ready 1.3×–3.2× faster in three noisy runs, and a 30 MB process instead of a 367 MiB renderer (which also lifts the memory ceiling that stopped the 3-worker test). The port keeps the 219 tests and all `expect` checks. Do a slice that includes `slowTheTimer`, `holdRoutes`, a `clock` test, key tests, one Idiomorph morph test, and the 13 layout tests, and report which fail and why. The expected result is a **coverage trade** for the layout tests (they stay on Chromium) and **same coverage** for the rest, to be labelled by the ticket.
2. **Obscura 0.2.9 through the same fixture** [K for probes]. Reason: layout equal to Chromium in the probe, so it may run the layout-reading tests that Lightpanda cannot. Caveats: no speed gain measured on the dashboard, `page.clock` fails, experimental. Run it on the same slice only if the Lightpanda fixture works; drop it if it is not faster.
3. **No third engine.** Nothing else on the list has a measured or sourced path to faster tests with the same checks. If the owner wants a third try, the best value is not an engine: run the Chromium suite under **Bun** (3j), a one-line change [G].

## 5. Candidates ruled out and why

| Candidate | Reason |
|---|---|
| Playwright + Firefox | measured 8× slower per context (323 ms vs 39 ms) |
| Playwright + WebKit | cannot start here (about 27 libraries missing, not root); no source says it is faster |
| Puppeteer (CDP or BiDi) | same Chromium; no runner, no auto-retrying `expect`; at most ~16 % of CPU saved for a rewrite |
| WebdriverIO, Selenium | same engines plus a driver process; BiDi "not guaranteed"; full rewrite |
| Vitest browser mode | component-test shape (page runs inside a Vite iframe); still Playwright and Chromium |
| `chromedp`, `go-rod` | same Chromium (73 % of CPU); full TS-to-Go rewrite with no `expect`/`clock`/`route.fetch`; rod's last release is 2024-07 |
| agent-browser, Stagehand, browser-use, Playwright MCP/CLI, Lightpanda agent mode | built for agents: LLM or one-command-per-process; non-deterministic or no assertions; where they use a browser it is Chrome, Lightpanda or Obscura |
| Servo, Ladybird | prototype / alpha; WebDriver Classic only (Servo); not fit for 0 retries |
| jsdom, happy-dom | already ruled out by the go-port research: no layout, XPath, `scrollHeight`, `getSelection` |

## 6. What this survey does not know

- WebKit cost per context: not measured (cannot start here). [K]
- Lightpanda and Obscura speed on the 219 tests: only the dashboard probe (2b) and the page probe (2a); the load was uneven. Ticket 12 must alternate A/B runs as the map's Measuring rule says.
- How many of the 24 layout-reading tests Lightpanda passes: not run (the suite is off limits for this ticket).
- Whether `connectOverCDP` supports Playwright Test's `context` fixture options the tests use (`viewport`, `actionTimeout`): the probe used `browser.newContext({viewport})`, which worked [K]; the full fixture override is untested.
- Puppeteer's, WebdriverIO's and `go-rod`'s request-interception limits were not read in full. The rule-out for them rests on the engine (unchanged) and the port size, not on a missing feature. [I]
