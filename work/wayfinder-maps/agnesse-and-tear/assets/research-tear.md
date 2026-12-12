# Research: what Tear is, and how this repo could use it

Ticket: [02-research-tear](../issues/02-research-tear.md).
Chronicler commit read: `8d8edccdb4befe00b42f1cd4cc50c3f33f3b7f72` (HEAD, 2026-12-11).
Tear commit read: `0ec1fd441f5b0ab795ccaf195c20804da3d31a1a` (2026-12-10, `dev`), clone at `/tmp/research/tear/` (shallow, depth 50).

Every claim below carries one of **known**, **inferred** or **guessed**. A known claim cites a path at the commit above, or a URL with the date it was read. A cost is guessed unless something measured it.

---

## 1. What it is

### Purpose

**Known.** Tear is a toolkit for finding concurrency, state and protocol bugs in real software. It runs generated sequences of actions against the *real* app (no mocks except outside services, which it stands in for at the network boundary), shrinks a failure to a minimal case, and prints a `tpbt1_…` replay token that reproduces it on any machine. Source: `README.md@0ec1fd4`, "What you get".

**Known.** It is organised as three layers, and the layers are meant to stay apart. `PRINCIPLES.md@0ec1fd4` §1:

1. **Layer 1, tests that drive real apps** (`crates/tear-mbt-core`, Rust): a test object composes *hosts*, each host opens, drives and observes one real app; the test lists choices for the next step, sends the chosen action, receives replies, and checks assertions and invariants at quiet. State is optional and never replaces the app. External services are *fake services* answered by the test.
2. **Layer 2, property-based testing** (`@anomaly/tear/pbt`, `tear-pbt`, `TearPBT`): pure properties over one input, run inside the project's own test runner, with shrinking. "Sequences of actions against a stateful system are Layer 1, not here."
3. **Layer 3, unit tests**: the project's own framework; Tear adds nothing.

### The parts

| Part | Path | What it is |
|---|---|---|
| Model-test engine | `crates/tear-mbt-core/` | Test, choice tape, `tpbt1_` tokens, step-framed shrinking, schedule strategies, assertion diffs. No I/O; builds for wasm. **Known**, `AGENTS.md@0ec1fd4` code map. |
| Runner | `crates/tear-run/` | Warm host processes, host dial-in over a socket, native stand-in services, systems, batches, replay, shrinking, live tree stepper. **Known**, same. |
| Host protocol | `crates/tear-protocol/` | Protocol version 4 frames, codecs, `StepScheduler`, driver protocol. **Known**, same. |
| Rust host helper | `crates/tear-host/` | `Host` and `Test` traits, `World`, `Hosts`, `serve_tests`, `Choice`, `Failure`, `expect_eq!`, the `g` generator builder, `parallel_round`. **Known**, `crates/tear-host/src/lib.rs@0ec1fd4`. |
| Property testing (Rust) | `crates/tear-pbt/`, `-core`, `-macros`, `-ffi` | `#[tear_pbt::test]` and `#[derive(Arbitrary)]` under `cargo test`; saved failures in `.tear-failures/`; `PBT_*` variables. **Known**, `crates/tear-pbt/README.md@0ec1fd4`. |
| Property testing (TS, Swift) | `pbt/typescript/`, `pbt/swift/`, `pbt/spec/` | Bindings over the same Rust core (wasm and static library), held to one spec with conformance fixtures. **Known**, `PRINCIPLES.md@0ec1fd4` §13. |
| Determinism (Rings 0–3) | `crates/tear-det/` | Ring 0 OS sandbox, Ring 1 `LD_PRELOAD` shim (clocks, entropy, sockets, timers, `epoll`), Ring 2 stock engine flags, Ring 3 in-host patching. **Known**, `DETERMINISM.md@0ec1fd4` §1. |
| CLI | `crates/tear-cli/` | `tear test`, `export`, `pin`, `view`, `det`, `pbt`, `doctor`, `init`. **Known**, `AGENTS.md@0ec1fd4`. |
| Hosts for other platforms | `hosts/typescript/`, `hosts/browser/`, `hosts/cloudflare/`, `hosts/swift/` | Process hosts for Node/Bun apps, real Chromium pages and components, Workers/DO/D1/KV in `workerd`, Swift apps. **Known**, `skills/tear/SKILL.md@0ec1fd4` "Hosts". |
| Agent skill | `skills/tear/SKILL.md@0ec1fd4` | Work in passes, pick the layer, plant a bug, read a failure, wire it into the project's commands. Installed with `npx skills add`, or printed by `npx -y @anomaly/tear skill`. **Known.** |

