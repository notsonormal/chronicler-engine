# Map: Port Chronicler to Go

Labels: wayfinder:map
Status: closed

## Destination

A decision, backed by measurements on `minipc`, on whether to port Chronicler from Rust to Go. If the answer is to port, the map also ends with a port plan for a new public repo that leaves the implementer nothing to decide. (Owner, 2026-12-18.)

## Notes

- **Origin (owner, 2026-12-18).** Builds are slow, use a lot of memory, and clash when several agents build at once on one machine. The owner has fought build time for weeks and thinks the cause is in Rust itself. This repo also holds many work records, skills and other clutter. So the owner planned to make it private and start a new public repo. A new language can start in that new repo.
- **The October decision.** [Decide: keep Rust and build the new design in place](../../_closed/platform-choice/issues/03-decide-keep-rust-build-in-place.md) kept Rust. [Prototype: decide the crate split and the dev-build loop](../../_closed/platform-choice/issues/07-prototype-crate-split-and-dev-build-loop.md) measured the loop and rejected a crate split and Cranelift. This map reopens the language question with new facts: the code grew, and the loop got slower.
- **Research.** [Language choice for local agents, 2026-12](../../wiki/reports/language-choice-for-local-agents-2026-12.md): who migrated between Rust, Go and TypeScript and why, agent benchmarks, build-cost facts, how cloud agents isolate builds, and a replacement for each Rust-only part.
- **The pass numbers (owner, 2026-12-18).** On `minipc`, 3 agents edit and test at the same time, with no build slot:
  - one targeted test after an edit: median 5 s or less, p90 15 s or less;
  - all tests except browser tests, after an edit: median 30 s or less;
  - peak memory of the 3 agents together: 6 GiB or less.

  Browser tests are not part of the pass numbers, because Chromium takes most of their time in any language.
- **The shape of the measurement (owner, 2026-12-18).** A small slice cannot show the build cost of the full app, because build time and memory grow with code size. The owner raised this. So the port itself is the measurement:
  1. A quick outside check: existing Go and TypeScript projects of Chronicler's size, built and tested on `minipc`. It only checks that nothing is badly wrong.
  2. The first Go slice in the new repo. It shows whether the stack fits Chronicler's code and gives the first measurement.
  3. The decision.
  4. The port plan. Each later slice is measured against the pass numbers at about 25 %, 50 % and 75 % of the code. If a check fails, the port stops and the owner decides again.
- **No Rust control (owner, 2026-12-18).** The measurements do not include Rust on a newer toolchain. The memory pass number very likely rules out today's Rust anyway: one build after an edit peaked at about 2 GB in October, so 3 agents need about 6 GB before pi and Chromium (inferred). A toolchain upgrade does not change the memory per build.
- **TypeScript (owner, 2026-12-18).** TypeScript is only in the quick check. The port is Go unless the quick check shows a problem with Go. The TypeScript candidates found use Node, not Bun ([comparable codebases](assets/comparable-codebases.md)).
- **The first slice (owner, 2026-12-18).** One Narration from end to end: start a Game in an existing World, send an Action, and show the Narration in the story log. It covers storage (WAL mode), prompt assembly, a model call against a fake model, an HTML fragment with HTMX, the busy state of the Job, and one guardrail check. There is no streaming: Chronicler does not stream today, and the unchanged dashboard JS cannot show partial text. An easy tab was rejected, because a slice exists to find the problems early.
- **The Rust repo during the port (owner, 2026-12-18; changed 2026-12-19).** The owner keeps working on the new-worlds map in Rust. All other open work pauses until the port plan sorts it ([ticket 04](issues/04-grilling-decide-whether-to-port-to-go.md), decision 2).
- **Overnight runs (owner, 2026-12-18).** The owner wants the work to run while he is away, so that each usage window is used, and wants the coordinator to check the app itself, not wait for him to spot-check it. So tickets 01 and 03 run unattended. Their evidence is screenshots, logs and result files. The owner's time goes to the decisions. Stop rules:
  - If ticket 01 shows Go at 3 copies missing a pass number by more than 2 times, ticket 03 does not start. The coordinator reports and waits. (Overruled on 2026-12-19: see Decisions so far, ticket 01.)
  - If a stage of ticket 03 fails its own check twice, the run stops at that stage and records why.
  - A slice that misses the pass numbers is a result, not a reason to stop: the stages still finish.
