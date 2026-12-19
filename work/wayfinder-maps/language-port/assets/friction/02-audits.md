# Friction points from the audits

Read at HEAD `f632cc77` (2026-12-19). Sources are the wayfinder audits, one-off audits and wiki reports listed in the brief. Claims are marked **known** (read in the cited record or the current tree), **inferred**, or **guessed** where they matter. "Status today" re-checks claims at HEAD when the check was cheap; a finding fixed since its report says so.

1. **Most friction was organizational/design, not raw Rust speed.** The engine's own turn work is under 0.15 s (known, ambition 01 report); the pain is 17,186 s of build-slot waiting against 9,794 s of work in one day, 2.8× test code, and a 9.9× scaffolding-to-product ratio.
2. **Making one decision in several homes is the recurring code defect.** 29 uncomplect findings and 44 nuance sites; most uncomplect tickets were fixed on 2026-12-13..17, but the same shape reappeared in new code.
3. **The test suite and its spec-coverage ratchet drove gate time and froze refactors** (only 824 lines cut in a delete-half attempt); the owner's rules and records made deletion harder than addition.
4. **Product friction is design-held:** off-map state drift, no streaming, one active Game per process, and knowledge (Mode rules, model markers) leaking into the HTTP/JS edge.
5. **The repo built its own versions of standard tools** (8,999 lines of guardrails, Python validators duplicating Rust checks, 37,050 lines of scripts), then measured that most prose rules and some checks buy little; a Go port should not carry them as-is.

---

### F1. Build/test loop waits on one machine-wide slot, not on the engine
- **What:** A one-line edit compiles and links nine test binaries; tests and builds compete for one slot on a 3-CPU/8 GiB host. Waiters poll without a queue, so longer holders (mutants, Kani) starve short steps for 6–26 minutes.
- **Category:** R
- **Evidence:** `work/issues/assets/ambition-audit-2026-11-28/01-faster/report.md` (17,186 s waited vs 9,794 s of work on 2026-11-28; waits up to 1,585 s; domain edit relinks 9 binaries in 16.6 s, `a3/timings-*.html`); `work/wiki/reports/language-choice-for-local-agents-2026-12.md` (§4; `build_history.txt` medians: `test-pattern` 28.6 s, `clippy` 39 s, gate 372 s); `work/wiki/reports/wsl-health-check-2026-12-16.md` (3 slots × 8 cargo jobs oversubscribed; gate 169 s during overlap; 2.3 GiB seed per worktree); `work/wiki/reports/test-suite-review-2026-12-13.md` (gate 373–376 s, browser 200 s); `work/wayfinder-maps/language-port/assets/first-slice-results.md` (Go 3-copy: targeted 1.42 s, all 17.2 s, 0.42 GiB).
- **How often / how costly:** Every build for months. The owner fought it for weeks; 13.7 h of build time and 26 OOM kills are recorded (development-environment.md; host-load-2026-12-07.md). It is the stated cause of the Go-port map.
- **Status today:** Partly mitigated, not fixed: test runs left the slot (issue 54), browser slot added (issue 68), queue ordered (issue 55), WSL slot cut to 2 (2026-12-16), gate trimmed by test-suite-lean. Minipc build_history median is still 372 s; on WSL 2026-12-16 a solo warm full gate was 85–98 s (`wsl-health-check-2026-12-16.md`). The port map is measuring Go instead.
- **If ported as-is to Go:** goes away by itself only if packages stay small and test binaries few. The Go slice measured 1.42 s targeted but 17.2 s all, dominated by relinking dependents (fit report §4–§6); a grown tree with shared types and many binaries would raise it toward the old failure.
- **Ideal design (infinite time):** small packages around a tiny stable domain/ident core, few test binaries, native test caching, no machine-global build slot because no step needs GBs or minutes. Measure at 25/50/75 %.

### F2. The meta-factory is larger than the product
- **What:** Audits, maps, tickets, guardrails, scripts, skills and tests grew to a multiple of the app. About 57–72 % of the owner's sessions were meta-work Aug–Oct; the ticket queue outran closing.
- **Category:** P
- **Evidence:** `work/_closed/simplify/assets/2026-12-audit.md` (29,286 product lines vs 288,769 scaffolding, 9.86×; 17 audits → 21 open maps, 210 tickets, 40 pending issues; $0.07→$0.80–5.72 median run cost); `work/_closed/fable-audit/assets/development-environment.md` (§4: 111 open tickets, 55 grilling, 26 of 41 skills model-invocable by name only, 77 % of 204 rules prose-only); `work/_closed/hex-comparison/assets/candidates.md` (C-19: commits wait for explicit approval; median 377.5 lines); HEAD counts (known, 2026-12-19): `work/` 78 MB / 1,660 markdown files; scripts 37,050 Python lines; 44 skills; 25 open maps.
- **How often / how costly:** Continuous. The 2026-12 audit records the cost as the reason release features (Character editor 0/11) and play stayed undone; agents burn turns reading rules/records.
- **Status today:** Partly cut (2026-12-05 text prune; AGENTS.md 84 lines at HEAD; index deleted; some 919 tests cut), but the queue and 78 MB archive remain.
- **If ported as-is to Go:** carries over if the workflow, skills and `work/` are copied; the port map says copy only what the work needs. Without that rule a new repo regrows it within months.
- **Ideal design (infinite time):** one short verified guide, one ranked work list, small active issue set; archive/delete history; no audit without a decision it unblocks.

### F3. Tests dominate the repo and the spec-coverage ratchet makes deletion costlier than addition
- **What:** A 1:1 requirement between declared spec scenarios and tagged tests, plus heavy tiers, pinned dead behaviour and made structural cuts fail on missing "coverage". Tests hold more lines than production and keep growing.
- **Category:** T
- **Evidence:** `work/wiki/reports/test-suite-review-2026-12-13.md` (71,577 LOC tests = 2.80× 25,599 prod; 583 HTTP tests; 49 browser runners; browser 200–237 s; 97.4 % of 720 scenarios had one tag; `validate_feature_spec.py` barred HTTP coverage of browser specs); `work/issues/assets/ambition-audit-2026-11-28/02-delete-half/report.md` (half target; could cut only 824 lines, 0.9 %; ~4,200–5,900 more by dedup; browser tier 16k lines / 210 scenarios left to owner; guardrail tier 8.2k lines blocked flattening); `work/issues/assets/quality-check-2026-12-12/code-quality.md` (unit tests 25,241→11,131 after deleting 919 non-spec tests on 2026-12-05); HEAD (known): `src/` 58,884 lines vs `tests/` 78,534 `.rs` lines.
- **How often / how costly:** Every gate and every structural change. It doubled the test cycle, needed a 2.8× multiplier in code review, and still left dead tests pinning old shapes (33 redundant unit tests named in `unit-tests-and-presets-audit.md`).
- **Status today:** Partly fixed: 919 unit tests deleted, quarantine drained, browser time reduced by test-suite-lean; the spec coverage check and large tier remain at HEAD.
- **If ported as-is to Go:** carries over, and Go's link cost per test binary makes it worse than Rust if 600+ scenarios stay in many binaries (fit report §6: keep 600 scenarios on `memstore`, few binaries, checkpoints).
- **Ideal design (infinite time):** test behaviour at the cheapest tier that can fail, no mandatory per-scenario tag count; a scenario's prose and its executable example live together; mutation/coverage checks judge redundancy.

