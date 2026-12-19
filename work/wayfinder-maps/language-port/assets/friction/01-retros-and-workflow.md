# Friction points: retros, audits, build and agent workflow


## Summary: strongest patterns

1. Rust build cost is the dominant environment friction: slow incremental compile/link, ~2 GB per compile, one machine-wide build slot on `minipc`, and a log showing 999 runs / 48,922 s (13.6 h) with full gates at a 372 s median; this is why the Go port map exists.
2. The repo compensates with a large homegrown tool and rule layer: a 1,807-line `build.py`, 13,452 lines of scripts, ~9,300 lines of Rust AST guardrails, a TLA+ model checker workflow, 44 skills and 23 role files; much of it exists to keep a large spec-first test suite honest.
3. Test volume and review rituals consume the rest of agent time: 813 declared spec scenarios, 78,534 lines of tests against 58,884 lines of `src/`, 594 `#[tokio::test]` functions in `tests/http/`, 216 browser scenario tags, 17 audits, and a retro bucket that grew faster than it drained.
4. The recurring agent failures are process seams rather than missing knowledge: shared-checkout collisions, reviews over a moving tree, rule text copied from map to map, subagent/tooling gaps, and "remember to check X" rules that data shows do not hold.
5. Friction that survives a Go port (the Job/busy-state concurrency model, screen/revision protocol, dashboard JS, prompt/model workarounds, schema history, concurrency discipline) should be redesigned; the Rust toolchain machinery (build slot, target seeding, slot scripts) mostly disappears.

Evidence base: `work/wayfinder-maps/retro-issue-bucket/`, `work/wayfinder-maps/weekly-retro-2026-11-04/`, `work/_closed/agent-workflow-friction/`, `work/wiki/`, `ENVIRONMENT.md`, `AGENTS.md`, `CODING_STANDARDS.md`, `tests/STRATEGY.md`, `build.py`, `logs/build_history.txt`, and a light re-check of the current tree. Claims are marked known, inferred or guessed; where a cited finding was fixed since its ticket, Status today says so.

## Entries, highest estimated cost first

### F1. Slow incremental Rust builds and memory cap serialize every agent's edit-to-test loop
- **What:** One edit costs a cargo rebuild and relink (test binaries included), and peak memory per compile (~2 GB) means `minipc` allows only one machine-wide build slot. The journal's wall times for passes (slot waits included) are a 28.6 s median / 168 s p90 for `test-pattern`, 39 s / 238 s for `clippy`, and 372 s for the full gate.
- **Category:** R
- **Evidence:** `work/wiki/reports/language-choice-for-local-agents-2026-12.md:88` (known medians); `ENVIRONMENT.md:16` (1 build slot on minipc, 2 on wsl) and `ENVIRONMENT.md:56`; `logs/build_history.txt` (999 rows, 2026-11-22 to 2026-12-19, 48,922 s total, 821 pass / 178 fail); `work/_closed/platform-choice/issues/07-prototype-crate-split-and-dev-build-loop.md`.
- **How often / how costly:** every agent edit and every gate; 13.6 h of logged wall time in the retained window (the journal is capped at 1,000 lines, `scripts/build_history.py:25`), plus slot waits and host contention (3-way overlap made a wsl gate 169.4 s, ~2x solo).
- **Status today:** accepted with a workaround (build slot). The Go first slice passes the owner's numbers: targeted median 1.42 s at 3 copies vs Rust's 28.6 s; the language-port map remains open.
- **If ported as-is to Go:** goes away by itself for typical packages (Go rebuilds only the edited package; shared `GOCACHE` is concurrent-safe), unless packages grow to PocketBase's 22k-line single-package scale (21.6 s targeted at 3 copies), where it carries over.
- **Ideal design (infinite time):** a compiler/cache with sub-second incremental rebuilds and low per-edit memory for the module graph, so several agents compile concurrently with no machine-wide slot.

### F2. The integration and browser test suite is larger than production code and taxes every gate
- **What:** At 2026-12-13 the suite was 71,577 Rust LOC against 25,599 production LOC (2.8x); by now `tests/` is 78,534 lines against 58,884 lines of `src/`. There are 813 declared spec scenarios in 42 spec files, 594 `#[tokio::test]` functions in `tests/http/`, and 216 browser scenario tags. The browser tier alone ran 200-228 s and `py-tests` 30.6-102 s.
- **Category:** T
- **Evidence:** `work/wiki/reports/test-suite-review-2026-12-13.md:7,9,10,12`; `work/_closed/test-suite-lean/map.md:39-43` (browser scenarios 267 -> 199, runners 49 -> 26 -> 14, wsl full gate 82.8-102.3 s -> 59.7-71.8 s); `tests/STRATEGY.md:42`; current line counts (`find src -name '*.rs'`, `find tests -name '*.rs'`).
- **How often / how costly:** every full gate and every added feature; full-gate history grew from 268-283 s (2026-12-06) to 373-376 s (2026-12-13) before pruning; the map's final benchmark on wsl was 59.7-71.8 s but browser wall stayed ~45-53 s.
- **Status today:** partly fixed — `test-suite-lean` closed 2026-12-17 after pruning/re-tiering; the suite has grown again since. Open issue 37 (run only reachable tests).
- **If ported as-is to Go:** carries over — Go makes each test cheaper to compile but 813 scenarios and 216 browser scenarios still cost seconds to minutes; the first Go slice tags only 107 of 813 and skips 706 with reasons.
- **Ideal design (infinite time):** one compact scenario table driving a fast in-memory engine, with browser journeys limited to cross-layer seams and all other checks at tier 1.

### F3. A homegrown build/test tooling layer keeps growing to cover each new friction
- **What:** `build.py` is 1,807 lines and imports 11 local modules; `scripts/` is 13,452 lines across 30+ Python/MJS files (2,390-line `trial.py`, 981-line `validate_docs.py`, 836-line `cdp.mjs`, 755-line `mutation.py`, 614-line `validate_data.py`, 563-line `healthcheck.py`), backed by 40 Python test files (1,107 tests). Many retro tickets (195-231) are small gaps in this tool layer.
- **Category:** P
- **Evidence:** `build.py:1-47` (header describes flags, steps, failure contract, prerequisites); line counts of `scripts/`; `ENVIRONMENT.md:134`; `work/wayfinder-maps/retro-issue-bucket/issues/195-232` (taxonomy: flags, parsers, message formats, skip rules); `audit-2026-12-15.md` top-ten groups 1-6.
- **How often / how costly:** every session interacts with `build.py`; the tool surface costs context and periodic fix tickets; `py-tests` takes 30.6 s warm / 102.4 s under load per run on script changes.
- **Status today:** continuously patched (Vale moved into `clippy`, failure parsing improved, `--repeat` added, skips added); many gaps remain open (195-231).
- **If ported as-is to Go:** carries over if copied; the new repo's stated direction is to copy only what the work needs, so much can be dropped in favor of `go test`, `gofmt`, `go vet` and a task runner.
- **Ideal design (infinite time):** a tiny declarative task runner over standard language tools, with generated/compiled checks instead of 30 bespoke Python scripts.

### F4. A bidirectional spec-to-test contract with hand-maintained tags and numbering
- **What:** `validate_feature_spec.py` (458 lines) requires every declared `#### Scenario` to have exactly one `SCENARIO:`-tagged test and every test to have exactly one tag; rules cover surface-specific specs, per-file numbering, spec-file-named references, and exempt files. The contract drives large numbers of edits (ticket 223 renumbered every tag; asset records 806 tags; validator and rule bugs in 172, 176, 185, 206, 227).
- **Category:** T
- **Evidence:** `tests/STRATEGY.md:217` (one scenario, one test), `tests/STRATEGY.md:225` (numbering); `work/wayfinder-maps/retro-issue-bucket/map.md:96` (ticket 223 renumbering, asset README: 806 tags); `work/wayfinder-maps/retro-issue-bucket/issues/110,184,206,227`; `scripts/validate_feature_spec.py`.
- **How often / how costly:** every spec or test edit; 2026-12-13 decision kept the 1:1 contract after a review questioned it; ticket 223 rewrote every scenario number and reference.
- **Status today:** partly fixed (per-file numbering landed 2026-12-18; `--scenario` selection still absent; 206/227 open).
- **If ported as-is to Go:** carries over — the spec files and tags move to the new repo, requiring a port or rewrite of the validator; the first Go slice already ports a simplified guardrail version.
- **Ideal design (infinite time):** scenarios are first-class identified objects referenced by stable generated ids, with tests discovered by metadata instead of hand-written comments.

