# Build: reassess docs and write Go README, ENVIRONMENT, and refreshed design docs

Type: build
Status: resolved
Blocked by: 21, 27

## Question

Which Rust documentation files are genuinely worth adapting for the public Go repository, and how do we bring Go's `README.md`, `ENVIRONMENT.md`, `docs/design.md`, and `docs/fit-notes.md` up to launch quality?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from latest Go `main` after Ticket 21 merges); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket exists:** The Go repo is about to become the public main repository, yet it has no `README.md`, no `ENVIRONMENT.md`, a `docs/design.md` with slice-1 sediment (e.g. early 9k-line / pre-consolidation notes), and 18 non-diagram Rust docs in `docs/diataxis/` that have never been assessed for keep / adapt / drop (we explicitly do **not** want a blind lift-and-shift of Rust-era documentation).
- **Coordination with Tickets 27 and 22:** Read [Ticket 27](27-research-audit-go-architecture-and-guardrails.md)'s Answer first. If the owner approved package merges or guardrail changes for Ticket 22, wait until Ticket 22 merges before executing Step 4 (`docs/design.md` refresh) so `docs/design.md` documents the final Go architecture.

## What already exists

Verified at Rust `main` `b091aba0` and Go `main` `9cc7b76`:

1. **Go repo docs today (`/workspace/chronicler-engine-go`):**
   - `docs/design.md` (contains D1 §7 and D2 §9 designs plus early slice-1 layout notes).
   - `docs/storage-spec.md` (D2 storage specification).
   - `docs/fit-notes.md` (log of spec-vs-Rust behavior notes recorded during slices S1–S15).
   - `docs/specs/*.md` (43 synced behavioral spec files — Rust-owned until Ticket 19's switch).
   - `CONTEXT.md`, `VISION.md`, `PRODUCT.md` (Rust-owned until Ticket 19's switch).
   - **Missing:** `README.md`, `ENVIRONMENT.md`, and any curated product/architecture reference docs beyond `docs/design.md` and `docs/storage-spec.md`.
2. **Rust repo non-diagram docs in `docs/diataxis/` (18 files; the other 21 files in `docs/diataxis/reference/diagrams/` are handled by Ticket 25):**
   - `docs/diataxis/explanation/`: `agent_system_design.md`, `architecture.md`, `dashboard_design.md`, `diataxis.md`, `prompt_system_design.md`, `storage_design.md` (6 files).
   - `docs/diataxis/reference/`: `architecture_system.md`, `game_flow.md`, `startup.md`, `storage.md`, `trials.md` (5 files).
   - `docs/diataxis/reference/coding_standards/`: `guardrails.md`, `integration_test_standards.md` (2 files).
   - `docs/diataxis/reference/frontend/`: `dashboard.md`, `http_routes.md` (2 files).
   - `docs/diataxis/reference/narrative/`: `agent_system.md`, `narration_system.md`, `prompt_system.md` (3 files).
   - Also in Rust root: `README.md` and `ENVIRONMENT.md` (reference only — do not copy Rust-specific sections).

## Plan

1. **File-by-file reassessment of the 18 Rust `docs/diataxis/` prose docs + `docs/fit-notes.md` (owner-decision checkpoint):**
   - Read all 18 non-diagram files under `/workspace/chronicler-engine/docs/diataxis/` and `/workspace/chronicler-engine-go/docs/fit-notes.md`.
   - Classify each of the 18 files as **Adapt for Go**, **Fold into existing Go doc** (e.g. `docs/design.md`, `docs/storage-spec.md`, `docs/testing.md`, or `CODING_STANDARDS.md`), or **Drop** (Rust-only, superseded by code/specs, or low-value drift trap — e.g. `http_routes.md` is explicitly **Drop** because Go's typed `server.Routes()` table is self-documenting and checked by `routes_guard_test.go`).
   - Audit every row of `docs/fit-notes.md` and classify each as: (a) already covered by `docs/specs/`, (b) genuine spec clarification to fold into Rust `docs/specs/` (and sync), or (c) temporary port-era note to drop before going public.
   - Present the concise 18-file table + `docs/fit-notes.md` disposition table to the owner and pause for sign-off before porting/deleting docs.
2. **Write public-ready `README.md` in Go repo:**
   - Concise, accurate, public-facing overview of Chronicler Engine: what it is (grounded in `VISION.md` / `PRODUCT.md` / `CONTEXT.md`), quick start (build & run binary, `.env` API keys, `--seed-dir`, `chronicler export`), development commands (`mise install`, `scripts/changed.sh`, `scripts/gate.sh`), high-level architecture links (`docs/design.md`, `docs/testing.md`, `docs/diagrams/`, `ENVIRONMENT.md`), and release bundling (`scripts/release.sh` + `harper-ls`).
3. **Write concise `ENVIRONMENT.md` in Go repo:**
   - Machine/toolchain setup (`mise.toml`, Go toolchain, `golangci-lint`, `gitleaks`, Java/TLC 2 GiB memory note, Node/Playwright, `harper-ls` 3.4.0), slot coordination (`scripts/gate_slot.py` and `scripts/browser_slot.py`), fast loop (`scripts/changed.sh`), and cross-compiling/packaging Windows `.exe` via `scripts/release.sh`.
   - Keep it generic and public-safe (no private machine hostnames like `galway-minipc`, no `/workspace/...` or `/home/...` paths — verify with `public_check.sh`).
4. **Refresh `docs/design.md` and adapt owner-approved docs:**
   - Update `docs/design.md` so the package layout, line/module descriptions, and architecture match the real 47-package Go codebase (removing stale slice-1 / pre-consolidation text while preserving D1 §7 and D2 §9 decisions).
   - **Drift 7 (owner-approved home):** `docs/design.md` §15 says a guardrail fails when git tracks `.env`, but no such test exists. Either add the guardrail in ticket 22 or correct the sentence so it describes the real rule; do not leave a claim of a check that does not exist.
   - Port/adapt only the `docs/diataxis/` files the owner approved in Step 1, rewritten accurately for Go's actual packages, types, and `CONTEXT.md` terminology (no Rust type names or file paths).
   - Apply the owner-approved `docs/fit-notes.md` disposition (if any spec clarifications go into Rust `docs/specs/`, update Rust `docs/specs/` with owner sign-off; do not run `scripts/sync_shared.py`: the catch-up ticket 28 syncs them, per the map's "Order to the switch").
5. **Verify with the gate:**
   - Run `./scripts/gate.sh --no-browser` (or full `./scripts/gate.sh` if any code/sync changed) and `./scripts/public_check.sh` (0 findings).
   - Verify all internal Markdown links between Go docs resolve to real files.
   - Merge to Go `main` and push.

## Not in scope

- Do not generate `http_routes.md` (Go's typed `server.Routes()` table + `routes_guard_test.go` replaces it).
- Do not copy `docs/agents/` or `docs/external_applications/` into the Go repo.
- Do not write `docs/testing.md` (Ticket 23), generate TLA+ Mermaid diagrams under `docs/diagrams/` (Ticket 25), or rewrite `AGENTS.md` / `CODING_STANDARDS.md` (Ticket 26).
- Do not edit the 6 Rust-owned shared files directly in Go (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`). If a `docs/fit-notes.md` row should become a spec scenario, edit Rust `docs/specs/` first (with owner approval) and leave the sync to the catch-up ticket 28; do not run `scripts/sync_shared.py` here.
- Do not remove `shared.lock` or `scripts/sync_shared.py` (Ticket 19's switch commit).

## Failure modes

- **Private-machine or Rust-path leaks:** Putting `minipc`, `/workspace`, `build.py`, or Rust crate/module names into `README.md`, `ENVIRONMENT.md`, or adapted docs breaks `./scripts/public_check.sh` or misleads public readers. Run `./scripts/public_check.sh` and grep for `Cargo`, `rustc`, `src/`, and `build.py` across all new/edited Go docs.
- **Blind lift-and-shift drift:** Copying Rust explanation docs whose architecture disagrees with Go's clean-room D1 (single-lock `jobs.Engine`) or D2 (`sqlite` + `memstore` + `storesuite`) creates misleading docs. Every adapted doc must be verified against current Go code.
- **Broken cross-links:** Linking to `docs/testing.md` or `docs/diagrams/` before Tickets 23/25 merge is fine only if the exact agreed paths are used (`docs/testing.md`, `docs/diagrams/README.md`) and verified in Ticket 26.

## Done when

1. The owner has approved the 18-file `docs/diataxis/` keep/adapt/drop table and `docs/fit-notes.md` disposition.
2. `/workspace/chronicler-engine-go/README.md` and `/workspace/chronicler-engine-go/ENVIRONMENT.md` exist, are accurate, and pass `./scripts/public_check.sh` with 0 findings.
3. `/workspace/chronicler-engine-go/docs/design.md` matches the actual 47-package Go architecture with zero stale slice-1 sediment (including the false `.env` guardrail claim, drift 7), and all owner-approved docs are adapted accurately for Go.
4. `./scripts/gate.sh --no-browser` (and full `./scripts/gate.sh` if specs synced) passes green, and `./scripts/public_check.sh` reports 0 findings.
5. Changes are merged to Go `main` and pushed, and this ticket's Answer records the commit SHA, the approved 18-file table, and `docs/fit-notes.md` disposition.

## Answer

Merged to Go `main` at `9d09f03` (pushed to `origin/main`, 2026-12-21).

### Owner-approved documentation architecture (2026-12-21)

- Replaced `docs/design.md` with repo-root `ARCHITECTURE.md` as the **intended architecture** conformance baseline against architectural drift/erosion (conformance rule at top, deep-module design principles, accurate 48-package layer/seam map, Go's shipped-overlay startup rules, Drift 7 `.env` rule naming `scripts/public_check.sh`, core runtime invariants, and 5-tier Verification Strategy framed as fitness functions replacing standalone `docs/testing.md`).
- Updated all 4 live pointers to `docs/design.md` (`AGENTS.md:3`, `CODING_STANDARDS.md:27`, `models/d1/spec.md:3`, `internal/scenarios/invariants_dom_parity_test.go:108`).
- Added public-ready `README.md` and public-safe `ENVIRONMENT.md`.
- Kept uncoupled `docs/explanation/` (*why*) and `docs/reference/` (*what*) for the 8 adapted subsystem docs (dropping `diataxis:` frontmatter and stripping all Rust post-sync features absent from Go today, verified against Go source).

### Approved 18-file Rust `docs/diataxis/` reassessment table

| Rust file | Verdict | Go destination / rationale |
| --- | --- | --- |
| `explanation/agent_system_design.md` | Adapt | `docs/explanation/agent-system.md` (verified against Go's 3 Agents; no `ObjectiveCheck`) |
| `explanation/dashboard_design.md` | Adapt | `docs/explanation/dashboard.md` (omitted `assertScreenConverged` / `integration_test_standards.md`) |
| `explanation/prompt_system_design.md` | Adapt | `docs/explanation/prompt-system.md` (removed `issue 59`, Nudges, Objective check, Story frame) |
| `explanation/architecture.md` | Drop | Superseded by repo-root `ARCHITECTURE.md` |
| `explanation/diataxis.md` | Drop | Meta-taxonomy prose; uncoupled `docs/explanation/` and `docs/reference/` folders speak for themselves |
| `explanation/storage_design.md` | Drop | Superseded by `ARCHITECTURE.md` + `docs/storage-spec.md` (Go has shipped overlay, not Rust two-phase DB seeding) |
| `reference/narrative/agent_system.md` | Adapt | `docs/reference/agent-system.md` (Go's Quantifier, Options, Story memory writer) |
| `reference/narrative/narration_system.md` | Adapt | `docs/reference/narration-system.md` (Go's 4 Connection slots, 4 preset types, `llm.WithWorkarounds`) |
| `reference/narrative/prompt_system.md` | Adapt | `docs/reference/prompt-system.md` (Go's actual layers, 8 `preset.Vars`, Lorebook, Story memory) |
| `reference/frontend/dashboard.md` | Adapt | `docs/reference/dashboard.md` (Go's 16 `render.KnownParts`, `server.Routes()`, `httpkit`) |
| `reference/game_flow.md` | Adapt | `docs/reference/game-flow.md` (rewritten for Go's single-lock `jobs.Engine`, `jobsteps`, `rules`, Mermaid pipeline) |
| `reference/startup.md` | Fold | Folded into `ARCHITECTURE.md` ("Startup, Data Loading, and Shipped Overlay") rewritten for Go's immutable `ports.Options.Shipped` overlay |
| `reference/architecture_system.md` | Drop | Superseded by `ARCHITECTURE.md` |
| `reference/storage.md` | Drop | Superseded by `docs/storage-spec.md` |
| `reference/trials.md` | Drop | Python trial tooling lives outside the public Go repo |
| `reference/coding_standards/guardrails.md` | Drop | Superseded by `ARCHITECTURE.md` Verification Strategy + self-documenting `internal/guardrails/` |
| `reference/coding_standards/integration_test_standards.md` | Drop | Dropped per owner's Bitter Lesson ruling (operational how-to duplicates scripts and guardrails) |
| `reference/frontend/http_routes.md` | Drop | Replaced by typed `server.Routes()` + `routes_guard_test.go` |

### `docs/fit-notes.md` disposition (owner Proposal 3)

Deleted `docs/fit-notes.md` from Go (port-era slice log, not public repo docs). Do **not** edit Rust `docs/specs/` here; the 3 genuine spec clarifications discovered in `docs/fit-notes.md` are recorded below for future spec work / Ticket 28:

1. **`docs/specs/failure_display.md` Scenario 14:** Examples rows ("story entries after the Narration call", "Swipe state of the start after the call", "Swipe state of the saved text after the analysis call") assume Rust's per-step DB re-reads, whereas Go's Job reads story state once at accept (`prepare`).
2. **`docs/specs/screen.md` Property `I.2` vs `docs/specs/autoplay.md` Scenarios 14 & 32:** `screen.md` I.2 describes validating Display name before checking busy on `POST /games/:id/settings`, whereas `models/d1/spec.md` G34 and `autoplay.md` 14/32 require busy refusal (409) before Display name and preset validation (Go follows `autoplay.md` 14/32 and G34).
3. **`docs/specs/story_log.md` Scenario 23:** `data-raw-text` retains raw Markdown (including `javascript:` strings) for the inline edit form while the rendered display text strips unsafe links; clarify the distinction between shown text and `data-raw-text`.

### Verification

- Automated Markdown link check across all non-testdata docs: **0 broken links**.
- Hygiene grep (`Cargo|rustc|build\.py|src/|diataxis|docs/design\.md|docs/testing\.md|fit-notes\.md`): **0 matches**.
- Independent read-only Document/Spec/Accuracy review (`6f7b716d`): **APPROVE** (0 Blockers, 0 Majors, 0 Minors).
- `./scripts/gate.sh --no-browser` on `d301029`: passed in **337 s** (cold cache after `go clean -cache`; `diagram staleness check`: `0 s`, `trace validation`: `63 s`, `golangci-lint`: 0 issues); `./scripts/public_check.sh`: **0 findings**.
