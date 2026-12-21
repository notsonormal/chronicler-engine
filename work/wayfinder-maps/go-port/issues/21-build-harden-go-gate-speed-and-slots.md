# Build: harden Go gate discovery, browser speed, RAM, and build slot

Type: build
Status: claimed
Blocked by: 15

## Question

Can the Go gate discover every gated test automatically, cut Playwright and Go test overhead substantially, and serialize full-gate runs with a lightweight machine lock?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (baseline `main` at `9cc7b76`); Rust archive/tracker at `/workspace/chronicler-engine` (`main` at `a0add738`; refreshed 2026-12-21, Go `main` still `9cc7b76` so every Go path and line below still holds). Go toolchain is at `~/.local/go/bin` (put it on `PATH`). Work in a linked Go worktree (`git worktree add ../worktrees/chronicler-engine-go/<branch> -b <branch> main`) and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket runs first:** At `9cc7b76`, `./scripts/gate.sh` takes **560 s** (Playwright `395 s` = 71 %, TLC `~47–76 s` = 11 %) and silently skips **3** gated tests because `scripts/gate.sh:71-81` hardcodes `-run` allowlists. Meanwhile, 1-copy `all` takes `23.34 s`, 3-copy `all` takes `68.86 s` (peaking at `3.485 GiB` anon growth, `8.000 GiB` total on `minipc`), and `AGENTS.md` enforces "one heavy build at a time" only as prose. Fixing the gate first makes every later ticket (22–26) faster and trustworthy.
- **Reference evidence [K]:** [checkpoint-3-s15.md](../assets/checkpoint-3-s15.md) §3.5 (speed & pprof diagnosis) and [port-plan.md](../assets/port-plan.md) §4.2 (build speed KPIs). Also closes the Go half of `work/wayfinder-maps/retro-issue-bucket/issues/239-chore-make-trace-and-rapid-test-discovery-automatic.md` (read for context only; never cite its path in Go).

## What already exists

All paths below are verified in `/workspace/chronicler-engine-go` at `9cc7b76`:

1. **Silently skipped tests in `scripts/gate.sh:71-81`:**
   - `traces()` runs `CHRONICLER_TLC=1 go test -count=1 -p 1 -run '^(...|...)$'` with an explicit list of 11 test names. It misses:
     - `TestDraftStopAtEachModelCallTraceValid` (`internal/application/jobs/jobs_draft_stop_test.go:411` checks `CHRONICLER_TLC=1`).
     - `TestEditLastNarrationClearsDockBeforeAutoplayTraceValid` (`internal/application/jobs/jobs_edits_test.go:148` checks `CHRONICLER_TLC=1`).
   - `rapid_suites()` runs `CHRONICLER_FULL_RAPID=1 go test -race -count=1 -run '^(...|...)$'` with an explicit list of 5 test names. It misses:
     - `TestRapidRewriteDraftLifecycle` (`internal/application/jobbridge/rewrite_rapid_test.go:232`, skips unless `CHRONICLER_FULL_RAPID=1`).
2. **Playwright 395 s runtime (`219` tests, `1` worker):**
   - `internal/bootstrap/bootstrap.go:232` calls `app.WarmUpTextCheck(ctx, log)` synchronously before `net.Listen`, adding `~0.8–0.95 s` to every server start (`~170–200 s` across 219 browser launches; 180 browser tests jumped from `183 s` in S10 to `355 s` in S14 right after `WarmUpTextCheck` landed).
   - `tests/browser/support/engine.ts:46` copies all `41 MB` of `data/` for every test (`~9 GB` copied per gate). `data/images/` is `41 MB`; the other 6 entries (`characters`, `personas`, `prompt_presets`, `schemas`, `settings.json`, `worlds`) total `~408 KB`. Verified in `internal/adapters/http/server/images.go:113-136,223-257`: `resolveSafeImage` evaluates symlinks on `root` before checking relative containment, and `collectImagesUnder` reads `imagesRoot` directly (checking symlinks only on entries inside it), while uploaded portraits are stored in SQLite (`SaveImage`), not `data/images/`. No `prepareData` callback in `tests/browser/*.spec.ts` writes inside `data/images/`.
   - `tests/browser/playwright.config.ts:9` sets `workers: 1` (`fullyParallel: false`), even though `engine.ts` already isolates each test with its own `tmpdir`, `127.0.0.1:0` port, and SQLite DB. `tests/browser/run.py` wraps the entire Playwright run in `scripts/browser_slot.py`.