### F5. Machine-wide slot, worktree, lock and target-seeding choreography
- **What:** To survive Rust build memory/disk, the repo carries `machine_slot.py`, `machine_slot_line.py`, `checkout_lock.py`, `machine_profile.py`, `target_dir.py`, `target_seed.py`, `nextest_reuse.py`, `remove_worktrees.py`, and `scripts/sccache-wrapper.sh`/`lld-linker.sh`, plus worktrees outside the checkout and target dirs under `~/.cache/chronicler-targets/`. Measured costs: seeding 344 s vs 728 s cold, 31 GiB across 9 target dirs (11.5 GiB orphaned before the fix), 2.3 GiB copied per new worktree, 3-way compile overlap slowed a full gate to 169.4 s.
- **Category:** P
- **Evidence:** `ENVIRONMENT.md:56-134`; `work/wiki/reports/wsl-health-check-2026-12-16.md:21-22`; `work/wiki/reports/host-load-2026-12-07.md`; `build.py:75-81,800`; `work/issues/closed/53,54,55,68`; retro tickets 104,129,138.
- **How often / how costly:** every build and every new worktree; slot waits of minutes are normal; host contention occasionally doubles gate time; disk usage grows quickly.
- **Status today:** partly fixed by many tickets (FIFO queue, test runs outside build slot, browser slot, immediate pruning of orphan target dirs, wsl capacity lowered to 2 on 2026-12-16); still an elaborate system.
- **If ported as-is to Go:** mostly goes away — Go's build cache is safe for concurrent invocations and artifacts are small (a Go binary ~23 MB vs multi-GB target dirs), so no build slot/target seeding is needed; a browser slot still carries over.
- **Ideal design (infinite time):** toolchain-native concurrent shared build cache and lightweight per-worktree output; no global slot, no seeding script, no pruning daemon.

### F6. Build-cache invalidation is brittle and cross-checkout sharing adds traps
- **What:** `build.py` exports `CARGO_TARGET_<host>_LINKER`; cargo hashes the linker value into every unit fingerprint, so a raw `cargo build`/`cargo run` or IDE build in the same target dir recompiles the tree (measured: 243 crates in 2m11s) and the next `build.py` run recompiles it back. Clippy compiles dependencies in check mode and tests compile them again in build mode, sccache misses the C code of four crates, seeding copies build outputs with absolute paths, and coverage overrides `RUSTC_WRAPPER` so it rebuilds everything into `llvm-cov-target/`.
- **Category:** R
- **Evidence:** `ENVIRONMENT.md:114-123` (two compiles per dependency; sccache, seeded outputs) and `ENVIRONMENT.md:166-173` ("What forces a rebuild"); `.cargo/config.toml` (rustc wrapper); `scripts/sccache-wrapper.sh`; `work/wayfinder-maps/weekly-retro-2026-11-04/issues/02-research-target-dir-dependencies.md`; `work/wiki/reports/host-load-2026-12-07.md` (leaked caches/tools context).
- **How often / how costly:** any raw cargo command or rust-analyzer in a build.py target dir invalidates the cache; a cold or seeded dir pays double C builds and multi-GB copies; coverage runs bypass sccache entirely.
- **Status today:** accepted and documented; the owner dropped further Rust optimization on 2026-12-18 (`work/wayfinder-maps/language-port/map.md` Out of scope).
- **If ported as-is to Go:** goes away by itself — Go's build cache keys on content/toolchain/flags, is safe across concurrent checkouts and has no C toolchain for `modernc.org/sqlite`.
- **Ideal design (infinite time):** content-addressed shared artifact cache keyed only by source, compiler and flags, with no environment-variable fingerprints and no per-checkout seeding.

### F7. Mutation testing is slow, tool-buggy and run by hand
- **What:** cargo-mutants full run: 22 h, 2,455 mutants, 575 unviable (23%, 43% on gate.rs), 166 missed, 92 missing tests written. Tool bugs: `--re/--exclude-re` skipped delete-field mutants (upstream fix unreleased), `--no-config` required, per-mutant timeout raised 600 -> 1,800 s because slot waits counted; only one run at a time; snapshot race fixed (139). Hand-built mutation harnesses were rewritten 5+ times (retro 23).
- **Category:** T
- **Evidence:** `work/wiki/reports/mutation-testing.md:36,51,63-69`; `work/wayfinder-maps/retro-issue-bucket/issues/23` (open); retro tickets 129,139,143; `audit-2026-12-15.md` appendix.
- **How often / how costly:** 22 h for one full run; every targeted run rebuilds each mutant (13-19 s build + 10-12 s test in logs); mutation is never a gate, so gaps in tests are found only when someone runs it.
- **Status today:** partly fixed (snapshot commits, test runs outside slot, `mutants start` command, worktree isolation); hand-mutation script still missing; ticket 23 open; never a gate by decision.
- **If ported as-is to Go:** carries over in cost (mutants still rebuild/test packages), but `go test` per package is much cheaper and tooling is simpler; unviable mutants remain.
- **Ideal design (infinite time):** fast targeted mutation on changed functions inside the normal test loop, with timeout measured from test execution, not queue time.