### F4. One rule or decision is made in several places
- **What:** The same decision exists in two or more layers: Connection read twice per call, answer/refusal helpers, settings/World edit rules in HTTP and services, last-Message rules in three layers, cut computed twice, Role as a free string, row-to-domain paths three ways.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/uncomplect-audit/assets/REPORT.md` (29 findings; groups A/B/C); `work/wayfinder-maps/nuance-audit/assets/report-2.md` (44 sites: N01 default vs refuse, N02 old data, N03 refusal type, N05 new preset/Role lists, N09 HTML escaping, N12 one transaction vs autocommit, N13 model call recorded/retried); `work/issues/assets/quality-check-2026-12-12/drift-verdict.md` (§3 Mode rule duplicated in Rust+JS; §8 four-slot preset shape in HTTP+JS); HEAD known residue: `src/application/pipeline/job.rs:436,684,903,919,945,968` repeated `world_bundle()` loads, `src/application/agents/runner.rs:16-17,33` string `agent_type` dispatch.
- **How often / how costly:** Pervasive; about 20 findings in uncomplect's "wrong result/silent failure" groups and 14 of 44 nuance sites high priority. Every new feature copied the nearest form and widened the split.
- **Status today:** Mostly fixed for uncomplect: 20 of 21 tickets resolved by 2026-12-17 (e.g. U4 `1fa05a1c`, U6 `dd4aa597`, U8 `e48fd389`, U22 `f35ddd01`); U7 accepted with reason. The pattern survives in `AgentSettings` union fields and new feature code.
- **If ported as-is to Go:** carries over; *gets worse*, because Go lacks exhaustive enum switches, nil checks and compiler-checked JSON shapes, so duplicated rules drift silently (fit report §1: unchecked `json.Unmarshal` found in a test).
- **Ideal design (infinite time):** pure decision types/functions (CallPlan, Refusal, PlannedCut, LastMessageControls) with one owner; types make illegal states unrepresentable; exhaustive matches everywhere.

### F5. Home-grown guardrail tier duplicates standard tools and blocks refactors
- **What:** A custom AST guardrail suite (file-scoped rules, allowlists, walker rows) enforces style and architecture that clippy, rustc, arch-lint or simple visibility could hold. Rules fail late (full gate), fire fail-open, or catch nothing while pinning file paths and blocking flattening.
- **Category:** T
- **Evidence:** `work/issues/assets/44-guardrail-value-audit/audit.md` (61 rows / 8,878 lines / 269 tests; keep 37, replace 11, delete 8; `no-unwrap-expect` duplicates clippy; `require-doc-comments` never fails; 17 zero-catch rules; import order 31 episodes); `work/_closed/simplify/assets/guardrails-audit.md` (8,586 lines, slowest rules 8.86 s + 4.47 s; `screen.rs` mini JS resolver fails open); `work/issues/assets/ambition-audit-2026-11-28/02-delete-half/report.md` (flattening blocked by `free_fn.rs`/`layers.rs` path rules and allowlist edits); HEAD (known): `tests/infrastructure/guardrails` 8,999 lines.
- **How often / how costly:** Gate 26–34 s and late failures; 133 sessions show a nextest guardrail failure (value audit); a dead exemption hid stale paths; moving files needs allowlist edits; agent-dev loop costs reference these rules.
- **Status today:** Partly trimmed (issue 45 deleted 9 rules / moved 10, Dec 13 cleanup; purge removed header rule); 8,999 lines and the path-coupled rules remain at HEAD; simplify skipped several planned cuts.
- **If ported as-is to Go:** carries over; the Go slice built a smaller `go/parser` set and already notes weaker checks (no exhaustive switch, nesting, free-fn, storage-row, screen-copy rules). Rebuilding the full tier in Go would rediscover the same cost.
- **Ideal design (infinite time):** standard linters and compiler for style; visibility/types for layer rules; only a handful of fail-closed architecture checks (import boundaries, one write path) with generated allowlists and checks that each rule has a detection test.

### F6. Work records, tickets and decisions go stale faster than they close
- **What:** Maps and tickets are left open after fixes, repeat the same finding across audits, cite moved lines, or ask questions already decided elsewhere. Agents re-audit and re-fix work that is done.
- **Category:** P
- **Evidence:** `work/issues/assets/pending-audit-2026-12-15.md` (32 pending; 09/10 already fixed `17f9194c`/`92e4d77c`; 33/42/43/52 cite dead paths or files; 19/23 taken over by story-log map; 79 of 111 opened in November); `work/wiki/reports/audits.md` §3.3 (records contradict git: map says statechart tickets open while closed; two audits have no work record); `work/wayfinder-maps/uncomplect-audit/assets/refresh-2026-12-16.md` (many tickets stale vs HEAD; two audit records still name old Trigger order); `work/wiki/reports/quality-check-2026-12-12/review-coverage.md` (41 of 155 commits "inferred" reviewed only by file overlap).
- **How often / how costly:** Each audit finds duplicates (fable audit: 24 of 59 leads already recorded, 10 of those in another audit); owner spends sessions on "close stale", "fix stale records", "merge"; ticket queue 18 pending + 25 open maps at HEAD 2026-12-19.
- **Status today:** Partially cleaned (2026-12-15 housekeeping; Dec 16 refresh); the structure still needs manual truth maintenance; no check that a closed fix updates its records.
- **If ported as-is to Go:** carries over if records are copied; without one current source it compounds in a new repo.
- **Ideal design (infinite time):** one live work list per effort plus one decision log; records generated/checked against commits; audit findings filed only after a "still holds at HEAD" check; automatic stale-ticket detection.

### F7. Agent instructions and rules grew huge with weak measured effect
- **What:** Tens of thousands of words of rules, 40+ skills and generated indexes load into every agent turn. A controlled trial found no score gain from the process text; several files contained wrong or contradictory facts.
- **Category:** P
- **Evidence:** `work/issues/assets/agent-text-audit-2026-12-04/RESULTS.md` (A vs B diff 0.0, B vs C −0.25; no set harmful; main gain was removing the 8,500-token structure index, later deleted) and its `structure-index/RESULTS.md`; `work/_closed/fable-audit/assets/development-environment.md` §3 (nine wrong sentences: duplicate judge role name, git sentence contradicts config, warm costs 2–3× too low, skills name a merger subagent that does not exist, `CODING_STANDARDS.md` violates itself); `work/_closed/hex-comparison/assets/candidates.md` C-01/C-02 (80 files; AGENTS.md 100 KB in the compared repo); HEAD (known): AGENTS.md already trimmed to 84 lines, but 44 skills and 283-line `CONTEXT.md` remain.
- **How often / how costly:** Every turn pays prompt tokens; agents also follow contradictions; the audit-owner spent two sessions measuring it; 341 permission blocks/6 weeks are minor noise (development-environment §4).
- **Status today:** Partly fixed: root text rewritten 29.5 KB→3.5 KB, index deleted, skills cut to 44 (9 model-invocable); pointers partially restored by owner; wrong prose mostly corrected.
- **If ported as-is to Go:** carries over if copied; map says copy only needed. Docs that don't match the new code would be worse than none.
- **Ideal design (infinite time):** a short, tested guide plus mechanical checks; skills only for workflows with demonstrated use; facts live in one place that a generator keeps current.

### F8. Dialogue-state tracking drifts from the story and is not measured
- **What:** The Quantifier infers Room and Characters present from prose; wrong ids/names, duplicated added Rooms, and off-map movement leave the sidebar and later prompts wrong (stale Room, stale Character card) while the story has left the map. No accuracy score exists.
- **Category:** U
- **Evidence:** `work/_closed/simplify/assets/2026-12-audit.md` (243 messages across 3 DBs: 1 Trigger fired, 0 added Rooms offered; msg 85 Bellhaven Bank vs pinned financial_office + 7 KB Jezebel card; 10/16 added Rooms duplicate; perspective/presence faults); `work/wayfinder-maps/invariant-audit/assets/REPORT.md` llm-01/llm-02/llm-03, world-04, http-01; `work/wayfinder-maps/fable-audit/assets/engine-defects-and-risks.md` findings 9, 11, 12; `work/wayfinder-maps/reframe/assets/reframe-report.md` §1 (five descriptions, most likely dialogue state tracking; action resolution absent).
- **How often / how costly:** Wrong state in long parts of every measured trial (14–20 wrong State lines in one story; 70 of 202 entries); a wrong Room then moves the story and costs an extra Quantifier call per turn (half of calls). The product's core differentiator fights play.
- **Status today:** Partly improved (Room id collision fixed `f7cea890`/`901f93cf`; Trigger order deterministic `5202a557`, later list order `b115dfab`; parser accepts added-room names; Character cards now stored as ids), but the drift mechanism and its measurement are open (ambition C1/C3; prompt-evals, jev-quantifier maps).
- **If ported as-is to Go:** carries over unchanged — it is a domain/prompt design, not Rust.
- **Ideal design (infinite time):** make tracked state explicit (known places, characters, unknown/off-map as valid states), resolve names→ids in one parser, show nothing stale, and measure joint goal accuracy per prompt/Connection before expanding mechanics.

### F9. Storage shape mixes domain objects, hand-kept column lists and versioned migrations
- **What:** Domain structs double as stored JSON; each table has hand-maintained COLUMN lists and positional reads; every model change needs schema+mapper tests; many branches add migrations.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/uncomplect-audit/assets/REPORT.md` U12/U13/U20/U29; `work/wayfinder-maps/invariant-audit/assets/REPORT.md` storage-01/02/03/06/09/11, gate-04; `work/issues/assets/quality-check-2026-12-12/code-quality.md` (largest files `plumbing.rs` 1,024 / `gate.rs` 986; `DbGame` column lists); `work/_closed/simplify/map.md` (01/02/13: ChangeCounters removed −1,012, migrations v9–v38 squashed −1,859, dead prompt columns −v40); HEAD: `plumbing.rs` now 352 lines, `scene_state.characters_present: Vec<String>`; `src/domain/model/message.rs:53-54` still stores both `message_type` and `kind`.
- **How often / how costly:** Each new field touched struct, `from_row`, `to_sheet`, schema, tests, and often a migration; branch collisions used the same `user_version` (ambition 04 report: v35 with `scene_entries` and no `memory_entries`); Swipe cards cost ~641 KB/game (15.3 KB/swipe) before ID storage; data loss possible on failed multi-step writes (storage-04, invariant ticket 07).
- **Status today:** Much improved Dec 13–17: one base schema, ChangeRevision, dead columns dropped, cards→ids, Backend enum removed `8e6cbad4`; remaining hand lists and JSON blobs in domain types (U29 partly open).
- **If ported as-is to Go:** carries over; *worse*, because Go has no serde derive or compile-time column mapping and every `Scan`/`json.Unmarshal` error is a runtime mistake (fit report found unchecked `json.Unmarshal` and panicking `Encode` in the slice).
- **Ideal design (infinite time):** one versioned storage-model package with its own structs and checked column mapping (generated or one destructure per table), tolerant JSON at the boundary but `deny_unknown_fields` on authored files, one schema base with a small migration history.

