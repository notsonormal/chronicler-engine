# Build: review and harden Go architecture, interfaces, and /screen consistency

Type: build
Status: open
Blocked by: 21, 27

## Question

Are there hidden runtime type-assertion seams, cross-part `/screen` snapshot races, goroutine lifecycle leaks, or unidiomatic Rust-isms across the 47 Go packages that should be cleaned up before launch?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from latest Go `main` after Ticket 21 merges); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket exists:** The Go port reached 100 % parity (`843 / 843` scenarios) across 15 feature slices built incrementally. Features added in later slices (Options, Games, Story Memory, Triggers, Rewrite, Autoplay) introduced **14 runtime type-assertion escape hatches** instead of extending the core interfaces, left a cross-part snapshot race in `GET /screen`, and have not had a single holistic Go-idiom and concurrency audit across all 47 packages.
- **Inputs from Ticket 27:** Read [Ticket 27](27-research-audit-go-architecture-and-guardrails.md)'s Answer and owner rulings before starting. Apply any owner-approved structural or `internal/guardrails/` simplifications from Ticket 27 as part of this ticket (or adjust Step 2 below if Ticket 27 approves simplifying `jobspec`/`jobbridge` rather than extending `jobspec` as-is).
- **Context inputs (read-only in Rust repo; never cite in Go):** `work/wayfinder-maps/retro-issue-bucket/issues/237-fix-story-log-pending-input-race-and-browser-assertion.md` (the server-side `GET /screen` race).

## What already exists

All paths below are verified in `/workspace/chronicler-engine-go` at `9cc7b76` (re-verify line numbers after Ticket 21):

1. **14 runtime type-assertion escape hatches (`foo.(someHiddenInterface)`):**
   - `internal/application/jobs/steps.go`:
     - `selfRetryingMemoryWriter` (line 96)
     - `jobCutPlanner` (lines 161, 519)
     - `writeMetaCleaner` (lines 232, 305)
     - `jobMemoryCleaner` (line 552)
     - `cutFloorCleaner` (line 643)
   - `internal/application/jobs/requests.go`:
     - `startStateChecker` (line 193)
     - `storyTextChecker` (line 200 — silently returns `true, nil` when absent)
     - `draftShower` (line 367 — silently returns `nil` when absent)
     - `worldWarmer` (line 416)
   - `internal/adapters/http/server/games.go`:
     - `resetIDEngine` (line 114 — asserts `ResetReturningID` on `s.Engine` with a racy fallback to `s.Games.Active`)
   - `internal/adapters/http/httpkit/httpkit.go`:
     - `postStamper` (line 81 — asserts `StampPost` on `s.ledger`; only production implementer is `revision.Ledger` and test fake is `&stamp{}` in `internal/adapters/http/httpkit/httpkit_test.go:111`).
   - `games.SettingsGuard` and `SetGameLifeObserver` runtime assertions across 5 call sites:
     - `internal/bootstrap/bootstrap.go:178,183`
     - `internal/testkit/harness/harness.go:261`
     - `internal/scenarios/dashboard_rig_test.go:352`
     - `internal/scenarios/invariants_game_life_rapid_test.go:249,253`
     - `internal/application/jobs/jobs_gamelife_test.go:59,110`
2. **`GET /screen` cross-part consistency race (`internal/adapters/http/server/server.go:223-246`):**
   - `screen()` calls `s.Ledger.StampScreen()` and `s.Games.Active(ctx)`, then loops over each requested part calling `s.renderPart(...)`. Each part queries `s.Engine` (`Status`, `Pending`, `Autoplay`, `Drafts`, `Failure`) and `s.Store` independently. When a Job finishes between rendering `story-log` and `status-display` (or `action-dock`), one `/screen` response can combine a stale pending-input entry with an idle/failed status under a single `X-Revision` header.
3. **Engine shutdown and `bg` context (`internal/application/jobs/engine.go:29,275-282,299`):**
   - `engine.Close()` sets `e.closed = true`, cancels `e.root`, and waits on `e.wg.Wait()`. `var bg = context.Background()` is used for `RecordCall` and potentially other post-cancel cleanup calls — verify whether any spawned goroutine or callback can block after `Close()` or ignore `e.root` cancellation.
4. **Known false positives (DO NOT touch):**
   - Four `panic(...)` calls in `internal/application/presets/service.go:69`, `internal/application/settings/service.go:117`, `internal/application/revision/revision.go:31`, and `internal/adapters/http/markdown/markdown.go:79,91` are unreachable invariants on `crypto/rand.Read` and `bytes.Buffer.Write`. Leave them alone.
   - `ports.Store` (49 methods) and `ports.GameTx` (31 methods) work cleanly across all 47 packages. Do not do a sweeping split across all packages unless a concrete defect demands it.

## Plan

1. **Holistic read-only architecture & Go-idiom review (pass 1 — before editing code):**
   - Run a thorough read-only review across `/workspace/chronicler-engine-go` (using a `strong-reviewer` subagent if available, or a dedicated read-only audit pass) focused on:
     - Concurrency & lock discipline (`jobs`, `revision`, `games`, `harper`, `sqlite`, `memstore`, `server`).
     - Error wrapping & silent error swallowing (`_ = ...`, missing `errors.Is`, swallowed `context.Canceled`).
     - Resource/goroutine leaks (`Close()`, HTTP response bodies, SQLite rows/tx, `harper-ls` process teardown).
     - `nil`-vs-empty slice consistency between `memstore` and `sqlite` (especially anything serialized to JSON or compared with `reflect.DeepEqual` in `storesuite`).
     - Any Rust-to-Go translation awkwardness (over-nested wrappers, redundant adapters, dead code, unnecessary mutexes).
   - Triage findings strictly: fix real bugs, race hazards, leaks, and clarity-blocking awkwardness; skip pure style churn and speculative rewrites.
