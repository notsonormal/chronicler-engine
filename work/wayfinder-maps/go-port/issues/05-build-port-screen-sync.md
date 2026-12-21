# Build: screen sync and the server side of the shell (S2)

Type: build
Status: resolved
Blocked by: 04

## Question

Does the Go version do what slice S2 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S2. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** Model 2 (screen sync) and the server scenarios of `screen`, `changes` and `dashboard`.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S2 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `a11c359` on 2026-12-20.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729` (Rust `main` only added `work/` commits).
- **Model 2 (screen sync) & trace validation:** Built `models/screen/{ScreenSync.tla,ScreenSync.cfg,Trace.tla,Trace.cfg,spec.md,README.md}` with 1 valid log (`models/screen/logs/screen-sync.ndjson`) and 4 refused counterexample logs (`models/screen/refused/*.ndjson`). TLC verified `ScreenSync.cfg` (945,354 states generated, 84,880 distinct states, 0 errors). Unified `GET /changes`, `GET /screen`, and `POST` `X-Revision` onto `revision.Ledger`; added non-blocking `screenobs` hooks and `CHRONICLER_TLC=1` live trace validation (`internal/testkit/screentlc`, including 100-run `rapid` `TestScreenSyncRapid`) wired into `scripts/gate.sh`.
- **Scenarios covered and skipped (134 server + 10 browser = 144 / 843 tagged):**
  - `docs/specs/dashboard.md`: **28 / 28** covered (17 newly covered: 1, 3, 4, 6, 7, 8, 11–15, 17, 18, 22, 23, 25, 28; 0 skipped).
  - `docs/specs/screen.md`: **20 / 29** covered (16 newly covered: 1–7, 11, 14, 15, 17, 20, 21, 23, 27, 28; 9 legitimately deferred to later-slice routes: 13 Worlds tab, 16/18 settings/delete/edit/worlds/connections/presets/reset, 19/22/26 last-Message routes, 24 History edit, 25 Connection test, 29 tab dialog openers).
  - `docs/specs/changes.md`: **6 / 8** covered (2 legitimately deferred: 5 settings/presets/worlds/connections saves, 6 Autoplay).
- **Go lines and binaries vs guess:** Real production + guardrails `18,409` (+1,361 vs `17,048` at `1113144`; excluding +437 lines of new route/contract guardrails, +924 prod lines vs +380 guess, including `views/debug.go`, `revision`, `screenobs`, `domain/action`, `failure.ClassifyLine`, and `routes.go`). `internal/testkit/*`: `14,111` (+94). Tests: `11,367` (+3,326). Test binaries: **42** (+2); SQLite-linked test binaries: **4** (unchanged).
- **Full gate (`./scripts/gate.sh`):** **79 s** (drift 0 s, public_check 2 s, gofmt/vet 1 s, golangci-lint 4 s, `go test -race` 22 s, SQLite rapid 2 s, Model 1 + Model 2 + Toy trace validation 33 s, 10/10 Playwright browser tests 15 s).
- **Group (i) tickets read and dispositions (notes added on each Rust ticket):**
  - `fable-audit 02` (Group A): Checked item 1 (D7 a per-part error isolation) against `docs/specs/screen.md` Scenarios 10 & 15 (which still require HTTP 500 with no `<template>`); Go follows the spec and recorded the tension in `docs/fit-notes.md`. Items 2–5 apply to later/sibling slices (S3 handles edit-clears-Options and Impersonate status label; S4/S10/S13 handle form 400s; S7 handles full-window story-log scroll).
  - `invariant-audit 15`: Closed for Go via typed `server.Routes()` (`ScopeGameBound` vs `ScopeGlobal`) + `internal/guardrails/routes.go` (`http-02`), `TestSlashCommandPaletteMatchesDomainAction` (`http-03`), and `TestFormFieldNamesMatchHandlers` (`http-04`); `http-06` is moot because Go embeds `assets/`.
  - `nuance-audit 03`: Closed for Go shell routes via explicit `ScopeGameBound`/`ScopeGlobal` table, uniform `httpkit` refusal/405/415 helpers, and `html/template` rendering.
  - `retro 225`: Closed for Go via `CheckRouteShadowing` in `internal/guardrails/routes.go` (same-method fixed-vs-`{param}` conflict check with explicit pair allowlist and reason).
- **New `docs/fit-notes.md` rows for owner awareness:**
  - `screen 4`: Go stamps `X-Revision` on non-`POST` stale `409` responses (`GET /debug/is_busy`) per spec; Rust's test did not check `X-Revision` there.
  - `screen 10, 15`: Go follows `docs/specs/screen.md` (HTTP 500, no `<template>`) rather than the earlier D7 a per-part error note until the spec updates.