3. **Go compile/link & RAM overhead:**
   - **5th SQLite-linked test binary in `internal/scenarios`:** `internal/scenarios/worlds_test.go:17,828` (`TestDeletedSeededWorldStaysDeletedAcrossRestartWhileNewArrives`, `[docs/specs/worlds.md] SCENARIO: 21`) is the only test in `internal/scenarios` that imports `internal/bootstrap`, pulling `modernc.org/sqlite` into `internal/scenarios.test` (the largest, most frequently relinked test binary). The other 4 SQLite-linked test binaries are `cmd/chronicler`, `internal/adapters/storage/sqlite`, `internal/bootstrap`, and `internal/testkit/storesuite` (which has both `migrations_test.go` and `selfcheck_test.go`). Verified in `internal/guardrails/speccov.go`: the scenario tag scanner scans all `*_test.go` files under `internal/`, so moving this test to `internal/bootstrap/` preserves scenario coverage automatically.
   - **Nested `go build` inside `go test`:** `cmd/chronicler/export_test.go:45` (`TestExportCLI`) runs `exec.Command("go", "build", "-o", bin, ".")`, relinking a separate binary with SQLite during `go test ./...` (`~2.39 s` / copy), even though `TestRunExportFlags` in the same file already calls `runExport(args, &out, &errBuf)` in-process.
   - **Uncached HTML template parsing:** `internal/adapters/http/render/render.go:43-59` re-parses 25 embedded HTML templates on every `render.New()` call (600+ times in `internal/scenarios`, allocating `783 MB` / `32.55 %` of `alloc_space` in pprof).
4. **Machine slot pattern:** `scripts/browser_slot.py` implements a clean blocking `flock` slot with `.holder` diagnostics, wait limit, and nested-call guard (`CHRONICLER_BROWSER_SLOT_HELD`). `scripts/gate.sh` has no build/gate slot yet; `scripts/changed.sh` is the fast edit-loop script (`0.93 s` targeted).

## Plan

1. **Automatic gated-test discovery and guardrail (`scripts/gate.sh` + `internal/guardrails`):**
   - Replace the hardcoded `-run '^(...|...)$'` lists in `scripts/gate.sh`'s `traces()` and `rapid_suites()` with convention-based discovery (or package-level runs with a clear naming prefix/suffix or tag) so every test gated on `CHRONICLER_TLC=1` or `CHRONICLER_FULL_RAPID=1` runs automatically without editing `scripts/gate.sh`.
   - Add a guardrail test in `internal/guardrails/` that scans all `*_test.go` files for `CHRONICLER_TLC`, `tlc.EnvEnable`, `CHRONICLER_FULL_RAPID`, and `memstore.EnvFullRapid`, and fails if any gated test function would not be matched by `scripts/gate.sh`'s `traces()` or `rapid_suites()` filters.
   - Run all 3 previously skipped tests (`TestRapidRewriteDraftLifecycle`, `TestDraftStopAtEachModelCallTraceValid`, `TestEditLastNarrationClearsDockBeforeAutoplayTraceValid`) under `-race` / `CHRONICLER_TLC=1` and fix any real failure they reveal.
2. **Playwright speedup without weakening production semantics or test isolation:**
   - Add an explicit CLI flag on `cmd/chronicler/main.go` (e.g. `-skip-text-check-warmup`, default `false` so real-user production boot still calls `app.WarmUpTextCheck` synchronously) wired through `bootstrap.Config`. Pass `-skip-text-check-warmup` in the spawn args of `tests/browser/support/engine.ts:70` by default (with an option on `EngineOptions` to enable warm-up if a browser test ever needs it; note `harper.Checker` still starts lazily on first `/action/check`).
   - Update `tests/browser/support/engine.ts` so `data/images` is symlinked to the repo's `data/images` (instead of recursively copying 41 MB per test) while copying only the remaining `~408 KB` of `data/` entries so `prepareData` can freely mutate JSON/worlds/personas/settings per test. Verify `visual_sidebar`, `story_log`, `characters`, `personas`, and `worlds` browser specs all pass with symlinked `data/images`.
   - Benchmark Playwright inside `tests/browser/run.py` (under `browser_slot.py`) at `workers: 1`, `workers: 2`, and `workers: 3` on `minipc`, recording wall time, peak anon memory, and flake count (run the chosen worker count twice consecutively with 0 retries/flakes). Keep the fastest flake-free worker count within safe RAM headroom (target `<= 2.5 GiB` peak browser RAM).
3. **Go compile/link and test RAM wins:**
   - Move `TestDeletedSeededWorldStaysDeletedAcrossRestartWhileNewArrives` (`[docs/specs/worlds.md] SCENARIO: 21`) out of `internal/scenarios/worlds_test.go` into `internal/bootstrap/` (keep the exact scenario tag comment so coverage stays `843 / 843`), removing `internal/bootstrap` from `internal/scenarios`. Add an import guardrail in `internal/guardrails/imports.go` forbidding `internal/scenarios` from importing `internal/bootstrap` or `internal/adapters/storage/sqlite`. Verify via `go list -test` that `internal/scenarios.test` no longer depends on `modernc.org/sqlite`.
   - Cache parsed embedded templates once in `internal/adapters/http/render/render.go` using `sync.Once` (ensure each returned renderer holds immutable parsed templates safe for concurrent `ExecuteTemplate` under `go test -race ./...`).
   - Refactor `TestExportCLI` in `cmd/chronicler/export_test.go` to invoke `runExport(...)` in-process instead of spawning `go build` during `go test ./...`.