### F8. Shared checkout causes cross-session collisions and moving-tree reviews
- **What:** Many efforts edit one checkout. Review bundles take the whole tree including other sessions' files (100), a second bundle of the same commit is refused on its default path (117), document review reads a moving tree and a two-dot diff (159), parallel branches pick the same scenario/ticket numbers (172, 116), and work records exist only uncommitted (155, 173).
- **Category:** P
- **Evidence:** `work/wayfinder-maps/retro-issue-bucket/issues/100,117,159`; `audit-2026-12-15.md` group 2 and appendix 100/117/159; `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do D2 (shared-checkout collisions accepted); `scripts/prepare_review_bundle.py` (no path filter — re-checked).
- **How often / how costly:** ticket 100 cites 8+ sessions (Nov 2 to Dec 13) with 830 KB bundles and false scope-creep findings; 117 has 3 sources; 159 1 source; `git add -A`/commit sweeps recur across many efforts.
- **Status today:** accepted for the shared checkout itself (decision D2); the bundle fixes (100, 117, 159) are still open tickets; 207 (`--branch` alias) open.
- **If ported as-is to Go:** carries over (process/harness, not language); Go's lighter target dirs reduce disk collisions but not file/bundle collisions.
- **Ideal design (infinite time):** each effort gets an isolated worktree/branch automatically; review bundles are commit-scoped and immutable; harness enforces staged paths.

### F9. Agent role/model routing and subagent orchestration lose wall-clock and context
- **What:** Writing/review roles ran on the Anthropic plan and stalled 58-130 min at the 5-hour limit (122, partly fixed by moving `implementer` to DeepSeek); sub-agents started without their session tools (226); subagent briefs were cut to 256 words at compaction (150, fixed in `agent-extensions` 0.1.10); background replies arrived late/duplicated (171, fixed in 0.1.11); one in-process delegation leaked a pi-session-search index worker per child that read 183 GB over 9 h (host-load report); delegated `/code-review` sometimes ended the task (coordinator fix).
- **Category:** P
- **Evidence:** `work/wayfinder-maps/retro-issue-bucket/issues/122,226,150,171`; `audit-2026-12-15.md` appendix 122; `work/wiki/reports/host-load-2026-12-07.md:24-38`; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 150, 171, coordinator fix.
- **How often / how costly:** ticket 122: 5 stalls of 58-130 min while work itself took 6-19 min; 7 reviewers waited >1 h on 2026-12-17 (ticket 220); host-load report: 10 workers, 1.68 GB read in 90 s, 183 GB in ~10 h.
- **Status today:** mixed — 150, 171 and session-tool plumbing fixed; 226 open; 122 and 220 open; `rate-limit-wait` only handles the 5-hour limit, not 7-day.
- **If ported as-is to Go:** carries over (harness, not language); model/provider configuration and delegation bugs are independent of Go.
- **Ideal design (infinite time):** a supervisor with per-role fallback models, durable subagent briefs, bounded child context, and per-effort isolation so a stalled or leaked child cannot take down the machine.

### F10. Job/busy-state concurrency and many implicit state machines
- **What:** The engine historically carried 53 implicit state machines; busy state lived in an in-memory registry and persisted status separately, causing stuck-Generating bugs and races (Stop/Reset/Delete, late tail jobs, ungated arrival). Fixes included polling from the live registry, centralized heal, one hold per writer, and a TLA+ verify-gate model; ticket 12 found a documented invariant had no test.
- **Category:** D
- **Evidence:** `work/_closed/agent-workflow-friction/issues/09-recover-stuck-generating.md` and `11-recover-stale-generating.md`, `12-doc-claimed-invariant-test.md`; `work/_closed/state-machines-next/map.md`; `work/wayfinder-maps/turn-flow/map.md`; `.agents/skills/verify-gate/SKILL.md`; `docs/specs/` gate scenarios.
- **How often / how costly:** multiple user-visible bugs across Nov-Dec; every gate change triggers TLA+ model and diagram work; state-machine sweep catalogued 53 machines; turn-flow map carried 10 closed issues.
- **Status today:** partly fixed — live-registry status, single heal path, gate split into `src/application/generation/gate/` (1,487 lines across 8 files, issue 97 closed) and modeled by TLA+; ticket 12 decision kept model+specs; new rules still require `/verify-gate`.
- **If ported as-is to Go:** gets worse before better — the first Go slice's review found a global lock held across I/O, a panic deadlock in `Hold.do`, and a missed revision bump; Go's explicit locks make ordering visible but easier to forget; carries over.
- **Ideal design (infinite time):** one owner of busy state with atomic derived transitions and a small checked state machine; properties tested at the seam instead of a parallel model.

### F11. Rule and skill proliferation, with prose vigilance that does not bind
- **What:** The repo has 44 skills under `.agents/skills/`, 23 role files, and many prose rules across AGENTS.md, standards and skills. Audits showed "remember to check X" rules failed: doc rules broke in 8/8 slices, agent-text trial found rules did not hold, and retro audit closed 11 vigilance findings as ineffective.
- **Category:** P
- **Evidence:** `.agents/skills` (44 entries); `work/wayfinder-maps/retro-issue-bucket/audit.md:17,150-155` (vigilance class, 8/8 slices, ticket 84); `audit-2026-12-15.md` "Rule prose / vigilance"; `work/wiki/reports/audits.md` agent-text audit (`56415d33`); `work/wiki/reports/oversight-check-2026-12-12.md` (comment policy split).
- **How often / how costly:** every session pays context for always-loaded rules; retro tickets repeatedly come back to rule text; owner correction rounds (e.g. grilling load, 45 answer turns in 16 sessions).
- **Status today:** partly pruned — 9 skills deleted 2026-10-23, after-plan workflow skills deleted 2026-12-17, retro filing filter added (115), yet 44 skills remain and audits continue.
- **If ported as-is to Go:** carries over if the skill/rule set is copied; the new repo's own direction is to copy only what the work needs, which is the opportunity to reset.
- **Ideal design (infinite time):** a small set of executable recipes and checks that encode invariants; almost no "remember to" prose; skills deleted when not used.

### F12. Homegrown screen/revision protocol and custom dashboard JavaScript
- **What:** The dashboard is server-rendered parts polled through `GET /changes` and `GET /screen?parts=...`, with `X-Revision`/`X-Game`/`X-Chronicler-Game` headers, a `server:revision` stamp, and client-side htmx + Idiomorph morphing with `data-keep` guards (15 JS files, 3,216 lines). Specs (`screen.md`, `dashboard.md`, `browser_screen.md` etc.) and 216 browser scenarios encode the protocol; the Go slice had to match header/form/JSON/markup exactly, and 10 browser tests passed against unchanged JS.
- **Category:** D
- **Evidence:** `assets/dashboard-screen.js` (516 lines; `Idiomorph.defaults`, `splitStamp`, `fetch("/changes")`); `docs/specs/screen.md`; `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §3; `work/wiki/reports/test-suite-review-2026-12-13.md` (many screen/dialog/reportAnswer tests); `work/wiki/work-streams/dashboard-ui.md`.
- **How often / how costly:** every UI feature touches JSON/header/DOM rules across Rust templates, JS and specs; browser scenarios (216 tags) and tier tests dominate browser runtime; several UI bugs stem from morph/poll interactions (92, 193).
- **Status today:** maintained; protocol remains; the Go first slice reuses today's JS unchanged, so any port must preserve or replace the protocol.
- **If ported as-is to Go:** carries over (JS and specs are language-neutral); if the Go port rewrites the protocol, rewrite JS and specs together rather than reproducing it.
- **Ideal design (infinite time):** a simpler request/response UI model (server-driven fragments without hand-rolled revision/morph guard logic) and a client framework with typed state, cutting the JS and browser test surface.

### F13. Two HTML rendering systems and hand-written view/markdown logic
- **What:** HTML is produced both by Askama templates (33 `#[template]` blocks inline in 24 `.rs` files) and by `format!`/raw strings in HTTP code (141 `format!` calls in `src/adapters/driving/http`); markdown rendering is homegrown (`markdown_to_html`, `markdown_to_inline_html`) with a long list of unit-test exceptions for edge inputs. `test-suite-lean` left "choose one HTML system" (25 Askama templates against HTML built with `format!`) as an unbuilt idea.
- **Category:** D
- **Evidence:** template/format counts (current tree); `tests/STRATEGY.md` unit-test exceptions table (`markdown_to_html`, `markdown_to_inline_html`); `work/_closed/test-suite-lean/map.md` Not yet specified Idea 5; `docs/diataxis/reference/coding_standards/guardrails.md`; `src/adapters/driving/http/utils/view_models.rs`.
- **How often / how costly:** every UI change may touch two systems; markup bugs and edge-case tests appear in browser/http suites; reviewer/agent confusion about where markup lives.
- **Status today:** open decision (Idea 5 never built); both systems still present.
- **If ported as-is to Go:** changes shape — Go's `html/template` removes the Askama/`format!` split but loses compile-time field checking; `templ` would restore typed compile-time templates (research report mentions it but the slice did not use it).
- **Ideal design (infinite time):** one typed template system for all HTML and one shared markdown renderer with equivalence tests.

### F14. Tests that cannot fail, weakened tests, and missing tests found late
- **What:** The weekly retro counted 9 instances in 8 efforts of tests that could not fail (assertions on set-up-made values, `is_ok()`-only checks, untested guards). The 2026-12-04 mutation kill matrix found ~300 of 421 HTTP spec tests caught no unique mutant; ticket 124 records a weakened test passing both reviews and hiding a product defect; "state-repair" tests (ticket 23) still rely on ad-hoc mutation.
- **Category:** T
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R3; `work/wiki/reports/mutation-testing.md` (ticket 20 kill matrix, survivors); `work/wayfinder-maps/retro-issue-bucket/issues/23`; `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do 124/147; `CODING_STANDARDS.md:25` (a test must be able to fail).
- **How often / how costly:** ticket 11 survivors included 8.8% of viable mutants (166 missed); 92 missing tests ordered; product defects escaped (mutant exposed panic in response parsing). Review is the only control for weakened tests.
- **Status today:** open/partly accepted — policy exists, mutation remains non-gating; tickets 23, 124, 147, 142 track variants; no automated kill check in the gate.
- **If ported as-is to Go:** carries over unless maintained mutation/coverage-per-test checks are built; Go's lack of exhaustiveness and interface checks may let more dead paths compile.
- **Ideal design (infinite time):** mutation-check changed functions in the fast loop and require a failing test before a fix; no test without a mutant or a documented unmutatable fact.

### F15. Prompt assembly and Agent duplication, plus unmeasured model workarounds
- **What:** Options and Quantifier prompts duplicate 67 lines (two prompt.rs files); the shared Agent call core was deferred as a later effort; `sanitize.rs` mixes prompt-input and model-output sanitization (ticket 212, open); token budgeting uses tuned `CHARS_PER_TOKEN = 4` constants; model workarounds (single-user-message merge off for shipped Connections, Gemma 4 fix in 3 places, parser shapes) have no exit test/measurement, and `trial.py` mirrors Rust token constants with no parity check.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R10, R12, R13; `work/_closed/architecture-deepening/issues/12-share-agent-call-core.md` (deferred later effort); `src/application/agents/options/prompt.rs`, `src/application/agents/quantifier/prompt.rs`; `src/application/prompting/sanitize.rs`; `scripts/trial.py:78`; `work/wayfinder-maps/retro-issue-bucket/issues/212`; `work/wayfinder-maps/retro-issue-bucket/issues/208` (Python/Rust prompt text parity).
- **How often / how costly:** every prompt/agent change risks divergence; each provider/model workaround runs on every call; evals slower to trust; ticket 212 already triggers false eval staleness warnings.
- **Status today:** partly — architecture decisions moved Agent boundaries to values/hooks; shared call core and sanitize split open; weekly ticket 05 still open.
- **If ported as-is to Go:** carries over — duplication/workarounds are application logic; Go's simpler syntax does not deduplicate them.
- **Ideal design (infinite time):** one prompt builder per concern with shared blocks, one sanitization boundary per direction, and a measured provider capability table whose workarounds have removal tests.

### F16. Work records grow into a large archive with bookkeeping drift
- **What:** `work/` holds 2,492 files / 78 MB, and git history has 2,072 commits (1,445 since 2026-10-01). The 2026-12-15 audit found 20 open ticket files missing from the map's Open list, three resolved tickets not deleted, duplicate ticket pairs, and a manual "highest number used" line; `validate-work-records` failed 8 times in the build journal. Closed maps retain old paths and links.
- **Category:** P
- **Evidence:** `work/` counts and `du -sh work`; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` appendix A map hygiene; `work/wayfinder-maps/retro-issue-bucket/map.md:21` (highest number 232); `logs/build_history.txt` (8 `validate-work-records` failures); `scripts/validate_work_records.py`.
- **How often / how costly:** every session reads/search work records; stale links fail the gate; audits spend effort reconciling records; 2,492 files add context and search noise.
- **Status today:** partly fixed (validators exist; work-only commits on `main` need no approval; 52 tickets closed 2026-12-15); archive still large and manual numbering remains.
- **If ported as-is to Go:** the new repo does not copy the archive, so the archive cost disappears there; the process (maps/tickets) carries over only if replicated.
- **Ideal design (infinite time):** machine-readable work items with generated indexes and status, one canonical location for links, and automatic archival; no hand-maintained list of open files.

