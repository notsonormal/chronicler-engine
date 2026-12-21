# Go architecture and guardrails audit (ticket 27)

- **Audited commit [K]:** Go `main` = `9cc7b76b57a2fb88e8fbadba63238c20d1b32937` (`9cc7b76`, "Merge S12: Autoplay, Model 1 Autoplay traces, and 100% spec coverage"). Go `main` did not move during the audit. All `path@9cc7b76` citations below are at this commit.
- **Ticket 21 [K]:** not merged into Go `main` when this report was written. Its branch `gate-speed-and-slots` (worktree `worktrees/chronicler-engine-go/gate-speed`, head `a7e3d45`, commits `55ff1e5`, `a7e3d45`) adds three guardrails. The section "Ticket 21's new guardrails" gives each a quick verdict.
- **Method:** raw code and `go list` first. I read `docs/design.md` only after both decision tables were drafted (Plan step 4). Tags: **[K]** known (read in code or measured, path cited), **[I]** inferred (reasoned from code, not run).
- **Status of every verdict:** a recommendation. Every decision is open for the owner.
- **Zero files changed** in `/workspace/chronicler-engine-go`; I ran only `go list`, `grep`, `wc`, `git log/show/diff`.

## 1. Summary

The layer rules, the SQLite link boundary, the two contract suites and the spec-coverage check pay for themselves. The real scar tissue is in the **Job seam**, not in the package count:

1. `jobspec` keeps its own string IDs and its own copies of domain types. So `jobbridge/ids.go` and 33 call sites outside `jobbridge` (in `games`, `views`, `server` and `harness`) convert IDs back and forth [K].
2. `jobspec` hides the data that flows from a model call to the store write. So `jobbridge.Bridge` keeps a side channel of per-Job maps (pending calls, readings, cut floors, write meta, staged memory, pinned cuts). `jobs` reaches it through 9 optional interfaces [K]. **The production engine and the `jobsuite`/D1-trace engine take different code paths at those 9 points** [K], so trace validation does not cover those production branches.
3. Seven places wire the server and the engine by hand. Each wiring differs a little, which is why the `SettingsGuard`/`SetGameLifeObserver`/`SetAutoplayPause` assertions keep reappearing [K].
4. The Game life has duplicate owners: `games.Service.{Switch,Delete,Reset}` is dead in production [K], and `engine.CreateGame` is used only by `jobsuite` [K].

The guardrails are mostly sound. A few allowlists cause busywork: `rapid` has 11 entries and has been edited in 7 commits, and the route-shadow allowlist has 31 entries, 30 of them the same root fallback. Two bakeoff checks are leftovers (the S8 separation check and the self-check stubs). One linter rule (`ST1005`) needs 47 `nolint` comments.

## 2. Measured package table [K]

Measured at `9cc7b76` with `go list ./...` (47 packages). Commands:

- Prod and test lines: `wc -l` of the non-test and `_test.go` files in each package folder.
- Fan-in (prod): the number of packages whose `.Imports` name the package.
- "Imported by tests of N pkgs": the number of packages whose `.TestImports`/`.XTestImports` name it.
- In-module imports: the count of the package's own `.Imports` inside the module.
- Exported symbols: an approximate count from `grep` of the exported top-level declarations, methods and interface methods.
- SQLite: whether `go list -deps -test <pkg>` contains `modernc.org/sqlite`.

Totals: 50,758 prod lines (with testkit) and 50,745 test lines. Exactly **5 test binaries link SQLite**: `cmd/chronicler`, `adapters/storage/sqlite`, `bootstrap`, `scenarios` and `testkit/storesuite`. Ticket 21 removes `scenarios` from that list. The largest test binary is `scenarios`, with 28,554 test lines.

