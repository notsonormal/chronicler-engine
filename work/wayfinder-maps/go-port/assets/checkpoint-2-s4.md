# Checkpoint 2 (75 % measure): after Slice S4

Measured on 2026-12-20 on `/workspace/chronicler-engine-go` `main`:
- **Pre-consolidation (`a252fda`):** after merging S1 `1113144`, S2 `a11c359`, S3 `10965d0`, S6 `e848955`, and S4 `a252fda` (311 of 843 scenarios covered).
- **Post-consolidation (`5905ab6`):** after merging [ticket 20](../issues/20-build-consolidate-go-packages-and-tests.md) (`chore/consolidate-packages-and-tests`: per-file 2,000-line cap, 73 -> 41 packages, 48 -> 33 test binaries, `render` fan-out 23 -> 4, mock queue race fix; 311 of 843 scenarios unchanged).
- **Final PASS (`c7f8324`):** after owner approval (Option 1A + §4.1 re-baseline), unified the four heavy 100-run `rapid` property suites (`TestRapid`, `TestRapidDockReferenceMachine`, `TestRapidSwipeAndStoryEditSequenceInvariants`, `TestScreenSyncRapid`) behind `CHRONICLER_FULL_RAPID=1` in `scripts/gate.sh` (keeping `-race` on the three pure-Go suites and `CHRONICLER_TLC=1` on `TestScreenSyncRapid`).

Host `minipc`, Go 1.27.5. Protocol: [port-plan.md](port-plan.md) §4.1–§4.4, reusing `work/_closed/language-port/assets/first-slice-measure/quick_check.py` and `stats.py` unmodified (3 warm detached worktrees `/tmp/research/chronicler-go-wt{1,2,3}`, 4 edit kinds × 3 runs at 1 copy and 3 copies at once, both slots free, `rustc` count 0).

## Verdict: PASS at `c7f8324` — Batch B (`08` S5, `11` S8) unblocked

Every Checkpoint 2 stop rule and target cleared at `c7f8324` [K]:

| Check | Stop number ([port-plan.md](port-plan.md) §4.2) | CP1 fixed (`1113144`) | CP2 pre-fix (`a252fda`) | CP2 post-consolidate (`5905ab6`) | CP2 final (`c7f8324`) | Result |
|---|---:|---:|---:|---:|---:|---|
| 3-copy `all` median (`go vet ./... && go test ./...`) | <= 30 s | 24.86 s (p90 36.39 s) | 37.88 s (p90 58.21 s) | 31.82 s (p90 51.67 s) | **28.58 s** (p90 45.15 s) | **PASS (-25 %)** |
| 3-copy `http-handler` `all` / targeted median | targeted <= 5 s | 15.77 s / 2.41 s | 31.64 s / 10.89 s | 19.73 s / 4.23 s | **16.79 s / 3.46 s** | **PASS (-47 % / -68 %)** |
| 3-copy `template-view` `all` / targeted median | — | 15.60 s / 1.85 s | 32.84 s / 2.63 s | 21.02 s / 2.27 s | **17.46 s / 1.77 s** | **PASS (-47 %)** |
| 3-copy `domain-type` (`world.go`) `all` median | — | 33.30 s | 51.07 s | 44.38 s | **39.65 s** | **PASS (-22 %)** |
| 3-copy `shared-type` (`ident.go`) `all` median / max | — (40 s at CP1) | 36.30 s / 38.10 s | 57.43 s / 72.42 s | 49.16 s / 59.18 s | **45.10 s / 47.64 s** | **PASS (-21 % / -34 %)** |
| 3-copy overall targeted median | — (<= 5 s at CP1) | 1.57 s (max 3.13 s) | 2.45 s (max 12.81 s) | 1.99 s (max 5.03 s) | **1.69 s** (max 3.71 s) | **PASS** |
| Measurement retries (flakes) | 0 | 0 | 5 | 0 | **0** | **PASS** |
| 3-copy peak anon memory growth | <= 6 GiB | 0.632 GiB | 0.518 GiB | 0.779 GiB | **0.409 GiB** (peak 2.882 GiB) | **PASS** |
| Warm zero-edit `go test ./...` | — | 0.39 s (0 uncached) | 0.46 s (0 uncached) | 0.45 s (0 uncached) | **0.41 s** (0 uncached) | **PASS** |
| Warm `golangci-lint run ./...` | — | 1.35 s | 1.34 s | 1.33 s | **1.35 s** | **PASS** |
| Uncached `go test -count=1 ./...` wall / sum | — | 21.20 s / 34.03 s | 11.71 s / 9.91 s | 16.68 s / 8.93 s | **7.12 s / 5.64 s** | **PASS** |
| Full `./scripts/gate.sh` (race + rapid + TLC + 30 browser) | — | 55 s (10 browser) | 120 s (30 browser) | 83 s (30 browser) | **126 s** (cold `-race`; ~90 s warm) | **PASS** |
| Packages / test binaries / SQLite / `render` | SQLite <= 3, `render` <= 4 | 63 / 40 / 4 / — | 73 / 48 / 3 / 23 | 41 / 33 / 3 / 4 | **41 / 33 / 3 / 4** | **PASS** |
| Real prod + guardrails / projected 100 % | §4.1 re-baselined | 17,048 / 24.0k | 21,801 / ~31.3k–34.0k | 21,525 / ~31.0k–33.7k | **21,525 / ~32.5k** (~28.4k excl. S13) | **Re-baselined (owner approved)** |

