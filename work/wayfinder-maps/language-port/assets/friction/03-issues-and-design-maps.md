# Friction points from the issue tracker, design maps and current tree

Scope: `work/issues/`, the closed and open wayfinder maps, and the current code shape where a
claim needed checking (2026-12-19). Claims are marked **known** (read in the tree/records),
**inferred**, or **guessed**. Line counts and ticket facts are known unless marked.

## Summary (5 lines)

1. The highest-cost friction is the concurrency/state model: one `GameWriter`/`JobWriter` gate
   carries Job holders, tail jobs, early Send, Autoplay runs, drafts, Settings locks and failure
   lines, and every feature adds another special case there.
2. Verification is a second architecture: a manually maintained TLA+ model (1,015 lines plus
   758 mutant lines) with per-function hash upkeep, a bespoke spec-scenario validator (813
   scenarios), 5.4k lines of AST guardrails, and a 78.5k-line Rust test suite for 38k production lines.
3. The screen is still a 1 s poll + revision stamp + full-fragment Idiomorph morph; streaming,
   fine-grained updates and multi-tab Games are held back behind that protocol.
4. Storage is one SQLite connection behind one process-wide `Mutex`, with a 16-step migration
   ladder that also rewrites shipped seed data in user databases; Swipe state is duplicated JSON
   per Swipe, and World edits are whole-row read-modify-write (one race still open).
5. Rust's build cost/memory is real (it triggered the port), but many other frictions are the
   repo's design and process, not Rust: they carry over to Go unless the port redesigns them.

---

### F1. One gate/Job choke point owns all per-Game concurrency
- **What:** All writes for a Game go through `GameWriter`/`JobWriter` under a private `BusyRegistry` mutex, which must also model Job holders, an active Job, a tail of post-Quantifier Jobs, early Send (`send_free`), Autoplay runs, Draft jobs, settings locks, pending rows, failure lines and Options fences. Every new turn-flow feature lands here and multiplies the orderings that must stay correct.
- **Category:** D
- **Evidence:** `src/application/generation/gate/` (1,932 lines including tests: holder.rs 249, job_writer.rs 516, game_writer.rs 288 + submodules, registry.rs 82); `src/application/pipeline/job.rs` (1,201 lines); issue `97-refactor-split-gate-rs-behind-one-game-writer.md` (gate grew 943→1,600 lines in 34 commits in 14 days); issue `99-refactor-one-holder-shape-for-the-gate.md` (four nested holder types fold to one `Holder { run, active, tail }`); turn-flow map tickets 04–10.
- **How often / how costly:** Constant. The 14-day review made `gate.rs` its only P1 across every reviewer; the splits (97, 99) were still being merged 2026-12-17. Bug tickets from this area include 12, 13, 15, 18, 29, 54, 69, 85 and the whole turn-flow map.
- **Status today:** Partly fixed. `gate/` is split into files and Holder was reduced to one shape (issue 99, 2026-12-17); `BusyRegistry::hold` is still the one lock and every function's hash is tracked by verify-gate (`coverage.toml`).
- **If ported as-is to Go:** Carries over and gets worse. Go hides no shared state and has no exhaustive switch; the first Go slice had a single global lock held across store I/O and a panic inside `Hold.do` never unlocked it (first-slice-fit-report.md §2).
- **Ideal design (infinite time):** One per-Game command queue/actor with immutable Swipe state and id-tagged commands; the Job is a data-described plan run by one loop, and tail/early-Send/Autoplay are scheduling states in that queue, not extra holder shapes.

### F2. TLA+ verify-gate is a hand-synced second source of truth
- **What:** A TLA+ model with TLC checks the gate in every reachable order, and an agent must manually edit the model, its mutants and diagrams, then record function hashes, whenever a covered function changes. It ships with a JDK/TLC toolchain through `mise`, and `build.py` prints a staleness warning at the end of every run.
- **Category:** T
- **Evidence:** `.agents/skills/verify-gate/SKILL.md` (205 lines, 30+ rules table); `model/VerifyGate.tla` (1,015 lines); `model/mutants.toml` (758 lines); `coverage.toml` (179 lines, function hashes); `scripts/verify_coverage.py` (474 lines); `build.py:1685-1717` (`_staleness_lines`); `work/_closed/statechart-models/map.md` (mise pins: 610 MB disk, TLC 550 MiB peak, 21–35 s per check); `work/_closed/state-machines-next/map.md` ("the test machinery ... has no disposition outside").
- **How often / how costly:** Every change to a listed function triggers a maintain pass and re-record; every build shows warnings if stale. Two closed maps plus the open invariant-audit map all route changes through it. The model itself duplicated rules already in `docs/specs/` (e.g. 15 rules and 18 mutants at first, later 30+ rules).
- **Status today:** Open/accepted with a reason. Owner kept the skill on 2026-11-08 (`statechart-models` ticket 04); no known breaks today.
- **If ported as-is to Go:** Carries over: the TLA+ model is language-neutral, so the upkeep and toolchain costs stay, and a fresh Go port would have to re-record hashes and reconcile the model against new code.
- **Ideal design (infinite time):** Keep a formal model only for the concurrent protocol, and tie it to code automatically (trace validation or generated ordering tests); let ordinary tier-1 tests cover state rules so no agent manually re-hashes functions.

### F3. Spec-scenario ↔ test contract is enforced by a bespoke regex validator and comment tags
- **What:** Every behaviour is supposed to have a numbered scenario in `docs/specs/*.md` and exactly one tagged test (`// [spec.md] SCENARIO: N.N`). A 458-line Python script scans prose and test comments to enforce numbering, one-to-one coverage, tag surfaces and citations; the rule plus its exemptions are a long section of `tests/STRATEGY.md`.
- **Category:** T
- **Evidence:** `scripts/validate_feature_spec.py` (458 lines; regexes at 46-52, 279-303); `docs/specs/` (42 files, 10,940 lines, 813 scenarios); `tests/STRATEGY.md:160-250`; `docs/specs/screen.md` (442 lines, 32 scenarios); maps `http-test-spec-mapping`, `test-strategy-execution`, `test-suite-lean`.
- **How often / how costly:** Constant review friction: scenario renumbering, surface rules, exemptions, quarantine ratchet, code fences and "used twice" errors consumed three maps and several cleanup tickets (`11-spec-restructure-http-observable-only`, `20-drain-requires-migration-quarantine`, test-suite-lean tickets 08–12). 813 scenario numbers are cited in source comments, docs and tests and go stale (`scripts/validate_docs.py:140` has a citation check).
- **Status today:** Open, accepted. Contract enforced by `spec-coverage` in the gate; quarantine drained; 1:1 tags.
- **If ported as-is to Go:** Carries over; the check is language-neutral but the comment-tag convention and 813 numbered IDs are extra machinery the new repo must maintain.
- **Ideal design (infinite time):** Make specs executable or derive test names/IDs from one machine-readable source; colocate each scenario with its test (or one file per feature) instead of hand-numbered IDs duplicated in Markdown and comments.