### F17. Browser test harness: playwright-rs, convergence polling, sleeps and flakes
- **What:** Browser tests use `playwright-rs 0.9` (community binding, not official Playwright), with stub and full-stack tiers sharing Chromium pages/batches, `assert_screen_converged()` sweeps (6-8 HTTP fetches each), 6 remaining `sleep(` calls, and custom CDP scripts (`scripts/cdp.mjs`). Bugs in tests recur: scroll closes popover (92), dialog-close race (204), native confirm hangs shots (151), bootstrap stdout drain race (205), focus-before-click (193); 3 browser tests at once consume 3-4 GiB RSS.
- **Category:** T
- **Evidence:** `work/wiki/reports/test-suite-review-2026-12-13.md` (browser breakdown, stub harness tax, 245 convergence sweeps); `work/_closed/test-suite-lean/map.md` 41-43; `work/wayfinder-maps/retro-issue-bucket/issues/151,204,205`; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 193/92; `work/wiki/reports/language-choice-for-local-agents-2026-12.md` §5 (playwright-go lag; Playwright TS official).
- **How often / how costly:** browser tier wall 200-228 s before pruning and ~45-53 s on wsl after; 49 -> 14 runners; flakes appear under load and cost re-runs.
- **Status today:** partly fixed (runner batching, shared Chromium, 25 ms polls, re-tiering; 6 sleeps remain).
- **If ported as-is to Go:** the Rust binding goes away; the new repo plans TypeScript Playwright against the Go server, which removes the binding risk but carries over spec/test and harness rewrites; browser time stays.
- **Ideal design (infinite time):** a small official-runner browser suite with deterministic event waits and virtual time; no custom binding-heavy harness.

### F18. Storage schema/migration duality and hand-built reverse-DDL test fixtures
- **What:** New databases run `schema.sql` at `BASE_VERSION = 38` and then `MIGRATION_STEPS` (18 steps; `LATEST_VERSION` derived), while `schema.sql` itself is edited in place to match latest version. Tests build old-version fixtures by running the latest schema and manually undoing columns; migration 47/slice 1 had `personas.world_id` placed in a different column order from the upgraded database, missed by four builds and caught in Spec review. Ticket 218 (open) asks whether to freeze schema at base or test a v38 fixture.
- **Category:** D
- **Evidence:** `src/adapters/driven/storage/utils/plumbing.rs:24-111`; `src/adapters/driven/storage/utils/plumbing_tests.rs` (hand-written `prepare_v46/v48/v49` helpers); `work/wayfinder-maps/retro-issue-bucket/issues/218`; `work/wiki/reports/drift-checks.md` (base schema squashed as v38 then edited by migration branches, matches no version).
- **How often / how costly:** every migration; the column-order drift already cost a review round; test fixtures are long manual reverse-DDL code; schema history is hard to reason about.
- **Status today:** open (ticket 218); WAL mode adopted via ticket 216; `LATEST_VERSION` centralized (158).
- **If ported as-is to Go:** carries over if schema style copied; Go can start with a chain of immutable migration files and a fresh-vs-upgraded parity test instead.
- **Ideal design (infinite time):** immutable versioned migrations applied from an empty database, one automatic fresh-vs-upgraded schema comparator, no reverse-DDL test helpers.

### F19. Domain structs' serde shape doubles as the stored row format
- **What:** Stored Swipe state is serialized from domain types with historical key names kept (`npcs_in_area`, `npc_encounter_log`, `trigger_context`, `npc_id`) and `#[serde(default)]` for old rows; migrations and legacy-id rules reach back to old saved Games. The owner rule "no backward compatibility unless the user asks" conflicts with about 10 comments defending old-data paths. A recent decision (character/persona editor ticket 01) moved SceneState to Character ids but still reads old whole-card rows.
- **Category:** D
- **Evidence:** `src/domain/model/state/scene_state.rs` (`characters_present: Vec<String>`), `src/domain/model/state/swipe_state.rs` (renames/defaults), `work/wayfinder-maps/character-and-persona-editor/issues/01-grilling-stored-shape-of-the-swipe-state.md`; `work/wiki/reports/audits.md` §2.7; `CODING_STANDARDS.md:7`; `audit-2026-12-15.md` 2.7.
- **How often / how costly:** each stored-state change needs migration logic and compatibility tests; old ids/keys persist across specs (`room.md` legacy added-Room ids, saved-Games tests); rename/refactor costs rise.
- **Status today:** partly changed — SceneState now holds ids (decision resolved), old keys and backward-compat paths remain; ticket 52 (clock in domain) related.
- **If ported as-is to Go:** carries over (Go struct tags keep legacy names just as easily); starting fresh with explicit storage DTOs is the real fix.
- **Ideal design (infinite time):** separate versioned storage models with explicit upcasters; domain types carry no legacy serde names.