2. **Promote all 14 hidden runtime type-assertion seams to explicit compile-checked interfaces:**
   - Extend the real interfaces in `internal/application/jobspec` (and `jobbridge`, `internal/testkit/jobsuite`, and test fakes as needed) so `internal/application/jobs/{steps,requests}.go` call methods directly with zero optional `.(...)` checks.
   - Promote `ResetReturningID` onto `jobspec.Engine` (removing `resetIDEngine` and its racy fallback in `server/games.go`).
   - Replace `postStamper` in `httpkit/httpkit.go` by having `StampPosts` require `PostStamper` (`StampPost(dialog bool) string`) directly (keeping `Stamper` minimal for `GameBoundObserved`, or adding `StampPost` to `Stamper`) and updating `&stamp{}` in `httpkit_test.go`.
   - Expose `games.SettingsGuard` and `SetGameLifeObserver` cleanly on the engine interface (or concrete wiring contract) and remove all 5 runtime type-assertion sites (`bootstrap.go`, `harness.go`, `dashboard_rig_test.go`, `invariants_game_life_rapid_test.go`, `jobs_gamelife_test.go`).
   - Verify with a repo-wide grep that no hidden optional-capability type assertions remain in `internal/application/` or `internal/adapters/http/`.
3. **Fix `GET /screen` cross-part atomic snapshot (`internal/adapters/http/server/server.go` + `internal/application/views`):**
   - Capture one atomic snapshot of engine live state (`Status`, `Pending`, `Autoplay`, `Draft`, `Failure`, active revision/incarnation as needed) per `GET /screen` request — taken consistently with `StampScreen()` / store read — and pass that snapshot into every part rendered during that `GET /screen` call so `story-log`, `status-display`, `action-dock`, `rewrite-panel`, and `autoplay` never disagree within one response.
   - Add a deterministic concurrency/scenario regression test (and check Model 2 `models/screen/ScreenSync.tla` traces still pass 100 %) proving `GET /screen` cannot return a pending-input entry in `story-log` paired with an idle/failed `status-display`.
4. **Harden `jobs.Engine.Close()`, `memstore`/`sqlite` slice parity, and any confirmed Pass 1 findings:**
   - Audit every goroutine spawned by `jobs.Engine` and every use of `var bg = context.Background()` in `internal/application/jobs/`; ensure `Close()` terminates cleanly without hanging or mutating closed stores, and add a focused test if a gap is found.
   - Fix any confirmed real bugs, leaks, or `memstore`/`sqlite` `nil`-slice mismatches found in Pass 1.
5. **Verify everything with the full gate:**
   - Run `./scripts/gate.sh` (full gate including `-race`, `golangci-lint`, all `CHRONICLER_FULL_RAPID=1` suites, all 3 TLA+ models + live trace validation, and all 219 Playwright browser tests).
   - Do a final diff review before merging to Go `main` and pushing.

## Not in scope

- Do not make sweeping package/interface restructures (such as splitting `ports.Store` / `ports.GameTx` across all 47 packages or collapsing `jobspec`/`jobbridge`) unless explicitly approved by the owner in [Ticket 27](27-research-audit-go-architecture-and-guardrails.md)'s Answer.
- Do not touch the 4 unreachable `panic()` invariants in `presets`, `settings`, `revision`, and `markdown`.
- Do not change any player-visible behavior, prompt bytes, or any of the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not rewrite `tests/browser/*.spec.ts` selectors (that is Ticket 23) or generate Mermaid diagrams (that is Ticket 25) or edit `CODING_STANDARDS.md`/`AGENTS.md` (that is Ticket 26).

## Failure modes

- **Breaking `jobsuite` / D1 TLA+ trace observers:** Changing `jobspec` interfaces can accidentally alter step ordering or observer emission (`models/d1/JobBusy.tla`). Run `CHRONICLER_TLC=1` trace validation early and verify every model trace passes with 0 errors.
- **Lock-order inversion on `/screen` snapshot:** Holding `jobs.Engine` lock while opening a SQLite read transaction (or vice versa) could deadlock with a Job calling `e.store.Update`. Take the engine snapshot under the engine lock, release it, and keep lock ordering strictly acyclic (`go test -race` + `TestScreenSyncRapid` + `TestGameLifeRapid`).
- **Breaking `TestScreenPartDOMParityAgainstRust`:** Refactoring `renderPart` / `views` must preserve exact 16/16 DOM parity and 843/843 scenario coverage.
- **Scope creep into style churn:** The holistic review must stick to real concurrency, correctness, lifecycle, and Go-idiom defects — not renaming clean packages or splitting working interfaces.

## Done when

1. A written summary of the holistic Pass 1 review findings (what was fixed and what was intentionally declined) is recorded in this ticket's Answer.
2. All 14 listed runtime type-assertion escape hatches are gone, replaced by compile-checked interfaces (`grep` confirms zero optional-capability assertions left in `jobs/`, `server/games.go`, `httpkit/`, and `bootstrap/`).
3. `GET /screen` renders all parts from one consistent engine-state snapshot, backed by a regression test that fails without the fix.
4. `jobs.Engine.Close()` and any confirmed Pass 1 defects (leaks, error handling, `memstore`/`sqlite` slice parity) are verified and tested.
5. `./scripts/gate.sh` passes green end-to-end (`843 / 843` scenarios, `16 / 16` DOM parity, all 3 TLA+ models + traces, all rapid suites, 219/219 Playwright green, `./scripts/public_check.sh` 0 findings).
6. Changes are merged to Go `main` and pushed, and this ticket's Answer records the commit SHA, summary of Pass 1 findings, and gate result.