### F4. The test suite is a parallel architecture to the product
- **What:** Rust tests total 78.5k lines against 38.2k production lines, split into unit, HTTP tier 1, two browser stub/full-stack tiers, storage, bootstrap, guardrails, infrastructure, LLM and Python/Pi suites. Tests rely on hand-written fakes at ports (mockall rejected), a 554-line `ScriptedModel`, large `test_support`/`test_utils` layers, exception tables and legacy lists.
- **Category:** T
- **Evidence:** line counts: `src/` non-test 38,231, `*_tests.rs` 20,653, `tests/` 78,534; `src/test_support/scripted_model.rs` (554); `tests/test_utils/` (16,489 across files, `stub_server.rs` alone 2,081); `tests/STRATEGY.md` (250 lines, "Unit-test exceptions" table); map `test-strategy-execution` ("no mockall — hand-written fakes"; component tier dissolved).
- **How often / how costly:** Every behaviour change lands in several tiers and must satisfy placement rules; multiple maps rewrote strategy (`test-strategy-execution` closed, `enforce-test-pairing` closed, `test-suite-lean` closed 2026-12-17, `ui-verification-redesign` closed). The first Go slice deliberately reads from `docs/specs/` rather than porting these tests.
- **Status today:** Accepted design ("spec tests are the main layer", owner 2026-12-13); ongoing pruning.
- **If ported as-is to Go:** Carries over in shape, but Go's faster test cycle makes it much cheaper per run; porting 78k lines of Rust tests is not needed if the Go repo writes tests from specs.
- **Ideal design (infinite time):** One behaviour-level suite per surface with a few table-driven cases, and test helpers built around the real HTTP API; unit tests only where fuzzing/properties need them.

### F5. Screen sync is polling + revision stamp + full-fragment morph
- **What:** Every mutation returns status only; the page polls `GET /changes` every second, compares a `server:revision` stamp, then asks `GET /screen?parts=<visible parts>` and morphs 16 server-rendered fragments into the DOM with Idiomorph callbacks, `data-keep` rules and focus/scroll preservation. Client state (tab, page, filters, selections) lives in DOM data attributes and sessionStorage.
- **Category:** D
- **Evidence:** `src/adapters/driving/http/screen/handlers/parts.rs:33` (16-part table), `screen.rs` (parts/rewrite_message/games_page/llm_game/worlds_selection query), `src/adapters/driving/http/utils/request_layers.rs` (`X-Revision`, `X-Chronicler-Game`); `assets/dashboard-screen.js` (516 lines; poll at ~380, morph at ~343); `docs/specs/screen.md` (442 lines, 32 scenarios); `work/_closed/dashboard-ui-review/map.md` and `dashboard-ui-review-phase2/map.md`; `work/wayfinder-maps/story-log/map.md` notes re-render cost.
- **How often / how costly:** Recurring UI defects: stale answers, lost typed text/edits during polls, focus jumps, stuck "Generating", story-log scroll position, 50-entry re-render. Two UI-review maps and dozens of issues (e.g. 10, 18, 30, 69, 70) came from swap/poll interplay. Every new screen part requires a table/guardrail/spec/test update (see `guardrails/mod.rs:480-700`).
- **Status today:** Open, accepted (working design). Revision stamps, `data-keep` and morph guards are hardened; turn-flow added `PendingTurn`/`draftGame` fixes.
- **If ported as-is to Go:** Carries over exactly; the Go port must reproduce the same stamps, part names and DOM-contract byte-for-byte, so all the polling/DOM-state complexity comes along.
- **Ideal design (infinite time):** Server push of small typed change events (SSE/WebSocket) keyed by Game revision; the client applies targeted updates and owns local draft state, with full-screen refetch as a fallback.

### F6. Rust build time and memory forced machine-wide slots and triggered the port
- **What:** Builds are slow and memory-heavy on the 3-CPU/8 GiB host, so the repo has a build slot, a browser slot, checkout locks, fair queueing, target-dir seeding, sccache/lld wrappers and timeout/retry policy. The owner's destination for the port is driven by these numbers.
- **Category:** R
- **Evidence:** `work/wayfinder-maps/language-port/map.md` (loop medians: test-pattern 28.6 s / p90 168 s, clippy 39 / 238, full gate 372; 3 agents pass numbers); `ENVIRONMENT.md` (8 GiB cgroup, `oom_kill` 26, build slot 1, browser slot 1); `scripts/machine_slot.py`, `scripts/build_slot_line.py`, `scripts/checkout_lock.py`; `work/issues/closed/53-*`, `54-*`, `55-*`, `68-*`; `.config/nextest.toml`.
- **How often / how costly:** Every edit/test cycle; the whole language-port map exists because of it. Multiple agents waited in line (waits up to 1,171 s recorded in retro 129). Full gate ~6 min median.
- **Status today:** Partly fixed by process (slot fairness, test runs outside slot) and superseded by the port decision; first Go slice passes all four pass numbers (`first-slice-results.md`: 1.42 s targeted, 17.2 s all, 0.42 GiB).
- **If ported as-is to Go:** Goes away by itself, mostly. Go compilation/memory are an order of magnitude lower, though the first slice showed linking dominates and big packages would regress; keep packages small and avoid one giant test binary.
- **Ideal design (infinite time):** Small packages with focused tests and `go test` caching, no shared build slots, no cross-checkout target seeding, linker-aware package boundaries.

### F7. SQLite is one connection behind a process-wide Mutex, with a 16-step migration ladder
- **What:** `DbPool` wraps a single `rusqlite::Connection` in `Arc<Mutex<Connection>>`, so every read and write of every Game serializes on one lock. The schema is maintained by `BASE_VERSION = 38` plus 16 handwritten migration steps (`schema.sql` 204 lines) and a `Tx`-per-Game transaction layer; every schema/seed change adds another step.
- **Category:** D
- **Evidence:** `src/adapters/driven/storage/db.rs:14-30` (`Arc<Mutex<Connection>>`, WAL, foreign_keys); `src/adapters/driven/storage/utils/plumbing.rs:24-95` (`BASE_VERSION`, `MIGRATION_STEPS` 39–54); `src/adapters/driven/storage/utils/schema.sql` (204 lines); `src/adapters/driven/storage/transaction.rs` (640 lines); `docs/diataxis/reference/storage.md:75`; issue `41-bug-the-probe-database-ran-a-draft-of-migration-step-35.md` (migration 35 draft ran on a probe DB); turn-flow ticket 10 ("bumped to migration 44 on merge").
- **How often / how costly:** Every feature adds a migration (16 since base 38; preset/seed rewrites at 41–46, 50–51). Dev/probe databases get migrated by unfinished branches (issue 41); version skew now refused only recently (issue 85). All storage I/O serializes behind one mutex; a panic in a closure had to be guarded with `unwrap_or_else(into_inner)` everywhere.
- **Status today:** Open/accepted. WAL kept (issue 38); newer-database refusal added 2026-12-12 (issue 85). Migrations remain append-only hand-written functions.
- **If ported as-is to Go:** Carries over partly. `database/sql` allows a connection pool and per-Game writer serialization without a global lock; the migration ladder and per-step functions still carry unless redesigned (`fit report`: review already found a panic on `Encode` and a missing `defer tx.Rollback()` in Go version).
- **Ideal design (infinite time):** Pooled WAL SQLite with short transactions and one writer per Game; a declarative schema (or generated migrations) with snapshot tests, no hand-patched seed data.