| Package | Prod files | Prod lines | Test lines | Fan-in (prod) | Imported by tests of N pkgs | In-module imports | Exported symbols | Test binary links SQLite |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| `assets` | 1 | 11 | 0 | 1 | 1 | 0 | 1 | n/a (no test files) |
| `cmd/chronicler` | 1 | 114 | 124 | 0 | 0 | 1 | 0 | yes |
| `internal/adapters/datafiles` | 2 | 499 | 106 | 1 | 6 | 5 | 1 | no |
| `internal/adapters/http/httpkit` | 1 | 170 | 147 | 1 | 2 | 1 | 16 | no |
| `internal/adapters/http/markdown` | 1 | 396 | 233 | 1 | 2 | 0 | 8 | no |
| `internal/adapters/http/render` | 2 | 557 | 639 | 3 | 3 | 4 | 40 | no |
| `internal/adapters/http/server` | 17 | 2917 | 1020 | 2 | 2 | 18 | 8 | no |
| `internal/adapters/llm` | 2 | 474 | 849 | 2 | 2 | 3 | 11 | no |
| `internal/adapters/llm/mock` | 1 | 217 | 149 | 2 | 9 | 1 | 9 | no |
| `internal/adapters/storage/sqlite` | 21 | 5245 | 618 | 1 | 2 | 7 | 76 | yes |
| `internal/adapters/textcheck/harper` | 3 | 956 | 738 | 1 | 1 | 2 | 9 | no |
| `internal/application/calls` | 5 | 497 | 406 | 7 | 2 | 6 | 25 | no |
| `internal/application/catalogue` | 6 | 1470 | 1483 | 4 | 4 | 4 | 73 | no |
| `internal/application/gamelifeobs` | 1 | 52 | 0 | 2 | 2 | 0 | 23 | n/a (no test files) |
| `internal/application/games` | 3 | 524 | 371 | 3 | 7 | 9 | 23 | no |
| `internal/application/jobbridge` | 4 | 3385 | 4066 | 4 | 6 | 14 | 78 | no |
| `internal/application/jobs` | 8 | 2425 | 1626 | 2 | 5 | 6 | 40 | no |
| `internal/application/jobspec` | 4 | 927 | 0 | 8 | 8 | 4 | 240 | n/a (no test files) |
| `internal/application/memory` | 2 | 564 | 182 | 1 | 1 | 8 | 7 | no |
| `internal/application/observe` | 1 | 21 | 0 | 8 | 6 | 0 | 4 | n/a (no test files) |
| `internal/application/options` | 1 | 109 | 162 | 1 | 1 | 2 | 4 | no |
| `internal/application/ports` | 6 | 820 | 0 | 23 | 22 | 6 | 95 | n/a (no test files) |
| `internal/application/presets` | 1 | 310 | 697 | 3 | 2 | 4 | 14 | no |
| `internal/application/prompt` | 7 | 1586 | 1003 | 4 | 3 | 6 | 34 | no |
| `internal/application/quantifier` | 3 | 311 | 187 | 1 | 1 | 10 | 9 | no |
| `internal/application/revision` | 1 | 208 | 45 | 5 | 5 | 2 | 17 | no |
| `internal/application/screenobs` | 1 | 65 | 0 | 1 | 1 | 0 | 31 | n/a (no test files) |
| `internal/application/settings` | 2 | 437 | 624 | 4 | 1 | 5 | 26 | no |
| `internal/application/textcheck` | 1 | 124 | 171 | 3 | 1 | 5 | 4 | no |
| `internal/application/views` | 14 | 3998 | 811 | 4 | 5 | 13 | 174 | no |
| `internal/bootstrap` | 3 | 661 | 759 | 1 | 3 | 23 | 17 | yes |
| `internal/domain/action` | 1 | 59 | 36 | 3 | 3 | 0 | 9 | no |
| `internal/domain/failure` | 2 | 241 | 88 | 15 | 8 | 0 | 45 | no |
| `internal/domain/ident` | 1 | 41 | 0 | 27 | 20 | 0 | 18 | n/a (no test files) |
| `internal/domain/preset` | 1 | 383 | 148 | 17 | 11 | 2 | 32 | no |
| `internal/domain/rules` | 3 | 652 | 923 | 5 | 2 | 4 | 18 | no |
| `internal/domain/settings` | 2 | 542 | 166 | 19 | 15 | 4 | 66 | no |
| `internal/domain/story` | 13 | 1783 | 763 | 16 | 18 | 5 | 152 | no |
| `internal/domain/world` | 6 | 929 | 419 | 19 | 22 | 1 | 94 | no |
| `internal/guardrails` | 8 | 1256 | 606 | 0 | 1 | 1 | 30 | no |
| `internal/promptproof` | 0 | 0 | 1250 | 0 | 0 | 0 | 0 | no |
| `internal/scenarios` | 0 | 0 | 28554 | 0 | 0 | 0 | 0 | yes |
| `internal/testkit/harness` | 7 | 1294 | 0 | 0 | 2 | 23 | 101 | n/a (no test files) |
| `internal/testkit/jobsuite` | 28 | 5723 | 99 | 0 | 1 | 3 | 257 | no |
| `internal/testkit/memstore` | 12 | 3756 | 153 | 2 | 12 | 7 | 131 | no |
| `internal/testkit/storesuite` | 16 | 3697 | 104 | 0 | 2 | 8 | 4 | yes |
| `internal/testkit/tlc` | 4 | 352 | 220 | 1 | 3 | 1 | 17 | no |

What the numbers say [K unless tagged]:

- **The widest exported surface is `jobspec`** (about 240 symbols, 48 types, 0 test lines), ahead of `views` (174) and `domain/story` (152). A "contract" package that big is a second domain model, not a seam (see A1, A2).
- **`jobbridge`** has 3,385 prod and 4,066 test lines. `docs/design.md` planned 900/0. It is the real Job application layer: it assembles prompts, records calls, plans memory and keeps per-Job state.
- **Tiny packages:** `observe` (21 lines), `gamelifeobs` (52), `screenobs` (65) and `assets` (11). `assets` must exist because `go:embed` cannot reach a parent folder.
- **High fan-in leaf types are cheap to edit:** `domain/ident` (27 prod importers) has no imports and only type declarations, which is the "one-second edit" rule of the design.

## 3. Three end-to-end traces [K, read at `9cc7b76`]

Each hop is marked **work** (it hides complexity) or **pass** (it only converts or forwards).

### 3.1 `POST /action` → Narration, Quantifier, memory commit

1. `server/routes.go:123` `gameRoute("POST","/action",…)` → `httpkit.GameBound` (stale-Game guard, `X-Revision`) — **work**.
2. `server/action.go:79` `action` → `action.Parse` (domain) → `sendAction` (`:118`) converts `action.Action` into `jobspec.Action` with a 4-way switch — **pass**, a type translation between two enums for the same thing.
3. `server/action.go:20` `expandUser` reads `s.Store.Game` and `s.Store.Persona` and replaces `{{user}}` — application logic in the HTTP adapter.
4. `server/action.go:60` `gameRefOf` turns an `ident.GameID` into a `jobspec.GameID(game.String())` — **pass**.
5. `jobs/requests.go:207` `Send` → `begin` / `prepare` / `acceptJob` → `spawn(runJob)` — **work** (the busy-state machine, R1–R43).
6. `jobs/steps.go:230` `stepWrite`. It asserts `e.store.(writeMetaCleaner)` (`:232`), reads `RecordWorld`, runs `memoryBefore` (`:150`, which asserts `e.memory.(jobCutPlanner)` at `:161`) and calls `e.model.Narrator`.
7. `jobbridge/model.go:288` `modelAdapter.Narrator`:
   - `ParseGameID(call.Game)` converts the string back to an int — **pass**.
   - It reads the Game, Settings, World, Persona, Story and Preset from `ports.Store`.
   - It plans the prompt with `prompt`, calls through `calls.Recorder` → `llm.WithWorkarounds` → `llm.Client`/`mock` — **work**.
   - It stores `setWorld`, write meta and pending call rows in `Bridge` maps keyed by `(game, jobID)` — the **side channel**.