**Known.** The failure identity is the assertion's name (`assert:<name>`), which is what shrinking and triage group on (`PRINCIPLES.md@0ec1fd4` §9, `skills/tear/SKILL.md` "Rules that matter").

### Rust support, in detail

**Known.** A Rust model test is a **host binary**, not a `cargo test` test: implement `Host` (`open`, `act`, `round`, `observe`, `settle`, `scheduler`, `next_timer_ns`, `close`) and `Test` (`info`, `hosts`, `state`, `choices`, `act`, `reply`, `check`), then call `serve_tests`. `tear test path/to/Cargo.toml` builds the crate and runs it; there is "no in-process Rust test path: `tear-mbt-core` is the engine, driven by tear over the wire". Source: `web/book/src/content/docs/reference/rust-api.mdx@0ec1fd4`.

**Known.** A host process is started through Tear's Rings 0–2 environment: `crates/tear-run/src/host_link/process.rs@0ec1fd4:647` builds `tear_det::DetEnv` and launches the host with it. So a Chronicler host binary would run with a virtual clock, seeded entropy and a network policy, and its SQLite file would live in the trial's `data_dir`.

**Known, and decisive for this repo: Tear does not control Tokio task order.** Three separate sources say so:

- `web/book/src/content/docs/project/roadmap.mdx@0ec1fd4:59` lists "An in-process task hook for a runtime that doesn't expose its ready queue (Tokio, say)" under what is **not** planned/available.
- `crates/tear-pbt/README.md@0ec1fd4` §"Concurrency and Tokio": "`tear-pbt` doesn't schedule tasks" (async properties run each case to completion on `tear_pbt::block_on`, "with no control over task interleaving").
- `web/book/src/content/docs/guides/flaky-race.mdx@0ec1fd4:19` and `roadmap.mdx:45`: "Real OS threads inside a native app aren't scheduled by tear", and "the host's runtime decides what happens next unless the host exposes its task order to tear".

**Known.** The one way to give Tear an interleaving in Rust is a **host scheduler**: the app's own executor asks `tear_host::StepScheduler` which runnable task runs at each yield, and `--schedule random|pct` explores the answers. That is implemented by the app, not by Tear: `web/book/src/content/docs/mbt/hosts.mdx@0ec1fd4:286` and `examples/fiber-race/src/lib.rs@0ec1fd4` (a small hand-written fiber runtime, 273 lines).

**Inferred.** A Tokio timer under the shim would advance with the virtual clock, because Ring 1 covers `clock_gettime`, `nanosleep`/`clock_nanosleep`, `timerfd` and `epoll_wait` (`crates/tear-det/c/linux/libtear_det.c@0ec1fd4:499, 2468, 2569`; `crates/tear-det/src/config.rs@0ec1fd4:38` "How Ring 1 handles native OS timers"). I did **not** test this.

**Known.** What an app must change to run under Tear:

- Layer 2 (property tests): nothing but a dev-dependency and a test file. The test file uses `#[tear_pbt::test]` and a pure function.
- Layer 1 (model tests): a new binary target that implements `Host` and `Test` and calls `serve_tests`. The app's own code is untouched; the host is the seam. The app must expose its actions and a snapshot at rest (`observe`), and must be openable fresh per trial (`open`).
- Interleaving control: the app's executor must yield through `StepScheduler`; without that, only the *external* order of actions is explored, never the order of tasks inside the app.

### Maturity

