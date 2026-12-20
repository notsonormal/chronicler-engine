# Research: Idiomatic Go Package & Test Architecture vs. Chronicler Engine Go

Researched on 2026-12-20 against primary sources: official Go documentation and issue tracker, 8 local Go reference codebases on disk in `/tmp/research/`, 6 external Go HTTP/DB/AI codebases inspected directly on GitHub, and `/workspace/chronicler-engine-go` at `main` (`a252fda`).

Labels: **[K]** known (measured or read directly in primary source on 2026-12-20), **[I]** inferred.

---

## 1. The Core Go Toolchain Fact Behind Test Structure [K]

- Every Go directory containing `*_test.go` files compiles and links a **separate static `pkg.test` executable** ([pkg.go.dev/cmd/go](https://pkg.go.dev/cmd/go)).
- **`cmd/go` caches compiled package `.a` objects in `GOCACHE`, NOT linked ephemeral test binaries** (Go proposals [golang/go#69290](https://github.com/golang/go/issues/69290) and [golang/go#77349](https://github.com/golang/go/issues/77349)).
- Whenever the test-result cache misses (any edit to a shared dependency, `-run=...`, `-count=1`, or non-cacheable flags), `go test ./...` runs `cmd/link` once per affected test package.
- Consequence verified on Chronicler Go (`a252fda`): compiling all 21,801 lines of production code (`go build ./...`) takes **3.68 s** on an `ident.go` edit and **1.91 s** on `sidebar.html`, while linking 48 separate test binaries takes **8.89 s** (and relinking 23 binaries on `sidebar.html` takes **9.86 s** out of **10.43 s** total).

---

## 2. Empirical Survey of Popular & Modern Go Projects [K]

### A. Eight Go SQLite / Web Server Repos Inspected on Disk (`/tmp/research/`)

| Repo (commit) | Go pkgs (prod / test bins) | Non-test Go lines | `*_test.go` lines | Avg / Med prod lines/pkg | `pkg` vs `pkg_test` files | Where HTTP / E2E tests live | Test DB strategy |
|---|---:|---:|---:|---:|---:|---|---|
| `pocketbase` (`7f2773e`) | 45 / 35 | 59,415 | 69,693 | 1,320 / 401 | 35 / 154 | Co-located in `apis/*_test.go` (38 files) | **Real SQLite** (clones `tests/data` to temp dir in `tests/app.go`) |
| `goatcounter` (`c031008`) | 17 / 12 | 28,180 | 11,040 | 1,658 / 547 | 35 / 22 | Co-located in `handlers/*_test.go` | **Real SQLite** (`:memory:?cache=shared` or `t.TempDir()` in `gctest/gctest.go`) |
| `mailpit` (`1f1ccd0`) | 36 / 32 | 23,741 | 30,170 | 660 / 294 | 137 / 0 | Co-located in `server/*_test.go`; Playwright in `e2e/` | **Real SQLite** temp file (`storage.InitDB()` in `os.MkdirTemp`) |
| `miniflux` (`d6a0075`) | 89 / 63 | 47,042 | 47,291 | 529 / 174 | 127 / 26 | Co-located unit + `*_integration_test.go` in `internal/api`, `internal/ui` | **Real Postgres** (`TEST_DATABASE_URL` in `servertest/server.go`) |
| `navidrome` (`1286150`) | 120 / 94 | 115,780 | 126,983 | 990 / 276 | 409 / 137 | Co-located + 1 E2E pkg per protocol (`server/subsonic/e2e`) | **Real SQLite** (`VACUUM INTO` snapshot + `RestoreFrom` in `persistencetest.go`) |
| `shiori` (`aebb402`) | 24 / 16 | 15,309 | 14,068 | 666 / 356 | 44 / 11 | Co-located in `internal/http/handlers/*_test.go`; `e2e/` | **Real SQLite** temp file (`internal/testutil/shiori.go`) |
| `vikunja` (`69a5f97`) | 100 / 70 | 144,722 | 127,059 | 1,447 / 481 | 539 / 6 | **1** consolidated pkg `pkg/webtests` (139 files) + `frontend/tests/e2e` | **Real SQLite** (`file::memory:?cache=shared` in `pkg/db/test.go`) |
| `slash` (`e5a4508`) | 24 / 8 | 19,501 | 1,674 | 813 / 163 | 14 / 1 | Co-located in `server/route/api/v1/` | **Real SQLite** in `t.TempDir()` (`store/test/store.go`) |
| **`chronicler-engine-go` (`a252fda`)** | **73 / 48** *(39 real prod pkgs)* | **36,013** *(20,266 real prod + 14,212 testkit + 1,535 guardrails)* | **20,377** | **520 / 305** *(real prod)* | **6 / 87** | **13 separate** `internal/scenarios/*` pkgs + `server/*_test.go` + `tests/browser/` | **Hand-written pure-Go `memstore`** (2,942 LOC) + `storesuite` parity suite (3,969 LOC) |

### B. External Infrastructure, HTTP & Modern AI/LLM Go Repos (Inspected 2026-12-20)

- **`benbjohnson/wtf`** ([github.com/benbjohnson/wtf](https://github.com/benbjohnson/wtf), [gobeyond.dev/standard-package-layout](https://gobeyond.dev/standard-package-layout/)): 11 prod packages, 4 test binaries. Root domain types + service interfaces; subpackages by external dependency (`sqlite/`, `http/`, `inmem/`, `mock/`). Tests `sqlite/` directly on real SQLite `:memory:`, mocks handlers with tiny function-field structs.
- **`caddyserver/caddy`** ([github.com/caddyserver/caddy](https://github.com/caddyserver/caddy)): 49 prod packages, 34 test binaries. **All 33 integration test files live in ONE package** (`caddytest/integration`). CI runs `go test -short -race ./...`.
- **`temporalio/temporal`** ([github.com/temporalio/temporal](https://github.com/temporalio/temporal)): **All 153 integration test files live in ONE package** (`tests/`), gated with `-tags integration`.
- **`tailscale/tailscale`** ([github.com/tailscale/tailscale](https://github.com/tailscale/tailscale)): `tstest` intentionally avoids importing `"testing"` so production packages cannot leak test flags; uses `net/memnet` + `testing/synctest` for socket-free networking; consolidates integration tests in `tstest/integration/`; enforces repo invariants in `go test` (`pkgdoc_test.go`, `depaware`); built `gotst` explicitly to avoid unnecessary test-binary links.
- **`charmbracelet/crush`** ([github.com/charmbracelet/crush](https://github.com/charmbracelet/crush)): Modern Go AI coding agent (102 pkgs / 89 test binaries). Flat `internal/<subsystem>` (`agent/`, `session/`, `db/`, `ui/`). Tests against **real pure-Go SQLite (`modernc` + `sqlc`)** in `t.TempDir()` + `t.Parallel()`. Uses **VCR HTTP cassettes** (`charm.land/x/vcr`) in `internal/agent/testdata/` for deterministic LLM replay. CI runs `go test -race -failfast ./...`.
- **`ollama/ollama`** ([github.com/ollama/ollama](https://github.com/ollama/ollama)): Flat domain/protocol packages (`api/`, `server/`, `model/`, `llm/`, `openai/`, `anthropic/`) plus top-level `integration/` and `apicompattest/`.
- **`dagger/dagger`** ([github.com/dagger/dagger](https://github.com/dagger/dagger)): `core/integration/llm_test.go` uses self-derived canned LLM conversations (`cannedRecordingModel`) built on every run so fixtures do not rot across schema changes.
- **`anthropics/anthropic-sdk-go`** ([github.com/anthropics/anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go)): Flat root + `internal/`. Pairs a stateful in-memory HTTP fake inside **`testing/synctest`** with **`pgregory.net/rapid` property-based state-machine tests** to fuzz concurrent tool loops, retries, and timeouts in virtual time.
- **`openai/openai-go`** ([github.com/openai/openai-go](https://github.com/openai/openai-go)): Flat root + `internal/`. Uses `http.RoundTripper` closure fakes and opt-in live tests.
- **Official Go & Practitioner Guidance:**
  - [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout), [google.github.io/styleguide/go/decisions](https://google.github.io/styleguide/go/decisions), [dave.cheney.net/practical-go](https://dave.cheney.net/practical-go/presentations/qcon-china.html): Prefer **fewer, larger packages** under `internal/<subsystem>`; use files inside a package to organize concerns; avoid Java/Rust-style empty intermediate layer folders (`domain/`, `application/`, `adapters/`); define interfaces in the consumer, not upfront for mocking.
  - Mat Ryer ([Grafana Labs, Feb 2024](https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/)): One `NewServer(...) http.Handler` + one `routes.go`; `main()` delegates to `run(...) error` so integration tests invoke it in-process in parallel.
  - Go team ([go.dev/blog/synctest](https://go.dev/blog/synctest), [go.dev/blog/testing-time](https://go.dev/blog/testing-time), [go.dev/wiki/TestComments](https://go.dev/wiki/TestComments)): `testing/synctest` (GA Go 1.25) for deterministic concurrency/time without sleeps or clock plumbing; no assertion DSLs; `t.TempDir()`, `t.Cleanup()`, `testing.Short()` for tiering.
  - Armin Ronacher ([agentic-coding, Jun 2025](https://lucumr.pocoo.org/2025/6/12/agentic-coding/), [minijinja-go-port, Jan 2026](https://lucumr.pocoo.org/2026/1/14/minijinja-go-port/)) & Mitchell Hashimoto ([my-ai-adoption-journey, Feb 2026](https://mitchellh.com/writing/my-ai-adoption-journey)): Go excels for coding agents because `go test` package caching gives fast, zero-ceremony mechanical verification; when porting from Rust to Go, port behavior via a tight oracle/fixture harness rather than translating Rust's crate/module boundaries literally.

---

## 3. Top-to-Bottom Audit of Chronicler Go's Test & Package Architecture [K/I]

### What Chronicler Go got right (aligned with top modern Go & AI repos)
1. **Server HTTP (`ServeHTTP`) vs. Playwright Browser split:** Still completely right in Go. Playwright Chromium speed is bounded by browser/DOM execution, not the backend (30 Playwright tests already take ~26 s vs. 281 `ServeHTTP` scenarios in ~1.7 s). `mailpit`, `vikunja`, and `shiori` keep Playwright in a separate E2E tier for the exact same reason.
2. **`testing/synctest` + `pgregory.net/rapid` + TLA+ trace validation:** Matches `anthropics/anthropic-sdk-go` (`synctest` + `rapid` for concurrent LLM loops), plus formal TLC trace validation for the D1/D2 state machines.
3. **Byte-for-byte `promptproof` golden checks against recorded Rust JSON:** Same family as `crush`'s VCR cassettes and `dagger`'s canned LLM fixtures — the strongest anti-drift oracle for a behavioral port.
4. **In-repo invariant tests (`internal/guardrails`):** Matches `tailscale`'s `pkgdoc_test.go` and `depaware`, and Hashimoto's "engineer the harness" principle.
5. **Fast default `go test ./...` with slow/external checks (TLC, Playwright, 100-run disk SQLite) separated into `scripts/gate.sh`:** Matches `caddy`, `temporal`, `mailpit`, and `miniflux`.

### What is a Rust carryover or Go anti-pattern
1. **13 separate `internal/scenarios/*` packages (growing to ~26 by S15) [K]:** Mirrors Rust's `tests/http/*.rs` integration crates. **0 of 11** surveyed Go repos split HTTP scenarios across a dozen+ packages; `caddy`, `temporal`, `vikunja`, and `pocketbase` all put them in **1** package. Every extra scenario package adds an uncached ~16 MiB `cmd/link` pass (`golang/go#69290`).
2. **Accidental reverse-dependency fan-out through `internal/testkit/harness` and `internal/guardrails` [K]:** `games`, `views`, `ordering`, and `promptproof` tests import `harness` (pulling `server` + `render` + `goldmark` + `net/http`), and `guardrails` imports `server` + `render` directly (even dragging them into `tracelog.test`). Editing `sidebar.html` therefore relinks **23** test binaries (including SQLite-linked `bootstrap.test`).
3. **Heavy 4-layer Hexagonal micro-package fragmentation (`73` packages for `20.3k` real prod lines) [K]:** Driven by copying Rust's `domain / application / adapters` tree plus a strict `MaxProductionLines = 2000` cap. That gives 2.4×–4.3× more packages per production line than `pocketbase`, `goatcounter`, `mailpit`, `vikunja`, or `navidrome`, and fractured test support into **18 `internal/testkit/*` packages (14,212 non-test lines — 70 % of all real production code)** vs. 0–2 small helper packages in every reference repo.
4. **Hand-maintained `memstore` (2,942 LOC) + `storesuite` parity suite (3,969 LOC) = 6,911 lines [K]:** **0 of 9** surveyed Go SQLite apps (`pocketbase`, `goatcounter`, `mailpit`, `navidrome`, `shiori`, `vikunja`, `slash`, `wtf`, `crush`) write a fake in-memory DB; all test against real SQLite (`:memory:?cache=shared`, `t.TempDir()`, or snapshot/restore).
   - **Important nuance for Chronicler Go [I]:** We had two real reasons for `memstore` when D2 was designed: (a) avoiding linking `modernc.org/sqlite` into 13+ scenario binaries (a problem that largely disappears once scenarios live in **1** binary, costing 0.65 s once!), and (b) `testing/synctest` bubbles cannot run `database/sql` background pool goroutines cleanly. Also, `memstore` + `storesuite` are already built for all 15 slices (grew only +195 lines across S2–S6) and execute 281 scenarios in ~1.7 s with zero disk I/O.
5. **White-box vs black-box default (`6` `pkg` vs `87` `pkg_test`) and ad-hoc env-var tiering [K]:** Using `_test` everywhere mirrors Rust `tests/` rather than Go's default of same-package unit tests (`mailpit` 137/0, `vikunja` 539/6, `miniflux` 127/26) with `_test` only for black-box suites or breaking cycles. And Go's standard `-short` / `//go:build` conventions are more recognizable to Go tooling and agents than bespoke env vars (`CHRONICLER_TLC`, `CHRONICLER_FULL_SQLITE_RAPID`).

---

## 4. Concrete Structural Options (From Least to Most Invasive) [I]

### Option A — Idiomatic Test-Tier Cleanup (Keep current production layout, fix Go test architecture)
- **What changes:**
  1. Consolidate all `internal/scenarios/*` into **1** `internal/scenarios` package (`package scenarios_test`, one `*_test.go` per spec file) — matching `caddytest/integration`, `vikunja/pkg/webtests`, `temporal/tests`.
  2. Decouple `games`, `views`, `ordering`, `promptproof`, `guardrails`, and `tracelog` from `harness`/`server`/`render` (and enforce in `imports.go` that `application` tests cannot import HTTP `harness`), and move HTTP `rapid` tests out of `server` into `internal/scenarios`.
  3. Fix `dock_rapid_test.go`'s `waitIdle` tail race.
  4. Standardize test tiers on Go idioms:
     - **Fast tier (`go test ./...`):** unit tests, 1 consolidated `internal/scenarios` binary, `guardrails`, `promptproof`, fast `rapid`/`synctest` checks.
     - **Heavy Go tier (`scripts/gate.sh` / `-tags` or `!testing.Short()`):** `-race`, 100-run on-disk SQLite differential `rapid`, TLC trace validation.
     - **Browser tier (`tests/browser/run.py`):** Playwright against real binary + real SQLite + mock LLM.
  5. Keep `memstore` + `storesuite` (already sunk & flat at +195 lines across 4 slices, keeps `synctest` clean and scenarios sub-2 s) — OR optionally run `internal/scenarios` against real SQLite `:memory:`/`t.TempDir()` once merged into 1 binary (testable as a 1-hour experiment).
- **Cost:** ~1 small slice (~2–3 hours); zero churn to completed slices S1–S6.
- **What it leaves behind:** Production code stays in the 4-layer `domain/application/adapters` tree (39 prod packages) and `internal/testkit/*` stays at 18 packages until/unless consolidated later.

### Option B — Idiomatic Go Test Overhaul + `testkit` Consolidation (Option A + shrink `testkit` & test real SQLite on scenarios)
- Everything in Option A, **plus**:
  1. Collapse the 18 `internal/testkit/*` packages down to **3–4 focused helpers** (e.g., `testkit/memstore`, `testkit/storesuite`, `testkit/jobsuite`, `testkit/harness`) by raising/removing `MaxProductionLines = 2000` on `testkit` (or raising the general package cap from 2,000 to ~4,000–5,000 lines, matching real Go projects like PocketBase/Vikunja/GoatCounter).
  2. Empirically benchmark running the 1 consolidated `internal/scenarios` binary on **real SQLite (`t.TempDir()` / `:memory:`)** vs `memstore`: if real SQLite runs all 281 scenarios in ~2–3 s, we can keep `memstore` tiny (or only for `synctest` `jobs` tests) OR even test both SQLite and `memstore` from the same scenario suite.
- **Cost:** ~1 medium slice (~half a day); lowers total packages from 73 to ~45 and aligns `testkit` with Go norms without rewriting production packages.

### Option C — Full Go-Idiomatic Package Flattening (Option B + collapse `domain/application/adapters` into ~12–18 subsystem packages)
- Collapse the 39 production packages under `internal/{domain,application,adapters}` into Go-idiomatic subsystem packages (`internal/story`, `internal/world`, `internal/jobs`, `internal/prompt`, `internal/sqlite`, `internal/llm`, `internal/web`, `internal/bootstrap`), matching `charmbracelet/crush`, `pocketbase`, and `benbjohnson/wtf`.
- **Cost:** Large refactor (~1–2 full days touching every file and import in the repo + rewriting `imports.go` and `docs/design.md`), zero new user-facing parity, high churn right at the 50%–75% mark of the port.
- **Honest trade-off:** What you would choose if starting from a blank repo (`go.dev/doc/modules/layout`), but expensive to do mid-port when the current 39 production packages already compile in **3.68 s** (`go build ./...`).
