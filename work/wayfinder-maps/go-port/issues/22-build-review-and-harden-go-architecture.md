# Build: review and harden Go architecture, interfaces, and /screen consistency

Type: build
Status: open
Blocked by: 21, 27

## Question

After the architecture audit and the target design are approved, can we land the clean-ups in one pass: one Job contract without hidden optional interfaces, one wiring function, the `/screen` atomic snapshot, the guardrail fixes, and the remaining package seams — without changing anything the player sees?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from Go `main` at `dfdd654`, the merge of ticket 21 and its review fixes; Go `main` did not move during the audit); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Inputs, read before starting:**
  - [Ticket 27](27-research-audit-go-architecture-and-guardrails.md)'s Answer and the full report [go-architecture-audit.md](../assets/go-architecture-audit.md). The owner approved every recommendation of both tables, with the rulings below.
  - [The target architecture page](../assets/go-target-architecture.html) and the map's "Order to the switch". The owner approved the homes of the 8 drift items listed in section 5 of that page; this ticket owns drifts 1, 4, 5, 6 and 8 (drifts 2 and 3 are ticket 25 and 23; drift 7 is ticket 24).
- **Owner rulings (2026-12-21) that shape this ticket [K]:**
  - **G6 (ST1005, 47 suppressions):** first try **one error type that carries the text shown to the player** (for example `type PlayerTextError string` with `Error() string`); that keeps `ST1005` on and removes the 47 `//nolint:staticcheck` comments. Turn `ST1005` off only if that type does not fit everywhere.
  - **A13:** keep `internal/scenarios` as one package. Ticket 21's timings decide whether a split is ever worth a ticket.
  - **A10 (`jobbridge` name):** keep the three-package `jobspec` / `jobs` / `jobbridge` split. The coordinator recommends keeping the name `jobbridge` (it implements the Job ports on top of the application ports); the owner left the rename open, so keep it unless the owner asks during the ticket.
  - No hardening ticket syncs shared files. The last sync is Rust `0ca44729`; ticket 28 owns the catch-up.
- **Context input (read-only in Rust repo; never cite in Go):** `work/wayfinder-maps/retro-issue-bucket/issues/237-fix-story-log-pending-input-race-and-browser-assertion.md` (the server-side `GET /screen` race).

## What already exists