### F20. Homegrown AST guardrails and module-shape rules built on syn/arch-lint
- **What:** Enforcement is ~9,300 lines of Rust tests under `tests/infrastructure/guardrails/` plus `arch-lint.toml` (layer rules; `arch-lint 0.4.3` cannot express an exception), with syn walkers for free-function locality, inherent-impl locality, nesting, enum variant docs, storage rows, dashboard copies, and test hygiene. Rules shaped architecture: single-file guardrails made `gate.rs` the only legal home for story features until it grew to 1,600 lines (split in issue 97); unused `pub fn` in `src/` passes clippy because every module is `pub mod` (ticket 180).
- **Category:** R
- **Evidence:** `tests/infrastructure/guardrails/` counts (9,308 lines across 33 files); `arch-lint.toml`; `docs/diataxis/reference/coding_standards/guardrails.md`; `work/issues/closed/97-refactor-split-gate-rs-behind-one-game-writer.md`; `work/wayfinder-maps/retro-issue-bucket/issues/180`; `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §4 (Go port ~1,000 lines, fewer rules, no exhaustiveness check).
- **How often / how costly:** runs on every clippy/gate; every architecture change may need a rule exception or rewrite; guardrail audits (value, correctness) found dead rules and stale exception lists; ~10.5 s gate step after audit.
- **Status today:** partly fixed (value audit pruned some, gate split done); 180 open; rules still central to design.
- **If ported as-is to Go:** weaker — the Go compiler does not enforce exhaustive switches, nil/Option, or typed errors, and the first Go guardrail port has fewer rules (~1,000 lines) than Rust's ~9,000.
- **Ideal design (infinite time):** express most invariants in types/small APIs, keep a tiny generated rule registry with detection tests, and rely on language checks where possible.

### F21. Documentation prose gate (Vale, Diátaxis, validators) and late prose failures
- **What:** Markdown is enforced by Vale rules (SentenceLength, FutureTense, etc.), a 981-line `validate_docs.py`, Diátaxis review rules, and a document-review skill. Vale errors reached `origin/main` in commits and blocked downstream gates (tickets 211, 228); 23 Vale failures appear in the retained build journal; one doc mention of a dead function name was fixed in 213.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/retro-issue-bucket/issues/211,228,213,215,227`; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` group 1 (Vale in clippy, closed 2026-12-15); `build.py:1348-1365` (clippy plan now includes Vale; re-checked); `AGENTS.md:42`; `logs/build_history.txt` (23 `vale` failures); `work/wayfinder-maps/retro-issue-bucket/audit.md` D4 (doc rules failed in 8/8 slices).
- **How often / how costly:** each prose edit; when a Vale error lands on main, downstream builds fail until fixed; doc review adds a pass per effort; 0 of 10 fix rounds were avoided by linting (D4 measurement).
- **Status today:** partly fixed — Vale runs in `clippy` (0.6 s) since 2026-12-15; 211/228 open; doc rules remain review-only; 82 Won't do.
- **If ported as-is to Go:** carries over — Vale works on Markdown regardless of language; only the tooling around it changes, and doc review remains a process cost.
- **Ideal design (infinite time):** a tiny set of high-value automated prose checks run in the fast loop; don't try to lint all Diátaxis judgement rules.

### F22. Comment cleanup policy churn and fixer/lead disagreement
- **What:** A 150-line `chronicler-comment-fixer` skill governs whole-file comment deletion (scope widened 2026-11-14, decision 96). The oversight report found 45 of 411 fixer edits (11%) were later undone by lead/reviewer across 20 passes; two worked examples contradicted the KEEP rule; decision 146 made deletions unilateral and moved the fixer after reviews (2026-12-13). The comment audit's 8 tickets were open as of 2026-12-12.
- **Category:** P
- **Evidence:** `work/wiki/reports/oversight-check-2026-12-12.md:10-35`; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 12, 96, 126, 146; `work/_closed/agent-workflow-friction/map.md`; `CODING_STANDARDS.md:15`.
- **How often / how costly:** every build effort runs a comment pass (edit counts rose from ~5 to 25-29 per run when whole-file scope landed); review restores comments; owner had to arbitrate the policy.
- **Status today:** partly decided — 146 landed (accept deletions unless a guardrail fails); comment audit open items remain; 12 restorations after 2026-12-05 where lead was right in 11 (by the lead's test, later partially withdrawn).
- **If ported as-is to Go:** carries over (policy/process; Go comments same), unless the new repo adopts a simpler automated rule.
- **Ideal design (infinite time):** automated comment lints with narrow rules, no subjective whole-file deletion pass.

### F23. Toolchain pin, stable-only levers, and target-specific dev-dependencies
- **What:** `rust-toolchain.toml` pins Rust 1.88.0 (edition 2024); several speed levers are nightly-only or unstable (coverage attribute forces file-level `--ignore-filename-regex` in build.py; parallel frontend default only on nightly; Cargo build-dir v2; Cranelift). A cheaper Rust lever (newer toolchain) was never tried. `Cargo.toml` puts most dev-dependencies under `cfg(not(target_os = "windows"))`, so lib tests using `proptest`/`tempfile` cannot build on Windows (issue 34).
- **Category:** R
- **Evidence:** `rust-toolchain.toml:4-8`; `Cargo.toml:33-54`; `docs/diataxis/reference/coding_standards/guardrails.md` §4 (coverage exclusion policy); `work/wiki/reports/language-choice-for-local-agents-2026-12.md:94` (one cheap lever untried); `work/_closed/platform-choice/issues/07-prototype-crate-split-and-dev-build-loop.md`; `work/issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md`.
- **How often / how costly:** limits build speed experiments and blocks Windows test runs; every target bump rebuilds/seeds caches once (`ENVIRONMENT.md:166`).
- **Status today:** accepted — owner dropped further Rust optimization/Cranelift and the Rust control on 2026-12-18; 34 pending.
- **If ported as-is to Go:** goes away — Go has one current toolchain and cross-compiles; loss of compile-time template checking/guardrails is the trade-off.
- **Ideal design (infinite time):** a current toolchain with a single target matrix verified in CI, no nightly-dependent checks.

### F24. Askama templates inline in Rust source
- **What:** 33 `#[template(...)]` definitions live inside 24 `.rs` files (e.g. `src/adapters/driving/http/worlds/templates/worlds.rs` has 1,338 lines with 367 template lines inside Rust). Template syntax is checked at compile time; a template edit triggers Rust recompilation; Go's `html/template` + `go:embed` is easier to edit but fails wrong field names at run time, requiring full/empty render tests; `templ` (compile-time Go templates) is named in the research report but was not used in the slice.
- **Category:** R
- **Evidence:** `grep -rn '#\[template(' src | wc -l` = 33 in 24 files; `src/adapters/driving/http/worlds/templates/worlds.rs`; `work/wiki/reports/language-choice-for-local-agents-2026-12.md` §5 (templ; Askama compile-time); `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §1 (html/template vs askama).
- **How often / how costly:** any UI/template change recompiles the crate; Rust macros add compile time; the Go slice's template choice trades compile checks for run-time tests.
- **Status today:** stays in Rust; Go slice uses `html/template` (124 template lines) and tests every named template on full and empty fixtures (fit report §1).
- **If ported as-is to Go:** changes — templates become plain files (faster edits) but lose compile-time checks; `templ` would restore them if adopted.
- **Ideal design (infinite time):** one typed template system whose compiler checks fields and whose edits rebuild in under a second.

### F25. Python tooling tests are slow, noisy, and skipped by path heuristics
- **What:** `py-tests` has 1,107 tests in 40 files, taking 30.6 s warm / 102.4 s under load; two files spend most time on real-clock sleeps and subprocesses. Passing runs print paths/requests/ResourceWarnings; a failing run had no parsed `FAIL:`/`ERROR:` lines until recently. The gate skips `py-tests` when `build.py`/`scripts/` did not change, yet `scripts/tests/` reads `work/` assets (ticket 200 open).
- **Category:** T
- **Evidence:** `work/wiki/reports/test-suite-review-2026-12-13.md:12`; `ENVIRONMENT.md:134`; `build.py:11,1215,1307` (skip rule); `work/wayfinder-maps/retro-issue-bucket/issues/196,200,222,231`; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` group 5.
- **How often / how costly:** every gate on script/build edits; noise misled agents on red runs; `work/`-only changes can skip tests that read work records.
- **Status today:** partly fixed — quiet output and failure parsing improved; 196/200/222/231 open; skip behavior is deliberate.
- **If ported as-is to Go:** carries over only if the Python tooling is ported; a Go-native repo would drop this suite.
- **Ideal design (infinite time):** a fast, quiet tool test suite using fake time and no subprocess-heavy setup; skip rules derived from actual file reads.

### F26. Test selection and inner-loop commands lack useful knobs
- **What:** `test-pattern` matches test names only and cannot select by spec scenario (110); a step run stops at first failure and said nothing about the rest until ticket 119; no change-reachability test map exists (issue 37 pending); nextest test threads are pinned to 3 in `.config/nextest.toml` even on 8-thread `wsl`; the full gate always runs all tests.
- **Category:** T
- **Evidence:** `work/wayfinder-maps/retro-issue-bucket/issues/110`; `work/issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md`; `work/wayfinder-maps/retro-issue-bucket/issues/119` (closed with fix); `AGENTS.md:43` (`test-pattern`, `--repeat`); `.config/nextest.toml` (`test-threads = 3`); `work/wiki/reports/wsl-health-check-2026-12-16.md:28`.
- **How often / how costly:** every inner loop; agents grep `SCENARIO:` tags to find test names; full runs pay for all 594 HTTP tests and browser batches; wasted CPUs on wsl.
- **Status today:** partly fixed (`--repeat N` added; failure reporting improved); 110 and 37 open.
- **If ported as-is to Go:** easier by default (`go test -run`, cached results) but scenario selection and reachability still need design; Go test caching can skip unchanged packages.
- **Ideal design (infinite time):** test metadata selectable by scenario/feature and dependency-aware test selection with a full check at merge.