### F10. One model call has too many owners: recording, retry, empty-answer judgement, Connection lookup
- **What:** The Job picks a Connection and call settings; the recorder also reads the Connection, decides retries per error, judged empty answers after saving, and callers had varied retry/log behaviour.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/uncomplect-audit/assets/REPORT.md` U4/U6/U7/U22/U23; `work/wayfinder-maps/uncomplect-audit/assets/refresh-2026-12-16.md` (U4/U7/U23 status at HEAD); `work/wayfinder-maps/uncomplect-audit/issues/03-grilling-reopen-three-earlier-decisions.md` (U7 accepted: any error retries; U5 fixed; U26 reopened); HEAD: `src/application/llm_recorder.rs:79-100` loops `complete_and_read` on any `Err`; `src/application/agents/trait_def.rs` etc.
- **How often / how costly:** Was 4 recorders and 2 Connection reads per call; a failed log write after a good answer caused a paid retry (rare but accepted); empty answer recorded Healthy while Job failed; model-family markers (Gemma `<channel|>`, thought tags) scattered in application code — all now one seam.
- **Status today:** Mostly fixed: one recorder path, one empty-answer rule (`NonEmptyText`), model workarounds per Connection (`f35ddd01`), role health reads newest row per Role (`c33a416a`/`0d038a66`); U7 remains by owner decision; `agent_name: &str` and `AGENT_DIALOGUE` residue partly open.
- **If ported as-is to Go:** carries over conceptually; *worse* with error-value plumbing unchecked. The fixes are design wins to port, not friction.
- **Ideal design (infinite time):** the Job builds one immutable `CallPlan`; the recorder owns one try, the record write and the exhaustive `LlmFailure::earns_second_try`; readers get `NonEmptyText`; Role is an enum.

### F11. Busy state, locking and shutdown rely on careful single-process coordination
- **What:** The Job holds a Game through a gate; lock order and "one process per DB" exist mostly in comments; an Autoplay run kept calling after Ctrl-C; two readers of the active pointer raced; failed writes can leave inconsistent state.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/fable-audit/assets/engine-defects-and-risks.md` finding 2 (Ctrl-C kept 25 s of model calls; probe log), 1; `work/wayfinder-maps/invariant-audit/assets/REPORT.md` gate-02, gate-04, gate-05, gate-07, storage-04; `work/issues/assets/ambition-audit-2026-11-28/04-invariants/report.md` F7 TLA+ counterexample (4-state trace); `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §2 (Go slice lock held across I/O; panic left lock → all Games hung; missing revision bump on failed Job).
- **How often / how costly:** Races need dedicated tests (races.rs, verify-gate TLA+ model); a crash/refused reset can strand state; a user hitting Ctrl-C pays for a whole remaining Budget. The Go slice reproduced two new ordering bugs immediately.
- **Status today:** Partly fixed: one active-Game read per request `bad465e2`, snapshot busy read `be062578`, Go-slice fixes for release/failure ordering; at HEAD no signal handler found in `src/bootstrap`/`utils`/`main.rs` (grep known), so Ctrl-C behaviour likely unchanged; lock order still comment-only; no file lock/busy_timeout found in `db.rs` (single WAL).
- **If ported as-is to Go:** *gets worse*. Go adds goroutines and explicit locks; the slice proved a lock bug before the first turn worked. Requires deliberate ownership, cancellation and one-writer tests.
- **Ideal design (infinite time):** a single process registry owning busy/Job cancellation; one hold type; every write transaction includes its release/revision action; process-level DB lock or single-writer service; shutdown cancels Jobs first.

### F12. One active Game pointer per server process blocks multi-tab play
- **What:** The server tracks one active Game globally; handlers read that pointer, so two tabs cannot play different Games. Switching creates races unless every Game-bound route re-checks the header under the lock.
- **Category:** D
- **Evidence:** `work/issues/assets/pending-audit-2026-12-15.md` issue 01 (one active pointer read per request, 13 call sites; owner wants two tabs "later"; future-states); `work/wayfinder-maps/invariant-audit/assets/REPORT.md` gate-02/http-01; `work/_closed/turn-state-model/assets/sketch-25-new-design.md`; `work/_closed/simplify/assets/2026-12-audit.md` ("two Games in two browser tabs" Oct 22 owner intent); HEAD `src/adapters/driving/http/utils/request_layers.rs:6,30-35` (`x-chronicler-game` header check).
- **How often / how costly:** It forced an extra request middleware (`refuse_stale_game`) and a single-read rule; the two-tab feature is blocked; a switch between checks can still target the wrong Game if routes miss the layer.
- **Status today:** Open/parked (future-states; active-Game read fixed Dec 5 `bad465e2`). Current design deliberately still one active Game.
- **If ported as-is to Go:** carries over; Go makes per-request Game context natural and removes a whole middleware/race class.
- **Ideal design (infinite time):** every request/URL carries the Game id; no process-global active pointer; only "default Game pick" is session state.

### F13. First word latency: no streaming, memory writer before the narrator, HTTP client rebuilt per call
- **What:** A player waits 2.5–3.3 s of blank pending row on a normal turn, 21–52 s on cut turns while the story-memory writer runs first; each model call builds a new reqwest client.
- **Category:** U
- **Evidence:** `work/issues/assets/ambition-audit-2026-11-28/01-faster/report.md` §B1/B2/B3 (first text 0.96–1.89 s of 2.46–3.28 s; cut turn 51 s; `reqwest` client 0.08–0.54 s, median 0.21 s per call; prompt JSON 89–97 KB); `src/adapters/driven/llm/transport/utils/request.rs:77` (`stream: false`); `src/adapters/driven/llm/transport/utils/client.rs:26`; `src/application/pipeline/job.rs:392-397` (story memory writer before narrator); `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`.
- **How often / how costly:** Every turn; cut turns are 5–13× slower and hurt most; streaming is the held-back fix with the owner's two open questions (may a later-refused draft show; does Autoplay stream).
- **Status today:** Open; streaming issue 30 pending, write-ahead landed (after response) but the before-narration writer still runs for cuts; shared client not built (known, grep `Client::builder`).
- **If ported as-is to Go:** carries over; Go makes SSE/streaming and a shared client straightforward, synctest makes timeout tests cheap — a good early win.
- **Ideal design (infinite time):** stream draft text over SSE into an in-memory draft (never stored), release controls when saved, run the memory writer between turns or after the response, share one HTTP client with per-call timeout.

### F14. Configuration is re-read per Step; owner accepted "load late" rather than one snapshot
- **What:** `world_bundle()` and settings/preset reads occur in several Job steps; a settings edit during a Job gives one generation two configurations. The owner kept live reads; the story-memory writer was split into its own Step on Dec 17.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/uncomplect-audit/issues/02-grilling-configuration-inside-one-generation.md` (answer 2026-12-16: keep load-late); `work/wayfinder-maps/uncomplect-audit/issues/08-task-one-set-of-inputs-for-each-generation.md` (merged `240f0539`, rule 8 row; `world_bundle()` still in `job.rs:436,684,903,919,945,968`); `work/wayfinder-maps/uncomplect-audit/assets/refresh-2026-12-16.md` ticket 02/08; `work/wayfinder-maps/invariant-audit/issues/03-grilling-small-product-rules.md` (gate-06 Game-settings half built `f5169149`).
- **How often / how costly:** Rare one-player edit during a Job; the cost is confusing test setups and extra reads per step. Accepted so not a defect.
- **Status today:** Accepted with reason (load late, pass ids); rule 8 story-memory Step landed 2026-12-17; global settings save still has no busy refusal beyond Game settings.
- **If ported as-is to Go:** carries over by owner choice; live reads are cheap but need explicit transaction boundaries per call.
- **Ideal design (infinite time):** if keeping live settings, define one read boundary per model call (the `CallPlan`) and document it; otherwise snapshot per Job.