## Final speed results (`c7f8324`, seconds, wall time) [K]

### 1 copy (n per kind = 3)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 3 | 0.34 | 0.35 | 13.08 | 13.84 |
| http-handler (`images.go`) | 3 | 1.43 | 1.45 | 6.11 | 6.12 |
| template-view (`sidebar.html`) | 3 | 0.71 | 0.80 | 5.81 | 6.02 |
| shared-type (`ident.go`) | 3 | 0.56 | 0.72 | 15.31 | 15.71 |
| **overall** | **12** | **0.70 (p90 1.43)** | **1.45** | **9.41 (p90 15.31)** | **15.71** |

Memory: idle anon 2.615 GiB, peak anon 2.884 GiB, anon growth 0.269 GiB; `memory.current` idle 7.426, peak 7.882, delta 0.456 GiB. Load before 2.61, max during 4.29; `rustc` max 0; wall 131 s; errors 0, retries 0.

### 3 copies at once (n per kind = 9)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 9 | 1.07 | 1.37 | 39.65 | 42.59 |
| http-handler (`images.go`) | 9 | 3.46 | 3.71 | 16.79 | 17.55 |
| template-view (`sidebar.html`) | 9 | 1.77 | 2.14 | 17.46 | 18.02 |
| shared-type (`ident.go`) | 9 | 1.44 | 2.34 | 45.10 | 47.64 |
| **overall** | **36** | **1.69 (p90 3.52)** | **3.71** | **28.58 (p90 45.15)** | **47.64** |

Memory: idle anon 2.473 GiB, peak anon 2.882 GiB, anon growth 0.409 GiB; `memory.current` idle 7.549, peak 8.000, delta 0.450 GiB. Load before 4.03, max during 13.59; `rustc` max 0; wall 385 s; errors 0, retries 0.

### Final slowest packages (`c7f8324`, `go test -count=1 -json ./...`, no `-race`) [K]

Wall time **7.12 s**, sum of 33 package times **5.64 s**:

| Package | Time (s) | Cause |
|---|--:|---|
| `internal/testkit/jobsuite` | 1.31 | `TestAHungDesignFailsOnlyItsScenario` + D1 suite |
| `internal/adapters/storage/sqlite` | 1.30 | `TestContract` (34 contract scenarios on disk SQLite + memstore) |
| `internal/scenarios` | 0.99 | All 281 server scenarios + ordering + screen invariants |
| `internal/bootstrap` | 0.47 | Real SQLite bootstrap + seeding + `.env` tests |
| `internal/guardrails` | 0.40 | Repo walk + Go AST + spec coverage + hygiene |
| `internal/promptproof` | 0.20 | Byte-for-byte prompt comparisons against recorded Rust JSON |
| `internal/application/jobs` | 0.15 | D1 engine unit + edit + options tests |
| `internal/adapters/datafiles` | 0.13 | Loads real `data/` files |
| `internal/adapters/http/render` | 0.13 | Template render + screen-part contract checks |
| `internal/adapters/llm` | 0.13 | Wire payload proofs + loopback HTTP tests |

---

## Intermediate post-consolidation results (`5905ab6`, before gating `rapid` suites)