| Fact | Value | Status |
|---|---|---|
| Public repo created | 2026-12-10T17:27Z; 1,199 stars, 28 forks, 9 open issues | **Known**, GitHub API, 2026-12-11 |
| Commits on `dev` | 7 | **Known**, `git log` in the shallow clone (`api.github.com/.../commits?per_page=1` last page = 7), 2026-12-11 |
| Tags | `v0.3.1` only | **Known**, `git tag@0ec1fd4` |
| Licence | MIT (changed from something else on 2026-12-10, commit `8cedf9f`) | **Known**, `LICENSE@0ec1fd4` |
| npm | `@anomaly/tear` 0.3.1, published 2026-12-10; first version 0.0.0-stage on 2026-12-01 | **Known**, registry.npmjs.org, 2026-12-11 |
| Rust crates on crates.io | **None**: `tear-pbt`, `tear-host`, `tear-cli` are Git dependencies | **Known**, `api.crates.io/crates/tear-pbt` → 404, 2026-12-11; `README.md@0ec1fd4` install lines use `git = "https://github.com/anomalyco/tear"` |
| Size by language | Rust 101k lines, TypeScript 124k, C/H 23k, Swift 15k, Markdown 18k | **Known**, `wc -l` over the clone, 2026-12-11 |
| Declared limits | no `inotify`/`fs.watch`; real OS threads unscheduled; calls outside the stand-in URLs unseen; no Python host yet | **Known**, `roadmap.mdx@0ec1fd4:44-59`, `DETERMINISM.md` Gate 3 |
| Test discipline of its own | every example ships a planted bug that `--plant-bug` must surface, and `AGENTS.md` requires "every check must be seen to fail" | **Known**, `PRINCIPLES.md@0ec1fd4` §12, `AGENTS.md@0ec1fd4` |

**Inferred.** The code is large and disciplined, but as a *public artifact* Tear is one day old with a single tag and no crates.io presence. Adopting it today means tracking `dev`.

### Relation to the tools this repo already knows

