# Checkpoint 1 (50 % re-measure): after Slice S1

Measured on 2026-12-20 on `/workspace/chronicler-engine-go` `main` at commit `376ca0a` (merge of S1 at `fa87eed` plus deterministic fix for a select race in `jobbridge_test.go` at `376ca0a`).

Host `minipc`, Go 1.27.5. Protocol: [port-plan.md](port-plan.md) §4.1–§4.4, reusing `work/_closed/language-port/assets/first-slice-measure/quick_check.py` and `stats.py` (3 warm detached worktrees `/tmp/research/chronicler-go-wt{1,2,3}`, 4 edit kinds × 3 runs at 1 copy and 3 copies at once, both slots free, `rustc` count 0).

## Verdict: PASS after test-loop fix (`1113144`) — Wave 2 unblocked

Initial run at `376ca0a` tripped all three stop numbers and paused for owner review. After owner approval (2026-12-20, Option 1 + SQLite `TestRapid` split + line-baseline update), commit `1113144` moved TLA+ (TLC) trace validation (`CHRONICLER_TLC=1`, serial `-p 1`) and full 100-run on-disk SQLite differential `TestRapid` (`CHRONICLER_FULL_SQLITE_RAPID=1`, non-`-race`) to dedicated steps inside `scripts/gate.sh`, and moved `jobtlc` scratch files to `os.MkdirTemp`. Re-measurement at `1113144` cleared every stop number:

| Check | Stop number ([port-plan.md](port-plan.md) §4.2) | Slice 1 baseline (`b986235`) | Initial CP1 (`376ca0a`) | Fixed CP1 (`1113144`) | Result |
|---|---:|---:|---:|---:|---|
| 3-copy `all` median (`go vet ./... && go test ./...`) | <= 25 s | 17.20 s | 56.15 s | **24.86 s** (p90 36.39 s) | **PASS** |
| 3-copy shared-type (`ident`) `all` max | <= 40 s | 32.39 s | 86.73 s | **38.10 s** (median 36.30 s) | **PASS** |
| 3-copy targeted median | <= 5 s | 1.42 s | 2.24 s | **1.57 s** (p90 2.60 s, max 3.13 s) | **PASS** |
| 3-copy peak anon memory growth | <= 6 GiB | 0.424 GiB | 0.866 GiB | **0.632 GiB** (peak anon 1.747 GiB) | **PASS** |
| Warm zero-edit `go test ./...` | — | < 1 s | 17.35 s (2 uncached) | **0.39 s** (0 uncached) | **PASS** |
| Warm `golangci-lint run ./...` | — | 4.8–7.5 s (ticket 06) | 1.35 s | **1.35 s** | **PASS** |
| Full `./scripts/gate.sh` (race + SQLite rapid + all TLC + Playwright) | — | 20 s warm (pre-S1) | 70 s (`--no-browser`) | **55 s** (full, with 10/10 browser) | **PASS** |
| Line baseline (owner re-baselined in §4.1) | ±15 % of 24k prod | 8,076 prod (+1,760 testkit) | 17,048 prod (+14,017 testkit) | **17,048 prod (+14,017 testkit)** | **Re-baselined** |

## Post-fix speed results (`1113144`, seconds, wall time)

### 1 copy (n per kind = 3)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 3 | 0.29 | 0.29 | 10.16 | 10.17 |
| http-handler (`images.go`) | 3 | 0.96 | 0.97 | 5.19 | 5.28 |
| template-view (`sidebar.html`) | 3 | 0.57 | 0.58 | 5.04 | 5.21 |
| shared-type (`ident.go`) | 3 | 0.38 | 0.42 | 12.00 | 12.55 |
| **overall** | **12** | **0.49 (p90 0.96)** | **0.97** | **7.71 (p90 12.00)** | **12.55** |

Memory: idle anon 1.107 GiB, peak anon 1.427 GiB, anon growth 0.320 GiB; `memory.current` idle 6.863, peak 7.323, delta 0.460 GiB. Load before 1.13, max during 4.94; `rustc` max 0; wall 105 s; errors 0, retries 0.