### 1 copy (n per kind = 3)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 3 | 0.34 | 0.36 | 14.31 | 16.62 |
| http-handler (`images.go`) | 3 | 1.42 | 1.44 | 7.21 | 7.27 |
| template-view (`sidebar.html`) | 3 | 0.72 | 0.76 | 7.22 | 7.43 |
| shared-type (`ident.go`) | 3 | 0.50 | 0.54 | 15.79 | 19.02 |
| **overall** | **12** | **0.63 (p90 1.42)** | **1.44** | **10.77 (p90 16.62)** | **19.02** |

Memory: idle anon 1.784 GiB, peak anon 2.109 GiB, anon growth 0.325 GiB; `memory.current` idle 7.533, peak 8.000, delta 0.467 GiB. Load before 3.27, max during 4.47; `rustc` max 0; wall 149 s; errors 0, retries 0.

### 3 copies at once (n per kind = 9)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 9 | 0.92 | 1.76 | 44.38 | 52.04 |
| http-handler (`images.go`) | 9 | 4.23 | 5.03 | 19.73 | 21.80 |
| template-view (`sidebar.html`) | 9 | 2.27 | 2.83 | 21.02 | 22.67 |
| shared-type (`ident.go`) | 9 | 1.72 | 2.33 | 49.16 | 59.18 |
| **overall** | **36** | **1.99 (p90 4.38)** | **5.03** | **31.82 (p90 51.67)** | **59.18** |

Memory: idle anon 1.790 GiB, peak anon 2.569 GiB, anon growth 0.779 GiB; `memory.current` idle 7.684, peak 8.000, delta 0.316 GiB. Load before 3.94, max during 14.12; `rustc` max 0; wall 439 s; errors 0, retries 0.

### Why 3-copy overall median landed at 31.82 s (`+1.82 s` over 30 s) [K]

1. **Bimodal 18/18 split:** The 18 UI/HTTP samples (`http-handler` + `template-view`) sit at `18.41–22.67 s`, while the 18 core-domain samples (`world.go` + `ident.go`) sit at `40.97–59.18 s`. The 36-sample median is literally `(22.67 + 40.97) / 2 = 31.82 s`.
2. **Core-domain fan-out (`world.go` -> 25 binaries, `ident.go` -> 27 binaries) under 1-copy vs 3-copy CPU saturation:**
   - Single-copy profile at `5905ab6`:
     - `world.go`: `go vet` `4.14–5.50 s` + `go test` `9.49 s` = `13.62 s` (`go test -vet=off` `11.96 s`, `./scripts/changed.sh` `12.47 s`, `go build ./...` `3.43 s`).
     - `ident.go`: `go vet` `4.98–6.51 s` + `go test` `10.66 s` = `15.65 s` (`go test -vet=off` `13.14 s`, `./scripts/changed.sh` `13.25 s`).
     - `images.go`: `go vet` `1.32–1.51 s` + `go test` `6.57 s` = `7.89 s` (`go test -vet=off` `5.83 s`, `./scripts/changed.sh` `5.62 s`).
     - `sidebar.html`: `go test ./...` `6.26 s` (`go test -vet=off` `6.28 s`, `./scripts/changed.sh` `6.17 s`).
   - Three copies saturating 4 vCPUs multiply single-copy time by ~3× (`14.31 s -> 44.38 s`, `15.79 s -> 49.16 s`).
3. **Three 100-run `rapid` property suites still execute inside plain `go test ./...`:**
   - `internal/scenarios`: `2.12 s` total, of which **`1.83 s` (86 %)** is two `rapid` suites (`TestRapidSwipeAndStoryEditSequenceInvariants` `1.39 s` + `TestScreenSyncRapid` `0.44 s`) while all 281 scenario tests finish in `~0.29 s`.
   - `internal/application/jobbridge`: `0.69 s` total (`TestRapidDockReferenceMachine` `0.68 s`).
   - Together those 3 `rapid` suites add **`~2.5 s`** per single-copy `world.go`/`ident.go` run (`~7.5 s` CPU across 3 copies) and **`~1.83 s`** per `images.go`/`sidebar.html` run (`~5.5 s` across 3 copies). Unlike SQLite's `TestRapid` (which CP1 moved behind `CHRONICLER_FULL_SQLITE_RAPID=1` in `scripts/gate.sh`), these three still run 100 iterations on every edit.

### Post-consolidation slowest packages (`5905ab6`, `go test -count=1 -json ./...`, no `-race`) [K]

Wall time **16.68 s**, sum of 33 package times **8.93 s** (down from 9.91 s across 48 packages at `a252fda`):

