# Build: write Go test strategy and tighten browser test assertions

Type: build
Status: resolved
Blocked by: 21, 27

## Question

What is the clear, permanent testing strategy for the Go codebase, and which browser test selectors and optional test suites should be tightened before launch?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from latest Go `main` after Ticket 21 merges); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket exists:** The Go repo has a mature, Go-native testing architecture that differs substantially from Rust's `tests/STRATEGY.md` (pure-Go `memstore` + `storesuite` contract suite, one unified `internal/scenarios` binary, `testing/synctest`, `rapid` property suites, live TLC trace validation across 3 TLA+ models, full-stack Playwright, and optional `gremlins` mutation testing), yet none of it is documented in the Go repo. In addition, browser specs mix `#story-log .log-entry` and `#story-log .log-entry[data-id]` selectors (which can count optimistic `data-pending` rows as persisted entries), and two optional testing additions need an owner call before building.
- **Coordination with Ticket 27:** Read [Ticket 27](27-research-audit-go-architecture-and-guardrails.md)'s Answer first so `docs/testing.md` reflects any owner-approved relaxations or changes to `internal/guardrails/` or test-package layout (wait for Ticket 22 if Ticket 27 approves moving test packages such as `internal/promptproof`).
- **Context inputs (read-only in Rust repo; never cite in Go):**
  - `/workspace/chronicler-engine/tests/STRATEGY.md`
  - `/workspace/chronicler-engine/docs/diataxis/reference/coding_standards/integration_test_standards.md`
  - `/workspace/chronicler-engine/docs/diataxis/reference/coding_standards/guardrails.md`
  - `/workspace/chronicler-engine/work/wayfinder-maps/retro-issue-bucket/issues/237-fix-story-log-pending-input-race-and-browser-assertion.md` (browser selector half)

## What already exists

Verified in `/workspace/chronicler-engine-go` at `9cc7b76` (re-check exact gate commands after Ticket 21):

1. **Go test layers currently in the repo:**
   - **Fast package unit tests (`go test ./...` and `scripts/changed.sh`):** Pure-Go domain, application, prompt, markdown, and adapter tests; `testing/synctest` for virtual-clock tests (`internal/application/jobs/`, `internal/adapters/textcheck/harper/`).
   - **Storage contract suite (`internal/testkit/storesuite` + `storecases` + `storekit`):** Same contract and differential `rapid` tests run against both pure-Go `memstore` and real on-disk/in-memory `sqlite`.
   - **Unified server scenario suite (`internal/scenarios`):** `624` server spec scenarios running against `memstore` + scripted mock LLM + real HTTP handler, plus `16 / 16` screen-part DOM parity and `5 / 5` Markdown parity checks.
   - **Prompt byte proofs (`internal/promptproof`):** Byte-for-byte prompt payload proofs for Narration, Retry, Guide, Impersonate, Options, Interactive Fiction, Story Memory, Lorebook, Triggers, Prompt Presets, and Rewrite.
   - **Property & state-machine suites (`pgregory.net/rapid`):** Fast smoke runs inside `go test -race ./...`; full 100-run stateful suites under `CHRONICLER_FULL_RAPID=1` in `scripts/gate.sh`.
   - **TLA+ models & live trace validation (`models/{d1,screen,game_life}/`, `internal/testkit/tlc`):** TLC checks both static `.ndjson` logs and live traces emitted by Go tests under `CHRONICLER_TLC=1` in `scripts/gate.sh`.
   - **Guardrails (`internal/guardrails`):** Package/layer import boundaries, file line budgets (`<= 2,000` lines), spec scenario coverage (`843 / 843`, `0` skipped), shared-file drift check, and route-shadowing checks (`internal/adapters/http/server/routes_guard_test.go`).
   - **Browser suite (`tests/browser/`):** `219` Playwright scenarios running against the compiled `chronicler` binary on virtual clock under `scripts/browser_slot.py`.
   - **Optional mutation testing:** `gremlins` (never part of the gate; run on demand).
2. **Browser support helpers & selector inconsistency (`tests/browser/`):**
   - Existing browser helpers live in `tests/browser/support/{engine.ts,fixtures.ts,global-setup.ts,paths.ts,screen.ts}`. Reuse `screen.ts` before adding any new browser assertion helper.
   - Several specs (`dashboard_part1.spec.ts:31,45,93,96,103,191,194,280,282,368,373,498,501,506,509,821,823,910`, `dashboard.spec.ts:95,102`, and others) assert counts on `#story-log .log-entry` when verifying persisted Messages instead of `#story-log .log-entry[data-id]`, while `autoplay.spec.ts:106` and `dashboard_part1.spec.ts:243-245` already use `#story-log .log-entry[data-id]`.

## Plan