### 3 copies at once (n per kind = 9)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 9 | 0.93 | 1.39 | 33.30 | 34.07 |
| http-handler (`images.go`) | 9 | 2.41 | 3.13 | 15.77 | 16.65 |
| template-view (`sidebar.html`) | 9 | 1.85 | 2.19 | 15.60 | 17.55 |
| shared-type (`ident.go`) | 9 | 1.48 | 2.01 | 36.30 | 38.10 |
| **overall** | **36** | **1.57 (p90 2.60)** | **3.13** | **24.86 (p90 36.39)** | **38.10** |

Memory: idle anon 1.115 GiB, peak anon 1.747 GiB, anon growth 0.632 GiB; `memory.current` idle 7.031, peak 8.000, delta 0.969 GiB. Load before 4.48, max during 12.67; `rustc` max 0; wall 328 s; errors 0, retries 0.

## Pre-fix speed results (`376ca0a`, kept for diagnosis history)

### 1 copy (n per kind = 3)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 3 | 0.33 | 0.35 | 24.04 | 27.61 |
| http-handler (`images.go`) | 3 | 1.17 | 1.31 | 11.46 | 12.34 |
| template-view (`sidebar.html`) | 3 | 0.62 | 0.66 | 16.80 | 17.06 |
| shared-type (`ident.go`) | 3 | 0.41 | 0.43 | 24.72 | 27.96 |
| **overall** | **12** | **0.52 (p90 1.17)** | **1.31** | **20.08 (p90 27.61)** | **27.96** |

Memory: idle anon 1.655 GiB, peak anon 2.039 GiB, anon growth 0.384 GiB; `memory.current` idle 7.099, peak 7.701, delta 0.602 GiB. Load before 3.95, max during 4.97; `rustc` max 0; wall 246 s; errors 0, retries 0.

### 3 copies at once (n per kind = 9)

| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type (`world.go`) | 9 | 1.38 | 1.94 | 69.69 | 83.31 |
| http-handler (`images.go`) | 9 | 3.93 | 6.27 | 33.98 | 35.85 |
| template-view (`sidebar.html`) | 9 | 2.25 | 2.78 | 48.06 | 52.51 |
| shared-type (`ident.go`) | 9 | 2.13 | 2.49 | 74.54 | 86.73 |
| **overall** | **36** | **2.24 (p90 3.98)** | **6.27** | **56.15 (p90 82.16)** | **86.73** |

Memory: idle anon 1.659 GiB, peak anon 2.525 GiB, anon growth 0.866 GiB; `memory.current` idle 7.318, peak 8.000, delta 0.682 GiB. Load before 4.41, max during 15.36; `rustc` max 0; wall 724 s; errors 0, retries 0.

## Root-cause diagnosis of the speed regression [K]

Go compilation and the scenario suite did **not** become slow: targeted edits stay at **0.52 s** (1 copy) / **2.24 s** (3 copies), warm `golangci-lint` takes **1.35 s**, and all 8 `internal/scenarios/*` packages (101 server scenarios on pure-Go `memstore`) finish in **0.70 s total**.

Two specific test-harness causes explain almost the entire jump from 17.20 s to 56.15 s:

1. **Java TLC runs inside plain `go test ./...` and defeats Go's test cache (primary cause).**
   - `internal/application/jobs` (**13.80 s**), `internal/testkit/jobtlc` (**7.89 s**), and `internal/testkit/tracelog` (**2.71 s**) invoke Java TLC (`scripts/tlc_check.sh`) inside `go test ./...`.
   - `internal/testkit/jobtlc/tlc.go:84` writes PID-named files into `<repo>/tmp/judge/<tag>-<pid>/` and runs `scripts/tlc_check.sh` into `<repo>/tmp/tlc/`. Because tests read/write changing paths under the module root, Go's test cache refuses to cache `jobs` and `jobtlc`: two consecutive zero-edit `go test ./...` runs still execute `jobs` (9.93 s) and `jobtlc` (8.54 s), making a zero-edit warm `go test ./...` take **17.35 s**.
   - As a result, even editing an unrelated template (`sidebar.html`) re-ran `jobs` (13.69 s) and `jobtlc` (8.07 s) on every copy. Three simultaneous JVMs fighting for 4 vCPUs pushed `template-view` from 4.51 s (Slice 1) to **48.06 s** and `shared-type` from 24.84 s to **74.54 s** (max **86.73 s**).