### F15. Ambient clock and clock-derived ids in domain code
- **What:** Constructors call `Utc::now()` (and `env::var` in settings), so ids/timestamps depend on wall time and tests depend on dates; two Rooms added in one second once shared an id.
- **Category:** D
- **Evidence:** `work/issues/pending/52-chore-the-domain-code-reads-the-clock.md` (pending; lists sites); HEAD grep (known): `src/domain/model/state/message_types.rs:57`, `src/domain/model/generation.rs:162`, `src/domain/model/message.rs:89`, `src/domain/model/utils/game_name.rs:6`, `src/application/ports/llm_provider.rs:147`, `src/application/llm_recorder.rs:231`; `work/issues/assets/ambition-audit-2026-11-28/04-invariants/report.md` D2/D5; `work/wayfinder-maps/agnesse-and-tear/issues/04-research-agnesse-capabilities.md` (17 clock sites; clock port take); `work/_closed/hex-comparison/assets/candidates.md` C-31 (broad ban rejected earlier).
- **How often / how costly:** Medium: duplicate ids (fixed for added Rooms by name-derived ids), property tests need clock stubs, tests read the clock; no visible bug today except old ids.
- **Status today:** Partly fixed (`Room::new_dynamic` gone; added-room id name-derived); clock reads remain (pending issue 52; owner has not chosen clock port).
- **If ported as-is to Go:** carries over and worsens if `time.Now()` is called directly in domain constructors.
- **Ideal design (infinite time):** pass `now`/id source as value parameters; one clock seam at the edge; deterministic ids from state/hash.