- **Facts about this repo (known, at `c8522946`).**
  - `src/` holds 58k lines: about 38k production and 20k unit-test lines. `tests/` holds 78k lines, 20k of them browser tests on `playwright-rs`.
  - There are 33 Askama templates, written inline in 16 `.rs` files, about 3k lines in all.
  - SQLite uses WAL mode only: no FTS5 and no JSON functions (`src/adapters/driven/storage/db.rs`).
  - The dashboard has 15 JS files with about 3.2k lines, and its CSS lives in `assets/`. Rust 1.88 is pinned in `rust-toolchain.toml`.
- **The Rust loop today (known, `logs/build_history.txt` on `minipc`, 2026-11-22 to 2026-12-18).** These are wall times of passed runs, slot waits included. `test-pattern`: median 28.6 s, p90 168 s. `clippy`: median 39 s, p90 238 s. Full gate: median 372 s.
- **The machine (known, 2026-12-18).** Go is not installed on `minipc`, and Node 24 is. The container has no `sudo`, so tools install under the home folder. `ENVIRONMENT.md` describes the host limits and the build and browser slots.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at a recorded commit, or a URL with the date it was read.
- **Ideal final result (owner, 2026-12-19).** Build the best Go version, as if time were unlimited: aim for a 100× better result, not a quick port. Agent time is not a cost to the owner. The Ideal Final Result of TRIZ is the test for each design choice.
- **Skills.** `/grilling` and `/domain-modeling` for decisions, `/prototype` for the slice, `/research` for outside facts.

## Decisions so far

<!-- one line per resolved ticket -->

