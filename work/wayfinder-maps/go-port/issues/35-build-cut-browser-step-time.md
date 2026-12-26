# Build: cut browser test step time (worker balance, dashboard wait, shipped images)

Type: build
Status: resolved
Blocked by: 21, 32

## Question

Can we cut the ~172-180 s browser step by about 24 s without changing any test's assertions or isolation: balance the two workers, collapse the redundant dashboard wait, and stop reading the 41 MB of shipped images at engine startup?

## Context

- **Input:** [browser-speed-research.md](../assets/browser-speed-research.md) (ticket 32), measured at Go `dfdd654`. The owner asked for the speed ticket and approved the research; proposals 1-3 are low risk and all keep per-test isolation. Proposal 4 (shorten/deterministic mock delays) is optional and not required here.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654` (or later Go `main`); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** every branch name, commit message, comment, doc and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace` or `/home/` in the Go repo.
- **Measured costs [K]:**
  1. **Worker imbalance 21.7 s:** `tests/browser/playwright.config.ts` has `fullyParallel: false`, so whole spec files split 9/11 across the 2 workers (worker 0 busy 173.7 s, worker 1 152.0 s). Expected ~10-11 s wall saving [I].
  2. **Dashboard wait 62.1 s sum:** `tests/browser/support/fixtures.ts` `openDashboard` does `page.goto`, then `waitForScreen` (19.8 s sum), then `expect(#status-display).toHaveText("Ready")` (17.2 s sum), two sequential waits for the same screen morph. The probe with one Ready `expect` passed 22/22 `screen_more` tests and cut `openDashboard` mean from 238 to 135 ms. Expected ~8 s wall saving [I].
  3. **Shipped images read at every engine launch:** `datafiles.LoadShipped` takes 45-59 ms with `data/images/` and 2.7-3.1 ms without; `loadImages` walks 44 files, reads 41 MB and SHA-256s every file on every launch; `sqlite.cloneShipped` drops `Shipped.Images` and no production code reads it (only the field, the loader and `datafiles_test.go`). ~46 ms per launch = ~10.1 s test-time sum, ~5 s wall at 2 workers, ~40 MiB RSS, and ~45 ms off every user server start. Expected ~5 s wall saving [I].

## Plan

1. **Proposal 1: `fullyParallel: true` in `tests/browser/playwright.config.ts`.** Check no spec has `beforeAll`/order dependencies across tests; then run the full browser step twice cleanly and compare wall time and worker balance. Confirm 219/219 and no new flakes.
2. **Proposal 2: collapse the two waits in `openDashboard` (`tests/browser/support/fixtures.ts`).** Keep one `expect(#status-display).toHaveText("Ready")`; keep `waitForScreen` for direct callers and for anything that still needs `data-revision` before Ready; if a test relies on `data-revision` being set when `openDashboard` returns, make the single wait also assert the revision or keep the order for that caller. Run the full browser step; prove `data-revision` is not read before Ready.
3. **Proposal 3: stop loading and hashing shipped images at startup (`internal/adapters/datafiles/shipped.go`, `ports.Store` if needed, `datafiles_test.go`).** Check every reader of `Shipped.Images` first (the audit found none in production; `sqlite.cloneShipped` drops it). If it is dead, remove the field and its load; if something still needs it (for example an export path), cache image metadata or add a startup option instead of reading 41 MB every time. Keep `data/` untouched. Update the tests and measure `bootstrap.Build` before and after.
4. **Verify with the full gate** (`./scripts/gate.sh`, which holds the gate slot), then `./scripts/public_check.sh` (0 findings). Record before/after browser-step time, total gate time, and `LoadShipped` timing in the Answer.
5. **Merge to Go `main` and push.**

## Not in scope

- Do not raise the browser worker count (3 workers flaked and peaked over the memory target; the container has a shared 3-core quota and 8 GiB cap).
- Do not share an engine or page across tests, and do not drop or skip any of the 219 browser tests or 843 scenarios.
- Do not edit `data/`, `imageFiles`, or any Rust-owned shared file.
- Do not do proposal 4 (mock delay changes) in this ticket; it is a separate decision if more speed is needed.

## Failure modes

- **A parallel-only ordering bug:** a spec that relied on another test's side effect would flake under `fullyParallel`. Two clean full runs, plus checking for `test.describe.configure` and shared temp paths, prove it.
- **Dropping `waitForScreen` too eagerly:** a test that reads `data-revision` or another screen attribute before Ready could fail intermittently. Assert the attribute in the wait or keep the explicit call where it is needed.
- **Removing `Shipped.Images` while a path uses it:** grep the whole Go module, including export and template code, before removing the field; the gate's contract and DOM parity tests are the backstop.
- **Timing measurements on a loaded machine:** other agents share the 3 cores; take the baseline and after numbers under the same conditions and note load in the Answer.

## Done when

