# Build: update Go AGENTS.md and CODING_STANDARDS.md with retro rules and doc pointers

Type: build
Status: resolved
Blocked by: 22, 23, 24, 25

## Question

Do Go's `AGENTS.md` and `CODING_STANDARDS.md` capture the proven Go engineering lessons from the port and point cleanly to the finished testing, environment, diagram, and gate docs — while staying lean and public-ready?

## Context

- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` (start from latest Go `main` after Tickets 22, 23, 24, and 25 all merge); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** Every Go branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **Why this ticket runs last (Wave C):** Tickets 21–25 create/update `scripts/gate_slot.py`, hardened interfaces, `docs/testing.md`, `README.md`, `ENVIRONMENT.md`, refreshed `docs/design.md`, and `docs/diagrams/`. Updating Go's `AGENTS.md` and `CODING_STANDARDS.md` once at the end guarantees every path, command, and rule matches the real codebase with zero churn or broken links.
- **Mandatory self-review rule [K]:** Per `/workspace/chronicler-engine/AGENTS.md` ("Self-review"), any change to agent instructions (`AGENTS.md`, `CODING_STANDARDS.md`) requires running:
  1. `/document-review` (`/workspace/chronicler-engine/.agents/skills/document-review/SKILL.md`) in a read-only `reviewer` subagent (or independent review pass if running in `pi`), and
  2. `/consider-the-bitter-lesson` (`/workspace/chronicler-engine/.agents/skills/consider-the-bitter-lesson/SKILL.md`) as the lead agent,
  before finalizing and merging. Also read `/workspace/chronicler-engine/.agents/skills/writing-for-agents/SKILL.md` before editing `AGENTS.md` / `CODING_STANDARDS.md`.

## What already exists

Verified in `/workspace/chronicler-engine-go` at `9cc7b76` (re-read live files after Tickets 21–25 merge):

1. **`AGENTS.md` (41 lines at `9cc7b76`):** Lean coordinator/contributor guide covering architecture, commands (`scripts/changed.sh`, `scripts/gate.sh`, currently saying "Run one heavy build or test run at a time"), shared-files sync note (keep this 4-line note intact until Ticket 19's switch commit removes `shared.lock`), traces, browser tests, public-check rule, and text check.
2. **`CODING_STANDARDS.md` (31 lines at `9cc7b76`):** Concise Go coding rules (error/compatibility discipline, glossary naming, form handlers, model workarounds, comments, code reviews, tests currently pointing to `docs/design.md`, and docs).
3. **Proven Go lessons from the port to embed (and ONLY these — no bloat or mechanical rules already enforced by `golangci-lint` / `guardrails`):**
   - **No optional runtime type-assertion escape hatches:** Extend the explicit compile-checked port/engine interface instead of asserting hidden capabilities (`x.(optionalHelper)`) at runtime (proven in Ticket 22).
   - **Empty slices in Go:** Prefer `nil` slices in domain/storage/application code; allocate an empty non-nil slice (`[]T{}`) only at JSON/wire boundaries that explicitly require `[]` instead of `null` (avoiding `memstore`/`sqlite` `DeepEqual` drift).
   - **Parse immutable embedded assets once:** Cache embedded `html/template` trees and static embedded assets once via `sync.Once` rather than re-parsing per app/request instance (proven in Ticket 21).
   - **In-process CLI tests:** Test CLI subcommands (`cmd/chronicler`) through in-process entrypoints (`runExport`), not by spawning `go build` inside `go test` (proven in Ticket 21).
   - **Keep TLA+ models, diagrams, and gated tests aligned with code:** Whenever a `jobs.Engine`, `revision.Ledger`, or `games` side effect changes, update the matching TLA+ model (`models/*/*.tla`), regenerate `docs/diagrams/`, and follow the automatic gate discovery convention for `CHRONICLER_TLC` / `CHRONICLER_FULL_RAPID` tests (proven in Tickets 21 & 25; also closes the Go half of `retro 238`).
   - **Run the TLA+ verification script on demand:** after editing any file under `models/` or the traced code (the Job engine, screen sync or Game life), run the model-checking and trace-validation script from ticket 25 (`scripts/tla_verify.sh` or the name ticket 25 chose) before committing. Model checking stays out of the automatic gate.

## Plan

1. **Read current Go docs and agent-writing standards:**
   - Read post-Ticket-25 `/workspace/chronicler-engine-go/{AGENTS.md,CODING_STANDARDS.md,README.md,ENVIRONMENT.md,docs/testing.md,docs/diagrams/README.md}` and `/workspace/chronicler-engine/.agents/skills/writing-for-agents/SKILL.md`.
2. **Update `/workspace/chronicler-engine-go/CODING_STANDARDS.md`:**
   - Add the 5 proven Go judgement rules above in crisp, active-voice, non-redundant prose (each 1–3 sentences; state *why* and the concrete Go idiom, not boilerplate), and update the `Tests` pointer from `docs/design.md` to `docs/testing.md`.
   - Do not duplicate rules already enforced by `golangci-lint`, `gofmt`, or `internal/guardrails` (only mention a guardrail if it explains a non-obvious judgement call).
3. **Update `/workspace/chronicler-engine-go/AGENTS.md`:**
   - Add lean navigation pointers to the exact files created by Tickets 21–25: `docs/testing.md`, `ENVIRONMENT.md`, `docs/diagrams/README.md`, `docs/design.md`, and `scripts/gate_slot.py` (noting that `scripts/gate.sh` acquires `gate_slot` automatically while `scripts/changed.sh` stays unlocked for fast edits). Add the on-demand TLA+ verification command from ticket 25 and when to run it (models or traced code changed) or point to `docs/testing.md` and the script's header where that rule lives.
   - Replace the prose "Run one heavy build or test run at a time" line with a crisp pointer to `scripts/gate_slot.py` and `ENVIRONMENT.md`, and keep `AGENTS.md` short (target `<= 65` lines; progressive disclosure — point to `docs/testing.md` and `ENVIRONMENT.md` instead of pasting their contents into `AGENTS.md`).
   - **Preserve** the existing 4-line "shared files are copies" section untouched (Ticket 19 deletes it atomically with `shared.lock` and `scripts/sync_shared.py` at the switch).
4. **Run mandatory self-reviews on `AGENTS.md` and `CODING_STANDARDS.md`:**
   - Run `/document-review` in a read-only `reviewer` subagent (checking clarity, redundancy, broken paths, and contradictions with `scripts/gate.sh` and `docs/`).
   - Run `/consider-the-bitter-lesson` as the lead agent (cutting any brittle micro-prescription that models will outgrow or that checks already enforce).
   - Apply all accepted review edits.
5. **Inventory Rust-repo skills that will need Go-aware updates at/after the switch (notes only — do NOT edit Rust skills in this ticket):**
   - Inspect `/workspace/chronicler-engine/.agents/skills/{verify-gate,code-review,chronicler-ui-investigator}/SKILL.md` and record in this ticket's **Answer** (private Rust tracker only) a short bullet list of what each skill assumes about Rust (`build.py`, `cargo`, `docs/diataxis/reference/diagrams/`) so the post-switch skill migration is ready when the owner decides where skills live.
6. **Verify with the gate:**
   - Run `./scripts/gate.sh --no-browser` and `./scripts/public_check.sh` (0 findings).
   - Merge to Go `main` and push.

## Not in scope

- Do not remove `shared.lock`, `scripts/sync_shared.py`, or the 4-line "shared files are copies" note in Go `AGENTS.md` (Ticket 19's switch commit owns that).
- Do not copy any workflow skill from `/workspace/chronicler-engine/.agents/skills/` into the Go repo.
- Do not edit any of the 6 Rust-owned shared files (`data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `assets/`).
- Do not edit Rust-repo skills in this ticket (only inventory what needs updating in the Answer).

## Failure modes

- **Bloating `AGENTS.md`:** Pasting full test tables or environment setup into `AGENTS.md` duplicates `docs/testing.md` and `ENVIRONMENT.md` and creates drift. Keep `AGENTS.md` as a tight map with one-line pointers.
- **Restating linter rules:** Adding rules to `CODING_STANDARDS.md` that `golangci-lint` or `internal/guardrails` already enforce wastes context. Keep only judgement rules that require human/agent taste.
- **Accidentally deleting the shared-file sync rule early:** Until Ticket 19 flips ownership to Go, `scripts/gate.sh` still runs `TestTheSharedFilesMatchTheLock`. Leave the shared-files note in Go `AGENTS.md` for Ticket 19.
- **Stale file paths:** Verify every path named in `AGENTS.md` and `CODING_STANDARDS.md` exists on disk in `/workspace/chronicler-engine-go` before merging.

## Done when

1. `/workspace/chronicler-engine-go/CODING_STANDARDS.md` contains the 5 proven Go judgement rules cleanly, with zero linter duplication.
2. `/workspace/chronicler-engine-go/AGENTS.md` points cleanly to `docs/testing.md`, `ENVIRONMENT.md`, `docs/diagrams/README.md`, `docs/design.md`, and `scripts/gate_slot.py`, stays concise (`<= 65` lines), and retains the shared-files note for Ticket 19.
3. Both `/document-review` (read-only reviewer pass) and `/consider-the-bitter-lesson` have been run on the edited docs and their findings resolved.
4. `./scripts/gate.sh --no-browser` passes green and `./scripts/public_check.sh` reports 0 findings.
5. Changes are merged to Go `main` and pushed, and this ticket's Answer records the commit SHA, review outcomes, and the private-tracker inventory of Rust skills needing Go-aware updates at/after the switch.

## Answer

Merged to Go `main` at `7eaf694` (pushed to `origin/main`, 2026-12-21).

### What changed

- **`CODING_STANDARDS.md` (41 lines):** Added the 5 proven Go judgement rules (explicit compile-checked interfaces over runtime `x.(optionalHelper)` type assertions; `nil` slices internally with `[]T{}` only at JSON/wire boundaries requiring `[]`; `sync.Once` for immutable embedded assets; in-process `cmd/chronicler` CLI tests such as `runExport`; keeping `models/`, `docs/diagrams/`, and `scripts/tla_verify.sh` aligned when changing `jobs.Engine`, `revision.Ledger`, or `games` lifecycle side effects) and pointed `Tests` to `ARCHITECTURE.md` ("Verification Strategy (Fitness Functions)"), with zero linter duplication.
- **`AGENTS.md` (27 lines, target `<= 65`):** Tight progressive-disclosure map with branched pointers to `ARCHITECTURE.md`, `CONTEXT.md`, `CODING_STANDARDS.md`, `ENVIRONMENT.md`, `docs/diagrams/README.md`, `docs/logging.md`, `scripts/gate.sh`, `scripts/gate_slot.py`, `scripts/changed.sh`, `scripts/tla_verify.sh`, `tests/browser/run.py`, `scripts/browser_slot.py`, and `scripts/public_check.sh`. Preserved the 4-line `## The shared files are copies` section verbatim for Ticket 19.

### Mandatory self-review outcomes

1. **`/document-review` (read-only `reviewer` subagent `021f9b57`):**
   - Caught an incomplete/stale traced-package list in `AGENTS.md` vs `scripts/gate.sh` -> replaced with a pointer to `scripts/gate.sh` (single source of truth).
   - Caught an accuracy error in `AGENTS.md` claiming `scripts/public_check.sh` scans commit messages in every gate -> clarified that `scripts/gate.sh` scans tracked files and `--history` scans commit messages.
   - Caught an exact-heading mismatch in `CODING_STANDARDS.md` (`"Verification Strategy"` -> `"Verification Strategy (Fitness Functions)"`).
   - Flagged duplication against `ENVIRONMENT.md` (9-step gate list, `mise install`, `harper-ls` lookup, `scripts/release.sh`), guardrail-covered browser tag rule, duplicate conformance sentence in `CODING_STANDARDS.md`, and em dashes -> pruned and rewritten cleanly (`AGENTS.md` trimmed from 46 lines to 27 lines).
2. **`/consider-the-bitter-lesson` (lead agent):**
   - Removed cached prose mirrors of scripts and guardrails (`scripts/gate.sh` steps, traced-package list, browser `SCENARIO:` guardrail rule, `harper-ls` lookup) that agents can read directly from the environment or `ENVIRONMENT.md`.
   - Retained only high-leverage branched pointers and the 5 non-mechanical Go judgement rules that cannot be enforced mechanically without false positives.

### Rust-repo skill inventory for post-switch Go migration (read-only audit; no Rust skills edited)

- **`.agents/skills/verify-gate/SKILL.md`:**
  - Hardcodes Rust paths (`src/application/generation/gate/`, `src/application/pipeline/job.rs`, `src/application/autoplay/driver.rs`, `src/application/games/{active.rs,catalogue.rs,view_query.rs}`), Rust symbols (`GameWriter`, `BusyRegistry`, `JobWriter`, `ActiveGame`, `GameCatalogue`), `docs/diataxis/reference/diagrams/`, `build.py`, `pgrep -a cargo`, and `.agents/skills/verify-gate/check.py` + `coverage.toml` + `scripts/verify_coverage.py`.
  - Go equivalent: 3 models under `models/{d1,screen,game_life}/`, `scripts/tla_verify.sh`, `python3 scripts/gen_diagrams.py [--check]`, `docs/diagrams/`, and `scripts/gate.sh` conditional `traces()`.
- **`.agents/skills/code-review/SKILL.md`:**
  - Assumes `docs/agents/review-checklist.md`, `docs/agents/issue-tracker.md`, `python scripts/prepare_review_bundle.py`, and `.agents/skills/{antipattern-checker,chronicler-docs-hygiene}/SKILL.md`.
  - Go equivalent: point Standards axis at Go's `CODING_STANDARDS.md` and `ARCHITECTURE.md` (conformance baseline), remove `chronicler-docs-hygiene` Diátaxis-specific checks or adapt to Go's `docs/explanation/` & `docs/reference/`, and decouple `prepare_review_bundle.py` / `docs/agents/` paths once the post-switch home for skills and work records is chosen.
- **`.agents/skills/chronicler-ui-investigator/SKILL.md`:**
  - Hardcodes `python build.py run -- --world redmist_estate --port 3001`, `db/chronicler_3001.db`, `logs/chronicler_<date>.*.log`, `pkill -f "[c]hronicler_engine.*--port 3001"`, Rust Playwright harness (`tests/browser/mod.rs`, `tests/test_utils/`, `tests/test_config.json`, `build.py test-pattern`), `docs/diataxis/reference/frontend/http_routes.md` / `router.rs`, and Rust's DB-copying seed note.
  - Go equivalent: `go run ./cmd/chronicler -addr 127.0.0.1:3001 -world <key> -db tmp/probe-3001.sqlite -log-level debug` (structured `slog` on `stderr`, see `docs/logging.md`), `python3 tests/browser/run.py` (TypeScript Playwright under `tests/browser/`), `internal/adapters/http/server/routes.go`, and Go's immutable `data/` shipped-overlay behavior (`ARCHITECTURE.md`).

### Verification

- Verified every file path named in `AGENTS.md` and `CODING_STANDARDS.md` exists on disk.
- `./scripts/gate.sh --no-browser` on `fdc1eac`: passed in **115 s** (`diagram staleness check`: `0 s`, conditional `trace validation` skipped cleanly because only `AGENTS.md` and `CODING_STANDARDS.md` changed, `golangci-lint`: 0 issues); `./scripts/public_check.sh`: **0 findings**.