### F8. Per-Swipe state is a full JSON copy on every Swipe
- **What:** Every Swipe stores a complete `SwipeState` (movement/room, added rooms, present characters, encounters, fired triggers, loaded entries, held triggers, event record) as one JSON column. A generation first saves text and then updates state on the same Swipe; scrap/delete/Restore paths all hinge on which Swipe carries which state.
- **Category:** D
- **Evidence:** `src/domain/model/message.rs:23-34` (`Swipe { ..., state: SwipeState }`); `src/domain/model/state/swipe_state.rs:19-30` (fields); `src/adapters/driven/storage/transaction.rs:218-219` (`serde_json::to_string(&swipe.state)`); `src/domain/model/state/swipe_state_tests.rs` (195 lines); migration v28/v30 dropping saved Games in `work/_closed/rust-rebuild-build/map.md`; `work/_closed/turn-state-model/map.md` (rebuild around per-Swipe state).
- **How often / how costly:** The design was rebuilt once from Snapshots to per-Swipe SwipeState; it deleted saved Games historically (v28) and required migrations for shape changes (v29/v30, v49). Each Swipe stores redundant room/map/state data, and storage reads deserialize JSON per Swipe.
- **Status today:** Accepted (target design v2, owner 2026-10-14). Recent work flattened trigger context and room report (tickets R3/R4).
- **If ported as-is to Go:** Carries over; JSON blob columns are opaque to SQLite and remain hard to query/constrain, though Go's encoding is straightforward. If instead redesigned in Go, this is the best moment.
- **Ideal design (infinite time):** Store per-Swipe state as a small immutable event log or versioned value in one table keyed by `(message_id, swipe_index)`, derive current state, and make `SwipeState` changes additive with explicit migrations from one schema definition.

### F9. Browser tests depend on a hand-built stub server and a limited playwright-rs
- **What:** Browser verification is split into stub-server (tier 2) and full-stack (tier 3) tests sharing one Chromium per batch, with a ~2,000-line Rust stub server, canned/re-rendered fixtures, convergence and htmx-settle helpers, 25 ms polls, fixed waits and a vendored htmx/Idiomorph. `playwright-rs` 0.9 has missing/broken APIs (e.g. `route.fulfill` verified broken for status and body, no clock API).
- **Category:** T
- **Evidence:** `tests/test_utils/stub_server.rs` (2,081 lines) + `tests/test_utils/stub_server/` (game_views 257, handles 579, rewrite 381, worlds 678); `tests/test_utils/browser.rs` (603), `htmx_settle.rs` (306), `convergence.rs` (53), `wait.rs` (290); `tests/browser/support.rs` (218); `work/_closed/test-strategy-execution/issues/15-browser-missing-tests-impl.md` (route.fulfill broken); `work/_closed/ui-verification-redesign/map.md` (three tired, networkidle banned, settle gate); `work/issues/pending/94-*` (flake under load); `tests/browser/stub/runners.rs` (8 stub batches) and `tests/browser/runners.rs` (4 full-stack batches).
- **How often / how costly:** Browser tier time dominated the gate for months (maps record `browser` 200–305 s before batching; 49 cold Chromium launches at the 2026-12-13 review). Fixtures drift from templates (dashboard-ui-review ticket 50 "Render stub fixtures from templates"); flake tickets include 30 and 94.
- **Status today:** Partly fixed by heavy pruning and batching (2026-12-13..17), but the custom harness remains open and is a recurring source of maintenance.
- **If ported as-is to Go:** Carries over but can get easier: Go's own build/test speed makes full-stack tests cheaper, though Playwright for Go lags (map notes TS Playwright likely); the stub server only needs porting if the tier split is kept.
- **Ideal design (infinite time):** Test the JS directly against the real HTTP API for most behaviour; keep a small set of full-stack browser flows, use the real server with a scripted model instead of a second fixture server.

### F10. Custom syn guardrails encode architecture rules and constrain refactors
- **What:** 57 `check_*` functions and ~5.4k lines of AST/text guardrails encode layer boundaries, file ownership, name bans, forbidden constructs and JS/template rules. Some rows are literally by-file or by-function allowlists; when `gate.rs` was the only allowed writer file, single-file ownership became architectural law.
- **Category:** P
- **Evidence:** `tests/infrastructure/guardrails/` (18 non-test files, 57 `check_*` functions, 5,424 lines; `mod.rs` sweep registry ~206-420 lists 20+ rules; `walkers.rs` 627 lines; `walker_rows.rs`: BannedName rows 1/6/22, CallSite rows 3/13/19/20/21, `WRITER_FILE = gate/`, `JOB_STEP_RUNNER`; `core_boundaries.rs` 153 names gate; `regressions` in issues 24 severity, 25 anchor, 26 dead entries, 27 false audit claims); issue `97-refactor-split-gate-rs-behind-one-game-writer.md` explicitly cites guardrail rows as why gate.rs grew; issues `44`/`45` value audit.
- **How often / how costly:** Guardrail step 25–35 s mostly syn parsing (issue 44); audit deleted 9 rules and moved 10; `arch-lint 0.4.3` could not make an exception, forcing `tests/` exclusion in `arch-lint.toml:14`; rule violations added work to many maps (`enforce-test-pairing`, `inherent-impl-locality`, `test-strategy-execution`).
- **Status today:** Partly fixed by the 2026-11-29 value audit (rules deleted/moved, parse-once sweep) and by splitting gate into a folder with named files; still 57 checks.
- **If ported as-is to Go:** Must be rewritten (`go/parser`/`go/analysis`); the first slice's guardrails are ~1k lines vs 5.4k here, but several Rust rules weaken (no exhaustive enum, no per-variant doc, etc.). Rewriting 57 rules as-is carries the cost; dropping rules is plausible.
- **Ideal design (infinite time):** Package boundaries + Go's `internal` + a handful of dependency checks enforced by the build, plus a short list of name/ownership rows only where tests catch a real regression.

### F11. Prompt assembly is a large hard-coded layered string builder
- **What:** `PromptAssembler` stacks XML-tagged sections (system, World, Character cards, lore placement, story memory, history, closing blocks, Guide, PlayerInput, Rewrite closing block), resolves template macros, sanitizes input, applies `token_budget` estimates, and applies provider workarounds (`single_user_message` merges everything into one user message; `<br>` cleanup). Most block wording lives in Rust code.
- **Category:** D
- **Evidence:** `src/application/prompting/assembler.rs` (815 lines), `builders/sections.rs` (427), `lore_placement.rs` (284), `story_memory.rs` (143), `token_budget.rs` (141), `sanitize.rs` (37); `src/adapters/driven/llm/model_workarounds.rs` (100); `src/application/narration/narrator.rs` + prompt tests; `src/application/agents/quantifier/prompt.rs` (75); `work/_closed/layout-trials/map.md` (prompt layout trials); `docs/specs/rewrite.md` scenarios on exact blocks.
- **How often / how costly:** Prompt layout trials and rewrites were repeated many times (`layout-trials`, `long-term-memory-and-state`, `prompt-flexibility`, `prompt-evals`); every new feature (guide, impersonate, story memory, rewrite panel, mode presets, lore entries) adds or edits layers. Model-specific quirks accumulate.
- **Status today:** Open/accepted. Prompt bytes are pinned by specs (rewrite, narrator prompts, prompt preset tests), so changes are risky and test-heavy.
- **If ported as-is to Go:** Carries over (strings and ordering), and byte-for-byte compatibility was proven checkable in the Go slice (`promptproof`). Better to redesign sections as data/templates than port 3k lines of assembler.
- **Ideal design (infinite time):** A declarative prompt pipeline (named blocks, ordering, conditions) with golden-master prompt snapshots and per-block tests; provider quirks isolated as small documented adapters.