Verified in `/workspace/chronicler-engine-go` at `dfdd654` unless noted (the audit's line numbers are from `9cc7b76`; re-check them first):

1. **The audit's two tables** ([go-architecture-audit.md](../assets/go-architecture-audit.md) sections 4 and 5) and the target design. The healthy "Keep" rules and packages stay as they are: the layer rules, file budget, hygiene rules, spec coverage, render contract, route scope, `.golangci.yml` defaults except G6/G7, `domain/*`, the application services, the adapters, `observe`, `ports.Store` / `ports.GameTx` (A7), flat `adapters/storage/sqlite` (A11), `internal/promptproof` (A12), `jobsuite` hang guard (G10), and the existing 3-form form-field check (G11 moves to ticket 23).
2. **Guardrails to change (G1–G9):** in `internal/guardrails/` — the 11-package `rapid` allowlist (G1), the wrong `adapterProblem` message (G2), the SQLite rule that checks only a direct import and ticket 21's special case for `scenarios` (G3), `routes_guard_test.go`'s 31-entry shadow allowlist (G4), `skips.go`'s unused parameter and slice wording (G5), 47 `//nolint:staticcheck` comments (G6), 4 stale `//nolint:gosec` comments and missing `nolintlint` (G7), `storesuite/separation.go` + `TestSeparation` (G8), and the `JOBSUITE_SELFCHECK` / `STORESUITE_SELFCHECK` stubs and tests (G9).
3. **The Job seam (A1–A4, plus drifts 4 and 5):**
   - `jobspec` has its own string IDs converted by `jobbridge/ids.go` (A1). It also keeps copies of other domain vocabulary: `jobspec.Action`/`ActionKind` (a 4-way switch in `server/action.go`), `FailureLine` with its own failure-line words, and `Dock`; the failure text lives in three packages — `jobspec/ports.go`, `jobs/lines.go` and `domain/failure` (drift 4 and ticket 29 report row D14).
   - `jobs` has 9 optional interfaces (`steps.go`, `requests.go`) and `jobbridge.Bridge` has about 25 `set/take/peek/clear` side-channel methods; production and `jobsuite` take different branches at each point. The `Bridge` also keeps a per-Game World cache that a World edit does not clear (A2 + drift 5).
   - `jobs.New` returns `jobspec.Engine`, forcing 5 type-assertion sites (A3).
   - `games.Service.{Switch,Delete,Reset}` are dead in production and `Engine.CreateGame` is used only by `jobsuite` (A4).
4. **The remaining seams (A5–A6, A8–A9):** 7 hand-written wirings (`bootstrap.wire`, `harness.wire` and 5 scenario rigs) that differ (A5); `gamelifeobs` (52 lines) and `screenobs` (65 lines) could fold into `observe` (A6); `ports.Design` is used only by the test suites (A8); `server.expandUser` does `{{user}}` expansion in the HTTP adapter (A9).
5. **The `/screen` race (ticket step 3):** `server/server.go` calls `StampScreen()`, reads `Games.Active`, then loops over the parts, each reading `s.Engine` on its own, so one response can pair a pending entry with an idle or failed status.
6. **`catalogue.Worlds.Create` (drift 8, inferred from the audit at `9cc7b76`):** it checks the key, then calls `SaveWorld`, an upsert, in a second transaction, so two concurrent creates of one key turn the second into an update instead of a duplicate-name refusal.
7. **Pass 1 items from the original ticket:** `jobs.Engine.Close()` / `var bg = context.Background()` lifecycle, confirmed real leaks or `nil`-vs-empty slice mismatches between `memstore` and `sqlite`, and the false positives to leave alone (the 4 unreachable `panic()` invariants in `presets`, `settings`, `revision` and `markdown`).

## Plan

Order the work so every change lands with its proof; run cheap checks after each step and the full gate at the end.

1. **Guardrails and linter (G1–G9).**
   - G1: rule becomes "`rapid` may be imported by any `_test.go` file and by `internal/testkit/**`, never by another non-test file"; update the fixture rows.
   - G2: correct the adapter refusal message to say what the code allows.
   - G3: replace ticket 21's special case with a transitive check: compute from `Imports(files)` which packages' test closures reach `internal/adapters/storage/sqlite`, and fail outside the allowlist `adapters/storage/sqlite`, `testkit/storesuite`, `bootstrap`, `cmd/chronicler`. Update the fixture rows.
   - G4: exempt the single `/{file...}` root fallback by rule; keep the allowlist for real shadow pairs (today `POST /history/delete` vs `/history/{id}`).
   - G5: drop the unused parameter and the slice-era wording; keep `Skip`/`Skips` and the stale-skip checks.
   - G6: add the one player-text error type, use it for every player-visible error text, remove the 47 `//nolint:staticcheck` comments, and keep `ST1005` on. If it cannot fit, stop and bring the owner the evidence before turning `ST1005` off.
   - G7: enable `nolintlint` (`allow-unused: false`, `require-explanation: true`), turn the 4 stale `//nolint:gosec` into plain comments.
   - G8: delete `storesuite/separation.go` and `TestSeparation`; optionally add a 10-line "no `db:`/`sql:` struct tags in domain/application" rule.
   - G9: delete both `*SELFCHECK` stubs and their tests.
2. **The Job seam (A1–A4 and drifts 4 and 5).** This is the heart of the ticket and needs the strong-implementer care.
   - **A1 + drift 4:** make `jobspec` alias the domain IDs (`type GameID = ident.GameID`, same for Message, Draft), and make it use `domain`'s Action/ActionKind, FailureLine and Dock instead of copies. Drop the ID round trips in `games`, `views`, `server`; trace fields stay strings (`id.String()`). Delete `jobbridge/ids.go` except any real translation that remains. **D14 (ticket 29):** make `jobspec/ports.go` and `jobs/lines.go` use one source of player-facing failure text from `domain/failure` (delete the duplicate constants) and add a guardrail test that no player-facing failure sentence is duplicated across packages.
   - **A2 + drift 5:** make the production path the only path. Delete the 9 optional interfaces in `jobs` and the side-channel maps in `jobbridge.Bridge`; carry the data from a model call to its store write through the contract (at most 3 contract changes) or as explicit arguments; name the per-Game World cache in the same change and clear it on a World edit (or remove the cache). Ensure `jobsuite` doubles and the D1 traces follow the same branches as production. Keep one retry owner: the engine owns the one retry (R39).
   - **A3:** `func New(jobspec.Deps) *Engine` (exported concrete type); `jobsuite` adapts it; `games.New(store, clock, guard)` takes the guard; remove the 5 type-assertion sites (`bootstrap`, `harness`, 3 test rigs, `jobs_gamelife_test.go`).
   - **A4:** delete `games.Service.{Switch,Delete,Reset}` and their test; route `jobsuite`'s create through `HoldGameCreate` + the double's own create; then delete `Engine.CreateGame` and `Store.Create` from `jobspec`.
   - **Drift 1 (production path trace validation):** give the one wiring function an observer option; the server scenarios (`internal/scenarios`) run with the trace recorder on, so the production Job path (`server → jobs → jobbridge → store`) writes trace logs that `scripts/tlc_check.sh` validates in the gate. Keep the existing 3 hand-built rigs or move them to the same wiring; prove at least one scenario log comes from the real HTTP server path.
3. **The other seams (A5–A6, A8–A9).**
   - **A5:** one `Wire(store ports.Store, deps WireDeps) *App` in a package that imports no storage adapter (for example `internal/wiring`, or `bootstrap/wire` with `bootstrap` reduced to "open SQLite, call Wire"); `harness` and the 5 rigs call it with `memstore`; it must not import `adapters/storage/sqlite` (G3 enforces it). The observer option for drift 1 lives here.
   - **A6:** move `gamelifeobs` and `screenobs` into `observe` (`observe/gamelife.go`, `observe/screen.go`); model step names stay unchanged so the trace validation files and logs remain valid.
   - **A8:** move `ports.Design` to `memstore.Design`.
   - **A9:** move `{{user}}` expansion from `server.expandUser` into the application (for example the Action-check service or `games`); stop swallowing the error; drop `Store` from `server.Deps` if nothing else needs it.
4. **`/screen` atomic snapshot (step 3 + drift 6).**
   - Take one atomic snapshot of engine live state per `GET /screen` request, consistent with `StampScreen()` and the store read, and pass it into every part renderer. Add a deterministic regression test proving a pending row can never pair with an idle/failed status under one `X-Revision`.
   - **Drift 6:** add the rule to `models/screen/ScreenSync.tla` that one response carries one consistent state, and make the model check and trace validation pass with it. Write the proposed spec scenario text in this ticket's Answer for the coordinator to hand to ticket 28 (hardening tickets do not edit Rust-owned `docs/specs/`).
5. **Pass 1 hardening and drift 8.**
   - Audit every goroutine in `jobs.Engine` and every use of `var bg = context.Background()`; ensure `Close()` terminates without hanging or touching a closed store, and add a focused test for any gap.
   - Fix `catalogue.Worlds.Create` so two concurrent creates of one key cannot overwrite each other (one transaction or an insert that relies on the key constraint); add a test (for example a `synctest` or store-level concurrency test) that fails before the fix.
   - Fix any confirmed real bug, leak, or `memstore`/`sqlite` `nil`-slice mismatch found in the read-only pass; list what was declined and why.
6. **Verify everything with the full gate.**
   - Run `./scripts/gate.sh` (race tests, rapid suites, TLA+ traces now including the production path, all 219 Playwright tests) and `./scripts/public_check.sh` (0 findings). Keep DOM parity 16/16 and `843 / 843` scenarios.
   - Do a final diff review before merging to Go `main` and pushing.

## Not in scope

- Do not touch the 4 unreachable `panic()` invariants in `presets`, `settings`, `revision`, `markdown`.
- Do not change the player-visible behaviour, prompt bytes, or any of the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not sync shared files or edit `docs/specs/` (ticket 28).
- Do not rewrite `tests/browser/*.spec.ts` selectors, extend the form-field check, or write `docs/testing.md` (ticket 23); do not rewrite Go docs (ticket 24); do not generate diagrams or the TLA verification script (ticket 25); do not edit `AGENTS.md` / `CODING_STANDARDS.md` (ticket 26); do not rename `jobbridge` unless the owner asks.
- Do not add logging (ticket 30).

## Failure modes

- **Breaking the model traces:** changing `jobspec` interfaces or observer steps can alter step order (`models/d1/JobBusy.tla`). Run `CHRONICLER_TLC=1` trace validation early and verify every model trace passes with 0 errors after each step.
- **Lock-order inversion on `/screen` snapshot:** take the engine snapshot under the engine lock, release it before storage reads, and keep lock ordering acyclic (`go test -race`, `TestScreenSyncRapid`, `TestGameLifeRapid`).
- **Breaking DOM parity:** refactoring `renderPart` / `views` must keep 16/16 DOM parity and the 843 scenarios.
- **Scope creep:** stick to the approved table items and the listed drifts; no style churn or speculative rewrites.
- **One big-bang merge:** land steps in order with tests; if the branch grows too large, split into reviewed commits so a failure can be traced to one step.

## Done when

1. The Answer records what changed for every approved audit item (G1–G9, A1–A6, A8, A9) and the five drifts, what was declined and why, plus the proposed `/screen` spec scenario text for ticket 28. Ticket 29 rows D12, D13 and D14 are covered by A1 and step 5.
2. Zero optional-capability type assertions remain in `jobs`, `server/games.go`, `httpkit`, and the wiring; `jobspec` aliases the domain IDs and uses the domain types; the side channel and the per-Game World cache are gone; one wiring function exists and never imports a storage adapter.
3. The server scenarios write trace logs on the production Job path, and the gate validates them with TLC.
4. `GET /screen` renders all parts from one consistent snapshot with a regression test, and `ScreenSync.tla` states and checks that rule.
5. `jobs.Engine.Close()`, the concurrent World create, and any confirmed Pass 1 defect are fixed and tested.
6. `./scripts/gate.sh` passes green end-to-end (`843 / 843` scenarios, `16 / 16` DOM parity, all 3 TLA+ models + traces, all rapid suites, 219/219 Playwright), `./scripts/public_check.sh` reports 0 findings, changes are merged to Go `main` and pushed, and the Answer records the commit SHA and gate result.