### F16. One-impl hooks, string dispatch and a union-of-all-inputs AgentSettings
- **What:** Three hook traits have one implementation and no test fake; the runner dispatches on a string `agent_type`; the shared `AgentSettings` accumulates Options-only fields.
- **Category:** D
- **Evidence:** HEAD (known): `src/application/agents/trait_def.rs:10,23,32`; `src/application/agents/runner.rs:16-17,33` (`match config.agent_type.as_str()`); `src/domain/model/agent.rs:195-196` (`option_count`, `authors_note` in `AgentSettings`); `work/issues/assets/ambition-audit-2026-11-28/02-delete-half/report.md` C-traits patch (net −36 lines, not landed; simplify skipped); `work/issues/assets/quality-check-2026-12-12/drift-verdict.md` §4 ("union of every Agent's inputs"); `work/issues/assets/pending-audit-2026-12-15.md` issue 33 (traits collapse still open; old patch obsolete).
- **How often / how costly:** Small per use, but forces `Box<dyn>`, duplicated defaults and docs; every new Agent field touches a shared struct. Ambition audit called out traits as one-impl abstractions.
- **Status today:** Open: traits and string match still at HEAD; unknown types now warn+skip (fixed `7df08fec`) rather than disappear silently; Options-only fields remain in shared settings.
- **If ported as-is to Go:** Go interfaces are structural and cheaper, but a string switch without exhaustive check is worse; shape should be concrete types per hook.
- **Ideal design (infinite time):** concrete `QuantifierAgent`/`OptionsAgent`/`StoryMemoryWriter` fields, closed `AgentType` enum with exhaustive config switch, Options context only on Options.

### F17. Prompt text is interpolated raw; sanitizing/stripping model markers is fragile
- **What:** Prompt layers embed authored/stored text without escaping `<`/`>`; model-family markers are stripped only opportunistically (removed from application code only Dec 18). A typed `</ConversationHistory>` can close a block; `<br>`/`<Jezebel>` tags reached stored story text.
- **Category:** D
- **Evidence:** `work/issues/assets/ambition-audit-2026-11-28/03-bugs-to-properties/report.md` G3/D3 (counterexamples with `</ConversationHistory>`, `</role>`, `"<channel|>"`; `sanitize_llm_output` non-idempotent); `work/wayfinder-maps/invariant-audit/assets/REPORT.md` llm-04 (empty message text), http-05 (stored tags); `work/wayfinder-maps/uncomplect-audit/issues/16-task-model-workarounds-behind-one-connection-seam.md` (resolved `f35ddd01`); `work/issues/closed/21-narration-line-break-tags.md` (closed 2026-12); `work/issues/pending/93-bug-narration-writes-xml-speaker-tags.md`; HEAD: `src/application/prompting/builders/sections.rs:14-36` only filters `{{...}}`, no tag escaping; adapter seam exists `f35ddd01`.
- **How often / how costly:** Rare but real (tags seen in stored DB; a model can close prompt blocks); sanitizer bugs and stale markers cost debugging across 36 files before the seam.
- **Status today:** Partly fixed: model-family workarounds behind one Connection seam, empty answer judged; `<br>` issue 21 closed 2026-12; escaping G3 not done at HEAD (`sanitize_for_prompt` only filters `{{...}}`); issue 93 XML tags pending owner choice.
- **If ported as-is to Go:** carries over; Go's `html/template` won't help prompt text; escaping must be explicit.
- **Ideal design (infinite time):** typed prompt parts that escape `<`/`>` once at render; adapter returns clean text with no markers; one sanitizer at the port; tests for closing tags per layer.

### F18. Token budget / prompt-fitting edge rules are intricate and easy to get wrong
- **What:** Prompt assembly estimates tokens at 4 chars/token, drops whole Messages, clamps response room at 1 token, and treats a cut answer as complete unless the caller notices. Multiple invariants broke under search.
- **Category:** D
- **Evidence:** `work/issues/assets/ambition-audit-2026-11-28/04-invariants/report.md` D1/D1b/D2/C6/C8 (long input overruns; `.max(1)` exceeds window; one Message above writer limit alone); `work/wayfinder-maps/invariant-audit/assets/REPORT.md` llm-05/llm-06/llm-10/c6; `work/wayfinder-maps/fable-audit/assets/engine-defects-and-risks.md` finding 4 (length cut reads Ready); `work/issues/assets/pending-audit-2026-12-15.md` issue 06; recent commits `c505deb6`/`a9c91fc2` (per-call Max output tokens), `3ffb89c0` (24,576 history).
- **How often / how costly:** Rare under default window; hits long inputs/cut answers; each rule needed proptests/Kani, and earlier assumptions (accuracy of 4 chars/token) failed under non-Latin/long input.
- **Status today:** Partly fixed: issue 100 redesign landed Dec 18 (own output room per call); issue 06 overflow-guard fix is tracked under invariant-audit ticket 04 (not re-verified here); finish_reason surfacing not re-checked at HEAD (inferred still open from fable finding 4).
- **If ported as-is to Go:** carries over; port the invariants as properties, not the 1-token clamp.
- **Ideal design (infinite time):** one budget type that refuses an impossible fit, character-safe truncation, reports finish_reason to the Job, property tests for input<limit and window contract.

### F19. Prompt presets and Mode rules duplicated; Allowed Modes not validated
- **What:** Default system/IF presets are ~93 % identical; Mode-change defaults and preset visibility live in both Rust and JS; `allowed_modes: []` accepted; preset types/slots enumerated in many places.
- **Category:** D
- **Evidence:** `work/_closed/simplify/assets/2026-12-audit.md` (4,702 lines of preset machinery; 52/56 lines identical); `work/_closed/simplify/assets/unit-tests-and-presets-audit.md` Part B (mode rule in 5 places; dummy Novel for Options; lists); `work/issues/assets/quality-check-2026-12-12/drift-verdict.md` §3; `work/issues/pending/84-feature-validate-allowed-modes-and-mode-preset-slots.md`; `work/_closed/simplify/map.md` ticket 18 (API cleanup landed).
- **How often / how costly:** Every preset/mode feature touches multiple layers; drift already visible (Mode defaulting in JS); owner manual edits can create unreachable presets.
- **Status today:** Partly improved (preset API cleanup `89fbb9f7`; per-Game Response Length and Options button landed, issues 88 and 89 closed by 2026-12-19); Mode rule still duplicated in HTTP/JS; Allowed Modes validation pending 84.
- **If ported as-is to Go:** carries over; Go server templates + JS duplication would remain.
- **Ideal design (infinite time):** domain function decides Mode transition and validates presets at load/save; one set of preset seed text; JS only displays server-computed values.