- **The quick outside check** ([01](issues/01-task-install-go-and-run-the-quick-outside-check.md)): PocketBase in Go fails both time numbers at 3 copies (targeted median 21.6 s, all tests median 106 s) and passes memory (1.5 GiB anon growth); Karakeep in TypeScript fails both at 1 copy ([results](assets/quick-check-results.md)). This misses by more than 2 times, so the stop rule said to wait. The owner said on 2026-12-19 to start ticket 03 without him. The coordinator's reason that the miss does not rule Go out (inferred): on a quiet host, one edit in PocketBase's `core` package (22k production and 25k test lines in one package) costs 11 s to compile and 18 s to run its tests. Go's cost per edit follows the size of the edited package and the speed of its tests, so the Go slice is designed for small packages and fast tests, and ticket 03 measures whether that holds.
- **The new repo and the first slice** ([02](issues/02-grilling-decide-the-new-repo-and-the-first-slice.md)): a private repo, `notsonormal/chronicler-engine-go`, with the specs, the glossary, the vision, the data and the dashboard assets copied across. The slice is one Death Flag turn in Novel mode: Narration, then Quantifier, with today's Game tab unchanged. It must pass 81 server scenarios and 10 browser scenarios.
- **The first Go slice** ([03](issues/03-prototype-build-the-first-go-slice-and-measure-it.md)): one Death Flag turn in Go, 8.1k production lines, passes all four pass numbers at 3 copies on `minipc`: a targeted test after an edit 1.4 s median (p90 3.6 s), all tests except browser 17.2 s median (p90 29.0 s, slowest 32.4 s), 0.42 GiB memory ([results](assets/first-slice-results.md), [fit report](assets/first-slice-fit-report.md)). The prompts equal Rust's byte for byte. The risk (inferred): the all-tests time grows with the number of test binaries, and the full port is about twice the slice.
- **The friction points of today's design** ([05](issues/05-research-the-friction-points-of-todays-design.md)): 88 points in 18 themes ([summary](assets/friction/summary.md)). 12 go away with Go, 63 carry over unless redesigned (about 20 of them agent process), and 13 get worse in Go.
- **Go linters and mutation testing** ([06](issues/06-task-measure-go-linters-and-mutation-testing-on-the-slice.md)): golangci-lint on the edited package takes 1–3 s and stays; nilaway is dropped (23 false positives out of 23); gremlins runs the whole slice in 4.5 min ([results](assets/go-tooling-results.md)).
- **The Go-native design and test strategy** ([07](issues/07-grilling-decide-the-go-native-design-and-test-strategy.md)): the inside is redesigned freely and what the player sees stays fixed during the port; streaming and two Games in two tabs come first after it. A clean-room design runs for the Job and busy state and for storage. Rust save databases are not read. Tests take Tear's ideas through `rapid`, `synctest` and Playwright's clock, and each scenario is covered at least once. TLA+ models are written in spec words and tied to the code by trace validation. `golangci-lint` stays, `nilaway` and the `syn` rules go, and the Go repo starts with a short `AGENTS.md`. The text check gets a spike before the port decision ([08](issues/08-prototype-run-harper-from-go.md)).
- **The text check in Go** ([08](issues/08-prototype-run-harper-from-go.md)): the recommendation is to run `harper-ls` 3.4.0 as a helper process of the Go server. No change to the dashboard or `/action/check`, warm check 6 ms, 175 MB of memory, and it finds the same issue as Rust on 28 of 30 inputs, mostly with better suggestions. `harper.js` in the browser suggests "cable" for "casle" where the specs expect "castle". The owner accepts or rejects this in ticket 04.
- **The decision** ([04](issues/04-grilling-decide-whether-to-port-to-go.md)): **Chronicler moves to Go.** The owner switches once, when the Go version does everything he uses. Until then he plays on Rust and keeps working on the new-worlds map there; all other open work pauses. During the port, this repo owns `data/`, the specs and the dashboard assets, and the Go repo copies them with a check. The stop rule stays, with the numbers of the fit report. The text check runs `harper-ls` as a helper. Next is the port plan ([09](issues/09-task-write-the-port-plan.md)).
- **The port plan** ([09](issues/09-task-write-the-port-plan.md), [plan](../../wayfinder-maps/go-port/assets/port-plan.md)): approved by the owner on 2026-12-19. Every spec scenario works in Go before the switch, plus the trial tools through a `chronicler export` command. The clean-room designs come first, then the rework of the first slice, then the parts the owner plays most. The blind designers are GLM, DeepSeek and Opus.

## Not yet specified

- **Docs in the new repo:** docs that explain how the code works are written there for the Go code, not moved from here (owner, 2026-12-18).
- **Which Worlds may go public:** The PK Girl adapts a free 2002 ADRIFT game by Robert Goodwin (`work/wayfinder-maps/new-worlds/issues/06-research-a-source-dossier-of-the-pk-girl.md`). The repo does not record where Redmist Estate and Death Flag came from. The new repo stays private until the decision, so this waits until then.
- **Where the work records and the workflow skills live (owner, 2026-12-19).** `work/` and a large part of the workflow skills never move into the Go repo. That repo will be public, and these files are noisy and personal. They may go to a separate private repo, stay in this repo as the archive, or be shared between repos. The owner has not chosen. Open tickets are not migrated as part of the port: the port plan sorts them, and a Go feature ticket is rewritten for Go when its work starts.
- **This repo after the port:** making it private, and when.

## Out of scope

- **Further work to make Rust build faster**, such as a toolchain upgrade, a crate split or Cranelift. The owner dropped the Rust control on 2026-12-18. The October map already rejected the crate split and Cranelift.
- **The port slices after the plan.** The plan is the destination. Its slices are a build effort of their own.