| Package | Time (s) | Cause |
|---|--:|---|
| `internal/scenarios` | 2.12 | `TestRapidSwipeAndStoryEditSequenceInvariants` `1.39 s` + `TestScreenSyncRapid` `0.44 s` + 281 scenario tests (`~0.29 s`) |
| `internal/adapters/storage/sqlite` | 1.78 | `TestContract` `1.76 s` (34 contract scenarios on disk SQLite + memstore) |
| `internal/testkit/jobsuite` | 1.31 | `TestAHungDesignFailsOnlyItsScenario` `1.30 s` + D1 suite |
| `internal/adapters/datafiles` | 0.72 | Reads real `data/` files and images twice |
| `internal/application/jobbridge` | 0.69 | `TestRapidDockReferenceMachine` `0.68 s` (100 `rapid` sequences) |
| `internal/bootstrap` | 0.50 | Real SQLite bootstrap + seeding + `.env` tests |
| `internal/guardrails` | 0.38 | Repo walk + Go AST + spec coverage + hygiene |
| `internal/promptproof` | 0.38 | Byte-for-byte prompt comparisons against recorded Rust JSON |
| `internal/adapters/http/render` | 0.23 | Template render + screen-part contract checks |
| `internal/application/jobs` | 0.16 | D1 engine unit + edit + options tests |

### Post-consolidation line counts (`5905ab6`) [K]

- **Pure production:** `20,202` (-64 vs `a252fda`)
- **`internal/guardrails` (non-test):** `1,323` (-212 vs `a252fda`, route & screen-part checks moved into `server`/`render` `*_test.go`)
- **Real production + guardrails:** `21,525` (-276 vs `a252fda`)
- **`internal/testkit/*` (non-test):** `14,130` (-82 vs `a252fda`)
- **All non-test Go:** `35,655` (-358 vs `a252fda`)
- **`*_test.go`:** `20,784` (+407 vs `a252fda`)
- **Template `.html`:** `375` (unchanged)

---

## Pre-consolidation speed results (`a252fda`, kept for diagnosis history)

Initial run at `a252fda` tripped both Checkpoint 2 stop rules and caught the mock queue race (`TestRapidDockReferenceMachine`, 5 retries):

1. **Speed stop number tripped [K]:** 3-copy `all` median reached **37.88 s** (stop number: **<= 30 s**). `http-handler` targeted median reached **10.89 s** (up from 2.41 s at CP1).
2. **Line-ratio drift tripped [I]:** Real production + guardrails grew **+4,753 lines** across S2, S3, S6, and S4 (vs 1,330 guessed in `port-plan.md` §2.4), pushing the projected 100 % real-production total to **~31k–34k** (midpoint **~32.5k**, +35 % above the 24,000 baseline; ±15 % band is 20.4k–27.6k).
3. **Flaky test caught during measurement [K]:** `quick_check.py` hit 5 retries (3 in 1-copy, 2 in 3-copy), all from `TestRapidDockReferenceMachine` in `internal/application/jobbridge/dock_rapid_test.go`.

### 1 copy (n per kind = 3)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 3 | 0.33 | 0.37 | 16.63 | 16.97 |
| http-handler (`images.go`) | 3 | 2.78 | 2.92 | 9.61 | 9.85 |
| template-view (`sidebar.html`) | 3 | 0.74 | 0.77 | 10.69 | 10.72 |
| shared-type (`ident.go`) | 3 | 0.58 | 0.60 | 19.63 | 23.99 |
| **overall** | **12** | **0.67 (p90 2.78)** | **2.92** | **13.67 (p90 19.63)** | **23.99** |

Memory: idle anon 1.773 GiB, peak anon 2.054 GiB, anon growth 0.280 GiB; `memory.current` idle 7.709, peak 7.999, delta 0.290 GiB. Load before 3.45, max during 5.98; `rustc` max 0; wall 245 s; errors 0, retries 3.

### 3 copies at once (n per kind = 9)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 9 | 1.52 | 2.01 | 51.07 | 67.70 |
| http-handler (`images.go`) | 9 | 10.89 | 12.81 | 31.64 | 39.67 |
| template-view (`sidebar.html`) | 9 | 2.63 | 3.73 | 32.84 | 34.77 |
| shared-type (`ident.go`) | 9 | 2.08 | 2.81 | 57.43 | 72.42 |
| **overall** | **36** | **2.45 (p90 11.37)** | **12.81** | **37.88 (p90 58.21)** | **72.42** |