8. `jobs/engine.go:284` `update` → `jobbridge/store.go:663` `storeAdapter.Update` (`ParseGameID` again) → `ports.Store.Update` → `txAdapter.SaveText` (`store.go:927`). The text arrives through `jobspec`. The guide direction, staged memory and cut floor arrive through `takeWriteMeta(GameID(t.gid))` and `takeStagedMemory(...)`, i.e. through the side channel, keyed by **Game only** for the write meta.
9. `adapters/storage/sqlite` `GameTx` commit → `Options.OnCommit` = `revision.Ledger.BumpData` — **work**.
10. `stepQuantify` → `modelAdapter.Quantifier` (`model.go:436`) → the `quantifier` package parses the answer → `domain/rules` applies it → `SaveQuantifierResult` (the reading is stashed in `Bridge` between the call and the write). `stepOptions` follows. `stepWriteAhead` (`steps.go:518`) asserts `jobCutPlanner` and `jobMemoryCleaner`, then runs `memory.Writer` through `selfRetryingMemoryWriter` (`steps.go:96`).

Indirection that hides nothing:

- The ID round trip `ident` → string → `ident` happens at least 3 times per Job.
- The `action.Action` → `jobspec.Action` switch.
- `jobspec.Dock`/`FailureLine` ↔ `story.Dock`/`failure` copies (`jobbridge/ids.go:175`).

The model-to-store data flow is hidden in mutable maps that the engine must remember to clean. It does so through type assertions.

### 3.2 `GET /screen` → view read → render

1. `server/routes.go:200` `globalFunc("GET","/screen",…)` → `server/server.go:200` `screen`. It parses `parts`, `games_page`, `rewrite_message`, `llm_game` and `worlds_selection`.
2. `Ledger.StampScreen()`, then `s.Games.Active` (`games/games.go:75`, a store read), then `Ledger.ScreenSnapshot` — **work** (stamp before data, R41).
3. For each part: `renderPart` → a closure from `partRenderers()` (`server.go:336`) → `views.Reader.X(ctx, game)` → `ports.Store` reads, and `jobspec.Engine` reads (`Status`, `Pending`, `Dock`, `Failure`) after `jobbridge.GameID(id)` conversions (8 in `views/views.go`) → `render.Renderer.X(view)` (`html/template`) — **work**, with one pure read model per part.
4. One `<template data-part>` per part, plus `X-Revision` and `X-Game`.

Indirection that hides nothing: only the ID conversion. The structural issue is that each part reads the engine on its own, which is ticket 22 step 3 (the snapshot race). Trace 3.2 confirms ticket 22's diagnosis [K].

### 3.3 `POST /worlds` (editor write)

1. `server/routes.go:166` `globalFunc("POST","/worlds",…)` → `server/worlds.go:54` `createWorld` → `parseForm` → `parseWorldMetaForm` — **work** (form → `world.WorldMeta`).
2. `catalogue/worlds.go:78` `Worlds.Create`: an empty-key check, `store.World` to refuse a duplicate, then `store.SaveWorld` with `ErrKeyReserved` re-wrapped into a sentence — **work**.
3. `sqlite/world.go:211` `SaveWorld`: tombstone check, exists → UPDATE or INSERT with shipped sections seeded — **work** → `OnCommit` → ledger bump.

Healthy: 3 hops, each does real work, with no translation layer. Side note for ticket 22 Pass 1 [I, low risk]: `Create` checks then upserts in two transactions, so two concurrent creates of one key can turn the second into an update instead of a duplicate-name error. A single user makes this unlikely.

## 4. Owner decision table 1: guardrail rules

**Healthy Keep, one line each** (I checked each against the three questions and found no distortion):

- `imports.go` layer direction (`domain ← application ← adapters ← bootstrap ← cmd`), `cmd` → `bootstrap` only, the `assets` isolation, "only test files import `testkit`", "domain tests need no testkit", `testFixtureAdapters` (`datafiles`, `llm/mock`), the `harness` allowlist, "guardrails must not import adapters", and "`testkit/tlc` must not import guardrails or `adapters/http`". The last one keeps the 6+ test binaries that import `tlc` light [I].
- `ioPackages` ban in `domain`/`application` [K: no workaround found; I/O sits in `adapters/datafiles`, `harper`, `llm`, `sqlite`; the environment comes in as `calls.Env`].
- `thirdParty` rows for `goldmark` and `modernc.org/sqlite` (direct import). See G3 for the transitive gap.
- `budget.go` `MaxFileLines = 2000`. The largest file is `jobbridge/store.go`, 1,341 lines [K], so the cap is never close and causes no splits.
- `hygiene.go`:
  - no wall-clock timers outside `synctest.Test` [K: the 3 `time.Sleep`/`time.After` uses in tests all sit inside bubbles: `calls/calls_test.go:181`, `scenarios/games_panel_test.go:246`, `scenarios/actions_delay_test.go:38`];
  - `t.Parallel()` first;
  - no `os.Getenv` in `domain`/`application`;
  - no `time.Now` in prod `domain`;
  - no dot imports of `time`/`os`/`synctest`.
- `speccov.go` (tag form, one test ↔ one tag, browser/server split, untagged `Test*` in `scenarios`, the `Scenario N` reference rule). It is the only thing that proves 843/843.
- `render/contract_test.go` (`data-part` set = assets = `docs/specs/screen.md`).
- `routes_guard_test.go`: the scope and `Words` check per route, and the "mux only in `server.New`, wrapped by `GameBound`" AST check.
- `shared.go`: out of scope, ticket 19 deletes it.
- `.golangci.yml`: `govet`, `errcheck`, `errorlint`, `exhaustive`, `gochecksumtype`, `unused`, `ineffassign`, `nilerr` (5 justified suppressions), `forcetypeassert`, `bodyclose`, `contextcheck` (6 justified suppressions), `unparam`, `revive` (2 rules), `gocritic`, `rowserrcheck`, `sqlclosecheck`, `durationcheck` and `misspell` are healthy defaults with no noise found. `staticcheck` is kept but see G6.