### F20. Dead or test-only abstractions survive because tests reference them
- **What:** Fields/types with no production reader stay alive via tests/guards: `currently_meeting`, earlier ChangeCounters and dead storage methods.
- **Category:** D
- **Evidence:** `work/issues/assets/ambition-audit-2026-11-28/02-delete-half/report.md` (§A: 10 dead items cost 17 files due to `StorageCall` enum/change tables; `currently_meeting` no production reader); `work/issues/pending/86-feature-server-state-proptests-and-return-to-added-rooms.md` (`currently_meeting` write-only; split removal); HEAD: `src/domain/model/trigger.rs:98-128` still present; `work/_closed/simplify/map.md` 01/02 removed ~2,871 lines of unread counters/migrations.
- **How often / how costly:** Low per item, but measured: deletion of one dead storage method cost 17 files; unread ChangeCounters/spec cost 1,512 lines; mutation survivors showed dead code and checks no test could fail.
- **Status today:** Partly fixed (ChangeCounters gone, Backend enum gone, schema squashed; `GenerationStatus` is gone at HEAD — the file now holds failure-kind text); `currently_meeting` and mutation-survivor cleanup open.
- **If ported as-is to Go:** goes away only if porting the current tree; carries if porting old shapes; test-only dead fields are cheap to leave and costly to remove later.
- **Ideal design (infinite time):** delete anything with no production reader; tests assert behaviour, never pin dead fields; mutation run exposes no-op code.

### F21. Test-only seams compiled into the production binary by default
- **What:** `default = ["testing"]` enables diagnostics/failure injection in every build; `#[cfg(feature = "testing")]` seam count grew from 21 to 37 in a week.
- **Category:** D
- **Evidence:** `Cargo.toml:56-58` (`default = ["testing"]`, `testing = ["diagnostics"]`) and `Cargo.toml:62-94` required-features; `work/issues/assets/quality-check-2026-12-12/code-quality.md` §3–4; `work/issues/assets/quality-check-2026-12-12/drift-verdict.md` §1 (16 new sites are labels but caveat: shipped binary includes them); `work/_closed/simplify/assets/2026-12-audit.md` (shipped binary contains test-only failure injection and panics).
- **How often / how costly:** Risk of production-only code rot and debugging confusion; every test seam drags API visibility; one dead production setter removed only when refactor noticed it.
- **Status today:** Open; default feature unchanged at HEAD; seam count 37 at 2026-12-12.
- **If ported as-is to Go:** *gets worse*: build tags (`//go:build`) are coarser and test helpers in non-`_test.go` files ship unless carefully separated.
- **Ideal design (infinite time):** production build has no test hooks; substitutes are in `_test.go` or the composition root injects fakes; a release build check proves absence.

### F22. Tool ecosystem limits and pinned old versions add work
- **What:** Tooling gaps: `playwright-rs` 0.9 lacks APIs (`wait_for_function`, screenshot builder), `proptest`/tempfile gated off Windows, `harper-core` heavy, Rust 1.88 pinned while newer compilers speed builds, `cargo-mutants` bugs, Kani RAM/timeouts, `tokei/scc/cloc` absent.
- **Category:** R
- **Evidence:** `work/wiki/reports/mutation-testing.md` (cargo-mutants skips `--exclude-re`; leaves mutants after SIGKILL; no commit in output; full run 22 h; 23 % unviable; 35 s/mutant); `work/issues/assets/ambition-audit-2026-11-28/04-invariants/report.md` (Kani 3.7 GB OOM; timeouts up to 900 s); `work/wiki/reports/language-choice-for-local-agents-2026-12.md` (Rust 1.88 pin; parallel frontend/other levers; Playwright-Go lag; Harper no Go binding); `work/issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md` (Windows gap); `work/issues/pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md`.
- **How often / how costly:** Tooling workarounds owned by agents: patches, lock bumps, offline fetch, skip lists, huge run times. Mutation-command issues alone span issues 53–56 and 5 retro tickets.
- **Status today:** Open; Rust pinned 1.88; owner dropped further Rust speed work 2026-12-18; port measures Go.
- **If ported as-is to Go:** old gaps vanish with Rust, but new ones exist: Go non-exhaustive switch/nil/unchecked errors, HTML template runtime errors, pure-Go SQLite 23 MB and 39 s cold link, Playwright-Go community lag (fit report §1, §7). Keep browser tests in TS Playwright.
- **Ideal design (infinite time):** mainstream maintained tools in their best language; pin toolchain intentionally and upgrade on a measured cadence; keep test harness independent of server language.

### F23. Prompt quality is tuned mostly by reading, not measured
- **What:** Prompt changes were judged by prose review or narrow trials; trial packs lacked counts for off-map state, wrong characters, room/portraits; no joint goal accuracy; a mechanism's value was never tested.
- **Category:** T
- **Evidence:** `work/_closed/fable-audit/assets/audit-catalogue.md` C1/C3 (mechanism value and measuring tool; needs credit); `work/_closed/fable-audit/assets/engine-defects-and-risks.md` finding 14/story faults; `work/_closed/prompt-evals/assets/trial-results.md`; `work/wayfinder-maps/reframe/assets/reframe-report.md` §1; `work/wayfinder-maps/nuance-audit/assets/report-2.md`.
- **How often / how costly:** Prompt edits and new agents require trial runs; without counters, regressions like perspective scramble and stale cards survived many changes; eval harness itself grew 4,008 lines (+ tests).
- **Status today:** Partly improved (prompt-evals maps, `scripts/eval/` checkers); still no automatic score for state accuracy or perspective in gate.
- **If ported as-is to Go:** carries over; evals are language-neutral and should move with the port.
- **Ideal design (infinite time):** named, automated counts per fault (state accuracy, perspective, format tags, repetition) in every trial; judge comparisons with error bars.

### F24. Validators and build tooling exist twice (Python and Rust) and carry dead sediment
- **What:** Python scripts duplicate Rust guardrails (DOC anchors, Rust lexers, route table) and `build.py` has dead flags/plan builders; unreferenced scripts and tests remain.
- **Category:** P
- **Evidence:** `work/_closed/simplify/assets/scripts-audit.md` (8,575 script lines reviewed; `validate_docs.py` duplicates DOC-anchor rules and route table; two Rust lexers; dead `--release`, `install-hooks`, 2 unreferenced scripts; ~985 lines savable); `work/_closed/simplify/map.md` tickets 05/10/11 (cleanup landed some, skipped others); `work/issues/assets/quality-check-2026-12-12/code-quality.md` (scripts/ includes python); HEAD (known): `scripts/` 37,050 py lines, `build.py` still drives many steps.
- **How often / how costly:** Every gate runs both layers; changes to a rule need two edits; dead scripts and flags cost confusion; the 37k Python tree is larger than the Rust engine.
- **Status today:** Partly cleaned by simplify 05/10/11; duplicate lexers and several deferred cuts remain (simplify map skipped list).
- **If ported as-is to Go:** carries over if copied; a new repo should keep only one build/test driver and language-native linters.
- **Ideal design (infinite time):** one build driver around standard tools; one owner per check; delete unreferenced scripts whenever noticed.