### F27. HTTP error policy fragmented across routes
- **What:** The weekly retro found the tuner saw "Internal Server Error" for failed create/rename/delete (`AnswerPolicy::GenericText`), two older failure paths returned 200 with an error fragment inside (14 callers), and `/screen` used its own `bad_request`/`internal_error` helpers. An architecture-deepening decision settled `Refusal` only for the rebuild's routes; the rest remains a later effort.
- **Category:** D
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R8; `work/_closed/architecture-deepening/issues/15-single-fragment-error-policy.md` and its sorted decision (`.../platform-choice/issues/04-research-sort-architecture-deepening.md`); `work/wayfinder-maps/weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md` (open); `docs/specs/failure_display.md`.
- **How often / how costly:** errors are part of the client contract; every route tests its own refusal/error scenarios; inconsistent messages confuse players and tests; shared error responses are repeated across specs.
- **Status today:** partly fixed/decided; weekly ticket 05 open; the Go slice built its own error types.
- **If ported as-is to Go:** gets worse if copied — Go's explicit error returns make it easy to produce another branch per route; needs one centralized mapping.
- **Ideal design (infinite time):** one typed engine error enum mapped once to status/body/failure kind; routes return that type only.

### F28. Domain purity defects: clock reads, HashMap ordering, non-transactional writes
- **What:** `Room::new_dynamic` read wall time, causing two added Rooms in the same second to share an id; triggers fired in `HashMap` order; world update wrote world row and map row outside one transaction; a guardrail banning clock reads under `src/domain/` is still open (issue 52). Multiple audits found the same defects.
- **Category:** D
- **Evidence:** `work/wiki/reports/audits.md` §2.1-2.4; `work/issues/pending/52-chore-the-domain-code-reads-the-clock.md`; `work/issues/closed/05-bug-added-room-id-from-whole-seconds.md`, `14-bug-trigger-choice-follows-hash-order.md`, `08-bug-world-update-writes-the-map-outside-the-transaction.md`; `work/_closed/state-machines-next/assets/catalogue.md`.
- **How often / how costly:** four defects found by repeated audits; clock-dependent tests and collision bugs; each fix required tests and guardrail changes.
- **Status today:** partly fixed — trigger order fixed (`5202a557`), added-room id fixed, transaction issue 08 is in `work/issues/closed/`, and the clock guardrail is still open (52).
- **If ported as-is to Go:** carries over; Go map iteration is randomized, making ordering bugs more prominent, and nil/zero-value handling adds similar purity traps.
- **Ideal design (infinite time):** pure domain functions take deterministic inputs (clock, ordering keys, ids); persistence applies one transaction per command.

### F29. Configuration ownership is split across layers and duplicated in JS/Python
- **What:** Settings have two owners: the Job and the recorder each resolve the Connection of one call; a preset's `custom` object can set `reasoning_effort`, routing and session that the Connection also sets; `max_tokens` travels twice. Drift check also found the mode-defaulting rule moved into HTTP and `dashboard-game-settings.js` (two preset display rules in Rust and JS), `AgentSettings` carrying Options-only fields, and `PresetType` doubling as the Connection slot key. `ResponseLength::prompt_text()` is duplicated in `scripts/eval/versions.py` with no parity test (ticket 208).
- **Category:** D
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R12; `work/_closed/architecture-deepening/issues/13-retire-or-justify-the-agent-registry.md` / `07-move-quantifier-preset-into-agent-context.md`; `work/wiki/reports/oversight-check-2026-12-12.md` drift verdict (T1->T2); `work/wayfinder-maps/retro-issue-bucket/issues/208`; `src/application/pipeline/job.rs` and `src/adapters/driven/llm/transport/utils/request.rs`.
- **How often / how costly:** each config change must touch Rust, JS and Python copies; the runtime split already caused a bug fixed in `856e36a5` (connection resolution); config/preset features stay error-prone.
- **Status today:** partly — decisions moved Agent preset resolution into values; weekly ticket 05 open; 208 open; drift remains per 2026-12-12 review.
- **If ported as-is to Go:** carries over; Go structs don't force one owner, so needs a single settings/connection resolver and generated prompt constants.
- **Ideal design (infinite time):** one settings/connection resolver returning a fully resolved call plan; generated JS/Python constants from one source.

### F30. Guardrail-tier maintenance, decay and value audits
- **What:** The guardrail tier ~9,300 lines / ~268 tests runs ~9-11 s per gate. Value and correctness audits found dead entries in exception lists, stale premise rules, and recommended keep/modify/replace/delete for 37/5/11/8 of 61 guardrails; registry tests are required to prove each rule runs; several rule violations were later fixed but two different validators disagreed about stale exception entries.
- **Category:** T
- **Evidence:** `work/wiki/reports/audits.md` §2.6, §2.10, §2.11; `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do 38 etc.; `work/issues/closed/44-task-guardrail-value-audit.md`, `45-task-apply-the-guardrail-value-audit.md`, `26-chore-dead-entries-in-the-guardrail-registers.md`; `work/wayfinder-maps/retro-issue-bucket/issues/180`; `docs/diataxis/reference/coding_standards/guardrails.md`.
- **How often / how costly:** every gate pays ~10 s; writing or exempting a rule requires tests; stale rules create false confidence; audits spend sessions.
- **Status today:** audit actions applied 2026-11-29; guardrail set still large and evolving; issue 180 open.
- **If ported as-is to Go:** carries over partially; a fresh Go set can start from only high-value rules, but the first slice already has ~1,000 lines of guardrails.
- **Ideal design (infinite time):** each rule justified by a measured defect it prevents, generated from one registry, with automatic stale-entry cleanup.

### F31. Permission-config denials and shell hazards cost turns and one long strand
- **What:** Tool permission deny rules produced frequent false denials: `grep * . *` blocked safe commands because `target/` was in the checkout (108 denials/week, 0 hit target); `pkill -f` killed the shell running it (5 sessions; one background sub-agent stranded 17 h); `timeout` was denied 4 times on Dec 14; `rg -r` is confused with recursive. Some rules were removed or narrowed, but deny message wording matters.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R6; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 90, Won't do 63; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` appendix 90, 109; `.pi/extensions/pi-permission-system/config.json` (owner-edited; not read).
- **How often / how costly:** hundreds of denied calls/week before fixes; 17 h stranded subagent; each denial costs a turn.
- **Status today:** mostly fixed (target moved out of checkout; grep deny rules removed; `pkill -A -f` deny added; timeout message names fix); some model slips accepted.
- **If ported as-is to Go:** mostly goes away — no `target/` dirs inside checkout and fewer regex rules; shell hazards carry over.
- **Ideal design (infinite time):** no glob-based deny rules; safe wrappers/pidfiles for process control; error messages that always name the fix.

### F32. Environment prerequisites drift; home-folder tool installs vanish on rebuild
- **What:** Container has no sudo; tools install under `~/.local/bin`/`~/.cargo` (`vale`, `cargo-llvm-cov`, `sccache`, `go`, `node`, `mise`/JDK for TLC). A rebuilt container drops them; `build.py` header says Rust 1.85+, README says 1.88; ticket 197 tracks prerequisites that disagree with the gate; `.ruff.toml` exists but ruff is not installed or wired (222); `pi-tests` needs Node 22+.
- **Category:** P
- **Evidence:** `build.py:42-47`; `README.md` Prerequisites; `ENVIRONMENT.md:126-131`; `work/wayfinder-maps/retro-issue-bucket/issues/197,222`; `work/wiki/reports/language-choice-for-local-agents-2026-12.md` §5; `.agents/skills/verify-gate/SKILL.md` (`mise` fetch of TLC/JDK).
- **How often / how costly:** each container rebuild or new machine; agents lose turns diagnosing missing tools; gates fail on missing prerequisites.
- **Status today:** open (197); some tools documented; Go was not installed until 2026-12-18.
- **If ported as-is to Go:** carries over unless the new repo provisions tools in a reproducible image; Go's single binary helps, but Node/Playwright/Vale-like tools still need setup.
- **Ideal design (infinite time):** a pinned devcontainer/tool manifest with a preflight doctor command; one version source.

### F33. Evidence and scratch cleanup deletes cited artifacts
- **What:** Gate deletes `tmp/` files older than 30 days, and evidence folders expire 30 days after owner close; the weekly retro found 614 MB of cited trial evidence about to be deleted and made a manual protective copy. Journal keeps only 1,000 lines (~one to four weeks), logs 3 days; retro ticket R1/R19 covered this; evidence now lives under `~/.local/share/chronicler-evidence/` and copies hourly between machines.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R1, R19; `work/wayfinder-maps/weekly-retro-2026-11-04/map.md` protective copy notes; `docs/agents/issue-tracker.md` (Evidence); `scripts/evidence.py`; `scripts/build_history.py:25`.
- **How often / how costly:** each retro must guard cited data; lost evidence breaks later audits; protective copies are manual and large.
- **Status today:** partly fixed (evidence.py, documented policy, copies); expiry remains by design; R1 decision still open in weekly map ticket 04.
- **If ported as-is to Go:** carries over as process; new repo should choose a different evidence storage policy.
- **Ideal design (infinite time):** content-addressed, never-expiring evidence store with references from work records; automatic garbage collection only of uncited data.