**Contested items:**

| # | What it is | Why it exists | What breaks if changed | Target shape after change | Blast radius | Recommended verdict |
|---|---|---|---|---|---|---|
| G1 | `thirdParty["pgregory.net/rapid"]`: a hand list of the 11 packages allowed to import `rapid` (`guardrails/imports.go@9cc7b76`, line 34) | Keep a test library out of production code | [K] The list equals the set of current users exactly; `git log -S` shows 7 commits that only grew it (`a7f7e4b`, `d110ea5`, `be3d790`, `2669836`, `0568750`, …). Each new property test needs a guardrail edit: busywork that protects nothing, because the real rule is "not in prod" | Rule: `rapid` may be imported by any `_test.go` file and by `internal/testkit/**`; never by another non-test file | `guardrails/imports.go`, `rules_test.go` (fixture rows). No production change | **Relax** (ticket 22) |
| G2 | `adapterProblem` fallthrough message "an adapter imports domain, application and its own sub-packages" (`imports.go@9cc7b76`, line 175) | Explain a refusal | [K] The code allows sibling imports only inside `adapters/http/*`, so the message is wrong for `storage/sqlite` and every other adapter, and for `layerOther`/`cmd`/`assets` targets | Message names what is allowed: "an adapter imports domain and application; inside adapters/http the http packages import each other" | One string, plus its test | **Fix** (ticket 22) |
| G3 | SQLite link boundary is checked only as a *direct* import (`thirdParty["modernc.org/sqlite"]`). Ticket 21 adds a special case "scenarios must not import bootstrap/sqlite/storesuite" | Build speed: every SQLite-linking test binary costs a relink (design §1) | [K] The direct rule did not stop `scenarios/worlds_test.go@9cc7b76` from linking SQLite through `bootstrap`. Ticket 21's fix is a one-package special case, so the next transitive leak (e.g. `harness` → `bootstrap`) would pass | A guardrail that computes, from the in-module import graph that `guardrails` already parses (`Imports(files)`), which packages' test closures reach `internal/adapters/storage/sqlite`, and fails outside an allowlist: `adapters/storage/sqlite`, `testkit/storesuite`, `bootstrap`, `cmd/chronicler` | `guardrails` only (+ fixtures). Replaces ticket 21's `specialImportProblem` row | **Relax / Fix**: generalize (ticket 22, after 21 merges) |
| G4 | `routes_guard_test.go` shadow allowlist: 31 entries, 30 of them `GET <route>` vs `/{file...}` with the same `rootFallbackReason` (`server/routes_guard_test.go@9cc7b76`, lines 186–220) | Catch a fixed route that a parameter route hides by accident | [K] Go 1.22 `ServeMux` gives the more specific pattern precedence and panics on true conflicts at registration. So the root catch-all overlap is always intended, and every new GET route needs a ritual allowlist line (8 commits touched the file). The duplicate-route check is also redundant: `ServeMux` panics on a duplicate at `server.New`, which every server test calls [I] | Exempt the single root fallback pattern `/{file...}` by rule. Keep the allowlist for real pairs (today one: `POST /history/delete` vs `/history/{id}`). Optional: drop the duplicate-route check | `routes_guard_test.go` only | **Relax** (ticket 22) |
| G5 | `skips.go`: `var Skips = []Skip{}`, `AllSkips(_ []string)` with an unused parameter, and slice-era reason wording ("later slice", "outside the slice") in the doc comment (`guardrails/skips.go@9cc7b76`) | Let a spec scenario exist before its test | [K] The list is empty at 843/843. The mechanism is still useful when the shared specs gain a scenario. The parameter and the wording are stale | Keep `Skip`/`Skips` and the stale-skip checks. Drop the unused parameter and the slice wording | `skips.go`, `repo_test.go` | **Relax / Fix** (cheap, ticket 22 or 26) |
| G6 | `staticcheck` `ST1005` (error strings must not be capitalised or end with punctuation) | Go convention for wrapped errors | [K] 47 `//nolint:staticcheck` comments, all "user-facing sentence" or "engine wording", in `domain/world` (26), `domain/preset` (8), `server/triggers.go` (5) and others. The engine shows error text to the player verbatim, so the rule fights the product | `.golangci.yml`: `staticcheck: checks: ["all", "-ST1005"]` (or the v2 equivalent); delete the 47 suppressions | Config + 47 comment deletions; no behaviour change | **Relax** (ticket 22) |
| G7 | Missing `nolintlint` | — | [K] 4 `//nolint:gosec` comments (`render/render.go:99,109,225`, `harper/lsp.go:96`) suppress a linter that is not enabled. Stale suppressions go unseen | Enable `nolintlint` (with `allow-unused: false`, `require-explanation: true`); turn the 4 into plain comments | Config + 4 comments | **Fix (add)** (ticket 22) |
| G8 | `storesuite.CheckSeparation` (S8), run by `sqlite/sqlite_test.go:36`: (1) `ports`/`domain` import no `database/sql`/`modernc` and carry no `db:`/`sql:` tags; (2) "the design defines at least one unexported struct and imports no third party but `modernc`" (`testkit/storesuite/separation.go@9cc7b76`, 175 lines) | Stage-1 bakeoff judging of storage *designs* | [K] Part (1) repeats `ioPackages` (`database` is banned in `domain`/`application`) and the `thirdParty` row for `modernc`. Part (2) judges the shape of a competing design; there is one design now. [I] Only the struct-tag check is new, and no code has tags | Delete `separation.go` and `TestSeparation`. Optional: a 10-line "no `db:`/`sql:` tags in domain/application" rule in `guardrails/hygiene.go` | `storesuite` (−175 lines), one test in `sqlite` | **Delete** (ticket 22) |
| G9 | Refusing-stub self-checks: `JOBSUITE_SELFCHECK` (`jobsuite/refusestub.go` 76 lines, `selfcheck_test.go` 23) and `STORESUITE_SELFCHECK` (`storesuite/selfcheck_test.go` 45) | Bakeoff: prove that a suite fails a design that refuses everything | [K] No script, doc or gate sets either variable (`grep -r SELFCHECK scripts docs AGENTS.md` finds nothing). Plain `go test` always skips these tests. Dead by-hand checks | Delete both stubs and tests. Mutation testing (`gremlins` is installed) is the general tool for "does the suite catch a broken design" | `jobsuite`, `storesuite` (−144 lines); no prod change | **Delete** (ticket 22) |
| G10 | `jobsuite` hang guard: `inBubble` kills a hung scenario and parks the doubles (`jobsuite/guard.go`, 85 lines). `TestAHungDesignFailsOnlyItsScenario` proves it with `spinner`/`deadlocker` designs (`guard_test.go`, 76 lines) | A design that hangs fails one scenario, not the whole binary | [I] With one engine it still pays: a deadlock or livelock in `jobs` would otherwise end in a whole-binary `-timeout` dump with no scenario name. `synctest` reports bubble deadlocks but not livelock (`spinner`) | No change | — | **Keep** |
| G11 | `contract.go` form-field parity: `#command-form` and the options-dock form vs `server/action.go`, and the New Game form vs `server/games.go` + JS + `render.go` json tags. It reads files and function names that are hard-coded (`createGame`, `settingsFieldsFromForm`) | Catch a renamed form field that no Go test posts | [K] It covers 3 of the ~20 forms. A rename of a handler function fails loudly (parse error), not silently. [I] The other forms are covered by scenario tests that post the field names | No change now. After the switch, either generalise it to every `hx-post` form or move it beside `server` as a test | — | **Keep** (Defer generalisation) |

