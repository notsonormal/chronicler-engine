# Friction summary for the Go-native design decision (ticket 07)

This file merges the four friction files (`01-retros-and-workflow.md`, `02-audits.md`, `03-issues-and-design-maps.md`, `04-session-history.md`: 43 + 31 + 34 + 39 = 147 entries) and the two Go tooling results (`chronicler-engine-go/tmp/lint/results.md`, `tmp/gremlins/results.md`).
Entry refs read `<file number>-F<n>`. For example `03-F1` is entry F1 of `03-issues-and-design-maps.md`.
Claims are marked **known** (read in a record or in the tree today), **inferred** or **guessed** where it matters.
The test for each theme is the Ideal Final Result: the best design with unlimited time.
"Port effect" means what happens if today's design is ported to Go **as it is**. It does not mean what the Go slice does today. The slice's own answer has its own line.

## 1. Overview

1. The same causes appear in all four files: the Rust build loop, the tooling and test apparatus that grew around it, and one decision that lives in many places.
2. The 147 entries merge into **88 friction points in 18 themes**. Counted by me, so it is inferred.
3. **12 points go away with Go by itself.** They are the Rust build cost, the build slot, target seeding, cache traps, the pinned toolchain, the borrow-checker code shapes, the Askama recompile, the one SQLite mutex and the cost of mutation runs.
4. **63 points carry over unless the port redesigns them.** About 20 of these are process (P) and follow the owner to any language: records, audits, skills, reviews, the shared checkout, sub-agent routing.
5. **13 points get worse in Go.** They are the lost compiler guarantees (exhaustive `switch`, nil, `error` values, JSON shape), the Job/busy state concurrency, the many implicit state machines, one decision in many layers, and the Harper text check.
6. Go tool results (known): `golangci-lint` found 99 items, 2 true (one missing `switch` case, one `!=` on an error). `nilaway` found 23 items, all false, at 2.5 to 2.9 GiB. Gremlins ran 744 mutants in 4 min 26 s and found 136 real test gaps, 72 of them in prompt assembly.
7. The Go slice already redesigned: a busy lock for each Game, End in one hold, Stop, Shutdown that cancels Jobs, scenario tests on an in-memory store, `go/parser` guardrails (1,453 lines), TypeScript Playwright against the real binary, no build script.
8. The slice has not redesigned: the screen protocol, the failure channels, the storage shape, the spec tag ratchet, and the scripted Mock model that ships in the binary.
9. The single theme that Go fixes by itself is build speed. It stays fixed only while packages stay small. The slice's line budget (2,000 production lines for each package) guards this.
10. Two owner decisions weigh most: the screen protocol (keep it, or push events with streaming) and the exactly-one-test-per-scenario ratchet. Harper (the text check) is a third, because the owner uses it.

### Theme table