### F34. TLA+ verify-gate model and diagram maintenance
- **What:** Gate correctness depends on a TLA+ model (`VerifyGate.tla`), a 179-line `coverage.toml`, 15 generated diagrams with hashes, `check.py`, and `.mjs` views; TLC comes through `mise` (JDK), can use up to 2 GiB and cannot run while cargo builds. Comments in `.tla` invalidated all 15 hashes (ticket 156, fixed by stripping comments); `record --function` self-stamps unmodelled changes and is unaudited (121, 181); spec text quotes in the model drifted before being dropped (105).
- **Category:** T
- **Evidence:** `.agents/skills/verify-gate/SKILL.md`; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 105, 121, 141, 156; `work/wayfinder-maps/retro-issue-bucket/issues/121` (closed) and 181; `work/wayfinder-maps/comparison-research/issues/28-warn-when-a-quoted-spec-sentence-changes.md`; `work/wayfinder-maps/retro-issue-bucket/issues/106` (statechart TS no typecheck).
- **How often / how costly:** every gate-touching change triggers model/diagram updates; a new break requires reading TLA+ traces; coverage hash warnings on unrecorded changes; model must be maintained in parallel with code.
- **Status today:** active (decision 156 stripped comments; 105 dropped quotes; check.py still warns on drift; 106 accepted as low).
- **If ported as-is to Go:** carries over (TLA+ model is language-neutral), while the TypeScript statechart tooling remains untyped/untested; a Go port could keep the model or replace it with property tests.
- **Ideal design (infinite time):** one specification of concurrency (TLA+ or property/state-machine tests at the seam) generated/checked against code, with no parallel hand-maintained hash list.

### F35. Retro/audit duplication and a finding backlog that grows faster than it drains
- **What:** Seventeen audits from 2026-08-12 to 2026-12-05 repeatedly found the same problems: trigger HashMap order (4 audits), clock in domain (3), Connection resolved twice per call (3), old-storage compatibility (2+). The retro bucket had 81 open tickets after 85 filed in three weeks, and its audit found duplicate pairs, missing map links and stale premises; 52 were closed on 2026-12-15.
- **Category:** P
- **Evidence:** `work/wiki/reports/audits.md` §2.1-2.14; `work/wayfinder-maps/retro-issue-bucket/audit.md:150-155`; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` (top ten, duplicates, 52 closes); `work/wayfinder-maps/retro-issue-bucket/map.md` Decisions so far.
- **How often / how costly:** overlapping audits and tickets consume sessions and tokens; duplicate tickets (163/123, 173/155, 182/120); stale premises cost review time; owner attention on dispositions.
- **Status today:** improved (2026-12-15 audit closed 52 tickets, new filing rule 115, docs-review filter); bucket still has ~47 open tickets; audits continue.
- **If ported as-is to Go:** carries over (process), and the new repo should avoid rebuilding this apparatus from scratch.
- **Ideal design (infinite time):** one deduplicated finding database with evidence classes and automatic cross-audit linking; audits run only for new questions.

### F36. Copy-pasted standing rules and stale pointers across maps and skills
- **What:** Rules and status copied from map to map go stale: the live long-term-memory map still told tickets to use deleted `/tdd`; a ticket lacked the doc-review step; resolved tickets stayed listed as open; the generated structure index in AGENTS.md grew to 8,500 tokens before deletion (commit `56415d33`); stale route references in skills were fixed by check 65, and map/ticket hygiene needed the 2026-12-15 cleanup. Ticket 135 fixed `tmp/` paths in work records.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R14, R18; `work/wiki/reports/audits.md` §3.3; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` map hygiene; `work/wayfinder-maps/retro-issue-bucket/map.md` decisions 65, 135; commit `56415d33` cited in audit-2026-12-15.md.
- **How often / how costly:** repeated small wastes; agents follow stale instructions; a full audit of work records takes a session; 1,000 tokens per run for a generated index (before removal).
- **Status today:** recurring and partly mitigated (validators, deletion of index, audit); no single rule home.
- **If ported as-is to Go:** carries over if maps/skills are copied; the new repo can start clean.
- **Ideal design (infinite time):** one canonical rule home per fact, generated indexes and generated map status; tickets carry no copied standing rules.