2. **`internal/adapters/storage/sqlite` `TestRapid` runs 100 on-disk SQLite differential sequences on every `go test ./...` (secondary cause).**
   - `internal/adapters/storage/sqlite` takes **5.80 s** without `-race` (and **43.29 s** under `go test -race` in `./scripts/gate.sh`), dominated by `storesuite.Rapid` creating 100 fresh on-disk SQLite databases, running migrations, seeding shipped data, and comparing against `memstore`.

## Test binaries, SQLite links, and slowest packages [K]

- **Test binaries:** `40` (up from 37 in Slice 1).
- **Test binaries linking `modernc.org/sqlite` (Lever 1):** **`4`** (`cmd/chronicler`, `internal/adapters/storage/sqlite`, `internal/bootstrap`, `internal/testkit/storesuite`). Unchanged from Slice 1.
- **Template lines:** `124` (unchanged).
- **`go test -count=1 -json ./...`:** wall **21.20 s**, sum of package times **34.03 s**.

Top 10 slowest packages (`go test -count=1`, without `-race`):

| Package | Time (s) | Cause |
|---|--:|---|
| `internal/application/jobs` | 13.80 | Runs Java TLC on 249 traces inside `go test` |
| `internal/testkit/jobtlc` | 7.89 | Runs Java TLC 3× (batch + 2 single logs) |
| `internal/adapters/storage/sqlite` | 5.80 | 100 `rapid` differential sequences on disk SQLite (43.29 s with `-race`) |
| `internal/testkit/tracelog` | 2.71 | Runs Java TLC on toy model |
| `internal/testkit/jobsuite` | 1.32 | 149 scenarios + 100 `rapid` sequences (pure Go, no TLC) |
| `internal/bootstrap` | 0.62 | Real SQLite bootstrap + seeding tests |
| `internal/guardrails` | 0.34 | Walks repo + parses Go ASTs + spec coverage |
| `internal/adapters/datafiles` | 0.18 | Loads real `data/` files |
| `internal/scenarios/failure_display` | 0.17 | 24 server scenarios on `memstore` |
| `internal/testkit/memstore` | 0.15 | Full 34-case `storesuite` (88 subtests) on pure-Go `memstore` |

## Line recount vs [port-plan.md](port-plan.md) §4.1 [K for counts, I for projection]

| Category | Slice 1 (`b986235`) | Checkpoint 1 (`376ca0a`) | Delta | Notes |
|---|--:|--:|--:|---|
| Non-test Go lines, total (`packages.md` definition) | 9,836 | **31,065** | +21,229 | Plan guessed +600 for S1 and 15,900 for 100 % |
| — Real production + guardrails (excl. `internal/testkit/`) | 8,076 | **17,048** | +8,972 | Guardrails = 1,105 (+81); real prod without guardrails = 15,943 |
| — `internal/testkit/*` (non-`_test.go` test harnesses) | 1,760 | **14,017** | +12,257 | D1 job testkits 5,931; D2 storage testkits & `memstore` 6,963; `harness` 1,123 |
| `_test.go` lines | 6,969 | **8,041** | +1,072 | |
| Template `.html` lines | 124 | **124** | 0 | |