### F25. Comment passes and layered reviews churn without improving yield
- **What:** Six review skills plus mandated comment passes ran per ticket; comment-fixer approved ~26,000 comment decisions, restored ~14 % of edits, and reviews find flat serious-defect counts; quality metrics did not degrade after text prune/model switch.
- **Category:** P
- **Evidence:** `work/issues/assets/quality-check-2026-12-12/review-yield.md` (96 comment passes; 14 % restoration median, flat after fix; findings per run flat; serious A findings trend 0.0 in last period); `work/_closed/simplify/assets/comment-audit` (`work/wayfinder-maps/comment-audit/assets/REPORT.md`: 3,454 blocks; 173 tautologies; 2 stale/2 excuses; 206/409 summaries restated paths); `work/issues/assets/quality-check-2026-12-12/code-quality.md` (quality same/better; comment restore pressure); `work/_closed/fable-audit/assets/development-environment.md` §3 (skills contradict AGENTS.md); `work/wiki/reports/test-suite-review-2026-12-13.md`.
- **How often / how costly:** Every ticket pays several agent passes; comment passes reported hundreds of edits per run; 20 of 139 edits were later restored. Review coverage 59 commits only inferred.
- **Status today:** Partly addressed (header rule deleted 2026-12-05; owner deleted after-plan workflow skills 2026-12-17, kept per-branch code review + drift checks); comment-pass rule still present.
- **If ported as-is to Go:** carries over if skills copied; the new repo should start with one code-review pass and no mandatory comment pass.
- **Ideal design (infinite time):** review for correctness/behaviour; comments only for non-obvious reasons; no numbered token edits; measure review yield and drop steps with flat value.

### F26. First-run, error display and security basics failed a stranger
- **What:** A keyless fresh start showed "engine failed with an internal error", Settings said "No calls yet", `Test Realm` was seeded, empty `POST /games` returned raw 422, and any web page could POST to `/connections/test` (sending the env API key).
- **Category:** U
- **Evidence:** `work/_closed/simplify/assets/2026-12-audit.md` §3–4 (probe screenshots 08/09; keyless errors; Origin bypass accepted); `work/wayfinder-maps/fable-audit/assets/engine-defects-and-risks.md` finding 1 (probe `curl` leaked env key; stored key in HTML; `data/settings.json` served), finding 5 (javascript links/remote images in story log); `work/_closed/simplify/map.md` 07/08/16 (MissingApiKey, form validation, test images); HEAD: `src/adapters/driving/http/utils/request_layers.rs:34-39` Origin/Host check; `simplify` removed test connection mock.
- **How often / how costly:** First-run blocked strangers (README had 202 words, no key names); security leak sat open on main 32 days; each is small to fix but blocks release.
- **Status today:** Mostly fixed Dec 13 (MissingApiKey banner, settings warnings, keyless UX, form validation, dead deps/images, cross-site middleware); some model/UX details remain (pending issues 30, 61).
- **If ported as-is to Go:** re-implement server-side; Go template auto-escaping helps HTML but not prompt/JS sanitizing; CSRF/Origin check still needed.
- **Ideal design (infinite time):** first run validates config and says the cause; never seed test data; reject unknown form fields; cross-site/Origin middleware and no keys in HTML from day one.

### F27. Dashboard is desktop-only; action bar crowding and mobile layout break play
- **What:** At tablet/phone widths the sidebar clips the estate photo/character, tabs overflow, the action bar/autoplay stack consumes ~31 %, leaving ~3 lines of story.
- **Category:** U
- **Evidence:** `work/_closed/simplify/assets/2026-12-audit.md` §3 (screenshots 02-tablet-768, 03-phone-390; 768px sidebar clipped; 390px 3 lines; `dashboard-design` 0/11 at audit); `work/wayfinder-maps/dashboard-design/map.md`; `work/issues/pending/87-feature-action-input-history-with-arrow-keys.md`; compact action bar issues 95 and 96 are closed by 2026-12-19 (`work/issues/closed/95-feature-compact-action-bar.md`).
- **How often / how costly:** Every phone/tablet player; the owner wanted a phone layout; visual check and dashboard-design tickets still open.
- **Status today:** Open: compact action bar and status-slot gaps closed (issues 95/96), but the responsive/mobile layout and dashboard-design remainder are open.
- **If ported as-is to Go:** carries over (CSS/HTML assets unchanged per port map).
- **Ideal design (infinite time):** responsive layout with a bottom bar that doesn't cover story; movable controls and a single place for status; measure lines visible at 390×844.