### F37. Dashboard UI defects and slow UI feedback
- **What:** The 2026-12-14 UI review found 4 P2 defects (screen doesn't follow new content in three places; Prompt Presets shows "Active" for an unused preset) plus P3s; other bugs: Retry hidden except on the last Swipe (ticket 82 open), popover closes on scroll (92), sticky status/role-health issues, scroll/focus/morph losses. Each fix requires JS, specs and browser tests.
- **Category:** U
- **Evidence:** `work/wiki/work-streams/dashboard-ui.md` (`work/_closed/ui-review-fixes/assets/review-2026-12-14/report.md`, clean re-review 2026-12-15); `work/issues/pending/82-feature-retry-from-any-opening-swipe-in-dashboard.md`; `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do 92; `assets/` 15 JS files / 3,216 lines.
- **How often / how costly:** UI review rounds and browser test runs; multiple small regressions; the Go slice reuses the JS unchanged, so these issues carry into the ported app until fixed.
- **Status today:** mostly fixed for 2026-12-14 findings (clean re-review 2026-12-15); 82 open; UI review is periodic.
- **If ported as-is to Go:** carries over (JS stays); the new repo gets no free fix from Go.
- **Ideal design (infinite time):** a typed client state model and far fewer DOM mutation rules; UI state bugs caught by unit tests of the state layer.

### F38. Streaming narration is designed but not built
- **What:** Calls send `"stream": false` and the screen learns of a Narration only after the full text exists; a probe measured the first token at 0.96-1.89 s vs full text at 2.46-3.28 s (a 1.6-2.6x shorter wait). The pending issue lists the design needs (draft state per Game, in-memory counter or SSE, screen draft part, failure clearing), and the Go first slice explicitly does not stream.
- **Category:** U
- **Evidence:** `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`; `work/wayfinder-maps/turn-flow/map.md` ("Streaming seam" scope); `work/wayfinder-maps/language-port/map.md` (first slice "no streaming").
- **How often / how costly:** every turn in both modes; user-visible delay (0.96-1.89 s to first word) on each Narration; deferral decision has been open since 2026-11-28.
- **Status today:** open (design not decided; streaming out of Go slice).
- **If ported as-is to Go:** carries over — Go makes SSE easy, but the unchanged JS cannot show partial text, so client/spec design is still needed.
- **Ideal design (infinite time):** stream tokens into an in-memory draft tied to revision, render incrementally, and clear atomically on failure.

### F39. Harper text check is a Rust-only crate with no Go equivalent
- **What:** Grammar checking uses `harper-core 0.25.0` (an optimized dev profile for curated dictionaries), and `POST /action/check` runs it in every mode. The research report finds no official Go binding; `harper.js` WASM is early access; the Go first slice has no text check at all and lists it as unresolved.
- **Category:** U
- **Evidence:** `Cargo.toml:33,101`; `work/wiki/reports/language-choice-for-local-agents-2026-12.md` §5 (Harper); `work/wayfinder-maps/language-port/assets/first-slice-fit-report.md` §7 ("Text check: no Go equivalent ... untested"); `work/wayfinder-maps/language-port/map.md` Not yet specified ("The text check: what replaces Harper").
- **How often / how costly:** one feature unavailable to the Go port until designed; Harper's dictionary build also costs compile time in Rust (noted optimization profile).
- **Status today:** open in language-port map; not built in slice.
- **If ported as-is to Go:** gets worse — no direct library equivalent; needs WASM/service or replacement.
- **Ideal design (infinite time):** text check behind a narrow port with a language-neutral/WASM implementation shared across languages.

### F40. Model workarounds accumulate without measurement
- **What:** The weekly retro lists model workarounds spread across the codebase: single-user-message merge disabled for every shipped Connection, a Gemma 4 fix in three places running on every answer, parsers accepting multiple shapes, hand-tuned `CHARS_PER_TOKEN` and margins, and `trial.py` reading token usage but comparing nothing. The prompt-evals loop exists now but does not gate or test each workaround's removal.
- **Category:** U
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R10; `src/domain/model/settings.rs:449` (`single_user_message`); `src/adapters/driven/llm/model_workarounds_tests.rs`; `src/application/prompting/token_budget.rs:126` (`CHARS_PER_TOKEN = 4`); `scripts/trial.py:78`; `work/wiki/work-streams/prompt-evals.md`.
- **How often / how costly:** affects every model call; makes model changes risky; workarounds persist indefinitely (one known since Gemma 4); prompt-evals trials cost money (judge-sonnet etc.).
- **Status today:** open; `prompt-evals` loop (closed 2026-12-15) gives a measurement home but no exit criteria for workarounds.
- **If ported as-is to Go:** carries over — model behavior logic moves with prompts; Go gives no advantage.
- **Ideal design (infinite time):** a per-provider capability matrix with a named eval case for each workaround, removed automatically when eval passes baseline.

### F41. Stub server is a partial second engine, plus hand-copied fixtures
- **What:** `tests/test_utils/stub_server/` (~1,895 lines) re-implements the screen envelope, request layers, refusal order and views for browser tests; it churned 612 lines across 12 commits with about 20% extra churn on dashboard changes. Four browser stub fixtures (`games.html`, `prompt_presets.html`, `visual_sidebar.html`, `worlds.html`) are hand copies of template output and can drift (Won't do 04 accepts the drift cost).
- **Category:** T
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R9; `tests/test_utils/stub_server/` (4 files, 1,895 lines); `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do 04; `work/wiki/reports/test-suite-review-2026-12-13.md`.
- **How often / how costly:** every dashboard protocol/markup change needs matching stub edits; copied fixtures drift only when a template changes; stub tests are fast but can pass while the real server differs.
- **Status today:** accepted for the 4 fixtures; stub reimplementation remains.
- **If ported as-is to Go:** carries over if the same browser harness is ported; TS Playwright with a lighter mock may reduce it, but parity risk stays.
- **Ideal design (infinite time):** the stub uses the same rendering code/handlers as the server behind a fake exchange; no hand-copied HTML.

### F42. Unused or overlapping skills and unchecked helper tooling
- **What:** Weekly retro R22 found 8 skills unused in a week and overlapping families (three grill skills, three after-plan skills, one documented as "intentionally a copy"). `.agents/skills/statechart` contains ~4,500 lines of TypeScript with a `test` script but no test folder and no TypeScript/type-check dependency; ticket 106 closed as low because the fork changes seldom, reopen when edited.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/weekly-retro-2026-11-04/assets/README.md` R22; `work/wayfinder-maps/retro-issue-bucket/map.md` Won't do 28; `work/wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md` appendix 106; `.agents/skills/statechart/scripts/package.json`.
- **How often / how costly:** every skill loads context and invites confusion; the untyped TS is a latent failure only when `/statechart` runs; 44 skills remain.
- **Status today:** accepted/low; some skills deleted, others remain.
- **If ported as-is to Go:** mostly goes away if the new repo does not copy the skill library; any copied statechart tool comes without checks.
- **Ideal design (infinite time):** a minimal set of skills; every checked-in tool has a test/type-check and a README trigger.

### F43. `ruff` is configured but not wired into the gate
- **What:** `.ruff.toml` sets line length 100 and lint rules, but `build.py` never runs `ruff` and the tool is not installed; ticket 222 asks whether the gate should run it or the config should go.
- **Category:** P
- **Evidence:** `work/wayfinder-maps/retro-issue-bucket/issues/222-grilling-ruff-config-is-not-wired-into-the-gate.md`; `.ruff.toml`; `logs/build_history.txt` (no ruff step).
- **How often / how costly:** low; a half-adopted config implies a check that does not exist; Python code relies on the 1,107-test suite and review.
- **Status today:** open (ticket 222).
- **If ported as-is to Go:** goes away with the Python tooling.
- **Ideal design (infinite time):** either run ruff in the fast loop (preferred for Python) or delete the config.

## Ideas held back

Things proposed, measured or wanted but not done because of Rust, ecosystem constraints, or the repo's existing homegrown tooling:

- **Crate split for faster builds** — prototype in `work/_closed/platform-choice/issues/07-prototype-crate-split-and-dev-build-loop.md` rejected it; Cranelift added ~2 s on all-binaries shape and nothing on targeted shape, cost outweighs benefit. (Platform-choice decision; Rust-specific lever.)
- **Newer Rust toolchain / nightly parallel frontend / Cargo build-dir layout v2** — the language-choice report says the cheap lever (newer toolchain) was never tried; the owner dropped Rust optimization on 2026-12-18 (`work/wiki/reports/language-choice-for-local-agents-2026-12.md:94`, language-port map Out of scope).
- **TypeScript `templ`-equivalent / compile-time templates** — Go `templ` exists (research report §5) but the first slice used `html/template`; no evaluation of `templ` yet (`work/wiki/reports/language-choice-for-local-agents-2026-12.md` §5; `language-port/map.md` Not yet specified).
- **Tear adoption** — rejected/deferred because `tear-pbt` is not on crates.io, needs a Git fetch outside the offline gate and five lockfile bumps; four ideas ported instead (`work/wayfinder-maps/agnesse-and-tear/map.md` ticket 02/05).
- **AgNesse adoption** — needs Java 21, its Rust Slim server is a simulation; overlap with spec-coverage; recommended reject (`work/wayfinder-maps/agnesse-and-tear/map.md` ticket 01).
- **proptest-state-machine / property-based state tests** — proposed by team/tool comparisons and the architecture-deepening research; deferred; `proptest` is used in only one file (`work/wayfinder-maps/comparison-research/issues/03-willison-review-ideas.md`, ticket 17 closed no bug; `work/wayfinder-maps/agnesse-and-tear/map.md` tickets 03-05).
- **Spec-text-to-TLA+ drift check / TLC coverage report** — dropped when the owner removed verbatim spec quotes from the model (decision 105) and closed comparison-research tickets 05/28/30 with nothing built.
- **"Each changed test fails once" / red-before-fix run on old code** — rejected: end condition and ticket 124/147/142 closed because tests often call code the fix creates; false claims; one of 31 bug fixes showed a red run (`work/wayfinder-maps/retro-issue-bucket/map.md` owner decisions 2026-12-18; `audit.md` 142).
- **Streaming narration** — design pending since 2026-11-28, intentionally out of the Go first slice (`work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`; `language-port/map.md`).
- **Run only tests a change can reach** — pending issue 37; risk of missing tests and no dependency map; would be the ~100x test-time saving (`work/issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md`).
- **Event-driven browser waits instead of sleeps** — comparison-research ticket 14 closed with nothing built because absence checks need a test hook in production code.
- **One HTML system for the dashboard** — `test-suite-lean` Idea 5 (Askama vs format!) left open as a design decision.
- **Collapse Agent traits/interfaces** — `test-suite-lean` Idea 3 (each Agent trait has one impl) left as a guess needing a separate issue.
- **Executable documentation / user guide verified by scenario suite** (AgNesse ideas) — deferred (AgNesse capabilities ticket 04; owner decisions outstanding).
- **Deterministic Game runs / replay recorded LLM answers** — comparison-research tickets 12 and 15 closed with no code built; no counted bug.
- **Statechart TS tests/type-check** — ticket 106 closed as low value; reopen only if the fork is edited (`audit-2026-12-15.md` appendix 106).
- **Go `templ` / Go guardrail parity** — language-port map lists the guards and text check as "not yet specified"; the first slice used a smaller Go guardrail set (`language-port/map.md`; `first-slice-fit-report.md` §4, §7).
- **Prove `build.py` cache/environment by keeping `.cargo/config.toml` linker setting** — the owner kept the linker in an env var because cargo hashes it; no shared `CARGO_TARGET_DIR` across checkouts, replaced by seeding (`ENVIRONMENT.md:114-123`).
- **Re-running a retro to confirm a fix held** — deliberately out of scope by Q1=A; a repeat is a fresh effort (`work/_closed/agent-workflow-friction/map.md` Out of scope).
- **Linting the *Avoid* terms of CONTEXT.md** — owner decided 2026-12-15 a check has false positives and a common word does no harm (`retro-issue-bucket/map.md` Won't do 111).