### F12. Token/context accounting is heuristic and repeatedly mis-budgeted
- **What:** Budget math estimates tokens as `chars / 4` (`CHARS_PER_TOKEN`), budgets output from measured maxima plus arbitrary margins, and assumes provider context windows (Ollama default 8,192). Several incidents came from reasoning consuming the output budget, overflow guards asking for silly answers, and provider windows silently cutting prompts.
- **Category:** D
- **Evidence:** `src/application/prompting/token_budget.rs:126-140` (`CHARS_PER_TOKEN = 4`, `estimate_tokens`); issues 06 (overflow asks 1-token answer), 100 (per-call output room, closed), 101 (Ollama window, pending), 78 (writer fails at reasoning low), 69 (`prompt-flexibility`); `src/domain/model/settings.rs:464-466` ("Chronicler does not stream"); `work/wayfinder-maps/jev-quantifier/map.md` unrelated budget cost notes.
- **How often / how costly:** At least four bug/feature issues plus the whole issue 100 redesign (rejected its narrow first version on 2026-12-18); fails unrecoverably when a model reasons.
- **Status today:** Partly fixed: issue 100 changed per-call output room and timeout settings; issue 101 open; char/4 estimate still used everywhere.
- **If ported as-is to Go:** Carries over; Go has no special advantage. Needs provider metadata and a real tokenizer.
- **Ideal design (infinite time):** Count tokens per model/tokenizer, store context/output limits on Connections, and separate reasoning vs answer budgets; cap with a provider-aware ceiling.