4. **Lightweight `gate_slot` and KPI re-baseline:**
   - Add `scripts/gate_slot.py` (modeled directly on `scripts/browser_slot.py`, with its own lock file `<tempdir>/chronicler-engine-go-gate-slot-<uid>.lock`, `.holder` record, `CHRONICLER_GATE_SLOT=0` bypass, and `CHRONICLER_GATE_SLOT_HELD` re-entry guard).
   - Wrap `scripts/gate.sh` in `scripts/gate_slot.py` (releasing or ordering cleanly with `browser_slot.py` — note `gate_slot` outer + `browser_slot` inner cannot deadlock as long as nothing acquires `browser_slot` then `gate_slot`). Keep `scripts/changed.sh` **unlocked** so fast edit-loop checks stay parallel and sub-second.
   - Measure before/after timings: full `./scripts/gate.sh` (with per-step breakdown), uncached `go test -count=1 ./...`, targeted `scripts/changed.sh`, 1-copy `all`, and 3-copy `all` (or document why `gate_slot.py` retires the 3-copy simultaneous full-suite `30 s` KPI while `3-copy targeted` stays `< 5 s`). Record the post-fix measurements in this ticket's Answer and update `work/wayfinder-maps/go-port/assets/port-plan.md` §4.2 (in the Rust repo) with the retired 3-copy KPI note.

## Not in scope

- Do not edit any of the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not change `harper-ls` production warm-up default behavior (`WarmUpTextCheck` must still run by default when a user launches `chronicler` without the test flag).
- Do not split `ports.Store` or refactor `jobs` interfaces (that is Ticket 22).
- Do not touch `scripts/sync_shared.py`, `shared.lock`, or `AGENTS.md` pointers (those belong to Tickets 26 and 19).
- Do not port `docs/testing.md` or `ENVIRONMENT.md` (those belong to Tickets 23 and 24).

## Failure modes

- **Hidden failure in the 3 newly un-skipped tests:** `TestRapidRewriteDraftLifecycle`, `TestDraftStopAtEachModelCallTraceValid`, or `TestEditLastNarrationClearsDockBeforeAutoplayTraceValid` may expose a real bug or TLC trace mismatch because they have not run in `gate.sh`. Fix the underlying defect rather than excluding the test.
- **Symlink rejection in image handlers or `prepareData`:** If any browser spec calls `prepareData` to mutate a file under `data/images/` (which would corrupt the working tree's tracked `data/images/`), catch it immediately via `git status --short` after the browser run and copy only mutated paths or copy-on-write instead.
- **Playwright parallel flakes or OOM:** Increasing Playwright `workers` may trigger CPU contention, port/timer races, or Chromium memory spikes on `minipc`. Never keep a worker count that causes retries or exceeds safe memory; prove stability with two consecutive full runs at 0 retries.
- **Scenario tag count regression:** Moving `worlds.md` Scenario 21 to `internal/bootstrap` must preserve `843 / 843` tagged scenarios (`0` skipped) in `internal/guardrails` scenario coverage check.
- **Template mutation race under `sync.Once`:** If `render.New()` ever mutated template funcs or clones after parse, sharing one `*template.Template` across tests would race under `-race`. Verify `render.go` never mutates templates after `sync.Once` parse and prove under `go test -race ./...`.
- **Slot deadlock:** `gate_slot.py` must be acquired outside `browser_slot.py`, and nothing may acquire `browser_slot.py` before `gate_slot.py`.

## Done when

1. `./scripts/gate.sh` discovers and executes all `CHRONICLER_TLC=1` and `CHRONICLER_FULL_RAPID=1` tests automatically (including the 3 previously skipped tests, all passing), and a guardrail test in `internal/guardrails/` proves no gated test can be silently skipped.
2. `go list -test` shows `internal/scenarios.test` does **not** depend on `modernc.org/sqlite` (at most 4 SQLite-linked test binaries remain, and `internal/guardrails` blocks `internal/scenarios` from importing `bootstrap` or `sqlite`).
3. `cmd/chronicler/export_test.go` contains no `exec.Command("go", "build", ...)` and tests `runExport` in-process; `render.New()` parses embedded templates once via `sync.Once`.
4. `scripts/gate_slot.py` serializes `./scripts/gate.sh` while `scripts/changed.sh` remains unlocked.
5. `./scripts/gate.sh` passes end-to-end twice consecutively with 0 browser retries, `843 / 843` scenarios covered (`0` skipped), `git status` clean (no tracked `data/images/` mutations), and `./scripts/public_check.sh` 0 findings.
6. Changes are merged to Go `main` and pushed, `port-plan.md` §4.2 is updated in Rust `work/`, and this ticket's Answer records the before/after gate timings (Playwright time, total gate time, worker count, uncached `go test -count=1 ./...`, targeted `changed.sh`, SQLite test binary count, and the commit SHA).
