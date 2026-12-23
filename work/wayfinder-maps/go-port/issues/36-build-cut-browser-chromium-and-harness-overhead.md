# Build: cut browser Chromium decode, cold-origin, and poll overhead

Type: build
Status: resolved
Blocked by: 35

## Question

Can we cut the Go browser suite (`219` Playwright tests, currently `155.5–159.0 s` standalone on `2` workers at Go `346d68d`) sharply toward `< 90 s` — purely inside `tests/browser/` with zero production Go changes and full per-test Go/SQLite isolation?

## Context

- **Baseline [K, Go `346d68d`]:** Standalone `python3 tests/browser/run.py` runs `219/219` (0 retries) in `155.5–159.0 s` on `2` workers (~`2.2 GiB` peak RSS). Full `./scripts/gate.sh` ran `307 s` under `6.3` load.
- **Where the remaining time lives [K, [browser-speed-research.md](../assets/browser-speed-research.md)]:**
  - Chromium accounts for **73% of total CPU (`244.5 s`)**, Playwright Node **16% (`52.2 s`)**, and Go engines only **11% (`36.2 s`)**.
  - `data/images/death_flag/` holds `21 MB` of high-res PNGs (`~16 MB` rendered on Death Flag's opening Message). Across `data/images/`, there are `32` `.png` and `12` `.jpg` files. Every test creates a fresh `BrowserContext` on a fresh `127.0.0.1:<random_port>` origin and forces Chromium to fetch, decompress, and rasterize `~16 MB` of PNGs (~`3.5 GB` per run) and cold-parse `htmx.min.js`, `idiomorph-ext.min.js`, `styles.css`, and all 13 `assets/dashboard-*.js` files `219` times.
  - Across `219` tests there are ~`306` `launch()` calls (`tests/browser/support/engine.ts`), of which only `15` pass `prepareData`; the other ~`290` copy all `55` JSON files from `data/` with `cpSync` identically.
  - `tests/browser/support/screen.ts` uses Playwright's default `expect.poll` backoff (`[100, 250, 500, 1000]` ms) across `waitUntilEngineIdle`, `pollUntilCount`, `pollUntilVisible`, `pollUntilReady`, `pollUntilContainText`, `pollUntilNonEmptyText`, and `holdRoutes.waitForHeld`.
- **Second-opinion design constraints [K]:**
  - Do **not** use `page.route` `1x1` image stubs: `page.route` adds 3,000+ CDP Fetch IPC round-trips to Playwright Node, hides real `/data/images/` serving bugs, and breaks `tests/browser/story_log.spec.ts:864-1015` (`after.height > 100` and `pictureInView === false`).
  - Do **not** replace per-test SQLite processes with a shared `memstore` server or `-db :memory:` (`internal/adapters/storage/sqlite/sqlite.go:145,257` intentionally rejects `:memory:`, and sharing a Go server drops SQLite/bootstrap coverage and risks cross-test goroutine/state leaks).
- **Repos & hygiene [K]:** Go repo `/workspace/chronicler-engine-go` (`PATH="$HOME/.local/go/bin:$HOME/.local/share/mise/shims:$PATH"`). Work in a linked Go worktree under `/workspace/worktrees/chronicler-engine-go/<public-safe-name>/`. Every branch, commit, comment, and test must pass `./scripts/public_check.sh` with `0` findings (never mention Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `work/`, `/workspace`, or `/home/` in Go).

## What already exists

- `tests/browser/support/global-setup.ts`: builds `tmp/chronicler-browser-bin` once before all workers start.
- `tests/browser/support/engine.ts`: prepares temp dir, symlinks `data/images`, writes mock `settings.json`, spawns `chronicler -addr 127.0.0.1:0 -data ... -db ... -skip-text-check-warmup`.
- `tests/browser/support/fixtures.ts`: test-scoped `launch` fixture (already unroutes and closes open pages before `SIGKILL`ing engines) and single-wait `openDashboard`.
- `tests/browser/support/screen.ts`: all `pollUntil*`, `waitUntilEngineIdle`, and `holdRoutes` polling helpers.
- `tests/browser/playwright.config.ts`: `workers: 2`, `fullyParallel: true`, `retries: 0`.
- `tests/browser/run.py`: holds the browser slot and verifies `git status --porcelain -- data/images` stays clean.

## Plan

Measure baseline standalone `python3 tests/browser/run.py` wall time and peak process-tree RSS first, then land and measure each step cleanly (keeping only steps that deliver a real, flake-free gain):

1. **Same-dimension tiny image mirror on disk (`tests/browser/support/global-setup.ts`, `engine.ts`):**
   - In `globalSetup`, mirror `data/images/` into `tmp/browser-images/` (git-ignored) as valid solid-color `.png` (`32` files) and `.jpg` (`12` files) images preserving each source file's real pixel `width x height` (~300–600 bytes each instead of 1–1.6 MB). Cache by file list/mtime so warm runs skip regeneration.
   - In `startEngine`, symlink `tmp/browser-images` instead of checkout `data/images` (add an optional `realImages?: boolean` flag on `EngineOptions` only if any test turns out to need original photo bytes).
   - Go's real `/data/images/` HTTP handler still serves valid 200 PNG/JPEG files with real dimensions (`naturalWidth` / `height > 100` in `story_log.spec.ts` stay intact), with zero `page.route` IPC overhead.

2. **Shared prepared `data/` directory for default launches (`tests/browser/support/global-setup.ts`, `engine.ts`):**
   - In `globalSetup`, create `tmp/browser-data/` once with the copied JSON files, the mock `settings.json`, and the symlink to `tmp/browser-images/`.
   - In `startEngine`, when `opts.prepareData` is not provided, pass `-data <tmp/browser-data>` directly instead of running `cpSync` per test (each test still gets its own temp dir for `mock-script.json` and `chronicler.sqlite`). Keep per-test `cpSync` only when `opts.prepareData` is set (`15` call sites).

3. **Tighten `expect.poll` backoff intervals (`tests/browser/support/screen.ts`):**
   - Pass explicit `intervals: [15, 30, 60, 120]` to `expect.poll(...)` in `waitUntilEngineIdle`, `pollUntilCount`, `pollUntilVisible`, `pollUntilReady`, `pollUntilContainText`, `pollUntilNonEmptyText`, and `holdRoutes.waitForHeld`.

4. **Headless Chromium launch flags + measured experiment for worker-scoped fixed-origin proxy & warm `BrowserContext` (`tests/browser/playwright.config.ts`, `tests/browser/support/fixtures.ts`):**
   - Add safe headless Chromium launch args (`--disable-gpu`, `--disable-extensions`, `--disable-background-networking`, `--disable-renderer-backgrounding`, `--no-default-browser-check`).
   - Test a worker-scoped loopback HTTP proxy (`127.0.0.1:<workerPort>` forwarding to the active test's ephemeral `engine.url`) paired with one reused `BrowserContext` per worker (clearing `localStorage`/`sessionStorage`/cookies/routes between tests, falling back to a fresh context when `page.clock` is installed or when a test launches more than one concurrent engine). Keep this proxy/context reuse **only** if measurement shows a clear wall-time win with zero flakes across two consecutive `219/219` runs; otherwise drop it and keep fresh contexts.

5. **Re-benchmark `2` vs `3` workers after Steps 1–4:**
   - Measure wall time and peak process-tree RSS at `2` workers and `3` workers. Raise `workers` to `3` **only** if peak RSS stays comfortably under `2.5 GiB`, wall time improves clearly, and two consecutive full browser runs pass `219/219` with `0` retries. Otherwise keep `workers: 2`.

6. **Verify and merge:**
   - Run two consecutive clean `python3 tests/browser/run.py` runs (`219/219`, `0` retries).
   - Run full `./scripts/gate.sh` and `./scripts/public_check.sh` (`0` findings).
   - Merge to Go `main` and push.

## Not in scope

- No changes to production Go packages (`internal/`, `cmd/`), SQLite storage, or Rust-owned shared files (`data/`, `docs/specs/`, `assets/`).
- No mock LLM `delay_ms` / hold-gate changes (covered separately in [ticket 37](37-build-replace-browser-mock-delays-with-gates.md)).
- No removing, skipping, or rewriting the `219` declared browser scenarios (post-switch work in [ticket 38](38-task-rebalance-browser-test-pyramid-after-switch.md)).
- No shared Go server or `memstore` swap.

## Failure modes

- **Broken JPEG/PNG header in mirrored images:** an invalid tiny `.jpg`/`.png` causes `img.complete` or `naturalWidth` checks (`characters.spec.ts:254`, `personas.spec.ts:204`, `story_log.spec.ts:864-1015`) to fail. Verify exact dimensions and decodability across all 44 files in `globalSetup` (e.g. via Python `PIL` if available or pure minimal PNG/JPEG writers tested against Chromium).
- **A test mutating shared `tmp/browser-data/`:** `chronicler` only reads `-data` and writes user edits to SQLite (`-db`), never back to `-data`. Still verify `tmp/browser-data/` checksums/file count stay unchanged after a full run (or chmod read-only).
- **Proxy / reused `BrowserContext` state leakage:** `page.clock`, lingering HTMX requests, `localStorage`, or multi-engine tests could leak between tests. Either isolate those cleanly (clear storage + close pages + unroute + fresh context for `page.clock`/multi-engine) or discard the proxy if its gain does not justify the complexity.
- **3-worker cgroup throttling or RAM spike:** measure peak RSS and wall time under load before accepting `workers: 3`.

## Done when

1. Steps 1–3 (and Steps 4–5 where proven faster and flake-free) are implemented cleanly in `tests/browser/` with zero production Go edits and zero `data/` edits.
2. Two consecutive `python3 tests/browser/run.py` runs pass `219/219` with `0` retries, `./scripts/gate.sh` passes green (`843/843` scenarios), and `./scripts/public_check.sh` reports `0` findings.
3. Changes are merged to Go `main` and pushed, and this ticket's Answer records the commit SHA, per-step before/after standalone browser wall times, peak RSS, worker count chosen, and full gate time.

## Answer

Moved out of this map on 2026-12-21. The owner asked for a map of its own for gate speed, [Make the Go gate fast](../../../_closed/go-gate-speed/map.md): its steps became tickets [04](../../../_closed/go-gate-speed/issues/04-task-serve-tiny-test-images.md) (tiny images), [05](../../../_closed/go-gate-speed/issues/05-task-cut-the-per-test-file-setup.md) (shared data folder), [06](../../../_closed/go-gate-speed/issues/06-task-cut-the-waits-in-the-browser-tests.md) (poll intervals), [07](../../../_closed/go-gate-speed/issues/07-task-tune-the-chromium-build-and-flags.md) (Chromium flags), [10](../../../_closed/go-gate-speed/issues/10-task-reuse-a-warm-browser-context.md) (warm context and fixed origin) and [18](../../../_closed/go-gate-speed/issues/18-task-measure-the-worker-count-again.md) (worker count). This plan stays as the context those tickets cite.