1. **Write `docs/testing.md` in the Go repo:**
   - Write a clear, concise, public-ready testing guide for contributors and agents in `/workspace/chronicler-engine-go/docs/testing.md` (no Rust repo references or internal tracker history — explain Go's design on its own merits).
   - Cover every layer:
     - When to run `scripts/changed.sh` vs `go test ./...` vs `./scripts/gate.sh --no-browser` vs `./scripts/gate.sh`.
     - The test pyramid: unit + `synctest`, `storesuite` dual-backend (`memstore` + `sqlite`), `internal/scenarios` (`memstore`-only rule and scenario tagging), `internal/promptproof`, `rapid` (`CHRONICLER_FULL_RAPID=1`), TLA+ models + live trace validation (`CHRONICLER_TLC=1`), `internal/guardrails`, Playwright browser suite (`tests/browser/run.py` + virtual clock + `browser_slot.py`), and on-demand `gremlins`.
     - Concrete rules for writing new tests: how to tag a spec scenario, why scenarios stay on `memstore`, how to write deterministic `synctest` and Playwright virtual-clock tests, and why browser specs use `#story-log .log-entry[data-id]` for persisted Messages vs `[data-pending]` for optimistic rows.
   - In this ticket's Answer (in the private Rust tracker, NOT in Go), include a short comparison table explaining how each section of Rust's `tests/STRATEGY.md` maps to Go's `docs/testing.md` (what changed and why).
2. **Standardize `#story-log .log-entry[data-id]` selectors in `tests/browser/*.spec.ts`:**
   - Audit every `#story-log .log-entry` locator across `tests/browser/*.spec.ts`.
   - Change persisted-entry count assertions to `#story-log .log-entry[data-id]` while keeping intentional pending/editing locators (`[data-pending]`, `[data-editing]`) and explicit tests that check optimistic rows.
3. **Gate convention, guardrail rules and form-field coverage (owner rulings 2026-12-21):**
   - **Document the post-21 gate convention:** gated tests call `internal/testkit/gate` (`gate.TLC(t)`, `gate.FullRapid(t)`, `gate.FullRapidOrTLC(t)`) in the body of a top-level `Test` function; no other file reads `CHRONICLER_TLC` or `CHRONICLER_FULL_RAPID`. Describe it in `docs/testing.md` (Ticket 21 merged at `dfdd654`).
   - **G11 (audit guardrail ruling):** extend the form-field parity check in `internal/adapters/http/server` (`contract_test.go`, currently `contract.go` covers only 3 of about 20 forms) so it covers **every form that posts to the server** (every `hx-post` / form `action` route in the templates and the JS), and fails if a new posting form is added without being covered. This runs before the switch, here in ticket 23.
   - **Drift 3 (spec coverage rule):** the language-port decision rejected "a scenario has exactly one tagged test", but `internal/guardrails/speccov.go` still fails a scenario covered by two tests. Relax the guardrail so a scenario may be covered by more than one tagged test (the tag form and `843 / 843` stay), update its fixtures and tests, and document the rule in `docs/testing.md`.
4. **Owner-decision checkpoint (pause once and ask the owner before coding these two optional additions):**
   - **Owner rulings so far (2026-12-21):** `-tags=llm` real-provider smoke tests are **declined** (do not build them; `docs/testing.md` says live provider checks stay manual). On `assertScreenConverged` the owner is **not sure yet**: before asking, gather evidence — which browser specs would use it, which past flakes or races (the browser-selector half of retro 237) it would have caught, and what it costs — and present that with your recommendation.
   - Present two crisp proposals (with recommended default and `Ideal fix:` line per `AGENTS.md`) and wait for owner approval:
     1. **Playwright `assertScreenConverged` helper:** Add a small helper in `tests/browser/support/` that asserts no in-flight screen/action settle mismatch (matching `X-Revision`, idle status when expected, zero stale `[data-pending]` rows) and adopt it in key multi-step specs, OR keep explicit per-spec assertions only.
     2. **(Declined 2026-12-21; kept for the record.) Opt-in `-tags=llm` real-provider smoke tests:** Add a build-tagged (`//go:build llm`) smoke test package/file that exercises real provider wire compatibility (OpenRouter / OpenCode Go / Ollama) when invoked explicitly with API keys from `.env` (never in `scripts/gate.sh`), OR rely on the existing HTTP wire-parity unit tests + manual live smoke runs.
   - Implement whichever option(s) the owner approves, and document the result in `docs/testing.md`.
4. **Verify with the full gate:**
   - Run `./scripts/gate.sh` (including all 219 Playwright specs) and `./scripts/public_check.sh` (0 findings).
   - Merge to Go `main` and push.

## Not in scope

- Do not change production server/engine code (the server-side `GET /screen` snapshot race is Ticket 22).
- Do not edit `scripts/gate.sh` speed/slot mechanics (Ticket 21) or `AGENTS.md` / `CODING_STANDARDS.md` pointers (Ticket 26).
- Do not edit any of the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not add real network LLM calls to `./scripts/gate.sh`.
- Do not build the model-checking script or make trace validation conditional (ticket 25).

## Failure modes

- **Breaking intentional optimistic-row tests:** Blindly replacing every `.log-entry` with `.log-entry[data-id]` would break browser scenarios that intentionally assert an optimistic `[data-pending]` entry appears before the Narration finishes. Inspect each call site before changing it.
- **Leaking Rust paths into `docs/testing.md`:** Mentioning Rust `build.py`, `tests/STRATEGY.md`, or Rust ticket numbers inside `docs/testing.md` will either fail `public_check.sh` or pollute the public repo. Keep the Rust-vs-Go mapping strictly in this ticket's Answer.
- **Documenting stale gate flags:** Ticket 21 changes `scripts/gate.sh` discovery and `gate_slot.py`; read the post-Ticket-21 `scripts/gate.sh` before writing `docs/testing.md` so every command and env var matches reality.

## Done when

1. `/workspace/chronicler-engine-go/docs/testing.md` accurately documents Go's actual post-Ticket-21 test architecture, commands, and conventions (including the `internal/testkit/gate` convention).
2. Persisted-entry assertions across `tests/browser/*.spec.ts` consistently use `#story-log .log-entry[data-id]` while intentional `[data-pending]` / `[data-editing]` tests remain intact.
3. The form-field parity check covers every form that posts to the server, and `speccov.go` allows one scenario to be covered by more than one tagged test.
4. The owner's decisions on `assertScreenConverged` and `-tags=llm` are recorded and any approved item is implemented, tested, and documented in `docs/testing.md`.
5. `./scripts/gate.sh` passes green (`219 / 219` Playwright, `843 / 843` scenarios) and `./scripts/public_check.sh` reports 0 findings.
6. Changes are merged to Go `main` and pushed, and this ticket's Answer includes the commit SHA, the owner rulings, and the Rust `tests/STRATEGY.md` vs Go `docs/testing.md` summary table.

## Answer

Merged to Go `main` at **`17f3ecc`** (`2026-12-21`).

### Owner rulings applied (`2026-12-21`)

- **Testing documentation (Bitter-Lesson ruling, Proposal 2):** Do **not** create a standalone operational `docs/testing.md` or port Rust's `integration_test_standards.md`. The Verification Strategy (which test tier enforces which architectural invariant, and why) lives inside repo-root `ARCHITECTURE.md` (delivered in ticket 24 immediately after), while operational how-to details stay in the self-documenting environment (`scripts/gate.sh`, `internal/testkit/gate`, `internal/guardrails/gated.go`, `internal/guardrails/speccov.go`). Note: `internal/guardrails/gated.go` (`CheckGateUse`) already enforces that no file outside `internal/testkit/gate` names `CHRONICLER_TLC` or `CHRONICLER_FULL_RAPID`.
- **`assertScreenConverged` (Proposal 5):** Skipped. Persisted-entry locators were standardized directly to `#story-log .log-entry[data-id]` instead.
- **`-tags=llm` real-provider smoke tests:** Declined (live provider checks remain manual).
- **Stale `// PARTIAL:` scenario tests (Proposal 6):** Tightened the three Go scenario tests whose missing features had since landed.

### Changes landed (`17f3ecc`)

1. **Multi-test scenario coverage (Drift 3 — `internal/guardrails/speccov.go`, `speccov_test.go`):**
   - Removed the `len(tags) > 1` rejection in `CheckCoverage` so more than one tagged test may cover a single spec scenario while `cov.Tagged` still counts distinct covered scenarios once (`843 / 843` and all other tag/skip/surface rules unchanged).
2. **Full posting-form field parity guardrail (G11 — `internal/guardrails/contract.go`, `contract_test.go`):**
   - Extended `CheckFormFieldContracts` from 3 forms to **all 19 posting `<form>` elements** across `assets/` (3) and `internal/adapters/http/render/templates/` (16), expanding `{{template}}` sub-templates, resolving `hx-include="#id"`, resolving dynamic `name="{{.Field}}"` from `internal/application/views/` AST, and extracting server handler reads via `go/ast` (including `cardSubmission` / `FormName()` switches, `url.Values`, `FormFile`, and forwarded local/package helpers).
   - Fails automatically on any unregistered or ambiguous posting `<form>`, missing/extra field, or stale `IgnoredFormFields`/`OptionalHandlerFields` exception. Preserves JS (`requestConfig.parameters`, `form.elements`) and `render.go` (`settingsFields` JSON tag) checks.
   - Four real template/handler differences recorded as stale-checked exceptions in `DefaultFormContracts()`: `world_form.html` (`updateWorld` ignores readonly `key`), `trigger_form.html` (`updateTrigger` ignores readonly `key`), `prompt_presets.html` add form (`createPreset` accepts optional `allowed_mode_novel`/`allowed_mode_if`), and `prompt_presets.html` edit form (`updatePreset` ignores hidden `preset_type`).
3. **Browser persisted-entry selectors (`tests/browser/*.spec.ts`):**
   - Standardized all persisted `#story-log .log-entry` locators across `dashboard.spec.ts`, `dashboard_part1.spec.ts`, `dashboard_part2.spec.ts`, `options.spec.ts`, `autoplay.spec.ts`, `screen.spec.ts`, and `screen_more.spec.ts` to `#story-log .log-entry[data-id]`, while keeping all intentional `[data-pending]` and `[data-editing]` locators intact. Every remaining `#story-log .log-entry` selector in `tests/browser/` carries `[data-id]`, `[data-pending]`, or `[data-editing]`.
4. **Tightened 3 Go scenario tests (`internal/scenarios/`):**
   - `dashboard_steps_test.go` (`dashboard.md` Scenario 4 row 9): seeds one-shot Trigger `alarm`, verifies stopping before event narration leaves `alarm` unfired, and verifies stopping at event quantifier preserves `alarm` in `FiredTriggers` without applying `room2`; removed stale `// PARTIAL:` comment.
   - `failure_display_reads_test.go` (`failure_display.md` Scenario 19): added `autoplay` (`POST /autoplay` `cycles=2`) panic subtest alongside `action`; removed stale `// PARTIAL:` comment.
   - `visual_sidebar_test.go` (`visual_sidebar.md` Scenarios 3 & 4): extended to test relative `--seed-dir` (`tests/data` -> `GET /tests/data/images/test_room.jpg` 200 and traversal/symlink rejection under `/tests/data/images/`) via `SeedDirBase` + `harness.WithRelativeSeedDir`.

### Rust `tests/STRATEGY.md` vs Go Verification Architecture

| Rust `tests/STRATEGY.md` section | Go equivalent | What changed and why |
|---|---|---|
| `# Test strategy` / `## The tiers` | `ARCHITECTURE.md` §Verification Strategy (ticket 24) | Replaced separate `tests/STRATEGY.md` with an architectural Verification Strategy section in `ARCHITECTURE.md`; operational test commands/tags live in `scripts/gate.sh`, `internal/testkit/gate`, and `internal/guardrails`. |
| `## Where a test goes` / `### Unit-test exceptions` | Standard Go `*_test.go` beside package + `internal/scenarios` + `internal/testkit/{storesuite,jobsuite}` + `tests/browser/` | Go places unit tests next to production code; one unified `internal/scenarios` binary runs all 624 server scenarios on pure-Go `memstore` (zero SQLite link cost), while `storesuite` + `rapid` prove `memstore`/`sqlite` parity. |
| `## What tier 1 reads` | `internal/guardrails/imports.go` + `hygiene.go` | Pure-Go `memstore` + `testing/synctest` eliminate wall-clock sleeps and SQLite I/O from the fast loop; enforced by AST guardrails rather than prose. |
| `## Spec scenarios` | `internal/guardrails/speccov.go` (`843 / 843` scenarios) | Same `// [docs/specs/*.md] SCENARIO: N` format across Go and TypeScript, now allowing >1 tagged test per scenario (Drift 3). |
| `## The UI placement rule` | `internal/adapters/http/server` + `internal/scenarios` (`invariants_dom_parity_test.go`) + `tests/browser/` | Server-rendered fragments and form contracts are verified in Go (`contract.go` across all 19 forms, `16 / 16` DOM parity); JS/HTMX interactions run in Playwright (`219 / 219` specs on virtual clock with `[data-id]` selectors). |
| `## SCENARIO tags` | `internal/guardrails/speccov.go` + `internal/guardrails/gated.go` | Tag rules and gated-test discovery (`gate.TLC`, `gate.FullRapid`, `gate.FullRapidOrTLC`) are enforced directly by `internal/guardrails` with self-documenting failure messages. |

### Verification

- Full `./scripts/gate.sh` on commit `7466ef8`: passed in **328 s** (`golangci-lint`: 0 issues, `go test -race ./...`: all pass, `843 / 843` scenarios, `16 / 16` DOM parity, all rapid + TLC suites pass, **`219 / 219` Playwright** in `160 s`).
- Post-review-fix commit `8c41bc0` (touched only `internal/guardrails/contract.go` & `contract_test.go`): `./scripts/gate.sh --no-browser` passed in **91 s**.
- `./scripts/public_check.sh` on Go `main` `17f3ecc`: `public_check: no finding`.