Where the +8,972 real production lines went:
- `internal/adapters/storage/sqlite/*`: **4,872** lines (replaces 926 lines -> **+3,946 net**). Already implements D2 storage for **all** slices (Worlds, Characters, Personas, Triggers, Lorebook, MemoryEntries, Presets, Settings, Drafts, Swipes, Revisions, LLM ledger, Export).
- `internal/application/{jobs,jobspec,jobbridge,observe}`: **4,340** lines (replaces 735 lines -> **+3,605 net**). Already implements the D1 Job/busy-state core for **all** slices (Autoplay, Draft, Options, Retry, Swipe, Trigger, Memory, Stop).
- Unified `internal/domain/*`, `internal/application/ports`, `internal/adapters/datafiles`: **+1,275 net**.

**Why the original 15.9k estimate shifted > 15 % [I]:**
1. `packages.md` counted `internal/testkit/*` non-`_test.go` files inside "prod lines". D1 and D2 added **12,257 lines** of permanent contract testkits and pure-Go `memstore` that cover the entire port upfront.
2. Even excluding `internal/testkit/`, D1 and D2 front-loaded full storage and Job-engine code for all 15 slices (**17,048** lines already, roughly 0.61–0.73× of covered Rust areas instead of 0.42×). Remaining slices S2–S15 are mostly HTTP handlers, templates, prompt builders, and scenario tests (estimated ~5k–9k additional non-test lines -> projected 100 % total roughly **22k–26k** real production lines, or **36k–40k** including `internal/testkit/`).

## Status of the six levers ([port-plan.md](port-plan.md) §4.3)

1. **Few SQLite-linked test binaries:** **Active** (4 of 40; unchanged from Slice 1).
2. **Tiny, stable `ident`, `world`, `story`, `ports`:** **Mostly active** (`ident` 41, `world` 299, `story` 612, `ports` 708).
3. **Fewer, larger scenario test binaries:** **Unused** (all 8 scenario packages take 0.70 s total; not a bottleneck).
4. **Test-what-changed (`scripts/changed.sh`):** **Active** for the edit loop, not used by `quick_check.py`'s `all` command.
5. **`-vet=off` + `-ldflags=-s -w` for test binaries:** `-vet=off` is in `scripts/changed.sh`; `-ldflags=-s -w` is **unused**.
6. **Keep fakes/harness out of domain tests:** **Active** (enforced by `internal/guardrails`; all 6 domain packages test in 0.05 s total).

## Per-package breakdown (`376ca0a`)

