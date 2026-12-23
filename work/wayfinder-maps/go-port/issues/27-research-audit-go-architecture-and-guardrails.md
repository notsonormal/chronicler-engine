# Research: audit Go architecture and guardrails from first principles

Type: research
Status: resolved
Blocked by: 15

## Question

Now that all 15 slices of Chronicler Engine are built in Go, which parts of the 47-package architecture and automated guardrails genuinely serve long-term clarity, correctness, and build speed—and which parts are irrational, redundant, or leftover scars from early slices and the Stage-1 bakeoff that should be simplified or deleted?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (audit against latest Go `main`; verified baseline below is `9cc7b76`, note Ticket 21 may add a gated-test discovery guardrail and block `scenarios` -> `bootstrap`/`sqlite` once merged); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`.
- **Read-only audit:** This ticket edits **zero Go files**. Its job is an adversarial, evidence-backed review and a concise **Keep / Simplify / Delete** decision table for the owner before Ticket 22 polishes seams or Ticket 24 refreshes `docs/design.md`.
- **Anti-bias rule (the reason this ticket exists):** Assume **nothing** in the current package layout or `internal/guardrails/` is sacred. The Go architecture evolved incrementally across 15 slices and a Stage-1 design bakeoff—previously producing arbitrary rules like the 2,000-line per-package cap (already removed). Never defend a package boundary or guardrail rule because "it already exists" or "docs/design.md says so." Judge every rule and boundary from first principles against what Chronicler Engine actually is today (a single-binary, local-first Go HTTP/HTMX server with SQLite + `memstore`, 3 TLA+ models, and 843 spec scenarios).
- **Vocabulary to reuse [K]:** Read `/workspace/chronicler-engine/.agents/skills/codebase-design/SKILL.md` for the repo's deep-module vocabulary (deep modules, shallow wrappers, pass-throughs, seam placement), and `/workspace/chronicler-engine-go/CONTEXT.md` for domain terms.

## What already exists

All paths, package counts, and line counts below are verified in `/workspace/chronicler-engine-go` at `9cc7b76` (re-check against latest Go `main` when starting):

1. **Automated guardrails and linters (audit every single rule):**
   - `internal/guardrails/imports.go` (layer direction `domain <- application <- adapters <- bootstrap <- cmd`; `ioPackages` ban in `domain`/`application`; `thirdParty` allowlist including a hardcoded 11-package allowlist for `pgregory.net/rapid`; `adapterProblem` whose error message says *"an adapter imports domain, application and its own sub-packages"* while its code only allows cross-subpackage imports inside `adapters/http/*` and forbids subpackages in every other adapter including `adapters/storage/sqlite`; `specialImportProblem` allowlists for `harness`, `guardrails`, and `tlc`; `cmd` imports only `bootstrap`).
   - `internal/guardrails/budget.go` (`MaxFileLines = 2000` per `.go` file; no per-package cap).
   - `internal/guardrails/hygiene.go` (no wall-clock `time.{Sleep,After,AfterFunc,NewTimer,NewTicker,Tick}` outside `synctest.Test` in tests and `testkit`; `t.Parallel()` must be statement 1 of every top-level test unless calling `synctest.Test`; no `os.{Getenv,LookupEnv,Environ}` in `domain`/`application`; no `time.Now` in `domain` prod files; no dot-imports of `time`/`os`/`testing/synctest`).
   - `internal/guardrails/speccov.go` and `skips.go` (843/843 spec scenario tags, browser-vs-server surface split, ban on untagged `Test*` in `internal/scenarios` except `invariants_*_test.go`, `Scenario N` reference check).
   - `internal/guardrails/contract.go` (slash-command palette vs `action.Parse`, form-field parity across HTML/JS/Go handlers).
   - `internal/guardrails/shared.go` (temporary `shared.lock` check — owned by Ticket 19's switch commit; do not recommend deleting early).
   - `.golangci.yml` (19 enabled linters).
   - Out-of-package guard tests: `internal/adapters/http/server/routes_guard_test.go` (duplicate routes, shadowing, `ScopeGameBound` words) and `internal/adapters/http/render/contract_test.go` (`data-part` parity with `docs/specs/screen.md`).
2. **47 Go packages (`go list ./...` at `9cc7b76`):**
   - Root/wiring (3): `assets`, `cmd/chronicler`, `internal/bootstrap`.
   - `internal/domain/*` (8): `action`, `failure`, `ident`, `preset`, `rules`, `settings`, `story`, `world`.
   - `internal/application/*` (19): `calls`, `catalogue`, `gamelifeobs` (52L), `games`, `jobbridge` (3,385 prod L), `jobs` (2,425 prod L), `jobspec` (927L), `memory`, `observe` (21L), `options`, `ports`, `presets`, `prompt`, `quantifier`, `revision`, `screenobs` (65L), `settings`, `textcheck`, `views`.
   - `internal/adapters/*` (9): `datafiles`, `http/httpkit`, `http/markdown`, `http/render`, `http/server`, `llm`, `llm/mock`, `storage/sqlite`, `textcheck/harper`.
   - Test/support (8): `internal/guardrails`, `internal/promptproof`, `internal/scenarios`, `internal/testkit/{harness,jobsuite,memstore,storesuite,tlc}`.
3. **Known structural hotspots to scrutinize without pre-judging the answer:**
   - **`jobspec` / `jobs` / `jobbridge` 3-package split (and bakeoff harness leftovers):** Originated from Stage 1's 3-way Job-engine bakeoff against a frozen `jobspec` contract (also visible in `internal/testkit/jobsuite/guard_test.go`'s `spinner`/`deadlocker` `TestAHungDesignFailsOnlyItsScenario` multi-design harness test). Now only one engine exists, and keeping `jobspec` narrow drove 9 of the 14 runtime type-assertion escape hatches listed in Ticket 22 (`steps.go`, `requests.go`). Conversely, `internal/testkit/jobsuite` and Model 1 (`models/d1/JobBusy.tla`) trace validation rely on `jobspec`'s fakeable seam. Evaluate both sides honestly: keep (with clean interfaces), simplify/fold `jobbridge`, or redesign the seam.
   - **Tiny observer packages (`observe` 21L, `gamelifeobs` 52L, `screenobs` 65L):** Check whether these exist to break real import cycles or are needless fragmentation.
   - **Wide central interfaces (`internal/application/ports/store.go`: `Store`, `GameTx`):** Check whether Go's consumer-defined interface style or one central `ports.Store` is actually clearer here, given `memstore` + `sqlite` + `storesuite` parity.
   - **Flat `internal/adapters/storage/sqlite` vs subpackages** and **top-level `internal/promptproof` vs living beside `prompt`/`scenarios`**.
   - **Shallow or pass-through packages across all 19 `application/*` and 8 `domain/*` packages.**

## Plan

1. **Inspect raw code and the real dependency graph first (do NOT read `docs/design.md` first):**
   - Measure live facts from `/workspace/chronicler-engine-go` using `go list`: every package's prod/test line counts, direct imports, reverse dependents (fan-in), exported symbol count, and which test binaries link `modernc.org/sqlite`.
   - Trace **3 real end-to-end flows** through the actual Go files (`POST /action` -> narration/quantifier/memory commit, `GET /screen` -> view read -> render, and one editor write like `POST /worlds`), noting every package hop, type translation, or wrapper that adds indirection without hiding complexity.
2. **Adversarial rule-by-rule audit of every guardrail and linter:**
   - Read every rule in `internal/guardrails/*.go`, `.golangci.yml`, `routes_guard_test.go`, and `render/contract_test.go` (plus any new guardrails merged by Ticket 21).
   - For each rule, answer three questions with code evidence:
     1. *What concrete bug, build-time cliff, or architectural rot does this prevent?*
     2. *Has this rule distorted code shape, contradicted itself, or caused busywork?* (Check actual workarounds in the codebase.)
     3. *What happens if we relax or delete it today?*
   - Assign a clear verdict: **Keep**, **Relax / Fix**, or **Delete**. Audit all 19 `.golangci.yml` linters, but summarize healthy defaults in one line and surface only noisy, redundant, or missing ones in the owner table.
3. **First-principles architecture audit of all 47 packages:**
   - Apply deep-module criteria (`codebase-design/SKILL.md`) across `domain/*`, `application/*`, `adapters/*`, and `testkit/*`/`scenarios`/`promptproof`.
   - Evaluate every hotspot in *What already exists* §3 plus any additional shallow modules, awkward Rust-isms, circular-dependency workarounds, or unnatural layer splits discovered in Step 1.
   - Assign each finding a verdict: **Keep as-is**, **Simplify before switch (in Ticket 22)**, **Delete / Merge before switch (in Ticket 22)**, or **Defer after switch** (with explicit justification).
4. **Outside check against hard constraints (before presenting any recommendation):**
   - Cross-check every `Simplify`, `Relax`, or `Delete` recommendation against two objective constraints so no recommendation silently causes a regression:
     1. **Build/link & SQLite boundary check:** Would this change pull `modernc.org/sqlite` into another test binary or harm incremental `go test` speed?
     2. **TLA+ & contract-suite seam check:** Would this change break `jobsuite`, `storesuite`, or trace validation for `models/{d1,screen,game_life}`, and if so, what is the exact minimal seam those checks actually require?
   - Read `docs/design.md` *only after* Steps 1–4 are drafted, to note where the original rationale still holds versus where it is obsolete.
5. **Present concise decision tables to the owner and record approved actions:**
   - Present two clean tables in plain language (one for **Guardrail rules**, one for **Package / architectural seams**). Summarize clearly cohesive `Keep` packages/linters in a short overview line and put every contested, shallow, awkward, or leftover item in the decision tables with: *what it is*, *why it exists*, *what breaks if changed*, *target shape after change* (for every `Relax`/`Simplify`/`Delete`), *blast radius* (packages/tests/TLA+ affected), and *recommended verdict*.
   - Mark epistemic status (`known` / `inferred`) on each claim and leave every decision open for the owner.
   - Wait for the owner's rulings. Once ruled, record the approved changes in this ticket's `Answer` and update Ticket 22's `Plan` / `Not in scope` (and Tickets 23/24/26 if affected) so Ticket 22 executes the exact approved structural and guardrail changes.

## Not in scope

- Do not edit any Go source, test, guardrail, or doc file in `/workspace/chronicler-engine-go` during this ticket.
- Do not audit or recommend removing `internal/guardrails/shared.go` (`shared.lock`), which Ticket 19 deletes at the switch.
- Do not re-litigate player-visible behavior, prompt bytes, or the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not turn this audit into a speculative greenfield rewrite plan; every `Simplify`/`Delete` proposal must state its concrete blast radius and cost vs benefit.

## Failure modes

- **Status-quo bias ("it's there for a reason"):** Reading `docs/design.md` before the code or justifying rules by citing prior slices defeats the ticket. Start from raw code, `go list` graphs, and end-to-end request traces.
- **Reverse bias ("churn everything"):** Recommending a sweeping rewrite of working code (for example, breaking `storesuite` or `jobsuite` without specifying the replacement seam) creates high-risk churn before launch. Every `Simplify`/`Delete` proposal must pass Step 4's outside check (SQLite link count + TLA+/contract-suite seam).
- **Missing Ticket 21's changes:** Ticket 21 may add new guardrails while this audit runs or right before it runs. Note the exact Go commit SHA audited in the Answer and flag if Ticket 21 added rules that need a quick follow-up check.
- **Orphaned recommendations:** Producing a long report without updating Ticket 22's scope leaves Ticket 22 running on its old assumptions. Closing this ticket requires recording the owner's rulings and updating Ticket 22 accordingly.

## Done when

1. Every rule in `internal/guardrails/*.go`, `.golangci.yml`, `routes_guard_test.go`, and `render/contract_test.go` has been audited from first principles with a concrete **Keep / Relax / Delete** verdict backed by code evidence.
2. All 47 Go packages (including `jobspec`/`jobs`/`jobbridge`, the 3 observer packages, `ports.Store`/`GameTx`, `sqlite`, `promptproof`, and `domain`/`application` module depth) have been audited from raw code and 3 end-to-end request traces, with every `Simplify`/`Delete` proposal specifying its target shape and passing the SQLite-link and TLA+/contract-suite outside check.
3. The owner has reviewed the decision tables and ruled on every proposed change.
4. This ticket's `Answer` records the audited Go commit SHA, the full guardrail and architecture decision tables, and the owner's rulings; Ticket 22 (and Tickets 23/24/26 if affected) has been updated to execute the approved changes; and zero Go files were modified by this ticket.

## Answer (in progress)

- **Audited Go commit [K]:** `9cc7b76b57a2fb88e8fbadba63238c20d1b32937` (Go `main` did not move during the audit). Ticket 21's branch `gate-speed-and-slots` at `a7e3d45` added 4 guardrails; the audit keeps 3 and replaces the scenarios-only SQLite rule with G3. Zero Go files modified.
- **Report:** [go-architecture-audit.md](../assets/go-architecture-audit.md) holds the measured package table, the 3 end-to-end traces, both decision tables and the outside check.
- **Owner rulings (2026-12-21):** the owner approved every recommendation of both tables, with the coordinator's three changes:
  - **G6:** ticket 22 first tries one error type that carries the text shown to the player, which keeps `ST1005` on and removes the 47 suppressions. It turns `ST1005` off only if that type does not fit.
  - **A13 (split `internal/scenarios`):** Keep, not "defer after switch". Ticket 21's timings decide whether a ticket is needed.
  - **G11 (form-field check covers 3 of ~20 forms):** done before the switch, in ticket 23, for every form that posts to the server.
  - **A10 (rename `jobbridge`):** open; settled with the target-architecture page below.
  - No "after the switch" verdicts remain (map Notes, "Order to the switch").
- **Resolved 2026-12-21.**
  - The target architecture page [go-target-architecture.html](../assets/go-target-architecture.html) was written and committed at Rust `fbd3ba1d`. It draws the Go design after tickets 21–28, the three request flows, the verification map, and the 37-row "was it intentional?" table (11 intended, 18 fixed by a ticket, 8 drifts with no home).
  - **Owner rulings from the page review (2026-12-21):**
    - The owner approved homes for all 8 unfixed drifts: 1, 4, 5, 6 and 8 in ticket 22; 2 in ticket 25; 3 in ticket 23; 7 in ticket 24.
    - **A10 (`jobbridge`):** the three-package split stays; the name stays unless the owner asks for a rename (the coordinator recommends keeping it; it implements the Job ports on the application ports).
    - **Hexagonal pattern:** the owner asked how closely the code follows it. The coordinator's answer, which he did not confirm: imports point inward and a guardrail enforces it; the application reaches the outside through `application/ports`; the one leak (HTTP reads the store for `{{user}}`, A9) is fixed in ticket 22; the HTTP adapter calls the application services directly, which is idiomatic Go.
    - **Dependency injection** (the coordinator's answer to the owner's question, not confirmed): `bootstrap` wiring stays; one `Wire(store, deps)` function (A5) is the Go-standard way here; no DI framework.
    - **Unit tests stay beside the production code** (the coordinator's answer, not confirmed; the owner found the layout "strange" for so few unit tests; it is the Go standard; tests that read unexported names must sit in the package folder); the scenario, promptproof and guardrail suites stay apart.
    - **TLA+:** model checking stays on demand (too slow for the gate); the owner asked to group it with trace validation in one on-demand verification command, and for trace validation in the gate to run only when the models or the traced code changed. Decision and work go into ticket 25.
    - **No known defect is kept:** ticket 29 audits the known Rust defects inherited by Go, so each is fixed before the switch or ruled on by the owner.
    - **Logging:** ticket 30 adds the logs a developer needs to find a failure quickly.
    - **Migration-only checks:** ticket 31 removes or converts the checks that exist only to compare Go with Rust, after the switch.
    - **Browser speed:** ticket 32 measures where the 172 s of Playwright goes and recommends what would cut it.
  - Tickets 22, 23, 24 and 25 were rewritten to carry these rulings and the drift homes; tickets 29–32 were filed. Nothing else remains before resolving.