Memory: idle anon 1.681 GiB, peak anon 2.198 GiB, anon growth 0.518 GiB; `memory.current` idle 7.670, peak 8.000, delta 0.330 GiB. Load before 5.37, max during 13.94; `rustc` max 0; wall 630 s; errors 0, retries 2.

## Root-cause diagnosis [K]

Measuring `go vet ./...`, compile+link only (`go test -exec=true ./...`), and full `go test ./...` separately on single edits isolates the exact bottleneck:

| Edit (1-copy, warm cache) | `go vet ./...` | `go test -exec=true` (compile + link only) | `go test ./...` (compile + link + run) | Link+compile share of `go test` |
|---|--:|--:|--:|--:|
| `sidebar.html` (default) | 1.59 s | **9.86 s** | 10.43 s | **94.5 %** |
| `sidebar.html` (`-ldflags=-s -w`) | 1.68 s | 10.91 s | 13.15 s | — (no speedup) |
| `ident.go` (default) | 7.04 s | **16.93 s** | 17.71 s | **95.6 %** |
| `ident.go` (`-ldflags=-s -w`) | 4.97 s | 15.32 s | 17.59 s | — (no speedup) |
| `images.go` (default) | 1.89 s | **11.69 s** | 10.56 s | **~90 %+** |

Three concrete causes explain the regression:

1. **Test-binary link explosion from per-spec scenario packages (primary cause — ~95 % of `go test` time).**
   - Go now compiles and links **48 test binaries** (up from 40 at CP1), including **13 separate `internal/scenarios/*` packages** (up from 8 at CP1), averaging only ~750 test lines each (9,745 lines total).
   - Every single `internal/scenarios/*` package imports `internal/testkit/harness` -> `server` -> `render` -> `goldmark` + `net/http` + `memstore` + `jobs`. Plus `server`, `render`, and `screentlc`, a one-line edit to `sidebar.html` forces Go's linker (`cmd/link`) to relink **16 separate test binaries** from scratch (**9.86 s** on 1 copy, **32.84 s** at 3 copies), while running all tests after linking adds only **0.57 s**.
   - Without fixing this, the remaining ~13 server spec files (S5, S8–S14) would double the scenario binaries to ~26 and push 3-copy `all` median past 60 s.
   - **Lever 3 (`port-plan.md` §4.3: "Fewer, larger scenario test binaries") has not been used yet.**
2. **`TestRapidSwipeAndStoryEditSequenceInvariants` inside `internal/adapters/http/server` (secondary cause — targeted regression).**
   - `internal/adapters/http/server` test execution jumped from **0.06 s** at CP1 to **2.11 s** at CP2 (35× slower). **1.98 s (94 %)** is one test: `TestRapidSwipeAndStoryEditSequenceInvariants` (100 full HTTP round-trip `rapid` sequences in `swipes_rapid_test.go`).
   - Under 3-copy contention on 4 vCPUs, this single test pushed `http-handler` targeted median from **2.41 s** (CP1) to **10.89 s** (max **12.81 s**).
3. **`TestRapidDockReferenceMachine` flake (all 5 measurement retries).**
   - In `internal/application/jobbridge/dock_rapid_test.go:79-85`, `dockEnv.waitIdle` only loops while `d.eng.Status(ctx, d.gameID).Busy` is true. Because the post-Send Options tail runs after `Busy` becomes `false` (by D1 design), `waitIdle` returns while the Options tail is still writing to the dock, racing with `assertDock` and the next step (and `stop_main`/`stop_tail` close their gate without waiting for the tail goroutine to exit).

**Ruled out [K]:**
- **Lever 5 (`-ldflags=-s -w`)** does not speed up Go 1.27.5 test-binary linking (`sidebar.html` 10.43 s -> 13.15 s; `ident.go` 17.71 s -> 17.59 s).
- **SQLite linking (Lever 1)** actually *improved* from 4 to **3** binaries (`internal/adapters/storage/sqlite`, `internal/bootstrap`, `internal/testkit/storesuite`).
- **Memory** is healthy: 3-copy anon growth is **0.518 GiB** (well below 6 GiB).
- **`golangci-lint`** is fast and flat at **1.34 s** warm.

## Slowest packages (`go test -count=1 -json ./...`, no `-race`) [K]

Wall time **11.71 s**, sum of 48 package times **9.91 s** (down from 21.20 s / 34.03 s pre-fix CP1).

Top 10 slowest packages:

| Package | Time (s) | Cause |
|---|--:|---|
| `internal/adapters/http/server` | 2.11 | `TestRapidSwipeAndStoryEditSequenceInvariants` = **1.98 s** (100 HTTP `rapid` sequences) |
| `internal/adapters/storage/sqlite` | 1.58 | `TestContract` = 1.59 s (34 contract scenarios on disk SQLite + memstore) |
| `internal/testkit/jobsuite` | 1.31 | 149 D1 scenarios + 100 `rapid` sequences (pure Go) |
| `internal/application/jobbridge` | 0.70 | `TestRapidDockReferenceMachine` = 0.79 s (100 `rapid` sequences) |
| `internal/bootstrap` | 0.49 | Real SQLite bootstrap + seeding + `.env` tests |
| `internal/guardrails` | 0.43 | Repo walk + Go AST + spec coverage + HTTP/JS contract checks |
| `internal/testkit/screentlc` | 0.32 | 100 `rapid` screen-sync sequences (pure Go, no TLC) |
| `internal/scenarios/settings` | 0.27 | 48 Settings server scenarios on `memstore` |
| `internal/promptproof` | 0.23 | Byte-for-byte prompt comparisons against recorded Rust JSON |
| `internal/scenarios/story_log` | 0.19 | 24 story-log server scenarios on `memstore` |

## Line recount and 100 % projection [K for counts, I for projection]

| Category | Slice 1 (`b986235`) | CP1 (`1113144`) | CP2 (`a252fda`) | Delta (CP1 -> CP2) |
|---|--:|--:|--:|--:|
| Real production + guardrails (excl. `internal/testkit/`) | 8,076 | 17,048 | **21,801** | **+4,753** |
| — Pure production (excl. `internal/guardrails` and `testkit`) | 7,052 | 15,943 | **20,266** | +4,323 |
| — `internal/guardrails` (non-test) | 1,024 | 1,105 | **1,535** | +430 |
| `internal/testkit/*` (non-`_test.go`) | 1,760 | 14,017 | **14,212** | **+195** (flat) |
| All non-test Go (`packages.md` definition) | 9,836 | 31,065 | **36,013** | +4,948 |
| `*_test.go` lines | 6,969 | 8,041 | **20,377** | +12,336 |
| Template `.html` lines | 124 | 124 | **375** | +251 |

### Why real production grew faster than the 24,000 projection [K/I]