| # | Theme | Points (go away / carry over / worse) | Disposition |
|---|---|---|---|
| T1 | The Rust build loop, the slot and the environment | 4 / 1 / 0 | **drop** (one item: a pinned tool list, **defer**) |
| T2 | The meta-factory: tooling and records | 0 / 5 / 0 | **redesign during the port** (copy nothing) |
| T3 | Agent instructions, reviews and docs prose | 0 / 6 / 0 | **redesign during the port** (start small); mostly process |
| T4 | Agent harness: shared checkout, sub-agents, shell | 1 / 3 / 0 | **defer until after the port**; process |
| T5 | The test suite and the spec ratchet | 0 / 4 / 1 | **owner decision needed** (ratchet) |
| T6 | Test quality and mutation testing | 1 / 2 / 0 | **redesign during the port** |
| T7 | Browser tests, the stub server, test seams in the binary | 1 / 4 / 0 | **redesign during the port** (mostly done in the slice) |
| T8 | Guardrails and static checks | 1 / 3 / 0 | **redesign during the port** (keep a small set) |
| T9 | Compiler guarantees that Go does not give | 0 / 0 / 4 | **redesign during the port** |
| T10 | The Job, the busy state, failure channels and the gate model | 1 / 4 / 2 | **redesign during the port**; one **owner decision** (TLA+) |
| T11 | The screen sync protocol and the dashboard JS | 0 / 4 / 0 | **owner decision needed** (keep, or push events) |
| T12 | HTML templates and Markdown | 1 / 0 / 2 | **keep as is** (the slice's choice) |
| T13 | Storage, migrations, seeds and Swipe state | 1 / 4 / 1 | **redesign during the port**; one **owner decision** |
| T14 | One decision in many places, and implicit inputs | 0 / 6 / 2 | **redesign during the port** |
| T15 | Model calls, prompts, token budgets, workarounds | 0 / 6 / 0 | **redesign during the port** (inside; prompt bytes stay fixed) |
| T16 | Story-state accuracy and prompt quality are not measured | 0 / 2 / 0 | **defer until after the port** |
| T17 | Features that the old design holds back | 1 / 4 / 0 | **owner decision needed** (what to leave room for) |
| T18 | Product and UI frictions, first run, packaging, Harper | 0 / 5 / 1 | mixed; Harper is an **owner decision** |

Sum: 12 / 63 / 13 = 88.

---

## 2. Themes

### T1. The Rust build loop, the slot and the environment
- **What it is:** One edit costs a cargo rebuild and relink of many test binaries. A compile needs about 1 to 2 GiB, so `minipc` has one machine-wide build slot. Around this sit target seeding, sccache and linker wrappers, a pinned Rust 1.88 and dev-dependencies that exclude Windows. The tool installs in the home folder also vanish when the container is rebuilt.
- **Entries:** 01-F1, 01-F5, 01-F6, 01-F23, 01-F32, 02-F1, 02-F22, 03-F6, 03-F32, 04-F1, 04-F37.
- **Evidence strength:** 4 of 4 sources. This is also the stated reason for the port map. It is the best-evidenced theme.
- **Cost (known):** The journal holds 999 runs and 48,922 s (13.6 h). Medians: `test-pattern` 28.6 s, `clippy` 39 s, full gate 372 s. One day had 17,186 s of slot wait against 9,794 s of work. 26 out-of-memory kills. 31 GiB across 9 target folders. A new worktree copies 2.3 GiB.
- **Port effect:** **Goes away** for 4 of 5 points: the slow rebuild, the cache traps and seeding, the toolchain pin and Windows gap, and the borrow-checker code shapes. The Go cache is safe across checkouts and the binary is 23 MB. **Carries over:** the home-folder tool installs (Go, Node, Vale, TLC) still need a pinned list.
- **Condition (inferred):** It goes away only while packages stay small. PocketBase `core` (22k lines in one package) cost 21.6 s for a targeted run at 3 copies. A SQLite-linking test binary costs 0.65 s to relink, and the cold build is 39 s once.
- **Go slice today (known):** Targeted median 1.42 s, all tests 17.2 s, 0.42 GiB, each at 3 copies. A line budget of 2,000 production and 3,000 test lines for each package. Few packages import SQLite.
- **Ideal design:** A compiler and cache with sub-second incremental rebuilds, so many agents compile at once and no slot exists.
- **Disposition:** **Drop** the slot, seeding, sccache and the Rust toolchain files. Keep the line budget as the guard. **Defer** one small item: a pinned tool manifest (Go, Node, Playwright, Vale) with a doctor command.
- Ideal fix: the same (drop the build slot; keep package size small by a test).

### T2. The meta-factory: tooling and records
- **What it is:** `build.py` (1,807 lines), 12,616 lines of top-level Python scripts, 44 skills and 25 maps. `work/` holds 2,492 files and 78 MB. Audits file the same findings again, tickets go stale, cited evidence expires after 30 days, and designs were rebuilt more than once. One audit counts 9.86 lines of scaffolding for each product line.
- **Entries:** 01-F3, 01-F16, 01-F25, 01-F33, 01-F35, 01-F36, 01-F43, 02-F2, 02-F6, 02-F24, 03-F13, 03-F25, 04-F2, 04-F26.
- **Evidence strength:** 4 of 4. This is the second-best-evidenced theme.
- **Cost (known):** 57 to 72 % of the owner's sessions in Aug to Oct were meta-work. 17 audits. 79 of 111 pending issues opened in November. The Character editor waited weeks. `py-tests` runs 30 to 102 s on script changes. The Turn-state design was rebuilt twice (3,577 lines replaced).
- **Port effect:** **Carries over** (5 points: tooling, records and tickets, evidence expiry, design churn, copied rules). It does not go away by itself. It goes away only if the new repo copies nothing. This is mostly process (P).
- **Go slice today (known):** No build script. The check is `go vet ./... && go test -race ./...`. One Python file (`tests/browser/run.py`) holds the browser slot. The slice has no `work/` folder and no skills.
- **Ideal design:** One short verified guide, one ranked work list outside the product repo, and no audit without a decision it unblocks. Findings are filed only after a "still holds at HEAD" check.
- **Disposition:** **Redesign during the port.** Copy no scripts, no skills and no work records. Keep the process records of the Rust era as an archive. See owner question 8.
- Ideal fix: the same (do not build the factory again; the standard tools are the gate).

### T3. Agent instructions, reviews and docs prose
- **What it is:** Rules, skills and role files load into every turn. A controlled trial found no score gain from the process text. Prose rules of the "remember to check X" kind did not hold (doc rules failed in 8 of 8 slices). The comment fixer and the lead disagreed (45 of 411 edits undone). Doc prose is gated by Vale. Docs repeat the code and go stale. Plans and final work drifted apart. The glossary and the field words are split.
- **Entries:** 01-F11, 01-F21, 01-F22, 01-F42, 02-F7, 02-F25, 02-F30, 04-F28, 04-F31, 04-F32, 04-F33.
- **Evidence strength:** 3 of 4 (not found in `03`).
- **Cost (known):** Agent text trial: process text scored the same as none. Review yield was flat across 96 comment passes, with 14 % restored. Vale errors reached `origin/main` 23 times in the retained journal. A generated index cost about 8,500 tokens a turn until deleted.
- **Port effect:** **Carries over** (6 points). It is independent of language, and it is P. It follows the owner to any language.
- **Go slice today (known):** `AGENTS.md` of the Go repo is 17 lines. It has `CONTEXT.md` and `VISION.md` copied, and 42 spec files. No skills, no comment pass, no Vale step.
- **Ideal design:** A short tested guide plus mechanical checks. Skills only for workflows that were used. One comment policy with one owner.
- **Disposition:** **Redesign during the port**: start small, add a rule only after a measured miss. This is a process choice. Do not expect Go to settle it.
- Ideal fix: the same (few rules; checks encode them).

### T4. Agent harness: shared checkout, sub-agents and the shell
- **What it is:** Many sessions edit one checkout, so reviews read a moving tree and commits sweep other sessions' files. Sub-agent routing stalled for 58 to 130 min at the 5-hour limit. Sub-agents lacked tools or briefs were cut. Permission deny globs blocked safe commands. `pkill -f` killed its own shell and left one sub-agent stranded for 17 h.
- **Entries:** 01-F8, 01-F9, 01-F31, 04-F29, 04-F30, 04-F34.
- **Evidence strength:** 2 of 4 (`01` and `04`).
- **Cost (known):** 108 denials in 90 sessions in one week (0 real harm). 6 collision reports in one week. An index worker read 183 GB over 10 h.
- **Port effect:** **Goes away** for one point: the denials caused by `target/` inside the checkout. **Carries over** for the other three: shared checkout, sub-agent routing and shell hazards. They are P.
- **Go slice today (known):** The Go repo is a separate checkout. Nothing there fixes the harness.
- **Ideal design:** One isolated worktree for each task, durable sub-agent briefs, a supervisor with fallback models and no glob deny rules.
- **Disposition:** **Defer until after the port.** It is process and not product. One cheap step now: one worktree for each task in the Go repo, because the Go cache is small.
- Ideal fix: the same (one isolated worktree for each effort, made by the harness).

### T5. The test suite and the spec ratchet
- **What it is:** Tests are larger than the product. Every `#### Scenario` of `docs/specs/` must have exactly one tagged test, and every test exactly one tag. A 458-line Python validator enforces it. Numbers are by hand, per file. Pruning waves deleted tests that were the only check of a behaviour, and four had to be restored.
- **Entries:** 01-F2, 01-F4, 01-F26, 02-F3, 03-F3, 03-F4, 03-F28, 04-F3.
- **Evidence strength:** 4 of 4.
- **Cost (known today):** 813 scenarios in 42 spec files. Tests are 99,187 lines (78,534 in `tests/` and 20,653 in `*_tests.rs`) against 38,231 production lines. That is 2.6 times. The gate grew from 268 to 376 s before pruning. 594 HTTP tests and 216 browser scenario tags. Ticket 223 renumbered every tag.
- **Port effect:** **Carries over** for 4 points: volume, the exactly-one tag rule, no selection by scenario, and the prune and restore waves. **Gets worse** for one: in Go every extra test binary costs a link (0.65 s with SQLite), so 600 scenarios in many binaries would cost more than in Rust. The slice's fit report says to keep them on memory in few binaries.
- **Go slice today (known):** It ports the tag rule as a guardrail test (`internal/guardrails`, 1,453 lines with the other guardrails). 97 scenarios are tagged in 8 packages, 10 in the browser suite. 706 are skipped, each with a reason. It reads `docs/specs/` as the contract and did not port the Rust tests.
- **Ideal design:** Behaviour specs with stable ids. Each scenario is covered at the cheapest tier that can fail. No rule on the count of tests for a scenario. Mutation or coverage evidence judges redundancy.
- **Disposition:** **Owner decision needed.** Question: keep "exactly one test for each scenario", or change it to "every scenario is covered at least once or skipped with a reason"? My answer is in question 2. The owner values specs as the contract (section 3), so the specs stay either way.
- Ideal fix: scenarios get stable generated ids and tests cite them. The check is "covered or skipped with a reason". No hand numbering.

### T6. Test quality and mutation testing
- **What it is:** Tests that cannot fail (9 cases in 8 efforts). About 300 of 421 HTTP spec tests caught no unique mutant. A weak test passed two reviews. Test fixtures did not match production (fake presets had no posture macros). A test filter matched nothing and skipped the browser suite. Rust mutation testing took 22 h for 2,455 mutants, and the tool had bugs.
- **Entries:** 01-F7, 01-F14, 04-F22, 04-F23, 04-F27.
- **Evidence strength:** 2 of 4 (`01` and `04`), plus the Go gremlins run.
- **Cost (known):** 166 missed mutants and 92 tests ordered after the one full Rust run. Mutation ran inside `/simple-after-plan` until 2026-12-05 and blocked the owner for hours.
- **Port effect:** **Goes away** for the cost of mutation runs: Gremlins ran the whole Go module in 266 s (744 mutants, 0.36 s each). The Rust run cost about 32 s each. **Carries over** for weak tests and for fixtures that differ from production.
- **Caveat (known):** The Go module is 7 times smaller. Gremlins runs only each package's own tests, so 140 mutants are "not covered" and scenario tests in other packages are not counted. Gremlins shows a token-swap diff that can differ from the compiled mutant.
- **Go slice today (known, from the gremlins run):** Efficacy 73.79 %, coverage 80.51 %. 157 mutants lived, 136 are real gaps. `application/prompt` has efficacy 40 % (72 lived), because its tests check substrings and not bytes. Other gaps: image symlink containment, the `forget` of a newer Job, the pending-row revision bump, token budget arithmetic.
- **Ideal design:** Mutation on the changed function inside the normal loop. A fix starts with a test that fails. No test without a mutant it kills.
- **Disposition:** **Redesign during the port.** Keep mutation as a request-only check, never a gate (the owner's rule). Use `gremlins --diff` in the agent loop. Fix the 10 gaps in the gremlins report first. Make the prompt tests byte-exact.
- Ideal fix: the same (mutation on the changed code, in the loop, never a gate).

### T7. Browser tests, the stub server and test seams in the binary
- **What it is:** The Rust browser tier uses a community binding (`playwright-rs 0.9`) and a 1,895 to 2,081-line stub server that re-implements the engine's screen envelope. Four fixtures are hand copies of template output. Tests flake under load, with convergence sweeps, 25 ms polls and fixed waits. Three browser tests use 3 to 4 GiB. The `testing` feature is on by default, so fakes and failure injection ship in the binary.
- **Entries:** 01-F17, 01-F41, 02-F21, 03-F9, 03-F26, 03-F27, 04-F4, 04-F24.
- **Evidence strength:** 4 of 4.
- **Cost (known):** Browser tier 200 to 228 s before pruning, and 315 s of a 651 s full gate on 2026-12-16. 49 Chromium launches before batching. The stub had 612 lines of churn in 12 commits. Ticket 94 is open (flake under load).
- **Port effect:** **Goes away:** the Rust binding limits. **Carries over:** the stub server (if the tier split is ported), timing flakes, the Chromium memory and the browser slot, and test code in the production binary. In Go, build tags are coarser than a Cargo feature, so test helpers in non-`_test.go` files ship by default.
- **Go slice today (known):** TypeScript Playwright against the real binary on a temp copy of `data/`, with a scripted Mock model and a delay for "Generating narration…". 10 scenarios, one worker, no stub. `run.py` holds the browser slot of the Rust repo's `machine_slot.py`, so the slot **carries over** too. The Mock provider is a normal package that `bootstrap` can wire. The default `settings.json` never names it. This is the same shape as the Rust `testing` default (design departure 5).
- **Ideal design:** The real server with a scripted model for all browser flows, a small set of journeys, event waits and a fake clock. Production code has no test hooks.
- **Disposition:** **Redesign during the port**, mostly done. One open choice that I decide as default: build the browser test binary with a build tag so the Mock model is not in the shipped binary. Cost: small. I recommend it (guess: about 20 lines).
- Ideal fix: the browser tests use the real server and a scripted model that only the test build contains.

### T8. Guardrails and static checks
- **What it is:** The Rust repo built about 9,000 lines of `syn` guardrails (8,999 lines in 32 files today) plus `arch-lint`. Rules are path-coupled. They made `gate.rs` the only legal home for story logic until it reached 1,600 lines. Allowlists must be edited when a file moves. Rules decay, and 17 caught nothing. Some scan source text instead of behaviour.
- **Entries:** 01-F20, 01-F30, 02-F5, 02-F29, 03-F10, 04-F25. Plus `lint/results.md`.
- **Evidence strength:** 4 of 4.
- **Cost (known):** The step costs 9 to 34 s in each gate. A value audit of 61 rules said keep 37, change 5 to 11 and delete 8. `arch-lint 0.4.3` cannot express an exception.
- **Port effect:** **Goes away** for `arch-lint` (Go has `internal` and an import test). **Carries over** for three points: the 9,000-line rule set if rebuilt, the path-coupled rules, and the rule decay.
- **Go slice today (known):** `internal/guardrails` has 1,453 lines. It checks imports and layers, the line budget, spec coverage, no sleeps, `t.Parallel()` first, and no `.env` in git. Self-tests with violating fixtures.
- **Go tool results (known):** The recommended `golangci-lint` set (19 linters, `revive` narrowed to two rules) gives 45 items. One edited package costs 0.95 to 2.97 s and under 180 MiB. A full run costs 1.5 s warm and 4.8 to 7.5 s after an edit. `nilaway`: drop it (23 of 23 false, 11 to 12 s, 2.9 GiB). `noctx`: drop.
- **Ideal design:** Standard linters for style and the checked types for layers. A handful of fail-closed checks (imports, one write path). Every rule has a detection test and a measured defect it prevents.
- **Disposition:** **Redesign during the port.** Keep the slice's small set. Add `golangci-lint` for the edited package in the loop and for `./...` in the gate. Do not rebuild the other Rust rules. The owner valued `free_fn` and `inherent_impl` (04 "Ideas held back"). Go has no equivalent, and the import test covers the intent.
- Ideal fix: layers by `internal/` and imports, size by a budget test, style by one standard linter set. No allowlist by file path.

### T9. Compiler guarantees that Go does not give
- **What it is:** Rust gave exhaustive `match`, no null, forced `Result` handling, serde-checked JSON shapes and checked column mapping. Go gives none of these. No entry names this as friction, because it is a cost of the port. But 12 entries say "gets worse in Go" for this reason. The Go review found an unchecked `json.Unmarshal` in a test, a panicking `Encode` and a missing `defer tx.Rollback()`.
- **Entries (port-effect lines only, so this theme is inferred):** 01-F10, 01-F20, 02-F4, 02-F9, 02-F16, 02-F21, 03-F1, 03-F34, 04-F6, 04-F16, plus `first-slice-fit-report.md` §1 and `lint/results.md`.
- **Evidence strength:** 4 of 4 mention it, and the lint run measured it (known).
- **Cost (known):** `exhaustive` found 8 `switch`es with a silent fallback. One is wrong today: `ports.ErrTooLong` becomes the generic internal error. `forcetypeassert` found 3. `errorlint` found a `!=` on a sentinel error. `nilaway` closes almost none of the nil gap (23 false findings). `gochecksumtype` found nothing, because the code has no sealed interfaces.
- **Port effect:** **Gets worse** (4 points: enums, nil and zero values, `error` and JSON and `Scan` results, checked column mapping).
- **Go slice today (known):** Typed ids (`ident.GameID`) catch mixed-up ids, not missing ones. Typed errors with `errors.As`. No sealed types. The linters above are not in the repo yet.
- **Ideal design:** Closed types for every kind and state, exhaustive handling that fails the build, storage rows decoded in one place with strict checks, and no zero value that passes as valid.
- **Disposition:** **Redesign during the port.** Make the kinds closed (typed constants plus the `exhaustive` linter with `default-signifies-exhaustive: false`, or sealed interfaces plus `gochecksumtype`). Run `errorlint`, `forcetypeassert`, `rowserrcheck` and `sqlclosecheck` in the gate. Decode storage rows and JSON in one package with strict decoding.
- Ideal fix: the types make an unhandled kind a compile error, and one decoder owns all row and JSON shapes.

### T10. The Job, the busy state, failure channels and the gate model
- **What it is:** All per-Game concurrency goes through one choke point that models the holder, the tail Job, early Send, the Autoplay run, Drafts, the pending row and the failure line. Every turn-flow feature adds a case. The engine had 53 to 55 implicit state machines. Busy state is in memory and the failure line is stored, so a restart or a panic needs special cases. Failure, Options failure, Role health and notices are four channels with different clearing rules. A TLA+ model of the gate (1,015 lines) and 179 lines of function hashes are kept in step by hand.
- **Entries:** 01-F10, 01-F34, 02-F11, 03-F1, 03-F2, 03-F15, 03-F16, 04-F7, 04-F16.
- **Evidence strength:** 4 of 4. It has the highest bug cost.
- **Cost (known):** The gate grew from 943 to 1,600 lines in 14 days and was the only P1 of the 14-day review. The turn-flow map used 10 tickets. Every change to a covered function needs a model and hash pass. The TLA+ tooling needs a JDK and up to 2 GiB.
- **Port effect:** **Gets worse** (2 points): the one choke point and the implicit state machines. In Go the explicit locks do not hide the order, but nothing checks them. The slice's first Job held a global lock across I/O, a panic left every Game locked, and a failed Job did not bump the revision. **Carries over** (4): memory-versus-stored state, four failure channels, the TLA+ upkeep, and shutdown that cancels Jobs. **Goes away** (1): Stop cannot cancel a call, because Go context cancel reaches the HTTP request.
- **Go slice today (known, `design.md` §7 and commits `50a0199`, `a10bc34`, `6980ed6`):** One lock for each Game, always released by `defer`. `Hold.End` writes the failure line and frees the Game in one hold. `Hold.Do` writes only while the Hold owns the Game. Stop cancels in the same step. Shutdown and Close cancel Jobs. Ordering tests for the release bump, the failure line, `onCommit` after `COMMIT` and a late save after Stop. Two steps only. No Options, Autoplay, Draft or write ahead yet.
- **Not yet in the slice:** The failure line, the Options failure and Role health are still separate things. The busy state is still memory only. The slice has not met Autoplay, Draft and write ahead, which are what made the Rust gate large.
- **Ideal design:** One owner of busy state for each Game with an atomic acquire and release. Persisted failure state is written inside the same transition. The Job is a small data-described plan. A small checked state machine tests the properties at the seam. A formal model only for the concurrent protocol, tied to the code by trace checks.
- **Disposition:** **Redesign during the port**, before Autoplay and Draft are added. **Owner decision needed** for the model: keep TLA+ and its hash upkeep, or replace it with tests (`testing/synctest`, `rapid` state-machine tests, `porcupine`)? My answer is in question 6.
- Ideal fix: one per-Game command queue (or the Registry as now) with one persisted "Game status" record written in the same transaction, and ordering tests instead of a parallel hand-hashed model.

### T11. The screen sync protocol and the dashboard JS
- **What it is:** The page polls `GET /changes` every second, compares a `server:revision` stamp, asks `GET /screen?parts=…` and morphs 16 server-rendered fragments with Idiomorph. Six hand-kept tables (routes, answer words, bound-route flags, stub routes, spec words, part names) must change together. Client state sits in `data-*` attributes and global flags in 15 JS files (3,216 lines). Layout and cross-language contracts are pinned by guardrails and browser tests.
- **Entries:** 01-F12, 03-F5, 03-F21, 03-F31, 04-F5, 04-F8 (the eight per-kind counters in 04-F8 are already replaced by one revision).
- **Evidence strength:** 3 of 4 (`01`, `03`, `04`).
- **Cost (known):** 216 browser tags. A new POST route needed 4 to 6 edits. Two UI-review maps and dozens of issues came from poll and morph interplay.
- **Port effect:** **Carries over exactly** (4 points). The Go slice had to match the stamp, headers, part names and markup so the unchanged JS works.
- **Go slice today (known):** Same protocol, same JS. The revision moves in two places only (the commit hook and the busy Registry). `/screen` reads the stamp before the data. `httpkit` holds the answer rules in one package. The part table is one map, checked against the spec line.
- **Ideal design:** The server pushes small typed change events keyed by the Game revision (SSE). The client applies targeted updates and owns its draft state. A full refetch is the fallback. Routes, answer words and part names come from one typed definition.
- **Disposition:** **Owner decision needed.** The coordinator's proposal (keep what the player sees, keep the JS and the dashboard protocol during the port) keeps this theme as it is. The ideal fix is a separate project. Question: do it after the port, together with streaming (T17)? My answer is in question 1.
- Ideal fix: server-sent change events and a typed client state, with one route definition that drives the routes, the words and the tests.

### T12. HTML templates and Markdown
- **What it is:** 33 Askama templates sit inline in 16 `.rs` files (one is 1,338 lines). 141 `format!` fragments make a second HTML system. A template edit recompiles the crate, and a design tool cannot write back to it. Markdown is rendered by `pulldown-cmark` plus unit-test exceptions.
- **Entries:** 01-F13, 01-F24, 03-F24, 04-F35.
- **Evidence strength:** 3 of 4 (`01`, `03`, `04`).
- **Cost (known):** Every UI change may touch two HTML systems. Askama compile cost is part of the build cost.
- **Port effect:** **Goes away** (1): inline templates become plain `.html` files that reload without a Rust rebuild. **Gets worse** (2): a wrong field name now fails at run time (a template test must run every named template on a full and an empty fixture), and `goldmark` differs from `pulldown-cmark` on smart quotes and hard breaks (not compared, known).
- **Go slice today (known):** `html/template` plus `go:embed`, 124 template lines. A template test with `missingkey=error`. One `markdown` package behind one function. `templ` is not evaluated.
- **Ideal design:** One typed template system for all HTML, checked at build time, and one shared Markdown renderer with equivalence tests.
- **Disposition:** **Keep as is.** Add a golden test for the 12-image Death Flag opening and for the smart-quote case. `templ` is a later option and not worth a decision now (guess).
- Ideal fix: `templ`-style typed templates in files. This is a small step from the slice, and I would not take it before the port.

### T13. Storage, migrations, seeds and Swipe state
- **What it is:** New databases run a base `schema.sql` (version 38) plus 16 migration steps (39 to 54). Six of the 16 rewrite shipped seed data inside user databases. Seed files and the database are two truths, and edits to a file do not reach an existing database. Domain structs double as stored JSON with old key names kept. Hand-kept column lists. Every Swipe stores a full copy of its state. A World edit reads a whole row, patches it and writes it back (one write without a transaction is still open). One SQLite connection sits behind one process-wide mutex.
- **Entries:** 01-F18, 01-F19, 02-F9, 03-F7, 03-F8, 03-F19, 03-F20, 04-F9, 04-F10, 04-F14.
- **Evidence strength:** 4 of 4.
- **Cost (known):** `plumbing.rs` was 1,046 lines plus 1,130 test lines before the squash. Column-order drift in migration 47 cost one review round. A draft migration ran on a probe database. Cards in every Swipe cost 641 KB for a 95-Message Game (fixed: ids now).
- **Port effect:** **Goes away** (1): the global mutex (Go has a write handle and a read pool). **Carries over** (4): the migration ladder and dual schema, seeds rewritten in user rows, the per-Swipe full state copy, and the read-modify-write races. **Gets worse** (1): no serde derive or checked column mapping, so every `Scan` and `json.Unmarshal` is a run-time risk.
- **Go slice today (known):** Same table and column names as Rust for its subset, JSON shapes kept "so a Rust database can be read later" (guess, not tested). Migrations are an ordered list for each package, with `user_version`. WAL, one write handle, a read pool. `storecontract` runs one behaviour suite on the memory store and on SQLite. A transaction helper with a commit hook.
- **Ideal design:** Immutable versioned migrations that run from an empty database. A fresh-versus-upgraded schema comparator. Separate storage structs with upcasters, and domain types with no legacy names. Shipped presets as read-only resources keyed by version, and user edits as copies. One write service for each aggregate with a transaction.
- **Disposition:** **Redesign during the port** for seeds (read-only resources), migrations, storage structs and the write path. **Owner decision needed:** does the Go version read existing Rust databases (question 3)? The per-Swipe state shape was decided on 2026-10-14. I would keep it for now.
- Ideal fix: separate storage models and read-only shipped presets. Upgrades never touch user rows.

### T14. One decision in many places, and implicit inputs
- **What it is:** The same decision is made in two or more layers: the Connection read twice for each call, the Mode rule in Rust and JS and a Python eval copy, the last-Message rules in three layers, answer and refusal mapping through three error types, and a Role as a free string. Other inputs are implicit: the wall clock in domain code, `HashMap` order that picked the Trigger, one-impl hook traits with a string `agent_type`, a union `AgentSettings`. Many invariants (53 are listed) are enforced by convention. Every feature touches 10 layers.
- **Entries:** 01-F27, 01-F28, 01-F29, 02-F4, 02-F14, 02-F15, 02-F16, 02-F19, 02-F20, 03-F22, 03-F23, 03-F29, 03-F34, 04-F6.
- **Evidence strength:** 4 of 4. The uncomplect audit alone found 29 cases and the nuance audit 44 sites.
- **Cost (known):** About 20 findings in the "wrong result or silent failure" groups. Four bugs from the clock or the map order (05, 14, a preset id collision, domain clock reads still open as issue 52). 19 invariant tickets are open.
- **Port effect:** **Carries over** (6): config re-read for each Step (the owner chose "load late"), three-layer error mapping, clock and map order (Go also randomizes map order), the one-impl hook traits, dead test-only fields, and feature breadth. **Gets worse** (2): the same decision drifts silently without exhaustive switches, and the invariants held only by convention. Most uncomplect tickets are fixed in Rust (20 of 21), and those fixes are design wins to port.
- **Go slice today (known):** `calls` is one place for a model call. `domain/failure` holds the failure kinds and lines in one place. `ports.Clock` is only for timestamps. `ordering` and `ident` packages exist. A `Refusal` helper in `httpkit`. It has not yet met the Mode rule, presets or Agents.
- **Ideal design:** One owner for each decision, exposed as a value (`CallPlan`, `Refusal`, a planned history cut). The clock and the id source are passed as values. One error type at the application boundary with one HTTP mapping table. Invariants as constructors and schema constraints.
- **Disposition:** **Redesign during the port.** This is cheapest at the start of a rewrite. Keep a short design list: one owner of the Connection, one error mapping, no `time.Now()` below `adapters`, sorted keys for anything shown.
- Ideal fix: pure decision functions with one owner each, and constructors that make the illegal state impossible.

### T15. Model calls, prompts, token budgets and workarounds
- **What it is:** The Job and the recorder both resolved the Connection, and retry and empty-answer rules were spread (now one `CallPlan`, one recorder). Prompt assembly is a large hard-coded layered string builder. Raw text goes into prompt layers without escaping `<` and `>`. Token counts are `chars / 4`. Reasoning shares the output budget (7 of 9 memory calls spent all tokens on reasoning). Three Agents use three answer formats with fallback parsers. Model workarounds have no exit test. Prompt text is copied in a Python eval script.
- **Entries:** 01-F15, 01-F40, 02-F10, 02-F17, 02-F18, 03-F11, 03-F12, 03-F14, 04-F11, 04-F12, 04-F15.
- **Evidence strength:** 4 of 4.
- **Cost (known):** Issue 100 rebuilt the output-room model. Issue 101 (Ollama window) is open. Prompt bytes are pinned by specs, so every prompt change is test-heavy.
- **Port effect:** **Carries over** (6 points). It is application logic. Go does not help. The slice proved the Narrator and Quantifier requests equal Rust's for one fixed Game, byte for byte (`promptproof`).
- **Go slice today (known):** `application/prompt` (pure function with sorted keys), `calls` and `quantifier` packages. It covers the Narration blocks of the first slice only. Gremlins shows the prompt tests are the weakest (efficacy 40 %).
- **Ideal design:** One immutable `CallPlan` for each call. A declarative prompt (typed layers, data-only preset text). Escaping at render. One answer schema for each Agent, and the parser path recorded. Token counts by the real tokenizer. A provider capability table where every workaround has a named eval and a removal test.
- **Disposition:** **Redesign during the port** inside the prompt builder, with the prompt bytes fixed (the byte check is the proof of the port). **Defer** the changes that the player would see: one JSON answer format (issue 102), escaping (issue 93 and G3), new token budgets (issue 101). Each is its own decision, as the coordinator's proposal says.
- Ideal fix: one `CallPlan`, one declarative prompt and one answer schema for each Agent, with a measured table of workarounds.

### T16. Story-state accuracy and prompt quality are not measured
- **What it is:** The Quantifier reads Room and Characters present from prose. In an audit of 243 Messages, 1 Trigger fired and no added Room was offered back. A stale Room kept a 7 KB Character card in the prompt after the story had left the map. Perspective scrambled across Messages. Prompt changes were judged by reading or by narrow trials, and no score exists for state accuracy.
- **Entries:** 02-F8, 02-F23, 04-F13, 04-F21.
- **Evidence strength:** 2 of 4 (`02` and `04`).
- **Cost (known):** 14 to 20 wrong State lines in one story. Half of all calls are Quantifier calls. The eval harness itself is 4,008 lines.
- **Port effect:** **Carries over** (2 points). This is domain and prompt design.
- **Go slice today (known):** It keeps the Quantifier step and the degraded-Role rule, nothing more. The evals are Python and language-neutral.
- **Ideal design:** Explicit tracked state with "off the map" as a valid state. One name-to-id parser. Named automated counts for each fault in every trial, with judge error bars.
- **Disposition:** **Defer until after the port.** Port the eval loop unchanged. A change here is visible to the player. Honest note: it is the part of the product that the owner's key difference (the engine keeps the state) depends on (VISION.md).
- Ideal fix: measure joint state accuracy first, then change the mechanism.

### T17. Features that the old design holds back
- **What it is:** Streaming Narration (first word 0.96 to 1.89 s against 2.46 to 3.28 s for the full text; 21 to 52 s on turns that cut the history while the story memory writer runs first). One active-Game pointer for each process, so two tabs cannot play two Games. The story log shows only the newest 50 Messages, so older story is unreachable. An HTTP client built for each call (0.21 s median).
- **Entries:** 01-F38, 02-F12, 02-F13, 03-F17, 03-F18, 03-F33, 04-F18.
- **Evidence strength:** 4 of 4. The first one (streaming) is in all four.
- **Cost (known):** Every turn pays the full wait. The 50 limit is "a historical ticket-avoidance choice" in the owner's words (2026-12-14).
- **Port effect:** **Carries over** (4): streaming, the active-Game pointer, the 50 cap, the memory writer before the narrator. **Goes away** (1): the client built for each call (Go shares one `http.Client`). Go makes SSE, per-request Game scope and pagination cheap.
- **Go slice today (known):** No streaming, as the unchanged JS cannot show partial text. It keeps the `X-Chronicler-Game` header and the stale-Game guard, so it still has an active Game. It keeps the 50-entry window (tested by story_log 10). Its busy lock is already for each Game (known), so the application layer does not need the pointer.
- **Ideal design:** Every request carries the Game id, and no process-global pointer exists. Streamed draft text in memory, never stored. Cursor-based story loading.
- **Disposition:** **Owner decision needed.** The decision is what to leave room for in the port. Cheap now, costly later: the Game id in each route and a draft slot in the busy state. Question in section 6 (numbers 1 and 5).
- Ideal fix: the Game id in the URL, a draft in the busy state with its own revision, and a story endpoint with a cursor.

### T18. Product and UI frictions, first run, packaging and Harper
- **What it is:** Dashboard defects (Retry hidden except on the last Swipe, a popover that closes on scroll). No design direction for the dashboard (`dashboard-design` has 0 decisions), and a layout that breaks on phone and tablet. The first-run path hid the missing API key (fixed in Rust). A cross-site POST could send the env key (fixed). Data and database paths sit next to the binary, and seed edits never reach the database. The order of Worlds and Personas was undefined (fixed). Failure UX and Game management were reworked (fixed). Harper, the text check, has no Go binding.
- **Entries:** 01-F37, 01-F39, 02-F26, 02-F27, 02-F28, 02-F31, 03-F30, 04-F17, 04-F19, 04-F20, 04-F36, 04-F38, 04-F39.
- **Evidence strength:** 4 of 4, but each point has one or two sources.
- **Cost (known):** UI churn was 70 or more tickets in two review maps. The Game menu was built and removed 11 days later. The cross-site hole stayed open on main for 32 days.
- **Port effect:** **Carries over** (5): the UI defects, the design and mobile gap, first-run and security (to be done again in Go), packaging, and list order (Go map iteration is random too). **Gets worse** (1): Harper.
- **Go slice today (known):** Same dashboard and JS. `RefuseCrossSite` exists in `httpkit`. It has no text check (`/action/check` passes the Action through for every mode). It has no Settings tab.
- **Ideal design:** Choose the design system first. First run names the missing key before any send. Explicit data and database paths. Every user-visible order is defined once. The text check sits behind a narrow port.
- **Disposition:** Mixed. UI defects and design: **defer until after the port** (the slice keeps the dashboard unchanged by decision). First run, security and ordering: **redesign during the port**, because they are cheap in new code. Harper: **owner decision needed**, because the owner has dyslexia and uses the pre-send popup (04-F36).
- Ideal fix: the same (decide the design first; keep the text check behind one port).

---

## 3. Keep

These are things the sources show the owner values. The port must keep them.

- **Specs as the contract.** The owner defended product specs and integration tests: "A written product spec describes a behaviour and the tests enforce that before" (04, 2026-12-12). The 2026-12-13 decision kept the 1:1 contract (01-F4, 03-F4). The Go slice reads `docs/specs/` and ports the tag check. The ratchet itself is open (T5).
- **The byte-for-byte prompt check.** The slice's `promptproof` shows how to know that the port is correct (design §12).
- **The engine keeps the Game state, the model only narrates.** `VISION.md` names it as a chosen difference. The owner defended it through the Go slice (04 "What to keep").
- **Known, inferred, guessed labels, and the "Ideal fix" line.** These are owner rules in `AGENTS.md`. All four sources and the fit report use them.
- **Autoplay and saved trial packs.** The owner used Autoplay to expose prompt and state bugs, and the eval loop depends on it (04 "What to keep", 02-F23).
- **Story memory and Rewrite.** Built and kept (04 "What to keep").
- **A local single executable with the same words as SillyTavern and Marinara Engine.** `VISION.md` and 04.
- **The text check before sending.** The owner has dyslexia, and browser underlines are not enough (04-F36).
- **One revision counter and "write, then bump; read the stamp first".** The owner replaced eight counters by one revision (04-F8), and the slice keeps the ordering rule (design §7).
- **The design wins made in Rust in Dec 2026, which the port should copy and not redo:** one `CallPlan` for each call, one empty-answer rule, one model-workaround seam, Character ids and not cards in Swipe state, a fixed Trigger order, per-call output room (02-F10, 04-F6, 04-F10).
- **The rule of no backward compatibility unless the owner asks** (`CODING_STANDARDS.md`, 01-F19). It is also why the Rust migration history could be squashed.
- **Mutation testing as a request-only check, never a gate** (owner decision; 01-F7, 04-F27).
- **No red-before-fix rule.** The owner rejected "each changed test fails once" because tests often call code that the fix creates (01 "Ideas held back").
- **The Game rules without a model call** and the `Avoid` words of `CONTEXT.md`. The owner decided not to lint the `Avoid` words (01 "Ideas held back").

## 4. Ideas held back

Each idea was proposed or measured and not built. "Go easier?" is my view (inferred unless marked).

| Idea | Evidence | Go easier? |
|---|---|---|
| Streaming Narration (draft in memory, SSE) | 01-F38, 02-F13, 03-F17, 04 ideas; issue 30; measured 1.6 to 2.6 times shorter wait | **Yes** for the server (SSE, context, shared client). The unchanged JS cannot show a draft, so it needs the protocol decision (T11) |
| Two Games in two tabs | 02-F12, 03-F33; issue 01 | **Yes**, if the Game id goes in each route |
| Run only the tests a change can reach | 01, 02, 03 ideas; issue 37; "up to 100 times" | **Yes.** `go test` caches by package and `go list -deps` gives reachability. The slice's targeted run is 1.42 s |
| Property and state-machine tests, Kani proofs, the ambition-audit properties | 01, 02, 03 ideas; issues 40, 86 | **Yes** for properties (`rapid`, `synctest`, `porcupine`). **No** for Kani (no Go equivalent) |
| Tear (model-based tests, virtual clock) | 01, 02, 03, 04 ideas | **No.** Tear has no Go support (ticket 07). Candidates are `synctest`, `rapid`, `porcupine` |
| AgNesse (Markdown acceptance suites) | 01, 02, 03, 04 ideas | **No.** It still needs Java 21 and a Slim server. The executable-guide idea is still open |
| A clock port in the domain | 02-F15, 03-F23, 01-F28; issue 52 | **Yes.** `ports.Clock` exists and `synctest` fakes timers |
| Deterministic Game runs, replay of recorded model answers | 01 ideas (comparison-research 12 and 15) | **Yes.** The scripted Mock model and the recorded requests of `promptproof` are a start |
| Event-driven browser waits and a fake clock | 01, 03, 04 ideas | **Yes** (inferred: the Playwright TypeScript runner has a clock API) |
| One HTML system, or compile-time templates (`templ`) | 01, 03, 04 ideas | **Partly.** One system is now true in the slice. `templ` is not evaluated |
| Collapse the one-impl Agent hook traits | 01 ideas, 02-F16, 03 ideas | Go interfaces are cheap and structural. See contradiction 6 (the owner kept the traits) |
| Executable docs and a user guide checked by the scenario suite | 01, 02, 04 ideas | **No** |
| One JSON answer format for every Agent, with the parser path recorded | 02-F11, 03-F14; issue 102 | **Slightly.** Strict decoding is easy. The trial is not run |
| Move the story memory writer off the Send path | 02-F13 (5 to 13 times on cut turns) | No difference |
| Shared HTTP client | 02-F13 (0.21 s for each call) | **Yes**, default in Go |
| Replace or measure the Quantifier (single-call tags, Jev) | 02 ideas, 03 ideas (jev-quantifier on hold) | No difference |
| Scroll back in the story log, or compaction | 03-F18, 04-F18; story-log map | **Yes**, pagination is cheap |
| Delete large parts of the test and guardrail tiers | 02 ideas, 04 ideas | **Yes**: the slice started fresh, with 1,453 guardrail lines |
| Rust levers (newer toolchain, crate split, Cranelift) | 01, 02, 04 ideas | Moot |
| Native Windows support | 02 ideas, 01-F23, 03-F32; issue 34 | **Yes**, one cross-compiled binary and no dev-dependency split |
| Drop `harper-core`, or use browser spell check | 02-F28, 04-F36 | **No.** Rejected by the owner. No Go binding |
| Spec-quote to TLA+ drift check; TLC coverage report | 01 ideas | Moot if TLA+ goes (T10) |
| Memory view tab; Autoplay run history table; action input history; Retry from any opening Swipe; validate Allowed Modes; endings and relationship meters | 03 ideas; issues 61, 03, 87, 82, 84; game-rules map | No difference (product work) |
| Story-memory type a person chooses, PNG card import, Ollama window options | 03 ideas; issues 62, 101; 04 ideas | No difference |
| Mutation on the diff inside the agent loop (new, from the Go run) | `gremlins/results.md` (`--diff`, `--mutant`) | **Yes**, newly cheap (0.36 s a mutant) |
| Re-run a retro to confirm a fix, statechart TypeScript checks, lint of `Avoid` words, red-before-fix | 01 ideas | Rejected or low value. Not Go related |

## 5. Contradictions and out-of-date entries

Each item says how I checked it. "Known" means I read the tree or the record today.

1. **Harper (known).** 01-F39 and 02-F28 treat Harper as a heavy dependency in a feature that is off by default (known: `TextCheckMode` defaults to `Disabled`). 02-F28's ideal says to rely on browser spell check. 04-F36 records that the owner rejected this because of dyslexia and kept Harper in Rust. The owner's record wins. Read 02-F28's ideal as out of date.
2. **Askama files (known).** 01-F13 and 01-F24 say 33 templates in **24** files. `grep` today gives 33 templates in **16** files, as 03-F24 and 04-F35 say.
3. **Migration steps (known).** 01-F18 says 18 steps. The tree has 16 (versions 39 to 54), as 03-F7 says. 04-F9 says "30 migrations", which is the state before the squash of 2026-12-13.
4. **Signal handling (known).** 02-F11 says no signal handler exists in `src/bootstrap`. There is a `ctrl_c` handler in `src/adapters/driving/http/bootstrap/server.rs:50`. It stops the server gracefully. Whether it cancels Jobs and an Autoplay run I did not check (the original finding was that Autoplay kept calling for 25 s after Ctrl-C). The Go slice cancels Jobs on shutdown (commits `50a0199`, `6980ed6`; `main.go` uses `signal.NotifyContext`).
5. **Test-to-product ratio (known, recounted).** 01 and 02 compare `tests/` (78,534) with all of `src/` (58,884, which holds 20,653 lines of inline `*_tests.rs`). 03 compares `tests/` with the 38,231 non-test lines. Both mix the two. All test code is 99,187 lines against 38,231 production lines: 2.6 times. The "2.8 times" of 2026-12-13 was close, and the cuts since then did not change the ratio much.
6. **One-impl Agent traits.** 02-F16 and 01 ideas say to collapse them. 04 ideas says the owner kept them as the extension point for future Agents. This is a design disagreement, not a fact. It needs one line from the owner (small).
7. **Guardrail size (known).** 01-F20 says 9,308 lines, 02-F5 and 04-F25 say 8,999, and 03-F10 says 5,424 lines in 18 non-test files. Today `tests/infrastructure/guardrails` has 8,999 lines in 32 files. The 5,424 counts the non-test files only.
8. **Script size (known).** 01-F3 says 13,452, 03-F25 says 12,616 and 02-F2/F24 say 37,050. Today top-level `scripts/*.py` is 12,616 lines, `scripts/` tests 18,439, and 37,050 is every `.py` file under `scripts/`. The numbers have different scopes.
9. **Spec scenario count (known).** 813 declared scenarios today (grep). The older figures 720 and 658 in other records are out of date.
10. **Mutation cost in Go.** 01-F7 and 04-F27 say mutation "carries over in cost". The gremlins run says it mostly does not (4 min 26 s for 744 mutants, against 22 h for 2,455). Caveats are in T6. The prediction was wrong for cost, and right that the real gaps need work.
11. **Gate file count.** 01-F10 says the gate is 1,487 lines in 8 files, 02-F29 says 10 files, and 03-F1 says 1,932 lines with tests. The folder has 9 entries today (1 is a subfolder). Different scope, not a conflict.
12. **Slice bugs in 01-F10, 02-F11, 03-F1 are now fixed.** The global lock across I/O, the panic that left the lock, and the missed revision bump are fixed in commits `50a0199` and `a10bc34`, with ordering tests. Read these entries as history. The "gets worse" verdict still stands, because it was caught by a strong review and not by the compiler.
13. **Guardrail disposition.** 01-F20, 02-F5 and 03-F10 say to replace the custom rules with standard tools. 04 ideas says the owner valued `free_fn` and `inherent_impl` and kept them. The Go slice has neither. This needs the owner's view once (T8).
14. **Spec ratchet.** 02-F3 and 04-F3 count the 1:1 rule as friction. 03-F3 and 04 "What to keep" show that the owner defends specs and kept the rule on 2026-12-13. Both are true: the specs are valued, and the exactly-one count is the open part.
15. **Status of `testing` default feature.** 02-F21 lists it as open. 03-F26 records that the owner decided to keep it (rust-rebuild ticket 22). The Go slice copied the idea with its Mock provider.

## 6. Questions for the owner

At most 8. Each is a decision only the owner can make.

1. **Screen protocol (T11, T17).** Do we keep the poll, stamp and morph protocol and the unchanged JS during the port, and do server-pushed events and streaming as the first project after it?
   - *My answer:* Yes. Keep the protocol in the port, because the specs and 216 browser scenarios are the proof that the port is correct. Plan SSE, streaming and a draft in the busy state together afterwards. In Go, keep one place that bumps the revision, so SSE is one more handler (inferred).
2. **The spec ratchet (T5).** Keep "exactly one tagged test for each scenario", or change to "every scenario is covered at least once, or skipped with a reason"?
   - *My answer:* Change to "covered or skipped with a reason" and keep the tags. Keep the specs. Drop the hand numbering later by generating ids (not now).
3. **Storage (T13).** Does the Go version have to read existing Rust databases? May it redesign seeds, migrations and the storage structs freely?
   - *My answer:* No to reading Rust databases (it matches the no-backward-compatibility rule; a one-time export can be built if you ever want it). Yes to free redesign of seeds as read-only resources, immutable migrations from an empty database, and storage structs. Keep the per-Swipe state shape for now.
4. **One active Game or per-tab Games (T17).** Is "two Games in two tabs" a goal for the first year?
   - *My answer:* Yes, if it is cheap. Put the Game id in each route of the Go application layer now. Keep the `X-Chronicler-Game` header for the unchanged JS, until question 1 is done.
5. **Harper (T18).** What replaces Harper, and does the port wait for it?
   - *My answer:* It must not block the port decision, but it blocks you from using Go every day, so decide the path soon. Keep `/action/check` behind one port. Try a small sidecar that keeps `harper-core` in a Rust process, or `harper.js` WASM (guess: the sidecar is the quicker one). Do not drop the feature.
6. **The gate model (T10).** Keep the TLA+ model with its function hashes (needs a JDK; each covered change needs a pass), or replace it with tests (`synctest` ordering tests, a `rapid` state-machine test of the Registry, perhaps `porcupine`)?
   - *My answer:* Replace. Stop the hand-kept hashes. Keep the scenario tests for the races (actions 26, dashboard 24). Keep the TLA+ files as an archive. This is a guess about quality. The model found real bugs before (02-F11 counterexample), so add the `rapid` test before you delete anything.
7. **Clean-room design (ticket 07, item 4).** Run a clean-room design, as in `turn-state-model` tickets 15 to 25, and over what scope?
   - *My answer:* Yes, but only for three areas where friction gathers: the Job, busy state and failure channels (T10); the storage shape (T13); and the screen protocol, if question 1 says push events (T11). Not for the whole application, because the byte-for-byte prompt check and the specs already bind the rest.
8. **Where records and skills live (T2, T3).** Do the work records, skills and audits stay in the product repo of the Go version?
   - *My answer:* No. Start the Go repo with a short `AGENTS.md`, `VISION.md`, `CONTEXT.md`, `docs/specs/` and `docs/design.md`. Keep `work/` of the Rust repo as the archive. Add a rule or a skill only after a measured miss.

## 7. Notes on method

- **Merged points:** I merged entries that describe one point (for example 01-F17, 03-F9 and 04-F4 on browser tests). The 88 points are my count of those. A different reader could get 80 to 95. The shares are stable (about 14 % go away, 72 % carry over, 15 % worse).
- **Rule for port effect:** I used "what happens if the Rust design is ported as it is". So the stub server and `build.py` are "carry over", although the slice already left them out.
- **What I checked in the tree today:** the counts of scenarios, templates, migration steps, guardrail, script and test lines, the `ctrl_c` handler, the Harper default, and the Go slice's guardrail size and packages. I did not run any build, and I did not read `.env`.
- **Not checked:** whether the Rust Ctrl-C path cancels Autoplay (contradiction 4), and whether `goldmark` and `pulldown-cmark` differ on the story-log golden cases (the slice has not compared them).