1. `fullyParallel: true`, the collapsed `openDashboard` wait, and the removed or cached shipped-image load are in the code and tests, with before/after measurements in the Answer.
2. `./scripts/gate.sh` passes green (`843 / 843` scenarios, all TLA+ traces, all rapid suites, 219/219 Playwright with 0 retries) and `./scripts/public_check.sh` reports 0 findings.
3. Changes are merged to Go `main` and pushed, and the Answer records the commit SHA, the before/after browser-step and gate times, and the `LoadShipped` timing.

## Answer

Resolved on 2026-12-21, merged to Go `main` at `346d68d` (feature commit `feaf203`, branch `browser-speed`, pushed to `origin/main`).

### Changes landed

1. **Proposal 1 (`tests/browser/playwright.config.ts`):** Set `fullyParallel: true` while keeping `workers: 2` and `retries: 0`. Verified zero `beforeAll`/`afterAll`/`describe.configure` or shared mutable state across all browser specs.
2. **Proposal 2 (`tests/browser/support/fixtures.ts`):** Collapsed `openDashboard` to `page.goto(engine.url)` plus one `expect(page.locator("#status-display")).toHaveText("Ready")`, keeping `waitForScreen` exported for direct callers. Verified in `assets/index.html` and `assets/dashboard-screen.js` (`morphParts`) that `#status-display` starts empty and receives `"Ready"` in the same synchronous JS turn that sets `document.documentElement.dataset.revision`.
3. **Teardown race fix found during 2x verification (`tests/browser/support/fixtures.ts`):** The second unfixed run caught `Error: route.fetch: read ECONNRESET` in `screen_more.spec.ts:129` because the `launch` fixture sent `SIGKILL` to the engine before Playwright tore down open pages and active `route.fetch()` handlers. Updated `launch` teardown to depend on `context`, call `unrouteAll({ behavior: "ignoreErrors" })` on the context and open pages, and close open pages before calling `engine.stop()`. Verified with `20 / 20` repeats of `screen_more.spec.ts:122` (`0` errors) and two consecutive clean full browser runs.
4. **Proposal 3 (`internal/application/ports/store.go`, `internal/adapters/datafiles/shipped.go`, `internal/adapters/datafiles/datafiles_test.go`, `ARCHITECTURE.md`):** Audited the Go module and confirmed zero production readers of `ports.Shipped.Images` (`sqlite.cloneShipped` and `memstore` ignored it; shipped images are served directly from `<data>/images/` at `/data/images/`). Removed `Shipped.Images`, `loadImages`, and `imageMIME`, updated `TestLoadShippedLoadsAllSections`, and updated `ARCHITECTURE.md` ("Startup, Data Loading, and Shipped Overlay") to match. Net diff: 6 files, `+14 / -71` lines (`data/` untouched).

### Before / after measurements (measured on `7eaf694` vs `feaf203`)

- **`datafiles.LoadShipped` (5-run mean) [K]:** `47.79 ms` (41.2–61.9 ms) → **`3.20 ms`** (2.66–4.43 ms) — **-44.6 ms (~15x faster)**.
- **`bootstrap.Build` (5-run mean, `SkipTextCheckWarmup: true`) [K]:** `62.52 ms` (57.8–69.8 ms) → **`19.44 ms`** (16.1–26.0 ms) — **-43.1 ms (~3.2x faster)**.
- **Standalone browser step (`python3 tests/browser/run.py --reporter=json`) [K]:**
  - Baseline (`7eaf694`, load avg `1.85 → 5.74`): `219/219` in **`179.4 s`** (`176.58 s` Playwright stats; worker 0 `170.98 s` vs worker 1 `151.81 s`, imbalance **`19.17 s`**).
  - After clean run 1 (load avg `3.17 → 7.86`): `219/219` (0 retries) in **`155.5 s`** (`154.37 s` Playwright stats; worker 0 `151.24 s` vs worker 1 `151.69 s`, imbalance **`0.45 s`**) — **-23.9 s**.
  - After clean run 2 (load avg `7.86 → 6.36`): `219/219` (0 retries) in **`159.0 s`** (`157.04 s` Playwright stats; worker 0 `153.28 s` vs worker 1 `152.24 s`, imbalance **`1.04 s`**) — **-20.4 s** under higher host load.
- **Full gate (`./scripts/gate.sh`) and public check [K]:**
  - Full gate passed in **`307 s`** under host load average `5.69 → 6.32` (compared with `317–332 s` in recent full gates on `30`/`23`/`25`; browser step inside the loaded gate ran `172 s` with `219/219`, 0 retries; `843/843` scenarios, `golangci-lint` `0 issues`, all rapid suites, diagram check `0 s`, conditional `traces()` skipped as no traced package changed).
  - `./scripts/public_check.sh` on Go `main` (`346d68d`): **`0` findings**.
  - Independent read-only review (`reviewer` subagent): **`APPROVE`** (0 findings).
