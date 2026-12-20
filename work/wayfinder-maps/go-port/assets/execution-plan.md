# Autonomous Execution Plan: Go Port (Tickets 04 to 19)

Status: draft (2026-12-20; reviewed with `/improve-ai-plan` and `/sharpen` against the Go and Rust repos on 2026-12-20). Companion to [port-plan.md](port-plan.md) (approved 2026-12-19) and [map.md](../map.md). `port-plan.md` stays the authority for parity scope, slice done-when, checkpoints, and open-work sorting; when this plan and `port-plan.md` disagree on scope or done-when, `port-plan.md` wins.

Labels: **[K]** known (verified on disk on 2026-12-20), **[I]** inferred, **[G]** guessed.

## 0. Goal, Authority, and Stateless Resume

### Goal

Drive the Go port from Go `main` (`5b45a73`, after tickets `01`–`03` and Go naming/standards cleanup) through tickets `04`–`18` unattended across `/goal` sessions, stopping only at planned checkpoints and hard tripwires, until ticket `19` (S15) is ready for the owner's 30-minute play session and switch.

### Merge and commit authority [K]

- **Go repo (`/workspace/chronicler-engine-go`) `main`:** The coordinator merges reviewed, gate-green slice branches into Go `main` and pushes (`map.md` line 15).
- **Rust repo (`/workspace/chronicler-engine`) `work/`:** The coordinator may commit `work/`-only updates on Rust `main` without extra approval, staging each path by name, after `git fetch origin && git merge --ff-only origin/main`, and pushing `origin main` (Rust `AGENTS.md`).
- **Rust repo non-`work/` files:** Never commit to Rust `main` without explicit approval. Three places can touch non-`work/` Rust files during the port:
  1. **Ticket `18` (Slice T):** Edits `scripts/trial.py`, `scripts/blind_playtest.py`, and `scripts/eval/`.
  2. **`data/prompt_presets/options/roadway_domains.json`:** Optional `"is_default": true` backfill (D2 Gap #27; Go already forces `IsDefault = true` on shipped presets at open, so Go does not block on this Rust edit).
  3. **Spec gap backfills (`docs/specs/*.md`):** If TLC finds a missing spec scenario that Rust already implements (`map.md` line 20).
  Default rule unless the owner pre-approves otherwise (Open Decision 4): put any non-`work/` Rust edit on a pushed branch in a linked Rust worktree and surface it at the next checkpoint rather than touching Rust `main`.

### Stateless resume protocol

Every new session (including overnight `/goal` runs) starts from repo state, never from chat memory:

1. Read `work/wayfinder-maps/go-port/map.md`, this file, and the next unblocked open ticket(s) under `work/wayfinder-maps/go-port/issues/`.
2. Check `git -C /workspace/chronicler-engine-go status` and `git -C /workspace/chronicler-engine-go worktree list` for any in-flight slice branch.
3. Verify shared-file drift with `python3 /workspace/chronicler-engine-go/scripts/sync_shared.py --from /workspace/chronicler-engine --check`.
4. Continue the in-flight slice or start the next eligible slice in the active batch.

---

## 1. Batch 0 — Tooling Prerequisites (Before S1)

Run once before claiming Ticket `04` (S1). Small (~15 min), unblocks clean autonomous linked-worktree gates for all 16 remaining slices.

1. **Fix retro ticket `235`** (`work/wayfinder-maps/retro-issue-bucket/issues/235-build-go-gate-gofmt-scans-gitignored-tmp.md`): update `/workspace/chronicler-engine-go/scripts/gate.sh:43` so `gofmt -l` checks tracked `.go` files (e.g. `git ls-files '*.go'` plus untracked non-ignored `.go` files via `git ls-files --cached --others --exclude-standard '*.go'`) instead of `gofmt -l .`, so git-ignored `tmp/` scratch files never break the gate.
2. **Fix retro ticket `236`** (`work/wayfinder-maps/retro-issue-bucket/issues/236-build-go-worktrees-link-browser-node-modules.md`):
   - Remove the trailing slash on `node_modules/` in `/workspace/chronicler-engine-go/.gitignore:3` so symlinked `node_modules` stays ignored.
   - Update `/workspace/chronicler-engine-go/tests/browser/run.py` to detect a linked worktree via `git rev-parse --git-common-dir` and symlink `tests/browser/node_modules` from the main Go checkout when missing.
3. **Prune stale finished Go worktrees** (keep pushed branches on `origin`): remove `01-setup`, `02-d1-interface`, `02-judge-deepseek`, `02-judge-glm`, `03-d2-interface`. Keep the 4 reference worktrees (`02-judge-opus`, `03-judge-sonnet`, `03-judge-glm`, `03-judge-deepseek`) only until S1 merges (or read them via `git show` and prune all 9 now). Use a clean Go branch name (`chore/gate-and-worktree-fixes`) without forbidden words (`scripts/public_check.sh` scans branch/merge names in commit messages).
4. **Outside check for Batch 0:** Create a temporary linked Go worktree, drop an unformatted `.go` file into `tmp/`, run `./scripts/gate.sh`, verify exit 0 and `git status --short` empty, then remove the temporary worktree. Resolve retro tickets `235` and `236` on Rust `main`.

---

## 2. Batch & Wave Schedule

### Dependency DAG [K, verified against ticket `Blocked by:` headers]

```text
Batch 0: Retro 235 + 236 (Go tooling fixes)
   │
   ▼
Batch A — Foundation & Playable Core
  Wave 1 (serial):    04 (S1: Rework first slice to D1+D2)
                         └─► CHECKPOINT 1 (50% speed measurement + line recount)
  Wave 2 (max 2):     05 (S2: Screen sync + Model 2)  ||  06 (S3: Retry, Swipes, Impersonate, Edits)
  Wave 3a (max 2):    07 (S4: Settings, Providers, LLM messages)  ||  09 (S6: Options & Dock)
                         └─► CHECKPOINT 2 after 07 (75% speed measurement + line recount)

Batch B — Game Life, Prompt Depth & Browser Shell
  Wave 3b (max 2):    08 (S5: Games, IF mode, Reset + Model 3)  ||  11 (S8: Story memory & Lorebook)
  Wave 4 (max 2):     10 (S7: Browser shell parity, 126 tests)  ||  12 (S9: Triggers, Rooms, Objectives*)
  Wave 5 (max 2):     13 (S10: Prompt Presets)  ||  18 (T: chronicler export + trial tools**)

Batch C — Remaining Features & Packaging
  Wave 6 (max 2):     14 (S11: Rewrite & Drafts)  ||  17 (S14: Harper text check & Windows .exe)
  Wave 7 (max 2):     15 (S12: Autoplay)  ||  16 (S13: World, Char, Persona, Trigger editors***)

Batch D — Human Switch Gate (HITL)
  Wave 8 (serial):    19 (S15: Parity close, Windows mock run, Chrome real-model, public_check --history, owner play)
```

- `*` **Objectives drift catch [K]:** Since `port-plan.md` was approved (813 scenarios across 42 spec files), Rust `main` merged `new-worlds` changes adding `docs/specs/objectives.md` (8 server scenarios) plus edits across 13 existing specs (`sync_shared.py --check` reports 140 commits ahead, 36 changed shared files). D2 already includes `Objectives` in storage. S1 syncs the shared files and skips `docs/specs/objectives.md` as `later slice: Objectives`; **S9 (Triggers & Rooms)** owns implementing and covering `objectives.md` (because Objectives hook into Quantifier, `<Objective>` prompt block after `<AuthorsNote>`, Trigger `done_by`, and `GET /debug/state`).
- `**` **Slice T (`18`)** is unblocked as soon as `11` (S8) merges; pairing it with `13` (S10) gives zero file overlap (`cmd/chronicler` export + Rust `scripts/` vs `prompt_presets`).
- `***` **Slice S13 (`16`)** is placed in the last AFK wave so that if Checkpoint 1 or 2 fires or the owner decides to defer dashboard editors after the switch (Open Decision 5), zero earlier work is wasted.

### Parallelism and Host-Resource Rules

- **Hard cap: at most 2 concurrent slices.** Each active slice lives in its own linked Go worktree under `/workspace/worktrees/chronicler-engine-go/<NN>-<slug>`.
- **Serial shared-file sync:** Run `python3 scripts/sync_shared.py --from /workspace/chronicler-engine` only on Go `main` between slices or at wave start—never let two concurrent slice branches both edit `shared.lock`.
- **Serial heavy verification:** Container RAM cap is 8 GiB; one TLC run uses up to 2 GiB (`scripts/tlc_check.sh:35`), and `tests/browser/run.py` takes the machine-wide 1-slot `browser_slot.py` flock. Never run two `./scripts/gate.sh` or two `tlc_check.sh` invocations concurrently.
- **Hot-file conflict discipline:** Nearly every slice touches `internal/guardrails/skips.go`, HTTP route registration (`internal/adapters/http/server/`), and template/part tables (`internal/adapters/http/render/`). Always pair slices with disjoint domain/application packages (as in the waves above) and rebase/merge Go `main` into the second slice before its final review and gate.

---

## 3. Per-Slice Autonomous Lifecycle

Every build ticket (`04`–`18`) executes this 7-step state machine:

1. **Prepare & Sync (Coordinator):**
   - Read the ticket, its `port-plan.md` §2.4 block, and every listed group (i) input ticket in Rust `work/`.
   - Check `python3 /workspace/chronicler-engine-go/scripts/sync_shared.py --from /workspace/chronicler-engine --check`. If Rust `main` moved and no other slice is in flight, sync shared files on Go `main` (commit `sync shared files from <short-sha>`), inspect new/changed spec scenarios, and assign them either to this slice (if in its area) or to `skips.go` under the owning later slice.
   - Mark the ticket `Status: claimed` on Rust `main` before starting multi-hour or parallel slices (so two sessions never claim the same ticket); for short sequential slices inside one session, updating `Status: resolved` at step 6 is sufficient.
2. **Branch Worktree (Coordinator):**
   - `git -C /workspace/chronicler-engine-go worktree add -b slice/<sN>-<slug> /workspace/worktrees/chronicler-engine-go/<sN>-<slug> main`
   - **Branch naming rule [K]:** Never put `go-port`, `ticket`, `issue`, `wayfinder`, or `language-port` in a Go branch name or commit message. `scripts/public_check.sh:44,100` flags `go-port` inside commit messages (including Git's default `Merge branch '...'` message).
3. **Execute Sub-Slices Sequentially (Delegated Subagents):**
   - Run the slice's sub-slices (Section 4) one at a time in the slice worktree.
   - **Context cap:** Keep every `implementer` / `strong-implementer` run well below ~200K tokens (no subagent auto-compaction). If a sub-slice grows past its expected scope, stop and split it before the agent bloats.
   - **Role choice:** Use `strong-implementer` for D1/D2 rework, TLA+ models (Model 2 in S2, Model 3 in S5), prompt assembly (`promptproof`), storage migrations, and cross-layer refactors. Use `implementer` for bounded handlers/templates, scenario test suites, and targeted review fixes.
   - **Per-subslice verification:** Every subagent must run `scripts/changed.sh` (or targeted `go test -race` on its packages) and `golangci-lint run ./internal/<changed>/...`, and return concrete proof of work (files changed, test counts, command outputs).
   - **One-step coordinator diff check:** Inspect `git diff --stat` and key changes after each sub-slice before launching the next.
4. **Read-Only Review Pass (Delegated Reviewers):**
   - Run `strong-reviewer` (Standards + Spec) on the slice diff against Go `CODING_STANDARDS.md`, `CONTEXT.md`, `docs/design.md`, the slice's `docs/specs/*.md` scenarios, `port-plan.md` §2.3–2.4 done-when, and group (i) ticket requirements. (Read-only: no compiling or running tests per `CODING_STANDARDS.md`.)
   - If the slice edits `docs/` or `models/`, also run `reviewer` for a doc/model clarity pass.
   - Fix verified findings via an `implementer` (or `strong-implementer` if cross-layer), then re-verify the fix diff.
   - **Two-strike circuit breaker:** If the same root cause fails review or gate twice, stop and escalate to the owner.
5. **Full Gate, Merge & Push (Coordinator):**
   - If Go `main` advanced while the slice ran, merge Go `main` into the slice branch and resolve `skips.go` / route conflicts cleanly.
   - Run full `./scripts/gate.sh` (drift check, `public_check.sh`, `gofmt`/`go vet`, `golangci-lint`, `go test -race ./...`, TLC trace validation, Playwright browser tests under `browser_slot.py`).
   - Verify commit messages contain zero forbidden terms (`public_check.sh` scans commit messages in `--history` mode: never write `ticket`, `issue #N`, `wayfinder`, `go-port`, `language-port`, `work/`, `/workspace`, or `.rs` in Go commit messages!).
   - Merge `--no-ff -m "Merge <sN>: <plain summary>"` into Go `main`, push `origin main`, and remove the slice worktree (`git worktree remove ...`).
6. **Resolve Ticket & Update Map (Coordinator):**
   - Fill the ticket's `Answer` section with: Go merge commit hash, scenarios covered and skipped, net Go production lines vs `port-plan.md` guess, gate wall time, count of test binaries and SQLite-linked test binaries (Lever 1/3 tracking), each group (i) ticket read and its disposition (note/close in Rust `work/`), and any new `docs/fit-notes.md` rows.
   - Mark `Status: resolved`, update `work/wayfinder-maps/go-port/map.md` (and `work/wiki/work-streams/build-and-test-speed.md` at checkpoints).
   - Fetch/ff-merge Rust `origin/main`, run `python3 build.py validate-work-records`, stage each `work/` path by name, commit, and push.
7. **Batch Retro (Coordinator):**
   - At the end of each Batch (or immediately after any slice that hit friction, flaky tests, or >1 review round), run a lightweight retro pass across that batch's transcripts and file any `build` or `grilling` tickets under `work/wayfinder-maps/retro-issue-bucket/issues/`.

---

## 4. Sub-Slice Breakdown for Tickets 04 to 19

### Cross-Cutting Rules Applied Across All Slices

- **Browser spec coverage transition (`internal/guardrails/skips.go`) [K]:** Today `AllSkips` (`skips.go:79-88`) adds a blanket `noBrowserTier` whole-file skip for every `browser_*.md` file. `speccov.go:244-246` fails the guardrail as soon as every scenario of a whole-file-skipped spec is tagged (which happens immediately in **S3** when `browser_swipes.md`'s single scenario is ported). In S3, replace `AllSkips`'s blanket loop with an explicit list of remaining unported browser spec files in `Skips`, removing each file (or converting it to `some(...)` entries) as its Playwright tests land. Every test in `tests/browser/` must carry `// [docs/specs/browser_*.md] SCENARIO: N` (`speccov.go:175-180`).
- **Prompt proof recipe (`internal/promptproof`) [K]:** `internal/promptproof/promptproof_test.go` compares Go's `max_tokens`, message roles, and exact message bytes against JSON fixtures in `internal/application/prompt/testdata/rust/` (`state_*.json`, `*.request.json`, `*.response.txt`), recorded from Rust's `llm_messages.raw_request_json` for the same World, Persona, Action, and scripted mock replies. Every slice that adds or changes a prompt (`S1`, `S3`, `S4`, `S5`, `S6`, `S8`, `S9`, `S10`, `S11`) records the Rust `raw_request_json` for its case into `internal/application/prompt/testdata/rust/` and adds a byte-for-byte test in `internal/promptproof`.
- **Scenario test package sizing (`budget.go` vs Lever 3) [K]:** `internal/guardrails/budget.go` caps every package at `MaxProductionLines = 2000` and `MaxTestLines = 3000`. Keep per-feature scenario packages under `internal/scenarios/<area>/` (like today's `actions`, `games`, `screen`, `story_log`), splitting a package only when approaching 3,000 test lines so test binary count stays low (Lever 3).
- **`rapid` & SQLite allowlists (`internal/guardrails/imports.go`) [K]:**
  - Update `thirdParty["modernc.org/sqlite"]` in S1 so only `internal/adapters/storage/sqlite/...` and `internal/testkit/storesuite` import SQLite; `internal/testkit/memstore` must have zero SQLite dependency.
  - Keep `pgregory.net/rapid` allowlist explicit in `imports.go` as slices add `rapid` sequence/property tests.

### Ticket 04 — S1: Rework the First Slice to D1 & D2 (`Blocked by: 02, 03`)

- **Estimated net delta:** +600 Go prod lines [G]; 107 existing scenarios + 3 new `failure_display` (2, 4, 23); Model 1 trace validation in gate; group (i) inputs: `invariant-audit 17, 18`, `pending 52`.
- **Sub-slices (6, sized to stay well below 200K context per run, following `d1/compare-slice1.md` §5–§7 and `d2/compare-slice1.md` §1–§4):**
  1. **S1.1 — Shared-file sync & prompt alignment (`strong-implementer`):** Run `sync_shared.py --from /workspace/chronicler-engine` (140 commits, 36 files). Update `internal/application/prompt/` for PascalCase XML tags (e.g. `<AvailableCharacterIds>` from `769abe23`) and any synced data changes; re-record `internal/application/prompt/testdata/rust/` from Rust `llm_messages.raw_request_json` and verify `internal/promptproof` byte-for-byte; update `skips.go` for `docs/specs/objectives.md` (`later slice: Objectives`) and any newly added scenarios in synced specs. (Go forces `IsDefault = true` on shipped presets at open per D2 Escalation #3, so S1 does not block on editing Rust's `roadway_domains.json`.)
  2. **S1.2a — D2 SQLite adapter (`strong-implementer`):** Implement `internal/adapters/storage/sqlite/` (`schema`, `dbx`, `catalog`, `play`, `ledger`) from `go-port/03-d2-judge-sonnet` (`417cde3`) applying all 10 fixes/cherry-picks from `d2/target-design.md` §4 (`go-port/03-d2-judge-glm` `e317d02` private `stored*` DTOs & surgical World updates; `go-port/03-d2-judge-deepseek` `7371ddb` post-write `mutated` flag & `ValidMessageKind`; `OnCommit` = 1 on empty-slice saves; no swallowed JSON errors; first-match `DefaultScenarioID`; `RowsAffected` check; non-nil slices; 0 linter warnings). Adapt old `Reading`/`SaveReading` names to `QuantifierResult`/`SaveQuantifierResult`/`SaveSwipeState`. Update `imports.go` SQLite allowlist. Prove SQLite passes `storesuite` (34/34 + migrations + AST separation + `-race`).
  3. **S1.2b — Pure-Go `memstore` & differential proof (`strong-implementer`):** Rewrite `internal/testkit/memstore` to implement full `storespec.Store` + `storespec.GameTx` in pure Go with **zero** `modernc.org/sqlite` import (`d2/target-design.md` §3.1, Escalation #1), and prove 34/34 + 100-run `rapid` differential parity against SQLite via `storesuite`.
  4. **S1.3 — D1 contract updates, `jobs` engine & application `Model` (`strong-implementer`):** Apply the 2 allowed `jobspec` contract changes (`d1/compare-slice1.md` §7.2: typed `Call` replacing `Input string`, and the story-memory port) and align `jobkit`/`jobflows` accept-time settings-read fault to `RecordGame` (`"the game"`). Copy `go-port/02-d1-judge-opus` (`dbbc22f`) `internal/application/jobs/` and fix all 15 Design B contradictions (`d1/compare-slice1.md` §5: single engine lock, no engine timeout, no prompt text/cut constants, health from `Store.NewestCalls`, full per-Job settings snapshot, blank typed Action -> Continue, one failure-line builder, observer non-blocking contract, keep `revision.Ledger` + `OnCommit: ledger.Bump`). Build the application-layer `Model` adapter in front of `ports.Model`. Check `invariant-audit 17, 18` and `pending 52`. Prove `jobsuite` green with `-race` + TLC.
  5. **S1.4 — Type unification, wiring & legacy cleanup (`strong-implementer`):** Unify temporary `jobspec`/`storespec` contract types with `internal/domain/*` and `internal/application/ports` (one definition per concept); update `datafiles.Load` to build `Shipped` (removing `ApplySeed`); rewire `bootstrap`, `games`, `views`, `calls`, HTTP `server` (Game-ID on routes, draft slot in busy state), and `harness`; retire legacy `busy/`, `job/`, `sqlitedb/`, `catalogue/`, `stories/`, `storecontract/`, and one-off `scripts/judge_d1*`/`scripts/judge_d2*` scripts (keeping permanent `jobsuite`/`storesuite`); cover `failure_display` scenarios 2, 4, 23 and update `skips.go` and `docs/design.md`.
  6. **S1.5 — Live Model 1 trace validation & gate closure (`implementer`):** Ensure `go test -race ./...` emits fresh Model 1 trace logs from real S1 scenario tests and `rapid` sequences (not only the 3 static logs currently in `models/d1/logs/`) and validates them via `scripts/tlc_check.sh` in `scripts/gate.sh`; retire `models/toy/` if superseded by live `models/d1/` checks. Run full `./scripts/gate.sh` including Playwright. Prune the remaining 4 `02-judge-opus` / `03-judge-*` worktrees once S1 merges.
- **After S1 merges:** Run **Checkpoint 1** (Section 5).

### Ticket 05 — S2: Screen Sync & Shell Server Side (`Blocked by: 04`)

- **Scope:** 43 server scenarios (`screen` 25, `changes` 2, `dashboard` 16); Model 2 (screen sync) TLA+ + trace validation; ~380 Go lines; group (i): `fable-audit 02`, `invariant-audit 15`, `nuance-audit 03`, `retro 225`.
- **Sub-slices (3):**
  1. **S2.1 — Model 2 (`models/d2_screen/` or `models/screen/`) & observer (`strong-implementer`):** Write TLA+ Model 2 (revision monotonicity, screen load, stale Game header, dialog Saving state as server sees it), verify with TLC, and wire observer hooks in `internal/application/revision` & HTTP screen handlers.
  2. **S2.2 — Screen, layout, debug & error-handling parity (`implementer`):** Port remaining `screen/`, `layout/`, `debug/`, `bootstrap/` handlers and per-part error rendering (`fable-audit 02`, `nuance-audit 03`, `retro 225` static-route shadowing check).
  3. **S2.3 — 43 server scenarios, `rapid` sequence & trace logs (`implementer`):** Add the 43 tagged scenario tests (`screen`, `changes`, `dashboard`), `rapid` revision/stale-header sequence test, emit Model 2 trace logs under `models/*/logs/`, and remove covered skips from `skips.go`.

### Ticket 06 — S3: Retry, Swipes, Impersonate & Story Edits (`Blocked by: 04`)

- **Scope:** 67 server + 1 browser (`actions` 16, `swipe_new` 30, `swipe_switch` 6, `story_log` 15, `browser_swipes` 1); ~150 Go lines; group (i): `invariant-audit 09`.
- **Sub-slices (3):**
  1. **S3.1 — Domain/application Retry, Swipes, Impersonate, Guide & Story Edits (`strong-implementer`):** Implement Swipe creation/switch, Retry (including opening Narration), Impersonate, Guide, and message edit/delete rules (`invariant-audit 09` empty text), plus byte-for-byte `promptproof` fixtures for Retry, Impersonate, and Guide.
  2. **S3.2 — HTTP handlers, templates & `rapid` Swipe invariant test (`implementer`):** Wire `history/` and `actions/` routes/templates; add `rapid` sequence test proving Swipe invariants (one Swipe per Scenario, active Swipe index).
  3. **S3.3 — 67 server scenarios + 1 browser scenario (`implementer`):** Cover `actions`, `swipe_new`, `swipe_switch`, `story_log` scenarios; replace `AllSkips` blanket browser skip with explicit browser-spec entries in `skips.go` and add `tests/browser/swipes.spec.ts` (`browser_swipes` SCENARIO 1).

### Ticket 07 — S4: Settings, Providers & LLM Messages (`Blocked by: 04, 06`)

- **Scope:** 61 server + 7 browser (`settings` 48, `llm_messages` 13, `browser_settings` 5, `browser_llm_messages` 2); ~710 Go lines; group (i): `pending 101`, `retro 232`, `fable-audit 06`.
- **Sub-slices (3):**
  1. **S4.1 — Settings, Connections, LLM recorder & `.env` path rules (`strong-implementer`):** Port `settings_service`, `connection_test_service`, `llm_recorder`, and `.env` loading (proved on Linux + unit tests for Windows path rules); wire through D2 `sqlite`/`memstore`.
  2. **S4.2 — Provider families & model workarounds (`strong-implementer`):** Port all Rust provider families and model workarounds (each citing its recorded answer per `retro 232`; `pending 101` Ollama window handling; `fable-audit 06`), with byte-for-byte HTTP payload proof tests against recorded Rust requests.
  3. **S4.3 — HTTP tabs + 61 server & 7 browser scenarios (`implementer`):** Wire Settings & LLM Messages tabs/templates, add `rapid` sequence test for Settings/Connections mutations, add 61 server scenarios and 7 Playwright tests (`browser_settings`, `browser_llm_messages`).
- **After S4 merges:** Run **Checkpoint 2** (Section 5).

### Ticket 08 — S5: Games, Narrator Mode, Reset & Game Life (`Blocked by: 05, 07`)

- **Scope:** 45 server + 18 browser (`games` 35, `narrator_mode` 3, `reset` 7, `browser_games` 18); Model 3 (Game life) TLA+ + trace validation; ~480 Go lines.
- **Sub-slices (3):**
  1. **S5.1 — Model 3 (`models/game_life/`) & observer (`strong-implementer`):** Write TLA+ Model 3 (create, switch, delete, reset interleaved with a running Job), verify with TLC, wire observer hooks.
  2. **S5.2 — Games tab, IF mode, Reset & Author's Note (`strong-implementer`):** Port create/switch/delete/reset, Game settings Save, Author's Note, Saved Games pager, name uniqueness, Scenario defaults, and Interactive Fiction mode inheritance; add byte-for-byte `promptproof` for an IF Game.
  3. **S5.3 — 45 server + 18 browser scenarios + Model 3 trace logs (`implementer`):** Add server scenarios, `rapid` Game-life sequence test emitting Model 3 trace logs, and `tests/browser/games.spec.ts` (18 scenarios).

### Ticket 09 — S6: Options & the Dock (`Blocked by: 06`)

- **Scope:** 30 server + 12 browser (`options` 30, `browser_options` 5, `browser_slash_menu` 7); ~90 Go lines; group (i): `pending 86` (dock sequence tests).
- **Sub-slices (2):**
  1. **S6.1 — Options Agent, Dock model & `promptproof` (`strong-implementer`):** Port Options Agent + Dock persistence; prove Options prompt byte-for-byte; prove Options arriving after Send is free via Model 1 trace validation; add `rapid` dock sequence tests (`pending 86`).
  2. **S6.2 — HTTP handlers + 30 server & 12 browser scenarios (`implementer`):** Wire dock/options routes and templates; add 30 server scenarios and 12 Playwright tests (`browser_options`, `browser_slash_menu`).

### Ticket 10 — S7: Browser Shell Parity (`Blocked by: 05, 08, 09`)

- **Scope:** 126 browser scenarios (`browser_dashboard` 64, `browser_screen` 41, `browser_story_log` 21), 16-part DOM parity against Rust, long-story `goldmark` vs `pulldown-cmark` markdown parity; ~300 Go lines of fixes.
- **Sub-slices (4):**
  1. **S7.1 — `browser_screen` (41 scenarios) (`implementer`):** Port remaining 41 Playwright tests on virtual clock with scripted fake text checker; fix any Go template/handler parity bugs exposed.
  2. **S7.2 — `browser_dashboard` Part 1 (scenarios 1–35) (`implementer`):** Port first half of remaining dashboard browser scenarios + fixes.
  3. **S7.3 — `browser_dashboard` Part 2 (remaining ~29) & `browser_story_log` (21) (`implementer`):** Finish remaining dashboard and story-log Playwright tests + fixes; remove covered browser specs from `skips.go`.
  4. **S7.4 — 16-part DOM diff & long-story markdown parity (`strong-implementer`):** Write a reproducible comparison check diffing all 16 screen parts rendered by Go vs Rust for one Game (normalizing only expected dynamic IDs/nonces if any) and comparing `goldmark` vs `pulldown-cmark` on a multi-turn story; fix every real mismatch or document spec-vs-Rust disagreements in `docs/fit-notes.md`.

### Ticket 11 — S8: Story Memory & Lorebook (`Blocked by: 06`)

- **Scope:** 43 server scenarios (`story_memory` 43); ~400 Go lines; group (i): `invariant-audit 04, 19`, `retro 212`.
- **Sub-slices (3):**
  1. **S8.1 — Domain models, history cut, token budget & sanitizing (`strong-implementer`):** Port `lorebook`, `memory_entry`, `history_cut`, `lore_placement`, `story_memory` prompt builders; apply `invariant-audit 04, 19` and `retro 212`; add thorough `rapid` property tests covering history cut, token budget overflow, and `{{...}}` sanitizing (closing the 72 `gremlins` prompt-assembly mutant gap).
  2. **S8.2 — Memory writer agent & byte-for-byte `promptproof` (`strong-implementer`):** Port memory writer agent and Job integration; prove memory writer, keyed Lorebook placement, Author's Note, and budget-overflow history cut byte-for-byte against recorded Rust requests.
  3. **S8.3 — HTTP & 43 server scenarios (`implementer`):** Wire story memory routes/templates and cover all 43 `story_memory.md` scenarios.

### Ticket 12 — S9: Triggers, Rooms & Objectives (`Blocked by: 06`)

- **Scope:** 19 + 8 = 27 server + 2 browser (`retrigger` 9, `room` 10, `objectives` 8 from `new-worlds`, `browser_room` 2); ~400 Go lines (+Objectives delta); group (i): `invariant-audit 01`, `pending 86` (added Rooms walk-back).
- **Sub-slices (3):**
  1. **S9.1 — Triggers, CardChanges, Rooms & `room_context` (`strong-implementer`):** Port trigger evaluation in Input-writing Job, event Narration (`promptproof` byte-for-byte), CardChanges, Retrigger (no state rollback), Room change (zero model call), and added-Rooms walk-back (`invariant-audit 01`, `pending 86`), plus `rapid` Room/Trigger sequence test.
  2. **S9.2 — Objectives (`docs/specs/objectives.md`, 8 scenarios) (`strong-implementer`):** Port Objective progression (current `<Objective>` block + plan lead-in after `</AuthorsNote>` before `<WritingStyle>`, Quantifier `done when`, Trigger `done_by`, Impersonate exclusion, `GET /debug/state` objective key & Narration count) with `promptproof` verification and 8 tagged scenarios.
  3. **S9.3 — HTTP handlers + 19 server & 2 browser scenarios (`implementer`):** Wire `chat_window`/room/retrigger handlers and cover `retrigger` (9), `room` (10), and `browser_room` (2).

### Ticket 13 — S10: Prompt Presets (`Blocked by: 07`)

- **Scope:** 43 server + 2 browser (`prompt_presets` 43, `browser_prompt_presets` 2); ~330 Go lines; group (i): `invariant-audit 08`.
- **Sub-slices (2):**
  1. **S10.1 — Preset service, copy-on-edit & byte-for-byte preset `promptproof` (`strong-implementer`):** Port `prompt_preset_service` over D2 read-only shipped presets + user copies (`invariant-audit 08` deleted-preset race); prove every shipped preset renders identical prompt bytes to Rust for one Game of each Narrator Mode; add `rapid` sequence test.
  2. **S10.2 — HTTP tab + 43 server & 2 browser scenarios (`implementer`):** Wire Prompt Presets tab/builders and cover 43 server + 2 Playwright scenarios.

### Ticket 14 — S11: Rewrite & Drafts (`Blocked by: 06, 13`)

- **Scope:** 44 server + 14 browser (`rewrite` 44, `browser_rewrite` 14); ~180 Go lines; group (i): `pending 94`.
- **Sub-slices (3):**
  1. **S11.1 — Draft Job, Rewrite prompt & trace validation (`strong-implementer`):** Wire Draft Job into D1's busy-state draft slot; prove Rewrite prompt byte-for-byte (`promptproof`); add Model 1 trace validation covering Stop at each model call of a Draft Job.
  2. **S11.2 — HTTP handlers + 44 server scenarios & `rapid` test (`implementer`):** Wire `rewrite/` handlers/templates, `rapid` draft-lifecycle sequence test, and 44 server scenarios.
  3. **S11.3 — 14 browser scenarios (`implementer`):** Add `tests/browser/rewrite.spec.ts` on Playwright virtual clock (verifying `pending 94` flake is gone). Note: the owner's manual Rewrite-panel use check (`port-plan.md:231`) can run during S15's 30-min play session so S11/S12 stay AFK (Open Decision 3).

### Ticket 15 — S12: Autoplay (`Blocked by: 06, 14`)

- **Scope:** 32 server + 8 browser (`autoplay` 32, `browser_autoplay` 8); ~80 Go lines.
- **Sub-slices (2):**
  1. **S12.1 — Autoplay runner & trace validation (`strong-implementer`):** Wire Autoplay over D1 busy-state run hold between Jobs (Stop, turn budget, accept-time read fault), add `rapid` Autoplay sequence test and Model 1 trace logs.
  2. **S12.2 — HTTP handlers + 32 server & 8 browser scenarios (`implementer`):** Wire `autoplay/` routes/templates, 32 server scenarios, and 8 Playwright scenarios.

### Ticket 16 — S13: World, Character, Persona & Trigger Editors (`Blocked by: 04, 07`)

- **Scope:** 64 server + 16 browser (`worlds` 24, `characters` 18, `personas` 14, `triggers` 8, + 4 browser files = 16); ~1,420 Go lines; group (i): `invariant-audit 02`.
- **Sub-slices (4):**
  1. **S13.1 — World editor, validation & Rust-era World load (`strong-implementer`):** Port `world_catalogue`, `card_validation` (`invariant-audit 02`), `card_copy`, copy-on-edit over D2 shipped Worlds, Rust-era World file load test, HTTP handlers, 24 server + 4 browser scenarios.
  2. **S13.2 — Character editor & Portrait upload/image security (`strong-implementer`):** Port `character_catalogue`, `image_catalogue`, `portrait_upload`, image path traversal/validation tests, HTTP handlers, 18 server + 6 browser scenarios.
  3. **S13.3 — Persona editor (`implementer`):** Port `persona_catalogue`, HTTP handlers, 14 server + 4 browser scenarios.
  4. **S13.4 — Trigger editor & `rapid` copy-on-edit/tombstone test (`implementer`):** Port `trigger_view`, HTTP handlers, `rapid` sequence test over edit/copy/delete/restore of shipped cards, 8 server + 2 browser scenarios.

### Ticket 17 — S14: Text Check (`harper-ls`) & Windows `.exe` (`Blocked by: 06`)

- **Scope:** 6 server scenarios (`actions` 36–40, 43); ~90 Go lines + supervisor + `scripts/release.sh`. Note [K]: `harper-ls` is not installed on `minipc` `PATH` today, so S14 fetches the pinned `v3.4.0` archive into a non-tracked location (e.g. `~/.local/bin` or `mise.toml`) for tests.
- **Sub-slices (2):**
  1. **S14.1 — Supervised `harper-ls` 3.4.0 adapter & 6 server scenarios (`strong-implementer`):** Implement `TextChecker` stdio LSP supervisor (lookup order: `os.Executable()` dir then `PATH`, warm-up check on start, one document URI per mode, restart on crash, spec-worded failure line when missing/crashed); install pinned `harper-ls` 3.4.0 locally (never committed to Git); pass `actions` 36–40, 43 against real `harper-ls` 3.4.0.
  2. **S14.2 — `scripts/release.sh` & Windows `.exe` packaging (`implementer`):** Download/unpack Windows `harper-ls-x86_64-pc-windows-msvc.zip` and Linux archive, pin sha256 checksums in `scripts/release.sh`, cross-compile `chronicler.exe`, bundle `chronicler.exe` + `harper-ls.exe`, and prove Linux packaged folder + Windows build artifacts.

### Ticket 18 — T: `chronicler export` & Trial/Eval Tools (`Blocked by: 03, 11`)

- **Scope:** ~150 Go lines + Python changes in Rust repo (`scripts/trial.py`, `scripts/blind_playtest.py`, `scripts/eval/`).
- **Sub-slices (2):**
  1. **T.1 — Go `chronicler export --db <path> --game <id>` CLI (`strong-implementer`):** Implement read-only JSON export command in `cmd/chronicler` over D2 `ExportGame` (verified against `docs/storage-spec.md` §Export contract) + CLI integration tests in Go repo.
  2. **T.2 — Dual-mode Python trial/eval tools on Rust branch (`strong-implementer`):** In a linked Rust worktree (`go-port/18-trial-export`), update `scripts/trial.py` (`run`, `resume`, `rebuild`, `compare`), `scripts/blind_playtest.py`, and `scripts/eval/case_builders.py` to read via `chronicler export` and configure Connections via Settings HTTP routes when targeting Go, while preserving Rust-server compatibility until the switch. Run Python tests and verify identical trial packs on one recorded Game (Rust vs Go). Hold on pushed branch until owner approves Rust `main` merge (unless pre-approved in Open Decision 4).

### Ticket 19 — S15: Parity Close & Switch (HITL Gate, `Blocked by: 01`–`18`)

- **Sub-slices (2 autonomous prep + 1 HITL close):**
  1. **S15.1 — Automated parity & public-readiness audit (`strong-implementer`):** Verify `skips.go` has zero unapproved skips (every scenario of all 43 spec files covered or owner-approved), close every remaining gap in `LP/assets/first-slice-fit-report.md` §7, run `scripts/public_check.sh --history`, and run full `./scripts/gate.sh` + final 100% speed measurement (confirm median <= 30 s).
  2. **S15.2 — Live checks (`coordinator`):** Run Windows `.exe` + `harper-ls.exe` mock smoke check (or prepare exact bundle for owner on Windows per `port-plan.md` Q6), drive a real-model play session in Chrome DevTools (`chronicler-ui-investigator`), and record evidence + list of Worlds needing public-origin confirmation (`Redmist Estate`, `Death Flag` per `map.md:36`).
  3. **S15.3 — Owner gate (HITL):** Present skip list, `fit-notes.md` summary, `public_check.sh --history` result, and live session evidence; owner runs 30-minute play session and authorizes the switch.

---

## 5. Checkpoints, Speed Measurements, and Hard Tripwires

### Planned Checkpoints

| Checkpoint | When | Protocol (reusing `LP/assets/first-slice-measure/`) | Stop numbers (`port-plan.md` §4.2) |
|---|---|---|---|
| **Checkpoint 1 (50% re-measure)** | Immediately after **Ticket 04 (S1)** merges | Create 3 warm worktrees at `/tmp/research/chronicler-go-wt{1,2,3}` at Go `main`; verify slots free & no `rustc`; run `quick_check.py` + `stats.py` (1-copy then 3-copy), plus `golangci-lint run ./...` and `tlc_check.sh` timings; recount Go vs Rust prod lines, test binaries, and SQLite-linked binaries. | 3-copy all-tests median **> 25 s**, OR shared-type (`ident`) slowest run **> 40 s**, OR total line estimate shifts **> 15%** from 15.9k. |
| **Checkpoint 2 (75% measure)** | Immediately after **Ticket 07 (S4)** merges | Same protocol as Checkpoint 1; verify all 6 levers (`port-plan.md` §4.3) are active. | 3-copy all-tests median **> 30 s**, OR total line estimate shifts **> 15%**. |
| **Checkpoint 3 (Switch gate)** | **Ticket 19 (S15)** | 0 unapproved skips, full gate green, 100% median <= 30 s, `public_check.sh --history`, real-model Chrome evidence, Windows mock `.exe` check, owner 30-min play session. | Owner approval required before switching default repo or making Go repo public. |

Note on `quick_check.py` [K]: `CG_EDITS` in `work/_closed/language-port/assets/first-slice-measure/quick_check.py:121-153` targets `internal/domain/world/world.go`, `internal/adapters/http/server/images.go`, `internal/adapters/http/render/templates/sidebar.html`, and `internal/domain/ident/ident.go` (using `var quickCheckSink string` + `init()`). Verify those 4 paths still exist after S1 before running the batch.

### Five Hard Automatic Tripwires (Stop & Ask Owner Immediately)

An autonomous run MUST pause and message the owner if any of these fire:

1. **Checkpoint stop number or >15% line-ratio drift** at Checkpoint 1 or 2 (bring the full measurement, slowest packages, and unused levers).
2. **TLC counterexample exposes a spec gap where Rust behaviour looks wrong or conflicts with an owner rule** (`map.md:20`). (If Rust cleanly implements an unstated rule, document it on a Rust branch and flag it rather than guessing.)
3. **`promptproof` byte mismatch where the Rust prompt bytes look buggy.** Default rule: match Rust prompt bytes exactly; only pause if Rust itself appears broken.
4. **A settled `language-port` decision looks wrong**, or a new `docs/fit-notes.md` disagreement cannot follow the default rule (Rust bytes for prompts, spec for everything else).
5. **Two-strike circuit breaker:** The same slice fails review or `./scripts/gate.sh` twice on the same root cause after a targeted fix attempt.

---

## 6. What Already Exists (Reuse Inventory) [K]

- **Go repo (`/workspace/chronicler-engine-go`, `main` at `5b45a73`):**
  - Gate & edit loop: `scripts/gate.sh`, `scripts/changed.sh`, `scripts/tlc_check.sh`, `scripts/trace_to_tla.py`, `scripts/public_check.sh`, `scripts/sync_shared.py`, `scripts/browser_slot.py`, `tests/browser/run.py`.
  - Guardrails: `internal/guardrails/{imports.go,budget.go,hygiene.go,speccov.go,skips.go,shared.go,repo.go}` (all run inside `go test -race ./...`).
  - D1 contract, model & suite: `internal/application/jobspec`, `internal/testkit/{jobkit,jobcheck,jobflows,jobgate,jobrec,jobsends,jobsuite,jobtlc,tracelog}`, `models/d1/`, plus Design B code on pushed branch `go-port/02-d1-judge-opus` (`dbbc22f`).
  - D2 contract & suite: `internal/application/storespec`, `internal/testkit/{storekit,storecases,storesuite}`, `docs/storage-spec.md`, `docs/design.md` §9, plus candidate code on pushed branches `go-port/03-d2-judge-sonnet` (`417cde3`), `go-port/03-d2-judge-glm` (`e317d02`), `go-port/03-d2-judge-deepseek` (`7371ddb`).
  - Prompt proof harness: `internal/promptproof/promptproof_test.go`.
  - Standards & glossary: `CODING_STANDARDS.md`, `CONTEXT.md`, `AGENTS.md`, `docs/design.md`, `docs/fit-notes.md`.
- **Rust repo (`/workspace/chronicler-engine`, `main` at `970658c9`):**
  - Speed measurement harness: `work/_closed/language-port/assets/first-slice-measure/{quick_check.py,stats.py}`.
  - Authoritative plan & design inputs: `work/wayfinder-maps/go-port/assets/{port-plan.md,d1/target-design.md,d1/compare-slice1.md,d2/target-design.md,d2/compare-slice1.md}`.
  - Open build tickets: `work/wayfinder-maps/go-port/issues/04-*.md` through `19-*.md`, plus retro prerequisites `235` and `236`.

---

## 7. Not in Scope

- **Group (ii) post-switch features** (`port-plan.md` §5): streaming Narration, per-tab Games, Autoplay run history, new dashboard redesign, art-from-code, Jev quantifier, optional game rules, etc.
- **Reopening settled `language-port` decisions** (`LP/issues/04`, `07`, `09`) or D1/D2 target designs unless a hard tripwire fires.
- **Copying `work/` records, tickets, or workflow skills into `/workspace/chronicler-engine-go`** (strictly forbidden; enforced by `scripts/public_check.sh`).
- **Running more than 2 slices concurrently** or overlapping two TLC / Playwright runs on `minipc`.
- **Merging non-`work/` edits into Rust `main`** without explicit owner approval.
- **Executing the port inside this planning task:** this document is the plan; Batch 0 starts after owner sign-off.

---

## 8. Failure Modes & Mitigations

| Failure mode | How it shows | Mitigation in this plan |
|---|---|---|
| **Subagent context exhaustion (>200K tokens)** | Auto-compaction at ~512K drops constraints or causes drift. | Every ticket is decomposed into 2–5 bounded sub-slices (Section 4), each scoped to 1–3 packages or ~20–40 scenarios. Coordinator splits any sub-slice that grows unexpectedly. |
| **`shared.lock` merge collision** | Two parallel slices sync different Rust commits. | `sync_shared.py` runs serially on Go `main` only (between slices / at wave start), never inside two parallel branches. |
| **`skips.go`, HTTP route, or template table merge conflict** | Second parallel slice conflicts on Go `main` merge. | Parallel pairs touch disjoint domain/app packages; coordinator merges Go `main` into the second branch and re-runs `./scripts/gate.sh` before landing. |
| **Container OOM (8 GiB cap) from overlapping TLC/builds** | Killed Java/Go/Chromium process (`SIGKILL`). | Max 2 slices; never overlap `gate.sh` or `tlc_check.sh`; Playwright always goes through `tests/browser/run.py` (`browser_slot.py` 1-slot flock). |
| **`new-worlds` spec/data drift in Rust `main`** | `sync_shared.py --check` reports new files/scenarios (already 36 files & `objectives.md` today). | S1 absorbs the 36-file sync immediately (skipping `objectives.md` for S9); each later slice checks drift at start and absorbs/routes new scenarios explicitly. |
| **`budget.go` 3,000-line test cap or `imports.go` allowlist failure** | `go test ./internal/guardrails` fails mid-slice. | Per-feature packages under `internal/scenarios/<area>/` stay under 3,000 test lines; S1 updates `imports.go` for `sqlite/` and each slice adding `rapid` updates the allowlist deliberately. |
| **`public_check.sh --history` failure at S15** | Private path, ticket word, or `.rs` reference in an earlier Go commit message. | Early prototype commits already contain historical hits (`public_check.sh --history` verified 2026-12-20), so S15 will use `port-plan.md` Q4's approved single-clean-commit public export. Keeping tracked files 100% clean every slice (`gate.sh`) and using clean branch names (`slice/sN-*`) ensures the public export passes with 0 findings. |
| **Flaky Playwright test under virtual clock** | Intermittent failure in `tests/browser/run.py`. | Re-run targeted spec with `--repeat-each=3` under `browser_slot.py`; fix root timing/DOM race rather than retrying blindly; 2-strike breaker escalates persistent flakes. |
| **Non-`work/` Rust edits blocked on approval (Slice T, `roadway_domains.json`, spec backfills)** | Autonomous session cannot merge to Rust `main`. | Keep non-`work/` Rust edits on a pushed branch (`go-port/18-trial-export`, etc.) and let all Go slices keep moving; owner approves merge at checkpoint (or pre-approves in Open Decision 4). |
| **Silent drift from Rust prompts or spec intent** | Go passes its own tests while breaking real play or evals. | Outside checks on every slice: byte-for-byte `promptproof`, TLC trace validation for all 3 models, `storesuite` + `rapid` differential tests, 16-part DOM + markdown parity in S7, real-model Chrome session in S15. |

---

## 9. Open Decisions for Owner (Before Launching Batch 0 / Batch A)

1. **Batch 0 + Batch A launch:** Approve starting Batch 0 (fix retro `235` & `236`, prune stale worktrees) immediately followed by Batch A (Ticket `04` S1)?
   - *Option A (Recommended):* Yes — fix `235`/`236` and start S1 right away.
   - *Option B:* Hold until we adjust the batch/slice structure first.
2. **Checkpoint 1 behaviour (after S1):** If Checkpoint 1 passes all stop numbers (3-copy median <= 25 s, shared-type max <= 40 s, line drift <= 15%), should an autonomous `/goal` run auto-continue into Wave 2 (`05` S2 + `06` S3) and log the report, or pause for your review even when green?
   - *Option A (Recommended):* Auto-continue when every stop number is green (and still hard-pause if any stop number or tripwire fires), leaving the full Checkpoint 1 report in `map.md` and `04`'s Answer.
   - *Option B:* Hard-pause after S1 even when green so you inspect the post-rework Go codebase before Waves 2–7 run unattended.
3. **S11 (Rewrite) manual play check (`port-plan.md:231`):** `port-plan.md` puts the owner's manual Rewrite-panel use check inside S11, which would block S12 (Autoplay) until you test it manually. Should we defer that manual play check into S15's 30-minute play session so S11 and S12 complete unattended?
   - *Option A (Recommended):* Defer the manual use check to S15; S11 still proves Rewrite byte-for-byte (`promptproof`), Draft Job trace validation, and all 58 automated scenarios (44 server + 14 browser).
   - *Option B:* Pause before closing S11 so you test Rewrite manually before S12 starts.
4. **Non-`work/` Rust repo edits during unattended runs** (Ticket `18` Slice T edits `scripts/trial.py`, `scripts/blind_playtest.py`, `scripts/eval/`; optional `data/prompt_presets/options/roadway_domains.json`; any TLC-discovered `docs/specs/*.md` backfill):
   - *Option A (Recommended):* Keep all non-`work/` Rust edits on pushed branches in linked Rust worktrees (never commit to Rust `main` unattended) and present them for your merge approval at the next checkpoint / S15.
   - *Option B:* Pre-approve committing `data/prompt_presets/options/roadway_domains.json` (`"is_default": true`) and/or Slice T `scripts/` to Rust `main` after passing `python build.py` + review.
5. **New `docs/specs/objectives.md` (8 scenarios merged from `new-worlds`) & S13 (World editors):**
   - Confirm assigning `docs/specs/objectives.md` to **S9 (Triggers & Rooms)**, and confirm whether **S13 (World editors, ~1,420 Go lines / 80 scenarios)** stays before the switch (last AFK wave, as approved in `port-plan.md` Q1) or moves after the switch.
   - *Option A (Recommended):* Assign `objectives.md` to S9, and keep S13 before the switch in Wave 7 (last AFK wave).
   - *Option B:* Assign `objectives.md` to S9, and move S13 after the switch to reach S15 faster.