| package | prod lines | test lines | test time (s) |
|---|--:|--:|--:|
| assets | 11 | 0 | |
| cmd/chronicler | 144 | 78 | 0.01 |
| internal/adapters/datafiles | 501 | 106 | 0.18 |
| internal/adapters/http/httpkit | 132 | 135 | 0.01 |
| internal/adapters/http/markdown | 233 | 102 | 0.01 |
| internal/adapters/http/render | 267 | 289 | 0.13 |
| internal/adapters/http/server | 473 | 233 | 0.06 |
| internal/adapters/llm | 173 | 186 | 0.06 |
| internal/adapters/llm/mock | 196 | 99 | 0.01 |
| internal/adapters/storage/sqlite | 278 | 356 | 5.80 |
| internal/adapters/storage/sqlite/catalog | 1967 | 0 | |
| internal/adapters/storage/sqlite/dbx | 237 | 0 | |
| internal/adapters/storage/sqlite/ledger | 544 | 0 | |
| internal/adapters/storage/sqlite/play | 1541 | 0 | |
| internal/adapters/storage/sqlite/schema | 305 | 0 | |
| internal/application/calls | 341 | 308 | 0.01 |
| internal/application/games | 266 | 129 | 0.01 |
| internal/application/jobbridge | 1418 | 343 | 0.01 |
| internal/application/jobs | 1998 | 337 | 13.80 |
| internal/application/jobspec | 903 | 0 | |
| internal/application/observe | 21 | 0 | |
| internal/application/ports | 708 | 0 | |
| internal/application/prompt | 518 | 196 | 0.01 |
| internal/application/quantifier | 297 | 132 | 0.01 |
| internal/application/revision | 35 | 45 | 0.00 |
| internal/application/views | 530 | 176 | 0.01 |
| internal/bootstrap | 196 | 182 | 0.62 |
| internal/domain/failure | 161 | 52 | 0.00 |
| internal/domain/ident | 41 | 0 | |
| internal/domain/preset | 188 | 22 | 0.01 |
| internal/domain/rules | 211 | 163 | 0.01 |
| internal/domain/settings | 198 | 31 | 0.01 |
| internal/domain/story | 612 | 104 | 0.01 |
| internal/domain/world | 299 | 53 | 0.01 |
| internal/guardrails | 1105 | 533 | 0.34 |
| internal/ordering | 0 | 55 | 0.01 |
| internal/promptproof | 0 | 127 | 0.12 |
| internal/scenarios/actions | 0 | 603 | 0.12 |
| internal/scenarios/changes | 0 | 135 | 0.03 |
| internal/scenarios/dashboard | 0 | 396 | 0.10 |
| internal/scenarios/failure_display | 0 | 766 | 0.17 |
| internal/scenarios/games | 0 | 551 | 0.09 |
| internal/scenarios/screen | 0 | 118 | 0.04 |
| internal/scenarios/story_log | 0 | 278 | 0.09 |
| internal/scenarios/visual_sidebar | 0 | 94 | 0.06 |
| internal/testkit/harness | 1123 | 0 | |
| internal/testkit/jobcheck | 572 | 0 | |
| internal/testkit/jobflows | 1428 | 0 | |
| internal/testkit/jobgate | 32 | 0 | |
| internal/testkit/jobkit | 1904 | 0 | |
| internal/testkit/jobrec | 255 | 0 | |
| internal/testkit/jobsends | 859 | 0 | |
| internal/testkit/jobsuite | 653 | 106 | 1.32 |
| internal/testkit/jobtlc | 175 | 46 | 7.89 |
| internal/testkit/memstore | 1107 | 154 | 0.15 |
| internal/testkit/memstore/data | 853 | 0 | |
| internal/testkit/memstore/play | 971 | 0 | |
| internal/testkit/refusestub | 78 | 0 | |
| internal/testkit/storecases | 1795 | 0 | |
| internal/testkit/storekit | 563 | 0 | |
| internal/testkit/storesuite | 1596 | 104 | 0.01 |
| internal/testkit/tracelog | 53 | 118 | 2.71 |
| **total Go** | **31,065** | **8,041** | **sum 34.03 (wall 21.20)** |

## Proposed fixes before resuming Wave 2

1. **Separate TLC from plain `go test ./...` and fix `jobtlc` test-cache invalidation (recommended).**
   - Guard TLC invocation in `jobs`, `jobtlc`, and `tracelog` behind an env var or build tag (e.g. `CHRONICLER_TLC=1`) that `scripts/gate.sh` enables in its dedicated `==> trace validation` step (serial, outside concurrent `go test` runs, matching `port-plan.md` §4.4).
   - Write `jobtlc` scratch files to `os.MkdirTemp("", ...)` / `t.TempDir()` instead of `<repo>/tmp/judge/` so Go's test cache works cleanly.
2. **Speed up `sqlite` `TestRapid` in default `go test ./...` while keeping full coverage in `gate.sh` (recommended).**
   - Run `storesuite.Rapid` with a fast default check count (or `:memory:` SQLite for the 100-run differential loop while `TestContract` proves on-disk WAL/lock/reopen), and run the full 100-check on-disk pass in `scripts/gate.sh` (outside `-race`, or in a dedicated step).
3. **Re-baseline the 100 % line estimate in [port-plan.md](port-plan.md) §4.1** to separate real production code (`17,048` today, projected ~22k–26k at 100 %) from `internal/testkit/*` (`14,017` today, mostly front-loaded by D1/D2).
4. **Re-run Checkpoint 1 after fixes 1–2** to verify the 3-copy `all` median is back <= 25 s and `shared-type` max <= 40 s before unlocking Wave 2 (`05` S2 + `06` S3).