### F28. Harper spell/grammar checker compiles into the binary though disabled by default
- **What:** `harper-core` is a full NLP engine in `Cargo.toml`, pulled into the build for a text-check feature that ships `Disabled`; no Go equivalent exists.
- **Category:** R
- **Evidence:** `Cargo.toml:33,101` (`harper-core`, dev profile opt); `work/_closed/simplify/assets/2026-12-audit.md` §3 (36 files, default Disabled, browser spellcheck exists); `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §7 (no Go equivalent; text check untested); `src/adapters/driven/text_check/harper_text_checker.rs:1-12` (Harper implementation); `work/_closed/simplify/map.md` ticket 03 (dropped wrapper not crate).
- **How often / how costly:** Build size/time and dependency surface; tests were custom-optimised in dev profile; feature is off by default.
- **Status today:** Open: crate still present at HEAD; simplify dropped wrapper/API but kept Harper.
- **If ported as-is to Go:** *goes away* only if text check is dropped; otherwise needs an external service or WASM (harper.js early access), a new cost.
- **Ideal design (infinite time):** rely on browser/OS spellcheck or an opt-in service; keep heavy NLP out of the server binary.

### F29. File-length and path-coupled guardrails force god files and freeze moves
- **What:** 2,000-line file cap plus path-based rules (`handlers/` required for form checks, impl must sit near type, free fns only in allowlisted folders) made `gate.rs` the only legal place for story logic and blocked flattening.
- **Category:** D
- **Evidence:** `work/wiki/reports/drift-checks.md` (gate.rs 943→1,600 lines; issue 97 split, issue 98 lost tests); `work/issues/assets/ambition-audit-2026-11-28/02-delete-half/report.md` (flattening blocked; ~90 lines gain; allowlist edits needed); `work/issues/assets/44-guardrail-value-audit/audit.md` (G3/G4/G10/G22/G25 path rules); HEAD (known): `gate` split to 10 files 1,487 lines, `job.rs` now 1,201 lines.
- **How often / how costly:** Forces splits along guardrail-legible paths, not cohesion; every move edits allowlists; gate.rs grew to 1,600 lines before issue 97; code review finds it harder to navigate.
- **Status today:** Partly fixed: gate split into `application/generation/gate/` (2026-12-17, issue 97); rule structure still path-based and file-length caps still 2,000.
- **If ported as-is to Go:** carries over if the guardrail set is copied; Go slice already has 2,000/3,000 line package budgets.
- **Ideal design (infinite time):** enforce module boundaries by imports/types, not filenames; size limits advisory; no allowlist tied to folders.

### F30. Domain vocabulary is split across product words and missing field terms
- **What:** The repo describes itself five ways; missing terms (dialogue state tracking, action resolution, storylet, experience manager, user simulator, structured outputs) are used in literature; two meanings for some words (Step, PresetType, Low).
- **Category:** D
- **Evidence:** `work/wayfinder-maps/reframe/assets/reframe-report.md` §1–2 (five one-line descriptions; 3 problems; five words missing); `work/_closed/uncomplect-audit/assets/REPORT.md` "Terms that carry more than one meaning today"; `work/wayfinder-maps/conceptual-integrity/map.md` (open questions on what earns an entry; evidence entries don't force alignment); `CONTEXT.md` (product terms, avoids).
- **How often / how costly:** Each new agent picks its own design ("model writes story then state is read" vs "engine decides"); glossary drifts (e.g. "turn", "replay blob" banned); docs and specs use old words.
- **Status today:** Open: reframe and conceptual-integrity maps open; `CONTEXT.md` updated per changes; a few terms added; no mechanism makes new writers use field words.
- **If ported as-is to Go:** carries over if code/docs copied; a fresh repo needs a small glossary plus field words from day one.
- **Ideal design (infinite time):** one glossary with product terms and engineering/problem-name aliases; specs use the field words; new concepts require an entry only when they cross a boundary.

### F31. Packaging/operability assumptions (data next to binary, served data folder, DB location)
- **What:** Data/DB paths sit next to the binary; cleaning the target dir deletes Games/settings; the server served the whole `data/` folder; edits to data files never reach an existing DB; Windows unsupported in tests.
- **Category:** U
- **Evidence:** `work/wayfinder-maps/fable-audit/assets/engine-defects-and-risks.md` findings 3, 8, 1 (data dir served; clean target deletes data; boot seeds only missing rows); `work/wiki/reports/language-choice-for-local-agents-2026-12.md` (§1/3 deployment, Windows); `work/issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md` (Windows dev deps); `work/issues/pending/60-chore-merge-global-rules-into-the-world-description.md` (seed overwrite rule open); `src/bootstrap` path conventions (`ENVIRONMENT.md`).
- **How often / how costly:** A user copying the binary elsewhere sees an empty page (finding 8); author edits to World/Character files don't apply to an existing DB; release packaging undefined.
- **Status today:** Partly fixed: `--seed-dir` and keyless UX (simplify 07/16), security middleware added; upsert-on-edit and packaging rules still open (owner decisions pending issue 60).
- **If ported as-is to Go:** carries over; Go cross-compiles one `.exe`/binary, so path conventions must be explicit from the start.
- **Ideal design (infinite time):** explicit `--data-dir`/`--db` with defaults under a user data dir; boot upserts seeded files with rules; never serve data except images.

---

## Ideas held back

- **Streaming narration** — held behind a design: port returns one text, draft needs in-memory state, change counters/SSE or new pixels; pending issue 30; owner questions unanswered (may a later-refused draft show; does Autoplay stream). Evidence: `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`; `work/issues/assets/ambition-audit-2026-11-28/01-faster/report.md` §B2.
- **Two Games in two tabs / multiplayer** — blocked by the one active-Game pointer and per-request game wiring; parked in `future-states` (issue 01). Evidence: `work/issues/pending/01-per-tab-games.md`; `work/issues/assets/pending-audit-2026-12-15.md` appendix A.
- **Story memory view (UI to read/fix memory)** — owner hold of 2026-12-05; write-ahead blocker now landed; pending issue 61. Evidence: `work/issues/pending/61-feature-build-memory-view.md`.
- **Moving the story-memory writer off the Send path** — measured 5–13× on cut turns, not built; the write-ahead was built after response but before-narration writer still runs. Evidence: ambition 01 §B1 recommendation; `src/application/pipeline/job.rs:392`.
- **Shared HTTP client** — measured 0.21 s saved per call, not built. Evidence: ambition 01 §B3.
- **Structured outputs / JSON schema for Quantifier and Options** — named as an option; not sent (findings-not-carried N10 no JSON mode). Evidence: `work/_closed/fable-audit/assets/findings-not-carried.md`; `work/wayfinder-maps/reframe/assets/reframe-report.md` item 5.
- **Quantifier mechanism value trial / replacing the Quantifier (single-call tags or Jev-first)** — C1/C3 needed credit; maps `jev-quantifier` and `prompt-evals` open. Evidence: `work/_closed/fable-audit/assets/audit-catalogue.md` C1/C3; `work/_closed/simplify/assets/2026-12-audit.md` options C/E.
- **Executable spec guide / AgNesse ideas** — AgNesse rejected (JVM, no Slim server for Rust, second source); five no-JVM takes not landed (executable-doc step, clock port, proptest strategy module, redacting `Debug`, two build.py selection steps). Evidence: `work/wayfinder-maps/agnesse-and-tear/issues/04-research-agnesse-capabilities.md`.
- **Tear adoption** — deferred: not on crates.io, lock-file bumps/offline gate, no Tokio hook; trial showed proptest caught a bug Tear missed. Evidence: `work/wayfinder-maps/agnesse-and-tear/issues/02-research-tear.md` and `05-research-tear-capabilities.md`.
- **Kani proofs as gate checks** — 3.7 GB per harness and timeouts; issue 40 pending owner decision. Evidence: `work/issues/pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md`; `work/issues/assets/ambition-audit-2026-11-28/04-invariants/report.md`.
- **Landing 7 proptest properties from the ambition audit** — written (+617 lines) but not landed; placement blocked by allowlists/legacy list and Windows dev-deps; kept in evidence only. Evidence: ambition 03 report; pending issue 40.
- **Clock port** — proposed by AgNesse/hex comparison; not done (pending issue 52, owner decision open; broad ban rejected earlier). Evidence: agnesse-and-tear ticket 04; `work/issues/pending/52-chore-the-domain-code-reads-the-clock.md`.
- **Deleting the test/guardrail tiers or large parts** — browser tier cut (16k lines) left to owner because it is the only client check; guardrail value audit recommended 8 deletions/11 replacements, only some applied; simplify map skipped remaining bucket C cuts. Evidence: ambition 02 report; 44-guardrail-value audit; `work/_closed/simplify/map.md`.
- **Rust performance levers** — toolchain upgrade beyond 1.88, crate split and Cranelift were rejected/deferred (October platform-choice; port map dropped Rust control 2026-12-18). Evidence: `work/wayfinder-maps/language-port/map.md`; `work/wiki/reports/language-choice-for-local-agents-2026-12.md`.
- **Dropping `harper-core` entirely** — simplify 03 dropped wrapper, not crate; no Go equivalent. Evidence: `work/_closed/simplify/map.md` ticket 03; fit report §7.
- **"Run only the tests a change can reach"** — high lever (up to 100×) parked pending test-suite-lean; issue 37 pending with no design. Evidence: `work/issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md`; ambition 01 §A.
- **Native Windows support** — dev-dependencies gated off Windows; never built; pending decision issue 34. Evidence: `work/issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md`; fit report §7.