| Tool | What it is (known from its own listing, crates.io, 2026-12-11) | How Tear differs (inferred from both tools' documented behaviour) |
|---|---|---|
| `proptest` 1.12 | "Hypothesis-like property-based testing and shrinking." | Same layer (pure properties), different engine. Tear's version adds portable `tpbt1_` tokens across three languages, named assertions, labels/`cover`, and a saved-failure database. proptest has richer strategies and is on crates.io. |
| `proptest-state-machine` 0.9 | "State machine based testing support for proptest." | Also sequences of actions with a reference model. Tear's Layer 1 refuses the reference model ("never a shadow model"), drives a whole process over a wire protocol, and adds concurrency rounds; proptest-state-machine stays in-process and is Rust-only. |
| `loom` 0.7.3 | "Permutation testing for concurrent code." | Exhaustive permutation testing of a model of small concurrent code, run on a special runtime. Tear samples seeds, drives the real binary, and never enumerates. |
| `shuttle` 0.9.11 | "A library for testing concurrent Rust code." | Randomised scheduling of code that runs on shuttle's runtime. Tear schedules only executors that cooperate with `StepScheduler`, but can also drive a whole process and a browser. |
| `turmoil` 0.7.2 | "Simulation testing framework for distributed systems." | Simulated network and time inside Tokio. Tear simulates around the process (Rings 0–2) and can drive any language; it cannot order Tokio tasks. |
| `madsim` 0.2.34 | "Deterministic Simulator for distributed systems." | A drop-in simulated runtime (time, network, fs) for Tokio-based services. Tear keeps the real runtime and replaces the world around it; the two stop at the same wall, the app's own thread scheduling. |

**Inferred.** For Chronicler the closest single-tool comparison is `turmoil`/`madsim` for the "whole server on a simulated clock and network" idea, and `proptest-state-machine` for the "sequences of actions with a model" idea. Tear is the only one of them that ships all of it behind one host protocol and one replay token, and the only one whose product is a separate binary rather than a library.

---

## 2. How it could be used here

Four candidate uses, cheapest first.

### A. Property tests with `tear-pbt` beside (or instead of) `proptest`

**Sketch.** Add `tear-pbt` as a dev-dependency and write the same properties the repo already has, with `#[tear_pbt::test]` and `#[derive(Arbitrary)]`. The trial (§4) did exactly this for `HistoryCut` and it works.

**Cost (measured, §4).** One dev-dependency (a Git dependency, not crates.io), one lockfile bump (serde, serde_json, serde_core, serde_derive, proc-macro2, quote, syn), 169 s for the first build in a cold worktree (Tear's crates plus the lib test), 30 s once warm. 200 runs of a `HistoryCut` property take 0.026 s.

**What code changes.** Nothing in `src/`: a property test is a test. The friction is at the build edge: `build.py` runs cargo in `--offline` mode (`scripts/nextest_reuse.py@8d8edccd:46`, `scripts/target_seed.py:104`), so a Git dependency must be fetched once outside the gate, and Tear's crates require `serde ^1.0.229` and `serde_json ^1.0.154`, which the repo's lock does not hold.

**Relation to the TLA+ model.** None. This replaces or duplicates `proptest`, and the TLA+ model checks the design, not single functions.

### B. A Rust-host model test of the gate's `GameWriter` against the real code

**Sketch.** A binary target (say `src/bin/gate_host.rs`, or a `tests/`-adjacent crate) implements `Host` over `GameWriter`:

- `open`: `Storage::new_in_memory()` (`src/adapters/driven/storage/core.rs@8d8edccd:126`), seed a Game and a story, build a `GameWriter::new(storage)` (`src/application/generation/gate.rs:331`), and a scripted LLM.
- `act`: one of the actions verify-gate already names — accept a Job, reserve for Autoplay, stop, reset, create, switch, delete, save the Game settings, edit, switch or delete a swipe.
- `observe`: the busy state (`GameWriter::busy`, `gate.rs:516`) plus the stored story and the active pointer.
- `check`: the same rules `VerifyGate.tla` states: a stop, a reset or a delete ends the work at once, no later write lands, no later end releases the next holder.

**Cost (guessed).** 400–800 lines of host and test, plus a `[[bin]]` target and a `tear test` invocation outside `build.py`. The tear CLI itself must be installed (`cargo install --locked --git … tear-cli`), which is another Rust build I did not measure. Every trial rebuilds the whole Chronicler library into the host binary.

**What code changes.** Nothing in production code — this is the appeal. But the interesting races happen **between threads**: a Job runs on `tokio::task::spawn_blocking` (`src/application/pipeline/job.rs:129`) and the Autoplay driver on a second one (`src/application/autoplay/driver.rs:63`), and the gate orders them with a `Mutex` (`BusyRegistry::hold`, `gate.rs:179`). Tear cannot order those threads (§1). So to get a deterministic interleaving you must keep the existing seam — hold the model answer with `ScriptedModel`/`ModelHold` (`src/test_support/scripted_model.rs:96`) — and the model test then explores *action sequences over the same holds* that `tests/http/races.rs` already explores by hand.

**Relation to the TLA+ model.** This is the classic split the repo already decided on: TLC checks the design in every order up to bounds; a model test would check the code on sampled sequences. `statechart-models/issues/02` ranked generated tests last, and ticket 04 rejected a test generator. A tear model test is not a generator from the model, but it lands on the same ground: a second place where the gate's rules are written.

### C. The client-visible races B1 and B12 (or the HTTP surface in general)

**Sketch.** B1 (the two-step status read, `work/wayfinder-maps/state-machines-next/map.md`) and B12 (the preset check outside the hold) are races a client can see. A Tear test would need a host over the **server**: boot the app, then `round` two requests with `parallel_round`. Tear would supply generation, shrinking and a replay token for the pair.

**Cost (guessed).** A host binary that boots the axum app in process, plus one action per request shape. The LLM stays the in-process `ScriptedModel` (the port is already there), or Tear's `llm` stand-in if the test drives the binary over HTTP.

**What code changes.** Nothing; the host is a new binary. But `tests/http/races.rs@8d8edccd` already races two requests on the same seam (`held_action()` holds the Narrator, `tokio::sync::Barrier` releases both requests). All Tear adds is *generated* sequences and shrinking. Whether the extra layer pays for one known race is a judgement, not a measurement.

### D. The dashboard machines G1–G15 through Tear's browser host

**Sketch.** `test({ hosts: { ui: browser({...}) } })` in a `*.tear.tsx` file drives a real Chromium page with virtual time, a scripted network and a page snapshot; G1 (`sendPending`) or G4 (a hold never released) are exactly the shapes that benefit.

**Cost (guessed, bounded by the repo's state).** A new toolchain in the build: Bun, the `@anomaly/tear` npm package (0.3.1), its browser host and a Chromium download. This repo has **no JS test runner** today (`package.json` holds `jsdom` and two OpenCode packages, with no test runner; the browser tier is Rust with `playwright-rs`, `tests/browser/`), which `state-machines-next` already names as open ("The JS test runner" in *Not yet specified*). It also splits the dashboard's tests across two runtimes.

**Relation to the TLA+ model.** None directly; the map's dashboard ticket proposed `verify-screen` models for the same machines, where a Tear browser test would be the code-level counterpart.

---

## 3. Overlap with this repo

Overlap is information, not a decision. Each row names the work that already stands on the same ground.

| Tear capability | Also in | Where |
|---|---|---|
| Model-based test of the gate's rules | the `verify-gate` skill: the TLA+ model, its configs, its mutants, its generated diagrams | `.agents/skills/verify-gate/` (`SKILL.md`, `model/VerifyGate.tla`, `coverage.toml`) |
| "Model-based test" as a disposition for a machine | the disposition rule and the 13 + 15 + 15 machines it applied to | `work/wayfinder-maps/state-machines-next/map.md`, tickets 03, 04, 05 |
| Generated action sequences, shrinking | `proptest` (dev-dependency) in 7 test files: `src/domain/model/trigger_tests.rs`, `src/domain/model/utils/game_rules_tests.rs`, `src/domain/model/history_cut_tests.rs`, `src/adapters/driven/storage/characters_tests.rs`, `src/adapters/driven/llm/transport/utils/response_tests.rs`, `src/application/prompting/builders/sections_tests.rs`, `src/application/prompting/assembler_tests.rs` | `rg -l proptest src tests` at `8d8edccd` |
| A stand-in for the LLM at a boundary | the holdable fake LLM: `ScriptedModel` (an in-process port, one script entry per call) and the older `MockBackend` | `src/test_support/scripted_model.rs:96`, `src/adapters/driven/llm/providers/mock.rs:13`; used by `tests/http/races.rs` |
| Races a client can see, on a held model answer | the tier-1 race tests with `ModelHold` and `tokio::sync::Barrier` | `tests/http/races.rs` |
| Browser-driven state checks | the Playwright browser tier (tiers 2 and 3), `playwright-rs` | `tests/browser/`, `tests/test_utils/wait.rs` |
| "Every check must be seen to fail" | mutation testing (`python build.py mutants start`, `scripts/mutation.py`) with per-mutant tests or `[[accepted]]` reasons | `tests/STRATEGY.md` "Where a test goes", item 4 |
| Deterministic time and network for a whole app | nothing: the repo fakes the LLM and uses `:memory:` SQLite, and has no virtual clock or network layer | `tests/STRATEGY.md` tier table |
| Test placement rules | `tests/STRATEGY.md` (tiers, spec-first, unit-test exceptions) | `tests/STRATEGY.md` |

**Known.** The repo's own answer to "who holds the interleaving" is the holdable model answer, not a scheduler: `ModelHold` releases a request when the test says so, and a `Barrier` starts two requests together. That is the same control Tear calls a *fake service* plus a *round*, built in Rust for one app.

---

## 4. Trial

**Ran.** Yes, inside the 45-minute budget: about 8 minutes of build wall time plus reading and writing the test.

**Where.** Linked worktree `/workspace/worktrees/chronicler-engine/tear-trial/`, detached at `8d8edccdb4befe00b42f1cd4cc50c3f33f3b7f72` (`git worktree add --detach`). Nothing in the main checkout was edited.

**What was added.**
- `Cargo.toml`, in `[target.'cfg(not(target_os = "windows"))'.dev-dependencies]`:
  `tear-pbt = { git = "https://github.com/anomalyco/tear", rev = "0ec1fd441f5b0ab795ccaf195c20804da3d31a1a" }`
- `src/domain/model/history_cut_tests.rs`: a `CutCase` with `#[derive(tear_pbt::Arbitrary)]` (a `Vec<usize>` of 1..=5 with 0..=40 elements, and a `history_space` of 4..=40) and one `#[tear_pbt::test(runs = 200)]` that states the same property as the existing `proptest` block: every cut keeps at most three quarters of the space, and keeps the most Messages it can.
- Planted bug: `KEPT_AFTER_CUT_PERCENT` in `src/domain/model/history_cut.rs:9` changed `75` → `80`. One token. Reverted afterwards (`75` is back).

**Results (measured, via `python build.py test-pattern … --test-target lib`).**

| Step | Result | Wall |
|---|---|---|
| First build with the dependency | **failed**: `cargo` is run with `--offline` (`scripts/nextest_reuse.py:46`), and the Git dependency cannot be fetched; then the lock cannot satisfy `serde ^1.0.229` | 7.21 s |
| `cargo update -p serde_json --precise 1.0.154` + `cargo fetch` (network, outside the gate, no compile) | resolved and downloaded: serde 1.0.228 → 1.0.230, serde_core, serde_derive, serde_json 1.0.149 → 1.0.154, proc-macro2, quote, syn 3.0.10, `foldhash` added | ~8 s |
| Second build | **failed to compile**: `gen` is a reserved keyword in edition 2024, and Chronicler is edition 2024. `tear_pbt::gen` must be written `tear_pbt::r#gen` | 169.42 s (all of Tear's crates + the lib test) |
| Third build, baseline | **pass**, 200 runs, 0.026 s of test | 30.71 s step |
| Planted bug | **caught and shrunk**: `AssertionFailed`, "shrunk from 32 atoms to 14 atoms in 140 trials (0.01s)", minimal counterexample `CutCase { tokens: [1, 1, 1, 1, 1, 1], history_space: 5 }`, reason "a cut keeps at most three quarters: 4 of 5 at src/domain/model/history_cut_tests.rs:433" | 7.33 s step |
| Replay, `PBT_REPLAY=tpbt1_…` | **same failure, same minimal counterexample**, master seed differs (8178127390229300062 vs 11756380115556463596) | 1.90 s step, 0.019 s of test |
| Bug reverted | **pass**; the passing run removed the saved failure, `.tear-failures/` ends empty | 7.67 s step |
| The same bug against the existing `proptest` test | **also caught**, minimal failing input `tokens = [1,1,4,4,4,2,3,1,1,1,1,1], history_space = 13` — 12 elements, so not the true minimum; no token, a saved regression seed instead | 7.65 s step |

**Replay token.** `tpbt1_VFBCVAEAcX6LiCaCg14OAQIAAAUAAQIAAAUAAQIAAAUAAQIAAAUAAQIAAAUAAQIAAAUAAAIAASUACQAADgQADgEADQIAAgICAgIEAgIGAgIIAgIKAt7PEI8`

**Frictions, all hit in one short trial.**

1. **The gate runs cargo offline.** A Git dependency needs one `cargo update`/`cargo fetch` outside `build.py` before the gate can build it. Two builds were wasted on this.
2. **Tear's Rust crates are not on crates.io**, so the dependency is a Git `rev` that must be tracked by hand; and their requirements force lock bumps this repo would otherwise not make. `serde 1.0.229` — the version Tear's own `Cargo.lock` pins, and the exact pin in its Rust examples (`examples/counter/Cargo.toml:10`) — is **yanked** on crates.io on 2026-12-11 (`index.crates.io/se/rd/serde`), so a fresh resolve takes 1.0.230 and rewrites six other packages.
3. **`gen` is a reserved keyword in edition 2024.** Every `tear_pbt::gen::…` in a Chronicler file must be `tear_pbt::r#gen::…`. Tear's own examples are edition 2021, so its docs and skill never show this.
4. **The replay command Tear prints is a bare `cargo test <test-name>`, which this repo forbids.** It is easy to translate to `PBT_REPLAY=… python build.py test-pattern …`, but it is a second place that knows the test command.
5. **Tear writes `.tear-failures/` into the checkout.** It needs a `.gitignore` entry and a rule for whether a saved failure may be committed; the passing run deleted the file, which is convenient but means the failure is not a durable regression until it is pinned with `.example([...])`.
6. **The failure report arrives as a panic inside nextest's stderr.** It is readable, but it is not nextest's own failure format, so the report and the exit code read differently from every other test in the repo.
7. **Shrink quality is visibly better than `proptest`'s** on this property (6 minimal elements against 12), which is the one thing the trial shows Tear doing better; the cost is the whole dependency chain above.

**Guessed.** The 169 s cold compile would be paid once per checkout and cached by sccache (`ENVIRONMENT.md`), so the steady-state cost of one more dev-dependency is small; the steady-state cost of a Rust *host binary* is a full library link into a second binary, on each trial.

---

## Recommendation

**Recommendation (labelled): defer Tear, and do not adopt it as a tier now. Keep one narrow use open for a decision later.** The owner decides.

1. **Why not now (evidence).** The races this repo actually has are thread-level — `spawn_blocking` jobs, a `Mutex`-guarded busy registry, SQLite — and Tear explicitly does not schedule a native host's threads (`roadmap.mdx:45`, `guides/flaky-race.mdx:19`). The control that makes those races deterministic here is the holdable fake LLM plus a `Barrier`, and `tests/http/races.rs` already uses it. A Tear model test would sit on the same seam, in a second language of test, and would re-write the gate's rules in a third place beside `VerifyGate.tla` and `docs/specs/`.
2. **Why the property-test layer is the only cheap candidate.** It touches no production code, costs a dev-dependency, and the trial shows it works, shrinks better than `proptest` here, and replays exactly from a token. Against that: it is not on crates.io, it forces seven package bumps, and it needs one offline-build workaround and one `.gitignore` rule.
3. **What would change this.** If Tear publishes to crates.io and gains a Tokio host hook — the roadmap names that hook as not planned — then candidate B becomes a real check on the code rather than a second model of the design. If the repo ever adds a JS test runner for the dashboard (`state-machines-next`, *Not yet specified*), Tear's browser host becomes the natural tool for G1–G15.
4. **If the owner wants one thing from Tear today, take the property-test layer on one module** (`HistoryCut` is the natural first: it already has a `proptest` property and the trial is written), measure it in the real gate, and decide from that.

## Questions for the owner

1. Is a Git dependency that is not on crates.io acceptable for a dev-dependency? It forces a `cargo update`/`cargo fetch` step outside the offline gate, and seven package bumps (serde, serde_json, serde_core, serde_derive, proc-macro2, quote, syn).
2. Is a second test runner acceptable at all? Today everything runs through `cargo nextest` inside `build.py`; a Tear model test runs through the `tear` CLI, and its browser host would add Bun and Chromium.
3. Should the "model-based test" disposition of `state-machines-next` pick its tool now — `proptest-state-machine` in-process, or a Tear Rust host over `GameWriter` — or wait until the B2/B4 work starts?
4. Is a code-level sequence test of the gate worth funding at all, given `verify-gate` checks the design and `tests/http/races.rs` checks the races a client sees? If yes, is a Tear host the shape you want, or a hand-written `proptest-state-machine` test?
5. Do you want Tear's `tpbt1_` tokens and smaller counterexamples enough to replace `proptest` in the seven files that use it, or is `proptest` enough?

## Sources

| Source | Read on | How it was read |
|---|---|---|
| `README.md@0ec1fd4` (142 lines) | 2026-12-11 | in full |
| `PRINCIPLES.md@0ec1fd4` (46 lines), `AGENTS.md@0ec1fd4` (120) | 2026-12-11 | in full |
| `DETERMINISM.md@0ec1fd4` (139 lines) | 2026-12-11 | in full |
| `skills/tear/SKILL.md@0ec1fd4` | 2026-12-11 | in full |
| `web/book/src/content/docs/start/choosing-a-layer.mdx`, `mbt/hosts.mdx` (scheduler section), `mbt/external-services.mdx`, `mbt/dst-runners.mdx`, `reference/rust-api.mdx`, `reference/cli.mdx`, `guides/flaky-race.mdx`, `project/roadmap.mdx` | 2026-12-11 | the sections named |
| `crates/tear-pbt/README.md`, `crates/tear-host/src/lib.rs`, `test.rs`, `crates/tear-protocol/src/step.rs`, `crates/tear-run/src/host_link/process.rs:647`, `crates/tear-det/src/config.rs`, `crates/tear-det/c/linux/libtear_det.c` (clock, nanosleep, epoll) | 2026-12-11 | the parts named |
| `examples/counter/` (263-line host), `examples/fiber-race/` (README, 273-line lib), `docs/plans/STATUS.md` | 2026-12-11 | the parts named |
| GitHub API: repo metadata, commit page count; registry.npmjs.org `@anomaly/tear`; `index.crates.io` for serde, serde_json, loom, shuttle, turmoil, madsim, proptest, proptest-state-machine | 2026-12-11 | metadata and the listed versions/descriptions |
| Chronicler `@8d8edccd`: `VISION.md`, `CONTEXT.md`, `AGENTS.md`, `tests/STRATEGY.md`, `docs/specs/`, `src/application/generation/gate.rs`, `src/application/pipeline/job.rs`, `src/application/autoplay/driver.rs`, `src/domain/model/history_cut.rs`, `src/test_support/scripted_model.rs`, `tests/http/races.rs`, `Cargo.toml`, `package.json`, `build.py --help`, `scripts/{nextest_reuse,target_seed}.py` | 2026-12-11 | the parts named |
| Chronicler maps: `state-machines-next/map.md` (dispositions), `statechart-models/issues/04`, `comparison-research/issues/06`, `.agents/skills/verify-gate/SKILL.md` | 2026-12-11 | the parts named |
| The trial worktree `/workspace/worktrees/chronicler-engine/tear-trial/` (logs under `tmp/`, `.tear-failures/`) | 2026-12-11 | every run quoted above |
