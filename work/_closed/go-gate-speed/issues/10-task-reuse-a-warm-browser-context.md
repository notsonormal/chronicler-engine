# Task: reuse a warm browser context per worker

Type: task
Status: resolved
Blocked by: 01, 12

## Question

Does it cut the browser step to keep one browser context per worker, behind one fixed origin, so that Chromium parses the scripts and styles once, instead of a fresh context on a new origin for each test?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Each test opens a fresh context on `127.0.0.1:<random port>`, so Chromium loads and parses `htmx.min.js`, `idiomorph-ext.min.js`, `styles.css` and the 13 `assets/dashboard-*.js` files 219 times. `page.goto` took 118 ms median per test at Go `dfdd654` [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md)].
- The plan is the second half of step 4 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): a worker-scoped loopback proxy on a fixed port that forwards to the current test's engine, and one context per worker. Clear storage, cookies, routes and pages between tests. Use a fresh context for tests that install `page.clock` or start more than one engine.
- Measure the HTTP cache and the code cache separately if you can: a fixed origin may give most of the gain without reusing the context.
- Label: same coverage if state is fully cleared. Name any state that leaks.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules.

## Answer

**Drop on the numbers (coordinator, 2026-12-23), not built.** The browser, context and page fixtures of all 219 tests take 6.2 test-seconds together at `d1a3fbd`, so 3.1 s of wall time on 2 workers is the most that a warm context can save, and 47 tests on Chromium have only a part of it [I, from the table in [ticket 09](09-task-start-the-next-engine-early.md)]. A shared context also keeps state between tests.

## Comments

- 2026-12-22 (coordinator): parked until the owner rules on Lightpanda. With the split suite of [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), Chromium uses about 39 CPU-seconds of the browser step in place of 257 [K], and only the tests that stay on Chromium would gain [I]. If he accepts it, close this ticket without work, unless a small trial looks worth it. If he refuses it, this ticket is open again.