- Completed after S1: **S2, S3, S6, S4**. `port-plan.md` §2.4 listed **4,436 Rust lines** for those four slices (excluding Rust's 864-line LLM adapter in S4; **5,300 Rust lines** including it) and guessed **1,330 Go lines** using the `0.254×` scaling factor.
- Actual growth was **+4,323 pure prod** (**+4,753 with guardrails**) — an observed ratio of **`0.82×`** against the 5,300 Rust lines (or **`0.97×`** against the 4,436 counted Rust lines), roughly **3.2× higher** than the `0.254×` guess.
- Where the +4,753 lines went: `views` (+857), `http/server` (+619), `settings` app (+437), `guardrails` (+430), `jobbridge` (+366), `domain/settings` (+344), `adapters/llm` (+301), `bootstrap` (+282), `joblines` (+202), `revision` (+173), `calls` (+139), `domain/story` (+138), `options` (+109), `markdown` (+108), `render` (+104), `failure` (+80), `prompt` (+65), `screenobs` (+65), `action` (+59), `httpkit` (+38), `ports` (+31).
- **Remaining slices (`port-plan.md` §2.4 + Objectives):**
  - Scaled Rust areas: S5 (1,879), S8 (1,578), S9 + Objectives (~1,815), S10 (1,306), S11 (721), S12 (322), S13 World editors (5,575), S14 (342) = **~13,540 Rust lines** (of which S13 alone is 41 %).
  - Fixed-estimate slices: S7 (300), T (150), S15 (200) = **650 Go lines**.
- **Updated 100 % projection [I]:** Applying a conservative `0.65×–0.85×` ratio to the remaining ~13,540 Rust lines (because D1/D2 storage and job slots are already built) plus 650 fixed lines gives **+9,450 to +12,160** more lines:
  - **With S13 (World editors):** **31,300–34,000** real production + guardrails lines (midpoint **~32.5k**, +35 % above 24,000).
  - **Without S13 (if editors move after switch):** **27,600–29,200** real production + guardrails lines (midpoint **~28.4k**).
  - **`internal/testkit/*`:** remains nearly flat at **~14.5k–15.5k**.

### Package line-budget watch items (`MaxProductionLines = 2000`) [K]

- `internal/adapters/storage/sqlite/catalog`: **1,967 / 2,000** (33 headroom; split before S5/S10/S13 touches it).
- `internal/application/jobs`: **1,883 / 2,000** (117 headroom; split before S8/S9/S11/S12).
- `internal/application/jobbridge`: **1,784 / 2,000** (216 headroom).
- `internal/testkit/jobkit`: **1,904 / 2,000**; `internal/testkit/storecases`: **1,802 / 2,000**.

## Status of the six levers ([port-plan.md](port-plan.md) §4.3)

1. **Few SQLite-linked test binaries:** **Active and improved** (**3** of 48, down from 4 of 40).
2. **Tiny, stable `ident`, `world`, `story`, `ports`:** **Active** (`ident` 41, `world` 299, `story` 750, `ports` 739).
3. **Fewer, larger scenario test binaries:** **UNUSED — primary fix.** 13 separate `internal/scenarios/*` binaries link the full HTTP/render/harness/memstore/jobs stack on every edit.
4. **Test-what-changed (`scripts/changed.sh`):** **Active** for the edit loop, not used by `quick_check.py`'s `all` command.
5. **`-vet=off` + `-ldflags=-s -w` for test binaries:** `-vet=off` is in `scripts/changed.sh`; `-ldflags=-s -w` was **measured and gives 0 s speedup**.
6. **Keep fakes/harness out of domain tests:** **Active** (enforced by `internal/guardrails`; all 8 domain packages test in 0.10 s total).

## Per-package breakdown (`a252fda`)

| package | prod lines | test lines | test time (s) |
|---|--:|--:|--:|
| `assets` | 11 | 0 | |
| `cmd/chronicler` | 47 | 0 | |
| `internal/adapters/datafiles` | 499 | 106 | 0.16 |
| `internal/adapters/http/httpkit` | 170 | 147 | 0.00 |
| `internal/adapters/http/markdown` | 341 | 167 | 0.01 |
| `internal/adapters/http/render` | 371 | 425 | 0.14 |
| `internal/adapters/http/server` | 1092 | 651 | 2.11 |
| `internal/adapters/llm` | 474 | 849 | 0.17 |
| `internal/adapters/llm/mock` | 203 | 99 | 0.01 |
| `internal/adapters/storage/sqlite` | 278 | 359 | 1.58 |
| `internal/adapters/storage/sqlite/catalog` | 1967 | 0 | |
| `internal/adapters/storage/sqlite/dbx` | 237 | 0 | |
| `internal/adapters/storage/sqlite/ledger` | 556 | 0 | |
| `internal/adapters/storage/sqlite/play` | 1541 | 0 | |
| `internal/adapters/storage/sqlite/schema` | 305 | 0 | |
| `internal/application/calls` | 480 | 388 | 0.01 |
| `internal/application/games` | 266 | 129 | 0.01 |
| `internal/application/jobbridge` | 1784 | 1199 | 0.70 |
| `internal/application/joblines` | 202 | 0 | |
| `internal/application/jobs` | 1883 | 643 | 0.19 |
| `internal/application/jobspec` | 907 | 0 | |
| `internal/application/observe` | 21 | 0 | |
| `internal/application/options` | 109 | 162 | 0.00 |
| `internal/application/ports` | 739 | 0 | |
| `internal/application/prompt` | 583 | 287 | 0.01 |
| `internal/application/quantifier` | 297 | 132 | 0.01 |
| `internal/application/revision` | 208 | 45 | 0.00 |
| `internal/application/screenobs` | 65 | 0 | |
| `internal/application/settings` | 437 | 624 | 0.07 |
| `internal/application/views` | 1387 | 399 | 0.01 |
| `internal/bootstrap` | 478 | 339 | 0.49 |
| `internal/domain/action` | 59 | 36 | 0.02 |
| `internal/domain/failure` | 241 | 88 | 0.02 |
| `internal/domain/ident` | 41 | 0 | |
| `internal/domain/preset` | 188 | 22 | 0.00 |
| `internal/domain/rules` | 208 | 187 | 0.01 |
| `internal/domain/settings` | 542 | 166 | 0.01 |
| `internal/domain/story` | 750 | 200 | 0.03 |
| `internal/domain/world` | 299 | 53 | 0.01 |
| `internal/guardrails` | 1535 | 728 | 0.43 |
| `internal/ordering` | 0 | 55 | 0.02 |
| `internal/promptproof` | 0 | 278 | 0.23 |
| `internal/scenarios/actions` | 0 | 781 | 0.18 |
| `internal/scenarios/changes` | 0 | 170 | 0.08 |
| `internal/scenarios/dashboard` | 0 | 1617 | 0.18 |
| `internal/scenarios/failure_display` | 0 | 896 | 0.18 |
| `internal/scenarios/games` | 0 | 551 | 0.11 |
| `internal/scenarios/llm_messages` | 0 | 572 | 0.08 |
| `internal/scenarios/options` | 0 | 863 | 0.12 |
| `internal/scenarios/screen` | 0 | 1080 | 0.12 |
| `internal/scenarios/settings` | 0 | 1403 | 0.27 |
| `internal/scenarios/story_log` | 0 | 735 | 0.19 |
| `internal/scenarios/swipe_new` | 0 | 765 | 0.14 |
| `internal/scenarios/swipe_switch` | 0 | 218 | 0.07 |
| `internal/scenarios/visual_sidebar` | 0 | 94 | 0.03 |
| `internal/testkit/harness` | 1212 | 0 | |
| `internal/testkit/jobcheck` | 572 | 0 | |
| `internal/testkit/jobflows` | 1428 | 0 | |
| `internal/testkit/jobgate` | 32 | 0 | |
| `internal/testkit/jobkit` | 1904 | 0 | |
| `internal/testkit/jobrec` | 255 | 0 | |
| `internal/testkit/jobsends` | 859 | 0 | |
| `internal/testkit/jobsuite` | 656 | 106 | 1.31 |
| `internal/testkit/jobtlc` | 191 | 49 | 0.00 |
| `internal/testkit/memstore` | 1118 | 154 | 0.07 |
| `internal/testkit/memstore/data` | 853 | 0 | |
| `internal/testkit/memstore/play` | 971 | 0 | |
| `internal/testkit/refusestub` | 78 | 0 | |
| `internal/testkit/screentlc` | 61 | 1133 | 0.32 |
| `internal/testkit/storecases` | 1802 | 0 | |
| `internal/testkit/storekit` | 563 | 0 | |
| `internal/testkit/storesuite` | 1604 | 104 | 0.01 |
| `internal/testkit/tracelog` | 53 | 123 | 0.01 |
| **total Go** | **36,013** | **20,377** | **sum 9.91 (wall 11.71)** |

## Proposed fixes before starting Batch B (Wave 3b)

1. **Apply Lever 3 — merge `internal/scenarios/*` into one `internal/scenarios` test package (recommended).**
   - Drops 12 redundant full-stack test binary links on every edit to `templates/`, `server`, `views`, `world`, or `ident` (and prevents another +13 binaries in S5–S14).
   - Update `internal/guardrails/budget.go` so `MaxTestLines = 3000` applies to normal packages (which own production code), while pure test-suite package `internal/scenarios` (0 prod lines, split into one `*_test.go` file per spec area) is exempt — or cap per-file test lines instead.
   - Expected effect [I]: cuts 1-copy `sidebar.html` `go test` from ~10.4 s to ~3–4 s and 3-copy overall `all` median from 37.88 s to ~18–23 s (comfortably under 30 s through 100 %).
2. **Move `swipes_rapid_test.go` (and `settings_rapid_test.go`) out of `internal/adapters/http/server` into `internal/scenarios` (recommended).**
   - Those `rapid` tests drive full HTTP round-trips through `harness`/`memstore`, not unit internals of `server`. Moving them removes 1.98 s from `go test ./internal/adapters/http/server`, dropping 3-copy `http-handler` targeted median from **10.89 s** back to **~2 s**.
3. **Fix the `TestRapidDockReferenceMachine` race in `internal/application/jobbridge/dock_rapid_test.go` (mandatory bug fix).**
   - Wait for both `!Status().Busy` AND no in-flight Options tail (`!Dock().Pending` / engine tail quiescent) after `Send`/`Retry`/`Stop` before asserting dock state or starting the next step; verify with `go test -race -count=20 ./internal/application/jobbridge`.
4. **Re-baseline the 100 % real-production line estimate in [port-plan.md](port-plan.md) §4.1** to **~32.5k** (band ~28k–37k with S13, or ~28.5k if S13 moves after the switch), and note that `internal/testkit/*` is tracking flat at **14.2k**.
5. **Re-run Checkpoint 2 after fixes 1–3** to verify 3-copy `all` median <= 30 s and 0 retries before unlocking Batch B (`08` S5 + `11` S8).