## 5. Owner decision table 2: packages and architectural seams

**Healthy Keep, one line each:**

- `domain/*` (8): pure, deep for their size, no I/O. `ident` is a type-only leaf with fan-in 27. `action` (59 lines) is the slash-command parser that both the guardrail and the server need.
- `application/{calls, catalogue, memory, options, prompt, quantifier, presets, settings, textcheck, revision, views}`: each owns one job behind a small interface. `views` (3,998 lines) is a deep read-model module, with HTML kept in `render`.
- `adapters/{datafiles, http/httpkit, http/markdown, http/render, http/server, llm, llm/mock, textcheck/harper}`: `httpkit` (170 lines, one prod importer) holds the answer rules with its own tests. Merging it into `server` saves nothing [I].
- `observe` (21 lines): a real leaf, needed so `testkit/tlc` can type the observer without importing the engine.
- `testkit/{harness, memstore, tlc}`, `guardrails`, `assets`, `cmd/chronicler`: support code that keeps SQLite out of most test binaries.

| # | What it is | Why it exists | What breaks if changed | Target shape after change | Blast radius | Recommended verdict |
|---|---|---|---|---|---|---|
| A1 | `jobspec` has its own ID types: `GameID string`, `MessageID string`, `DraftID string` (`jobspec/engine.go@9cc7b76`, lines 9–17), while the rest of the code uses `ident.GameID int64` etc. `jobbridge/ids.go` (232 lines) converts them | Bakeoff: a design-neutral, frozen contract that a model checker can log as strings | [K] 33 conversion calls outside `jobbridge`: `games` 12, `views` 12, `harness` 1, `server` 8 (`action.go:60`, `games.go:90,101,120`, `history.go:32,60,87`, `rewrite.go:48`). Plus `ParseGameID` at the top of every `jobbridge` adapter method. `views` and `games` import `jobbridge` only to convert IDs [K] | `jobspec` aliases the domain IDs (`type GameID = ident.GameID`, the same for Message, Draft; `RoomID` already does this). `ids.go` keeps only the real domain↔jobspec translations or loses them too (see A2). Trace fields stay strings: emit `id.String()` | `jobspec`, `jobs`, `jobbridge`, `games`, `views`, `server`, `harness`, `jobsuite` (its store double hands out `"g1"`/`"m3"`; it would hand out ints and log them as strings). No SQLite link change | **Simplify before switch** (ticket 22) |
| A2 | The 9 optional interfaces in `jobs` (`steps.go:80–91,222–228`; `requests.go:176–190`) and the per-Job side channel in `jobbridge.Bridge` (`store.go:77`: pending calls, readings, cut floors, write meta, staged memory, pinned cuts, memory plans; ~25 `set/take/peek/clear` methods) | `jobspec` was frozen narrow (it is "content-free", `jobspec/ports.go:213` comment), so the data that must flow from a model call to its store write could not go through it | [K] **The production engine and the `jobsuite`/D1-trace engine take different branches at each of the 9 points.** Examples: the memory write retries inside `jobbridge` in production (`steps.go:96`) but twice in the engine under `jobsuite` (`steps.go:103`); the cut is `CutForJob` in production and `StoryMemory.Cut` under `jobsuite` (`steps.go:161`); `storyHasText` answers `true` under `jobsuite` (`requests.go:200`). Only `jobbridge`, `sqlite/rewrite.go` and `memstore/tx.go` implement these methods; no `jobsuite` double does [K]. [K] `txAdapter.SaveText` finds its write meta by **Game alone** (`store.go:928`), so it relies on the engine lock to stay correct | Make the production path the only path, with ≤3 contract changes instead of 9 promotions: (a) `StoryMemory.Cut/WriteAhead` take the `Call` (so `CutForJob` is the method); (b) one owner of the memory-write retry (the engine, as R39 says) and `MemoryWriter` drops its private retry; (c) one `JobEnded(game, jobID)` hook on `jobspec.Store` (or a per-Job handle returned at accept) replaces `ClearWriteMeta`/`ClearCutFloor`/`CleanupJob`. `StoryHasText`, `CheckStartState`, `ShowDraft`, `WarmWorld` become plain `jobspec` methods that the doubles implement. Data that today rides in the side channel (guide direction, staged memory) goes in the `Call`/`Tx` arguments | `jobspec`, `jobs`, `jobbridge`, `jobsuite` doubles, `memstore/tx.go`, `sqlite/rewrite.go`. D1 traces: step names are unchanged; `jobsuite` now exercises the production branches, so a trace that fails afterwards is a real finding | **Simplify before switch** (ticket 22, replaces its 1:1 promotion plan; see §8) |
| A3 | `jobs.New` returns the interface `jobspec.Engine` (`jobs/engine.go:56`), so wiring code must type-assert to reach `HoldGameCreate/HoldGameSettings` (`games.SettingsGuard`), `SetGameLifeObserver` and `SetAutoplayPause` | `jobspec.Constructor` signature from the bakeoff | [K] 5 assertion sites (`bootstrap.go:178,183`, `harness.go:261,264`, `dashboard_rig_test.go:352`, `invariants_game_life_rapid_test.go:249,253`, `jobs_gamelife_test.go:59,110`) | `func New(jobspec.Deps) *Engine` (exported concrete type). `jobsuite` keeps its constructor through `func(d jobspec.Deps) jobspec.Engine { return jobs.New(d) }`. `games.New(store, clock, guard)` takes the guard as a required argument | `jobs`, `bootstrap`, `harness`, 3 test rigs, `games` | **Simplify before switch** (ticket 22; this alone removes its step-2 wiring assertions) |
| A4 | The Game life has duplicate owners: `games.Service.{Switch, Delete, Reset}` (`games/games.go:166,185,214`) and `engine.CreateGame` + `jobspec.Store.Create` + `jobbridge.storeAdapter.Create` (`jobs/games.go:110`, `jobbridge/store.go:753`) | Slices grew the service and the engine apart | [K] Production never calls `games.Service.{Switch,Delete,Reset}`: the server calls `Engine.SwitchGame/RemoveGame/ResetReturningID`; only `games/life_test.go` calls them. They also emit `gamelifeobs` steps that duplicate the engine's. [K] Production never calls `engine.CreateGame`: games are created by `games.Service.Create` under `HoldGameCreate`. Only `jobsuite/flow_games.go:107` calls it, and its `storeAdapter.Create` picks `worlds[0]`, a path no player takes | Delete the three dead `games.Service` methods and their test. Route `jobsuite`'s create through the production seam (`HoldGameCreate` + the double's own create), then delete `Engine.CreateGame` and `Store.Create` from `jobspec` | `games`, `jobs`, `jobspec`, `jobbridge`, `jobsuite/flow_games.go`. game_life traces come from `scenarios` (production path) and are unchanged [I] | **Delete / Merge before switch** (ticket 22) |
| A5 | 7 hand-written wirings of engine + services + `server.New(server.Deps{…})`: `bootstrap.wire` (`bootstrap.go:150`), `harness.wire` (`harness.go:244`) and 5 rigs in `scenarios` (`dashboard_rig_test.go`, `invariants_game_life_rapid_test.go`, `invariants_screen_rapid_test.go`, `invariants_screen_tlc_test.go` ×2) | `harness` and `scenarios` cannot import `bootstrap` without linking SQLite | [K] The wirings drift: `bootstrap` sets `SetGameLifeObserver` but not `SetAutoplayPause`; `harness` does the reverse; the 3 invariant rigs use `jobbridge.NoopMemory{}` instead of story memory | One `Wire(store ports.Store, deps WireDeps) *App` in a new package that imports no storage adapter (e.g. `internal/wiring`), or in `bootstrap/wire` with `bootstrap` reduced to "open SQLite, call Wire". `harness` and the rigs call it with `memstore` and options (observer, pause, memory) | `bootstrap`, `harness`, 5 rigs. SQLite: the new package must not import `adapters/storage/sqlite` (G3's check enforces it) | **Simplify before switch** (ticket 22; do it with A3, which touches the same lines) |
| A6 | `gamelifeobs` (52 lines) and `screenobs` (65 lines): the action and field names of the game_life and screen TLA+ models | One vocabulary per model, shared by the emitter and the trace test | [K] No import cycle needs them: `observe` imports nothing, and every importer of these two already imports `observe` (`games`, `jobs`, `revision`, 3 `scenarios` tests) | Move both files into `observe` (`observe/gamelife.go`, `observe/screen.go`). The D1 names stay in `jobspec/observer.go` | ~10 import lines. TLC: names unchanged | **Merge before switch** (optional, cheap, ticket 22) |
| A7 | `ports.Store` (49 methods) and `ports.GameTx` (24 own methods), one central interface | One storage contract that `memstore` and `sqlite` both satisfy, proved by `storesuite` | [K] Consumer-side interfaces would not shrink either implementation, and `storesuite` needs the whole surface anyway. [I] `harness.Faults` wraps the store by method name, which is simpler with one interface | No change | — | **Keep** (agrees with ticket 22 "known false positives") |
| A8 | `ports.Design` (`ports/store.go:49`): `OpenSQLite`/`OpenMemory`/`Migrations` constructors in a production package | Bakeoff: the suite judged several storage designs | [K] Used only by `storesuite`, `memstore/assert.go` and `sqlite_test.go` | Move the type to `memstore` (which `storesuite` already imports) as `memstore.Design` | `ports`, `memstore`, `storesuite`, `sqlite_test.go`. SQLite links unchanged | **Simplify before switch** (cheap, ticket 22) |
| A9 | `server.expandUser` (`server/action.go:20`) reads `Store.Game` and `Store.Persona` to replace `{{user}}`; `server.Deps.Store` exists for this alone in prod code [K] | Quick fix in a slice | [K] Application logic (template variables) in the HTTP adapter, with errors swallowed (falls back to the raw text) | Move the expansion into the application (e.g. a method on the Action-check service or on `games`); drop `Store` from `server.Deps` if nothing else needs it | `server`, one application package | **Simplify before switch** (small, ticket 22) |
| A10 | `jobspec` / `jobs` / `jobbridge` as three packages | Contract / engine / application glue | [I] The split itself is sound once A1–A4 land: `jobspec` is the seam `jobsuite` and the D1 traces need (`Engine`, `Store`, `Model`, `Clock`, `StoryMemory`, `Observer`), `jobs` is the busy-state machine, `jobbridge` is prompt + calls + memory glue. Folding them would give `jobsuite` no fake seam | No package merge. Rename `jobbridge` → e.g. `jobapp` later if the owner wants a name for what it does (Defer) | — | **Keep** (the seam); fix its contents via A1–A4 |
| A11 | `adapters/storage/sqlite` flat (21 files, 5,245 lines) | One adapter, organised by file | [K] Files are cohesive (`catalog`, `play`, `ledger`, …); sub-packages would need exported internals | No change | — | **Keep** |
| A12 | `internal/promptproof` (test-only package, 1,250 lines) | Byte-equality proof of the Rust prompts | [K] It imports `adapters/llm`, which an `application` test may not import (`testFixtureAdapters`), so it cannot live beside `prompt` or `jobbridge`. In `scenarios` it would add to the biggest test binary | No change | — | **Keep** |
| A13 | `internal/scenarios` as one 28,554-line test package | One home for tagged server scenarios | [I] It recompiles on any change under it and is the longest link. Ticket 21 already keeps SQLite out of it. Splitting it by spec file would multiply harness setup | No change before switch; measure after ticket 21 | — | **Defer after switch** |

## 6. Outside check (Plan step 4) for every Simplify, Relax, Fix and Delete

Check 1: would the change pull `modernc.org/sqlite` into another test binary or slow incremental `go test`? Check 2: would it break `jobsuite`, `storesuite` or trace validation for `models/{d1,screen,game_life}`, and what is the minimal seam those need?

| # | 1. SQLite link / build speed | 2. TLA+ and contract-suite seam |
|---|---|---|
| G1 rapid rule | None: a guardrail rule only [K] | None |
| G2 message | None | None |
| G3 transitive SQLite rule | Strengthens the boundary. Cost: one graph walk over imports that `guardrails` already parses, <10 ms [I] | None |
| G4 shadow allowlist | None | None |
| G5 skips | None | None |
| G6 ST1005 off | None (lint only) | None |
| G7 nolintlint | None (lint only) | None |
| G8 delete S8 check | `sqlite` test binary loses one test; links unchanged [K] | `storesuite.Run` and `storesuite.Rapid` (the real contract) are untouched [K] |
| G9 delete self-checks | None; they never run in the gate [K] | `jobsuite.Run`/`Random` and `storesuite.Run` untouched. Mutation testing remains the check on the suites' strength |
| A1 domain IDs in `jobspec` | `jobspec` gains an import of `domain/ident`, which it already has for `RoomID` [K]. No new SQLite link | `jobsuite` doubles mint int IDs. The D1 recorder types `game` as a string (`jobsuite/recorder.go:125`), so emitters use `id.String()`. game_life traces already log numeric strings via `jobbridge.GameID` [K], so their logs keep the same shape. Minimal seam kept: `jobspec.Engine`/`Store`/`Model`/`Clock`/`StoryMemory` |
| A2 explicit Job data flow | None | Highest risk item. `jobsuite` doubles gain the new methods/arguments (no-op or recorded), and now run the production branches. Step names and observer emission order in `jobs` must not move: run `CHRONICLER_TLC=1` D1 trace validation first and last. Minimal seam: the same five ports, with `Call` carrying the Job id to memory planning and one `JobEnded` hook |
| A3 concrete `jobs.New` | None | `jobsuite.NewWorld(t, ctor)` keeps taking a `jobspec.Constructor` through a one-line adapter [I] |
| A4 delete Game-life duplicates | None | game_life traces are produced by `scenarios` through the HTTP → engine path, not by `games.Service.{Switch,Delete,Reset}` [K: only `life_test.go` calls them]. `jobsuite`'s `create` flow needs a create seam: `HoldGameCreate(fn)` plus the double's store create is enough [I] |
| A5 one wiring function | Must not import `adapters/storage/sqlite` or `bootstrap`; otherwise `harness` (and so `server` and `scenarios` tests) would link SQLite. G3 enforces it [I] | Rigs pass their observer, pause and memory options in; trace rigs keep `NoopMemory` if the owner wants them memory-free |
| A6 merge observer vocabularies | None: `observe` is a leaf | Action names unchanged, so TLC configs and `testkit/tlc` are unaffected [I] |
| A8 move `ports.Design` | None: `memstore` has no SQLite import, and `storesuite` already imports it [K] | `storesuite.Run(t, design)` keeps its argument; only the type's package changes |
| A9 move `expandUser` | None | None |

## 7. Ticket 21's new guardrails (branch `gate-speed-and-slots` @ `a7e3d45`, not on `main`)

| Rule | What it does | Quick verdict |
|---|---|---|
| `guardrails/gated.go` `FindGated` + `scripts/gated_tests.go` + `TestEveryGatedTestRunsInTheGate` | Finds from the source the tests that `CHRONICLER_TLC=1` / `CHRONICLER_FULL_RAPID=1` turn on, following helper calls, so `gate.sh` runs exactly them with no hand list | **Keep.** It removes a hand-maintained list, the same kind of busywork as G1. It does not follow method calls (documented), which `CheckGateMarkers` partly covers |
| `CheckGateMarkers` | Fails a gate variable named outside a function body (where `FindGated` cannot see it), except in the two exported constants | **Keep.** Closes the hole `FindGated` leaves |
| `specialImportProblem`: `scenarios` must not import `bootstrap`, `adapters/storage/sqlite`, `testkit/storesuite` | Keeps SQLite out of the largest test binary | **Keep the intent, replace the rule with G3's transitive check** once merged. A one-package special case does not stop the next transitive leak |
| `TestTheGateTakesTheGateSlotAndTheEditLoopDoesNot` | `strings.Contains` checks that `gate.sh` takes the gate slot and `changed.sh`, `run.py`, `browser_slot.py` do not | **Keep** (cheap). It is brittle (a comment that names `gate_slot` would trip it) but protects a real deadlock rule |

## 8. What this means for ticket 22

Items to add to ticket 22's Plan if the owner approves them: G1–G9 (G3 after ticket 21 merges), A1–A6, A8 and A9.

Findings that contradict or change ticket 22's current plan:

1. **Step 2, "promote the 9 `jobs` interfaces onto `jobspec`" (partly disagree).** A 1:1 promotion makes them compile-checked but writes `jobbridge`'s private bookkeeping (`ClearWriteMeta`, `ClearCutFloor`, `CleanupJob`) into the engine contract. It also keeps two retry owners and two cut planners unless the doubles copy the production behaviour. The defect is that `jobsuite` and the D1 traces run different branches from production [K]. A2 fixes the cause: ≤3 contract changes and one Job-end hook, after which the doubles run the production branches. Ticket 22's own verification (D1 traces green) still applies.
2. **Step 2, the wiring assertions.** Exposing `SettingsGuard`/`SetGameLifeObserver` "on the engine interface" is not needed. A3 (`jobs.New` returns `*jobs.Engine`) plus A5 (one wiring function) remove all 5 sites without widening `jobspec.Engine`.
3. **Not in scope, "do not collapse `jobspec`/`jobbridge`" (agree).** I recommend no package merge (A10). A1 and A2 change the contents of the seam, not the package count, and need the owner's approval under that clause.
4. **Not in scope, `ports.Store`/`GameTx` "work cleanly" (agree)**, with A8 as a small cleanup of a test type in `ports`.
5. **Step 3 (`/screen` snapshot) (agree).** Trace 3.2 confirms each part reads the engine on its own [K]. A1 makes the snapshot struct simpler, because `views` would stop converting IDs.
6. **New, not in ticket 22:** the dead `games.Service.{Switch,Delete,Reset}` and the test-only `engine.CreateGame` (A4). Ticket 22's Pass 1 "dead code" sweep would find them, but they are cheaper to delete before A2 touches `jobspec.Store`.
7. **Ticket 22 count check [K].** Its "14 escape hatches" means 9 interface types in `jobs` (11 assertion sites), plus `resetIDEngine`, `postStamper` and the wiring assertions. That is consistent with the code.

## 9. Where `docs/design.md`'s rationale still holds or is obsolete

Read after the tables were drafted.

**Still holds [K unless tagged]:**

- §1/§4, "one edit costs about one second": few SQLite-linking binaries, a type-only `ident`, memory first, no sleeps, `t.Parallel()`. Every rule I kept serves it.
- §2 layers: the code follows them, and the guardrail enforces them.
- §7.2–7.6: one engine lock, nothing cached that the store holds, stamp before data, the commit hook bumps the revision. The code matches.
- §9.1 unified store plus `storesuite` parity: the reason A7 is Keep.
- §14.3 scenarios on `memstore`: ticket 21 restores it after `worlds_test.go` broke it.

**Obsolete or wrong now:**

- §7.1 "`jobspec` is the fixed interface", and the bakeoff framing ("a design is a package with `func New(Deps) Engine`"): there is one design. The contract can now change with the engine (A1–A3).
- §7.7 "The engine asks through a port": true in name, but the memory and write-meta data flow runs through the `jobbridge` side channel and optional interfaces, not the port (A2).
- §3 size table: `jobbridge` "900 / 0, covered via harness" is now 3,385 / 4,066. `jobspec` "250" is now 927. `application/games` "active Game, create Game, resolve boot Game" now also holds dead Switch/Delete/Reset (A4).
- §6.1 import rules text: the `rapid` table (G1) and the adapter message (G2) changed since.
- §9.1 "Separation (S8)" as a separate AST check: the import rules already cover it (G8).
- §15 "a guardrail test fails when `git ls-files` names `.env`": no such test exists at `9cc7b76` [K: grep for `.env` in `internal/` finds none]. `.gitignore` is the only protection. Ticket 24 should either drop the sentence or ticket 22 should add the 10-line test.
- §8 "parts not in the slice answer an empty template", §14.11 skip-list entries and "later slice" reasons: all 16 parts are built and the skip list is empty.

## 10. Verdict counts and limits

| Table | Keep | Relax / Fix | Simplify before switch | Delete / Merge before switch | Defer after switch |
|---|---:|---:|---:|---:|---:|
| Guardrail rules (contested rows G1–G11) | 2 (G10, G11) | 7 (G1–G7) | — | 2 (G8, G9) | — |
| Packages / seams (contested rows A1–A13) | 4 (A7, A10, A11, A12) | — | 6 (A1, A2, A3, A5, A8, A9) | 2 (A4, A6) | 1 (A13) |
| Ticket 21's new rules | 3 | 1 (replace by G3) | — | — | — |

Plus the one-line Keep overviews: all other import, hygiene, budget, spec-coverage, route and render rules, all 19 linters (G6 turns off one `staticcheck` check), 8 `domain` packages, 11 `application` packages, 8 adapters, `observe` and the test support packages.

**Limits of this audit:**

- I could not run `golang.org/x/tools/cmd/deadcode`: the module proxy is off and the cache lacks its dependencies. The dead-code findings (A4) come from `grep` of every call site, not from a reachability tool [K for the sites found; I for "no others"].
- Exported-symbol counts are a `grep` approximation.
- Nothing was executed beyond `go list`. Verdicts about TLC and `jobsuite` behaviour after a change are [I].