### F13. Design churn: generation/state model and presets were rebuilt more than once
- **What:** The game-state lifecycle was redesigned from Snapshot-per-turn to per-Swipe `SwipeState` and rebuilt in a multi-slice plan, then responded to architecture reviews with R1–R9. Narrator modes/options went through a per-mode preset registry, then per-preset allowed_modes, then flattened Swipe inputs and dropped the preset pin/replay blob. Game management added a Game menu and removed it eleven days later.
- **Category:** D
- **Evidence:** `work/_closed/turn-state-model/map.md` (target design v2, 3,577 lines replaced/deleted, ~7,400 test lines); `work/_closed/rust-rebuild-build/map.md` (P0–P5 + C1–C7 + response R1–R9); `work/_closed/narrator-modes-and-options/map.md` (tickets 13–17 flip registry/pin decisions); `work/_closed/game-management/map.md` (menu tickets 09–11); `work/wayfinder-maps/agnesse-and-tear/map.md` (owner's "rebuilt more than once" search context).
- **How often / how costly:** At least two full rebuilds of the generation lifecycle; months of maps, reviews and migration versions (v19–v30) were spent revising designs that later changed again.
- **Status today:** Closed maps; current design (Swipe state + one Job loop + hooks) is stable since 2026-10-21, with later UI/rewrite additions.
- **If ported as-is to Go:** Carries over if the port copies evolving design records rather than final specs; the port should port the settled spec + code, not replay these rewrites.
- **Ideal design (infinite time):** Freeze a small domain model with written invariants first, validate on a vertical slice, then build; keep aborted intermediates out of the permanent vocabulary.

### F14. Agents use three hand-rolled answer formats and parsers
- **What:** The Quantifier parses JSON with fallbacks, code-fence stripping and a final Character-name scan; the story-memory writer parses one JSON object with its own reader; Options uses `<suggestion>` tags from shipped presets, plus numbered lists and a `Suggestion N:` fallback, with a regex parser. Nothing records which parser path was used.
- **Category:** D
- **Evidence:** `src/application/agents/quantifier/utils/parser.rs` (186), `src/application/agents/memory/parser.rs` (321), `src/application/agents/options/utils/parser.rs` (53); `data/prompt_presets/options/default.json` / `if_default.json` / `roadway_domains.json`; pending issue `102-feature-one-answer-format-for-every-agent.md` (lists all formats and goal to unify on JSON; not yet trialled).
- **How often / how costly:** Prompt/preset experiments had to match each parser; parser edges are listed as unit-test exceptions in `tests/STRATEGY.md` and generated issues (e.g. 78, 102).
- **Status today:** Open; issue 102 proposes one JSON format but needs a trial.
- **If ported as-is to Go:** Carries over; parsers are small but their format rules and prompt coupling transfer.
- **Ideal design (infinite time):** One strict JSON schema per Agent, validated and recorded (including fallback path) on the call record; presets state the schema.

### F15. Failure, Options failure, Role health and notices live in separate channels
- **What:** A failed Job writes a persisted `Game.failure` line; Options failure is stored separately on the dock record; Role health is derived from the newest `llm_messages` row per Role; the failure banner shows either an engine-wide role error or an unreachable server; pending rows live in memory. Clearing rules differ per channel (Stop clears both failures; Retry clears one; Swipe switch clears both; successful narration clears Options failure; etc.).
- **Category:** D
- **Evidence:** `src/domain/model/game.rs:36-37` (`failure: Option<GenerationFailure>`); `src/application/generation/gate/job_writer.rs` (`save_failure`, `clear_failure_and_put_dock`), `game_writer/status.rs`; `src/adapters/driving/http/layout/handlers/endpoints.rs`; issues 12 (failed Job with no line), 13 (accept keeps Options failure), 57 (banner not dismissible/role wording), 02 (role health after Stop), 18 (refused request ends pending state); turn-flow map tickets 08–09; `docs/specs/failure_display.md`.
- **How often / how costly:** Dozens of spec scenarios and at least 5 bug tickets across 2026-11/12; turn-flow map spent four tickets (04, 08, 09, 10) on this boundary alone.
- **Status today:** Partly fixed (turn-flow 2026-12-14: dismissible banner, Role rows, Quantifier cut recording). Still split across Game row, dock, `llm_messages` and memory.
- **If ported as-is to Go:** Carries over and is easy to get wrong again; unify before porting.
- **Ideal design (infinite time):** One "Game status" record (failure line, Options failure, active Job phase) written in one transaction, plus a separate append-only call log; the UI derives banners and role health from these two.

### F16. Busy state lives only in memory while failure survives; stop/panic/restart special cases
- **What:** The busy holder (`BusyRegistry`) is in-memory only, so a restart loses every running Job while persisted failure lines remain. Pending rows are memory-only until the single atomic save; a Stop cancels a running model call only by ignoring its answer; panic recovery writes an `Other` failure line. The TLA+ model explicitly leaves restart and storage faults out of scope.
- **Category:** D
- **Evidence:** `src/application/generation/gate/registry.rs` (in-memory `Mutex<Holders>`); `src/application/pipeline/job.rs:1056` (`end`, failure line), `job.rs:1189` (panic message); `docs/specs/dashboard.md` 39.4; `work/_closed/turn-state-model/map.md` research 12; `work/_closed/state-machines-next/map.md` (A1–A7 gate scope); `docs/diataxis/reference/two_state_channels.md` (per dashboard-ui map notes).
- **How often / how costly:** Produced special cases in model, UI and tests (stuck generating, stale status, stop during each phase; issues 12, 18, 57; `_closed/agent-workflow-friction` tickets 09/11). Model scope notes list many excluded cases.
- **Status today:** Accepted with reasons (documented two-channel design; Stop cannot cancel non-streaming HTTP call, issue 12 of rebuild map).
- **If ported as-is to Go:** Carries over; Go's context cancellation could make Stop real, but persistence still separate.
- **Ideal design (infinite time):** Make a Job an explicit persisted state machine with generations/ids, cancel via context, and on boot either resume or mark an interrupted Job failed in one place.

### F17. No streaming: one-shot transport and poll-only screen (held back)
- **What:** Every model call sends `"stream": false`, waits for the whole answer, and the screen only learns of the Narration from the 1 s `/changes` poll. A measured streaming probe showed first word 0.96–1.89 s vs full answer 2.46–3.28 s, but streaming needs transport, Job draft, change counter and screen route changes.
- **Category:** D
- **Evidence:** `src/adapters/driven/llm/transport/utils/request.rs:77` (`payload["stream"] = json!(false)`); pending `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md` (design outline, 5 blockers); `work/_closed/turn-state-model/...` pending-row rule; `docs/specs/` don't have SSE route; `work/wayfinder-maps/turn-flow/map.md` ("Do not block future streaming").
- **How often / how costly:** Every turn pays full narration latency before any text; feature is held back and its changes touch transport, Job, revisions and screen.
- **Status today:** Open/held back (pending issue 30).
- **If ported as-is to Go:** Carries over if copied; Go makes SSE/streaming straightforward, so the port opportunity is large.
- **Ideal design (infinite time):** Stream model output to an in-memory draft with its own revision, push to the client, and commit only the final saved text.

### F18. Story log is capped at the newest 50 Messages; scroll-back held for its own map
- **What:** `GameViewQuery::story_window` hard-codes `STORY_WINDOW_SIZE = 50`, and the DOM contract (delete/retry/rewrite controls attach to the last rendered entry) depends on it; reaching older Messages is a separate open map with no implementation yet. The UI review also found the log stops short of its end while images load.
- **Category:** D
- **Evidence:** `src/application/games/view_query.rs:25` (`const STORY_WINDOW_SIZE: usize = 50`), `:198-199`; `work/_closed/rust-rebuild-build/issues/23-story-log-past-50-messages.md`; `work/issues/closed/19-story-scroll-back.md`; `work/issues/closed/23-story-log-earlier-messages-investigation-plan.md`; `work/wayfinder-maps/story-log/map.md` (open, research done 2026-12-15); `work/issues/closed/69-*`.
- **How often / how costly:** Every player past 50 Messages cannot read older story on screen; the 50 cap drives re-render cost and several UI bugs; a whole map and open research remain.
- **Status today:** Open, accepted as a limit for now; scroll-back map charted 2026-12-15.
- **If ported as-is to Go:** Carries over unless the story window and screen fetch are redesigned; Go makes server-side pagination cheap, so no reason to keep cap.
- **Ideal design (infinite time):** Cursor-based story endpoint loading older entries on demand, rendering messages incrementally instead of re-rendering 50 every poll.

### F19. Shipped seed data is rewritten in user databases by migrations
- **What:** Default presets and settings are shipped as JSON files under `data/` and seeded into each database; later releases use code migrations to rewrite those rows inside existing user DBs (`refresh_default_presets`, `refresh_system_default_presets`, `split_options_presets_by_mode`, `refresh_quantifier_default`, `refresh_system_default_perspective`, built-in seed updates), plus a `deleted_seeds` table to avoid re-adding removed seeds.
- **Category:** D
- **Evidence:** `src/adapters/driven/storage/utils/plumbing.rs:33-66` (steps 41, 42, 43, 45, 46, 51); `utils/interactive_fiction_impersonate_migration.rs` (118), `options_mode_split_migration.rs` (123), `refresh_quantifier_default_migration.rs` (16), `refresh_system_default_presets_migration.rs` (17), `built_in_default_seeds.rs` (325); `src/adapters/driven/storage/deleted_seeds.rs`; narrator-modes map ticket 14 ("seeder stays insert-only").
- **How often / how costly:** Six of the sixteen migrations since base 38 are seed/data rewrites; each shipped default change needs a migration and tests (e.g. migration 41, 42, 43, 45, 46, 51). Overwriting/merging user customizations is a recurring hazard (options/preset migrations mention merges/orphans).
- **Status today:** Accepted approach; migrations tested; issue 41 shows a draft migration leaked into a probe DB.
- **If ported as-is to Go:** Carries over; the Go port should separate shipped resources from user copies.
- **Ideal design (infinite time):** Ship presets as read-only resources keyed by version; user edits are overrides/copies, so upgrading never mutates user rows.

### F20. World/card JSON documents and whole-row read-modify-write races
- **What:** Worlds store their map as an embedded JSON column and games/cards as JSON blobs; HTTP handlers read a whole World, patch fields, and write it back (detail save vs posture save raced over each other). One invariant (World edit writes card and map in one transaction) is still open; the reset path writes two Games across two transactions.
- **Category:** D
- **Evidence:** `src/adapters/driven/storage/worlds.rs:250-274` (`update_world` runs `UPDATE worlds` then `write_map_row` on bare `conn`, no transaction); issues `08-*` (moved to `work/wayfinder-maps/invariant-audit/issues/07-task-all-or-nothing-world-edit-and-reset.md`, Status: open); issue `16-*` (fixed by one World save form, 2026-12-09); issue `09-*` (fixed `17f9194c`); `src/adapters/driven/storage/utils/schema.sql` (JSON columns); `work/wayfinder-maps/invariant-audit/map.md` (53 invariants, 19 open tickets).
- **How often / how costly:** Multiple semi-overlapping write paths (detail, posture, map, reset) caused races; invariant-audit tickets 07, 08, 12–15 remain open.
- **Status today:** Partly fixed (posture route removed, seeder fixed); World edit transaction open.
- **If ported as-is to Go:** Carries over; Go's SQL layer makes explicit `BeginTx` easy but does not prevent read-modify-write bugs.
- **Ideal design (infinite time):** One write service per aggregate (World, Game) owning a transaction and optimistic version; JSON only for opaque authored card fields, not for relational structure.

### F21. Client action area keeps global mutable state and ad-hoc DOM conventions
- **What:** Frontend JS is vanilla files with module-level flags (`sendPending` boolean serving all senders), htmx lifecycle listeners, `data-*` attributes as state, localStorage/sessionStorage keys, and manual morph/focus preservation. Several bugs came from one flag or one global listener shared across requests/dialogs.
- **Category:** U
- **Evidence:** `assets/dashboard-action-area.js` (510 lines; `sendPending`, `updateToThinking`, `endPendingAfterRequest`); issues `18-*` (refused request ends accepted send), `10-*`, `11-*`, `12-*` in dashboard-ui-review; `assets/dashboard-dialog.js` (184), `dashboard-errors.js` (368), `dashboard-saves.js`, `dashboard-story-log.js` (298); `tests/infrastructure/guardrails/mod.rs:480-700` (JS rules); `work/_closed/dashboard-ui-review-phase2/map.md`.
- **How often / how costly:** Several bug tickets over two UI review phases; each UI feature adds another listener/guard and browser test; global state makes races under concurrent polls likely.
- **Status today:** Partly fixed by turn-flow ticket 04 (pure action-area reducer, XHR end handling, focus rules), still vanilla global JS.
- **If ported as-is to Go:** Carries over with the JS untouched; unrelated to language. Could be simplified during port while preserving selectors.
- **Ideal design (infinite time):** One small client state machine (or framework) per surface with typed events, explicit pending state per request, and declarative DOM binding.

### F22. Error/refusal types and per-route mapping are layered and partly stringly
- **What:** `EngineError` (many variants) maps to `ApplicationError` (`Refused(Refusal)`, `NotAccepted`, `Engine`), which maps to HTTP status/text through per-route words; some renderers/functions still return `Result<String, String>`. Cross-cutting request identity (Game) is carried in headers and middleware because an `Option<CurrentGame>` extractor swallowed rejections.
- **Category:** D
- **Evidence:** `src/error.rs` (287 lines, `EngineError` at 125); `src/application/errors.rs` (155 lines, `ApplicationError` at 75); `src/adapters/driving/http/utils/request_layers.rs:69-90` (middleware comment "Option<CurrentGame> swallows extractor rejections"); `answer_words.rs`; 23 `Result<..., String>` sites in `src/` e.g. `screen/handlers/parts.rs:31` (`PartRenderer`), `memory/parser.rs:207`; `src/adapters/driving/http/utils/error.rs`; `docs/specs/screen.md` per-route refusal wording.
- **How often / how costly:** Many refusal/busy/bad-message scenarios per route; new routes repeatedly map statuses by hand (spec text quotes routes' words). Audit tickets mention inconsistent fragment error policy (architecture-deepening ticket 15).
- **Status today:** Working but layered; error policy ticket unresolved/out of scope in rebuild.
- **If ported as-is to Go:** Carries over; Go's error wrapping plus a small typed status mapper would be simpler, but the same three-layer mapping is easy to copy.
- **Ideal design (infinite time):** One error type at the application boundary with a typed refusal reason and one HTTP mapping table; renderers return errors, not strings.

### F23. Clock and HashMap order leak into domain logic
- **What:** Domain constructors read the system clock (added Room IDs from Unix seconds, Message timestamps, Game name date), and Trigger selection iterated a `HashMap`, making which Trigger fires random per Job. There is still an open issue to inject a clock into the domain.
- **Category:** D
- **Evidence:** `src/domain/model/map.rs` (`Room::new_dynamic`), `src/domain/model/message.rs` (`Message::new` / `now`), `src/domain/model/utils/game_name.rs`; issues `05-*` (added Room id from whole seconds), `14-*` (Trigger choice follows HashMap order), pending `52-chore-the-domain-code-reads-the-clock.md`; `ui-verification-redesign` ticket 08 (preset id millisecond collision `generate_preset_id`).
- **How often / how costly:** At least four separate bugs (05, 14, preset id collision, remaining clock reads); flaky tests needed fixed-time workarounds.
- **Status today:** Issue 14 fixed 2026-11-29 (`in_id_order`); issue 05 closed by `rooms-and-transitions` ticket 01 (2026-12-14); clock read in the domain still pending (issue 52).
- **If ported as-is to Go:** Carries over: Go map iteration is also randomized (explicitly), and time calls remain.
- **Ideal design (infinite time):** Clock and ID generator injected at the edge; domain is deterministic; ordered collections for anything observable.

### F24. HTML lives inline as Askama strings inside Rust files plus `format!` fragments
- **What:** 33 Askama templates are written inline in 16 `.rs` files (about 3k lines), mixed with 141 `format!` HTML fragments and template files embedded in Rust; JS builds DOM strings too. A UI design tool could not write back into inline templates, and template edits require Rust recompiles.
- **Category:** R
- **Evidence:** `grep -rn '#\[template' src` → 33; `src/adapters/driving/http/worlds/templates/worlds.rs` (1,338 lines), `games/templates/*`, `templates.rs`; `format!` in HTTP handlers: 141 occurrences; `work/wayfinder-maps/language-port/map.md` notes ("33 Askama templates, written inline in 16 `.rs` files"); `work/wayfinder-maps/dashboard-design/map.md` ("HTML is in Askama templates inside Rust strings, so Impeccable's live mode cannot write back").
- **How often / how costly:** Every template edit rebuilds Rust; design iteration and template documentation are harder; HTML correctness is only caught by tests/guardrails, and many templates are large (worlds.rs 1,338 lines).
- **Status today:** Accepted; guardrails enforce part names and copy.
- **If ported as-is to Go:** Gets better if templates move to `.html` files with `go:embed` (first slice did this: 124 template lines). Keep them as files, not Go string constants.
- **Ideal design (infinite time):** Templates in `.html` files with typed view models and `go:embed`; small components instead of generating HTML in string builders.

### F25. Process and tooling sprawl around the repo
- **What:** A 1,807-line `build.py` plus ~12.6k lines of Python scripts, 44 skills, 2,492 work-record files, machine/browser slot scripts, molecule utilities (Vale, jscpd via Node, nextest, TLC/JDK/mise, Chromium), and repeated templates for maps/tickets/retros. The owner already names repo clutter as a reason for a new repo.
- **Category:** P
- **Evidence:** `build.py` 1,807 lines; `scripts/*.py` ~12,616 lines (largest: `trial.py` 2,390, `validate_docs.py` 981, `mutation.py` 755, `healthcheck.py` 563, `verify_coverage.py` 474, `validate_feature_spec.py` 458); `.agents/skills/` 44 entries; `find work -type f | wc -l` = 2,492; `work/wayfinder-maps/language-port/map.md` ("This repo also holds many work records, skills and other clutter"); `work/wayfinder-maps/language-port/issues/02-grilling-decide-the-new-repo-and-the-first-slice.md` (copy only what the work needs).
- **How often / how costly:** Every agent session pays context for reading skills/maps; toolchain prerequisites and scripts add maintenance (Vale download, jscpd Node, TLC/JDK, Playwright).
- **Status today:** Open; owner plans to keep workflow skills/work records out of the new Go repo or make them global.
- **If ported as-is to Go:** Must not be copied wholesale; Go's std tooling (`go test`, `go vet`, `go/analysis`) can replace much of `build.py`/guardrail/coverage tooling.
- **Ideal design (infinite time):** A minimal Go repo with `go test ./...`, a short Make/Go script, specs + a single validation script, and durable process docs kept outside the product repo.

### F26. Test machinery compiles into production
- **What:** The `testing` feature is enabled by default (`default = ["testing"]`), so `MockBackend`, `ScriptedModel`, `AutoplayPause`, `JobTasks`, Harper caches, storage pause/failure injection and `src/test_support` are built into the production binary unless explicitly disabled; test seams are marked with `#[cfg(feature = "testing")]`.
- **Category:** T
- **Evidence:** `Cargo.toml:38` (`default = ["testing"]`), `testing = ["diagnostics"]`; `src/test_support/` (fixtures 723, scripted_model 554); `src/adapters/driven/storage/test_support.rs` (179) and `test_support.rs` uses `MockBackend`/pause hooks; `work/_closed/state-machines-next/map.md` ("test machinery that is compiled into `src/`: Test storage, MockBackend, AutoplayPause, JobTasks and the Harper cache"); `work/_closed/rust-rebuild-build/issues/22-test-machinery-in-production.md` (owner: keep `testing` default).
- **How often / how costly:** Builds and tests link extra code in every build; feature-gated seams complicate dead-code/guardrail rules; test fakes embedded in modules require deliberate allowlists (e.g. `test-structure`, `test_hygiene`).
- **Status today:** Accepted by owner (ticket 22 decision "no code change": keep `testing` default).
- **If ported as-is to Go:** Goes away naturally if fakes live in `_test.go` files; otherwise carries the same compile-in-test-support cost.
- **Ideal design (infinite time):** Production code has no test fakes; test doubles live in `_test.go` packages (Go makes this idiomatic) and integration harnesses use real SQLite `:memory:`.

### F27. Flaky timing-sensitive browser tests under concurrent load
- **What:** Browser tests use polling waits, fixed 10 s timeouts, 25 ms poll loops and convergence helpers, and fail intermittently when several browser batches run concurrently (e.g. `check_a_delete_of_another_game_leaves_the_panel_open` timed out twice under load, passed alone). Retries are disabled (0) so flakes fail the gate.
- **Category:** T
- **Evidence:** `work/issues/pending/94-bug-rewrite-delete-other-game-browser-check-flakes-under-load.md`; `.config/nextest.toml` (`test-threads = 3`, "Retries stay 0: a flake must fail the gate"); `tests/test_utils/wait.rs` (290 lines), `convergence.rs` (53), `htmx_settle.rs`; `work/_closed/dashboard-ui-review/issues/30-fix-flaky-story-log-delete-test.md`; `work/_closed/ui-verification-redesign/map.md` (races "structurally removed" attempt).
- **How often / how costly:** At least two flake removal maps (UI verification redesign, test-strategy) plus recurring retries/manual reruns; late gate failures cost full-gate reruns.
- **Status today:** Open; one pending ticket (94), past flakes fixed.
- **If ported as-is to Go:** Carries over if browser tier uses timing waits; Go's faster engine boot helps but Chromium is still the bottleneck.
- **Ideal design (infinite time):** Server-pushed readiness events instead of polling/timeouts, deterministic clock/fake timers, one browser process per suite with isolated contexts.

### F28. Test deletion/restoration churn and quarantine drains
- **What:** Aggressive test-suite pruning and tier moves repeatedly deleted tests that were the only check on a behaviour (e.g. `parse_chat_response`, `sanitize_llm_output`, cascade delete), producing restoration tickets; 66 `requires_migration` tests were quarantined and later deleted/moved; tests were switched between component and HTTP tiers multiple times.
- **Category:** T
- **Evidence:** `work/issues/closed/98-test-restore-tests-whose-deletion-left-behaviour-untested.md` (4 behaviours lost, restored); `work/issues/closed/20-drain-requires-migration-quarantine.md`; `work/_closed/test-suite-lean/map.md` (66 quarantined tests deleted 2026-12-14; browser scenarios 267→199); `work/_closed/test-strategy-execution/map.md` (component tier dissolved across 13 tickets); `work/issues/closed/33-chore-land-the-ambition-audit-deletions.md`.
- **How often / how costly:** At least three waves of suite movement (test-strategy-execution, test-suite-lean, ambition-audit deletions 5–7k lines), and a restoration issue (98) within days of the last prune.
- **Status today:** Closed maps, but test suite still undergoing pruning/ratchets; 1:1 spec test rule now protects against deleting spec tests without changing specs.
- **If ported as-is to Go:** Does not carry automatically (new tests written from specs); do not repeat the prune/restore cycles.
- **Ideal design (infinite time):** Every behaviour has one obvious test location and deletion requires deleting the behaviour; rely on coverage/mutation runs as signals, not waves of manual re-tiering.

### F29. Every feature touches many layers, routes, presets, migrations and specs
- **What:** Adding a feature (e.g. Rewrite panel, Options, Narrator Mode, author's note, Response Length) requires coordinated edits across domain model, JSON storage migration, application services, pipeline/gate/Job, 4–8 HTTP routes, Askama templates, JS, `data/` presets, `CONTEXT.md`, `docs/specs`, HTTP tests, browser tests and guardrails. The rewrite feature alone added a chat table, 4 routes, a panel, diff view, tests and specs.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/rewrite/map.md` (3 build tickets, routes list `docs/specs/rewrite.md`); `work/_closed/narrator-modes-and-options/map.md` (tickets 05–17); `work/wayfinder-maps/turn-flow/map.md` (10 tickets touching gate, job, spec, browser tests, guardrail rules); `src/adapters/driving/http/builders/router.rs` (81 routes); `docs/specs/rewrite.md`; `work/issues/closed/81-*` (opening Swipes), `100-*`.
- **How often / how costly:** Each feature needs many PR-sized tickets and migrations; maps repeatedly document cross-layer side effects and stale paths.
- **Status today:** Open/accepted architecture; rebuild reduced some duplication but not the layer count.
- **If ported as-is to Go:** Carries over; Go's faster tooling reduces iteration cost but not the breadth of edits.
- **Ideal design (infinite time):** Cohesive vertical slices (feature package owning domain+HTTP+templates+tests) with shared core invariants, and generated routes/templates so adding a feature does not touch 10 layers manually.

### F30. Dashboard UI direction churned (Game menu added then removed; repeated reviews)
- **What:** The UI had multiple review phases and direction changes: a "Game menu" built (tickets 09/10/11 in game-management) and removed days later; settings dialog reworked; visual identity and palette passes; layout and copy sweeps; dashboard-design map still open.
- **Category:** U
- **Evidence:** `work/_closed/game-management/map.md` (tickets 09 build Game menu, 10 decide location, 11 remove it, 2026-12-08); `work/_closed/dashboard-ui-review/map.md` (71 tickets) and `dashboard-ui-review-phase2/map.md`; `work/wayfinder-maps/dashboard-design/map.md` (open; Game tab 23/40 at start); `work/issues/closed/95-*`, `96-*` (compact action bar, 300 px gap).
- **How often / how costly:** Weeks of work and 70+ tickets were reversed or reworked; many browser tests and selectors changed with UI shifts.
- **Status today:** Active; dashboard-design map still specifying layout/design.
- **If ported as-is to Go:** Carries over only if the port also carries the unstable UI; better to port the settled spec/HTML/JS and not the churn.
- **Ideal design (infinite time):** Decide the navigation and visual system once from prototypes before building; keep UI structure stable while porting.

### F31. Layout and cross-language contracts pinned by browser tests/guardrails
- **What:** The repo enforces layout invariants (portrait width 50–120 px, flex-wrap, textarea max-height, line clamp) and cross-language contracts (screen part names, JS-created markup, slash-command lists, scripts that write parts/fetch routes) with bespoke guardrails and browser `layout.rs` checks. A restyle must update tests and specs together.
- **Category:** U
- **Evidence:** `tests/infrastructure/guardrails/mod.rs:480-740` (slash palette, disclosure template, parts in shell, scripts write no part, scripts fetch only screen reads); `tests/browser/stub/layout.rs` (layout checks); `work/wayfinder-maps/dashboard-design/map.md` ("browser selectors in specs enforced by tests/browser"; layout checks); `tests/STRATEGY.md` (exceptional files `layout.rs`, `htmx_events.rs`); `work/_closed/ui-verification-redesign/issues/14-pin-the-message-edit-template-hooks.md` (5 mutations to pin template hooks).
- **How often / how costly:** Every visual change risks breaking layout checks; guardrail rule maintenance is constant; cross-language glue is only verified by bespoke checks and browser tests.
- **Status today:** Accepted; extensive guardrails in place.
- **If ported as-is to Go:** Carries over if the frontend and these contracts are copied; likely worth thinning to a few contract tests.
- **Ideal design (infinite time):** Keep layout conventions in CSS/design tokens and a handful of visual regression tests; generate shared part/route names from one source instead of regex checks.

### F32. Rust-specific test/dev-dependency and cfg limitations
- **What:** Dev-dependencies (`proptest`, `tempfile`, `tower`, etc.) are declared only for non-Windows via `cfg(not(target_os = "windows"))`, so Windows cannot compile lib tests; import-group sorting was dropped because only nightly rustfmt can do it; feature flags (`testing`, `diagnostics`) complicate builds and guardrail allowances.
- **Category:** R
- **Evidence:** `Cargo.toml:35-56` (target cfg dev-deps; `syn`, `proptest`, `chrono`, `tempfile`); pending `work/issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md`; issue `45-task-apply-the-guardrail-value-audit.md` (import-order rule deleted: only nightly rustfmt sorts groups); `src/lib.rs` crate-level deny lints; `Cargo.toml:58-63` (`default = ["testing"]`).
- **How often / how costly:** Prevents Windows test runs, requires feature/config workarounds, and limits formatter/lint choices; relatively low per-change cost but permanently constrains.
- **Status today:** Open (issue 34) / accepted (import sorting dropped).
- **If ported as-is to Go:** Goes away (Go has no target-cfg dev-dep split, `gofmt` sorts imports canonically, build tags are simple).
- **Ideal design (infinite time):** In Go, standardize on one toolchain and `go test ./...` with build tags only where truly needed.

### F33. One global active-Game pointer couples the UI to a single Game (per-tab Games held back)
- **What:** Server and client assume one active Game: `CurrentGame` extractor and `GameCatalogue::active_game_id`, the `X-Chronicler-Game` header, and a single games-panel polling query. Opening two Games in two tabs is a pending task because client polls and some routes carry no Game id.
- **Category:** D
- **Evidence:** `src/adapters/driving/http/utils/current_game.rs`; `src/adapters/driving/http/utils/request_layers.rs` (`X-Chronicler-Game` refusal); `work/issues/pending/01-per-tab-games.md` ("the client polls (`/status/generating`, `/fragment/story-log`, `/fragment/games`) carry no Game id"); `src/application/games/catalogue.rs` (`active_game_id`); `docs/specs/screen.md` (Game header rules).
- **How often / how costly:** Forces header middleware, refusal scenarios and stale-Game handling; blocks multi-tab and multi-player features; every screen request must resolve active Game or be refused.
- **Status today:** Open pending task (01); single active Game by design.
- **If ported as-is to Go:** Carries over; redesigning URLs/state to be Game-scoped would remove middleware and enable multi-tab/multi-user.
- **Ideal design (infinite time):** Game id in URL/session per client tab, every stateful route Game-scoped; the server keeps no single global "current Game".

### F34. Known invariants are enforced by convention; 53-item invariant audit still open
- **What:** The invariant-audit map catalogued 53 invariants the engine relies on (transaction atomicity, row-write counts, lock ordering, schema groups, wiring/config validation, HTTP/JS contracts) and still has open task tickets for World edit transaction, reset atomicity, create/delete races, schema groups, lock groups and wiring groups. Fixes were drafted as properties in the ambition audit but not landed in the gate.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/invariant-audit/map.md` (Status open; 53 invariants; enforcement preference list); `issues/07-task-all-or-nothing-world-edit-and-reset.md` (Status open), issues 08, 12, 13, 14, 15; `work/issues/pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md` (unlanded proptest/Kani checks); `work/_closed/state-machines-next/map.md` (B2/B4/B9 model-based tests).
- **How often / how costly:** Many known defects remain unfixed or only documented; 28 invariants were deferred to group tickets, and 19 tickets remain open; repeated rediscovery of the same bugs across scans (e.g. `update_world` no transaction reported in Nov, still open 2026-12-15).
- **Status today:** Open.
- **If ported as-is to Go:** If the invariants are not encoded as types/constraints/transactions in Go, they carry over as latent bugs; Go's weaker compile-time checks make relying on convention worse.
- **Ideal design (infinite time):** Encode invariants in schema constraints and validating constructors (types), write generate-and-check property tests for the few sequence-heavy rules, and delete dead/ speculative paths the invariants protect.

---

## Ideas held back

- **AgNesse adoption (rejected on 2026-12-11):** needs Java 21, its Rust Slim server is a simulation with hardcoded method names, and the in-process tier-1 fake LLM cannot reach it; `docs/specs/` + `spec-coverage` already covered the same ground. Evidence: `work/wayfinder-maps/agnesse-and-tear/map.md`; `issues/01-research-agnesse.md`, `04-research-agnesse-capabilities.md`.
- **Tear adoption (deferred):** Tear has no Tokio hook; the gate's races run on `spawn_blocking` behind a `Mutex`; `tear-pbt` is a non-crates.io Git dependency and was weaker than proptest on a planted bug. Evidence: `work/wayfinder-maps/agnesse-and-tear/map.md`; `issues/02-research-tear.md`, `05-research-tear-capabilities.md`.
- **Streaming the Narration (pending issue 30):** held back by one-shot transport (`stream: false`), poll-based screen, draft/change-counter design; measured 1.6–2.6x shorter time to first word. Evidence: `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`.
- **Scroll back through the whole story (pending 19 / story-log map):** newest-50 window kept for re-render cost; research 2026-12-15 found reference apps load older messages in place. Evidence: `work/issues/closed/19-story-scroll-back.md`; `work/wayfinder-maps/story-log/map.md`.
- **Run only tests a change can reach (pending 37):** audit called this the only change that could make tests ~100x faster; no dependency map built. Evidence: `work/issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md`.
- **Keep the ambition audit properties and Kani proofs as regular checks (pending 40):** blocked by guardrail test-placement rules and Kani toolchain/memory. Evidence: `work/issues/pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md`.
- **Domain clock port (pending 52):** three `src/domain/` files still read the clock; a runtime clock seam and guardrail not built. Evidence: `work/issues/pending/52-chore-the-domain-code-reads-the-clock.md`.
- **Memory view tab (pending 61):** design done (`long-term-memory-and-state` ticket 19) but build on owner hold. Evidence: `work/issues/pending/61-feature-build-memory-view.md`; `work/_closed/long-term-memory-and-state/map.md`.
- **One JSON answer format for every Agent (pending 102):** trial not run, parsers still hold three formats; one answer format was held pending measurement. Evidence: `work/issues/pending/102-feature-one-answer-format-for-every-agent.md`.
- **Jev / decision model in the Quantifier (map on hold since 2026-12-15):** measured as tied on movement and 5.9–8.0 points worse on Characters present; about 13x faster/third of cost, but needs an LLM call for every new Room and an extra Connection type. Evidence: `work/wayfinder-maps/jev-quantifier/map.md`.
- **Optional game rules, endings, relationship meters (game-rules map, planning only):** design approved but no build; rules optional, decisions deferred. Evidence: `work/wayfinder-maps/game-rules/map.md`.
- **Per-tab two Games (pending 01):** blocked by global active-game pointer and Game-less poll routes. Evidence: `work/issues/pending/01-per-tab-games.md`; `src/adapters/driving/http/utils/current_game.rs`.
- **Autoplay run history table (pending 03):** run is transient/in-memory; creating a table reverses two prior decisions. Evidence: `work/issues/pending/03-autoplay-runs-history-table.md`.
- **Action input history with arrow keys (pending 87):** left out of turn-flow map as standalone feature, not built. Evidence: `work/issues/pending/87-feature-action-input-history-with-arrow-keys.md`.
- **Retry from any opening Swipe in dashboard (pending 82), validate preset Allowed Modes / registry (pending 84), proptest sequence tests for docks/encounters/added rooms (pending 86), and schema validation of presets:** all open pending tickets from state-machine dispositions. Evidence: `work/issues/pending/82-*`, `84-*`, `86-*`; `work/_closed/state-machines-next/map.md`.
- **Agents that disappear at boot / unknown Agent type (closed as bug 85 item), random Trigger order (fable-audit ticket 02), four deferred fixes:** some moved between maps instead of landing. Evidence: `work/wayfinder-maps/invariant-audit/map.md`; `work/wayfinder-maps/fable-audit/map.md`.
- **Ollama context-window fix (pending 101):** four options (lower default, native `/api/chat`, env advice, query model) undecided; prompt start can be truncated silently. Evidence: `work/issues/pending/101-bug-ollama-cuts-the-prompt-to-its-own-window.md`.
- **AgNesse-style executable docs and Tear-style property/sequence tools (deferred/rejected):** recommendations deferred or rejected under `agnesse-and-tear`; not built. Evidence: `work/wayfinder-maps/agnesse-and-tear/map.md`.
