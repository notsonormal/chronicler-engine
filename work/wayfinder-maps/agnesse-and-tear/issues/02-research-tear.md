# Research: what Tear is, and how this repo could use it

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What is Tear, how does it work, and could Chronicler Engine use it to find concurrency, state and protocol bugs, especially in the gate, the Job, the Autoplay run and the dashboard?

## Context

- Repo: https://github.com/anomalyco/tear, cloned at `/tmp/research/tear/` (`0ec1fd4`, 2026-12-10). Read `README.md`, `PRINCIPLES.md`, `DETERMINISM.md`, `AGENTS.md`, `skills/tear/SKILL.md`, `docs/`, and the Rust crates under `crates/` (the Rust property-test API and any model-based test API). Look at `mbt/`, `pbt/`, `hosts/`, `runners/` and `examples/` enough to say what each is. Follow each claim to the source that owns it.
- Chronicler: read `VISION.md`, `CONTEXT.md`, `tests/STRATEGY.md`, and the state-machine work: the wiki page [state charts](../../../wiki/work-streams/state-charts.md), the `verify-gate` skill (`.agents/skills/verify-gate/SKILL.md`), [The next state machines](../../../_closed/state-machines-next/map.md) and its disposition rule (ticket 01: "model-based test" is a disposition), [statechart ticket 04](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) (rejected a test generator and TLC trace validation in the build), and [comparison-research ticket 06](../../comparison-research/issues/06-vibestack-model-checks.md) (`proptest` use). `proptest` is a dev-dependency used in about seven test files (`rg -l proptest src tests`). The engine runs async on Tokio (check `Cargo.toml`) and calls an LLM, which Tear says it can stand in for.

## What to answer

1. **What it is.** Purpose, parts (property testing, model-based testing, deterministic scheduler, network and clock, replay, viewer, agent skill), the Rust support in detail (does it control Tokio task order? what must the app change to run under it?), maturity (commits, releases, licence, language mix), and its relation to proptest, `proptest-state-machine`, loom, shuttle, turmoil and madsim.
2. **How it could be used here.** Concrete candidate uses with a sketch each: for example a model-based test of the gate and busy registry against the real code (the same rules as `VerifyGate.tla`), races a client can see (B1, B12 in the next-state-machines map), dashboard machines (G1 to G15, through its browser support), or replacing `proptest` in the property tests. For each: the cost, what code would change to be testable under it, and how it sits beside the TLA+ model (a check on the code, where TLC checks the design).
3. **Overlap with this repo.** Existing work on the same ground, each as "also in" with a path: `verify-gate`, the state-machines-next dispositions, `proptest` tests, the holdable fake LLM, browser tests, mutation testing.
4. **Optional trial.** Only if it fits in about 45 minutes: in a worktree under `/workspace/worktrees/chronicler-engine/tear-trial/` or in `tmp/`, follow the agent skill far enough to write one small Rust test of one pure or small stateful part (for example `HistoryCut` or the busy registry), plant a bug, and show Tear catches it with a replay token. Record time, compile cost and every friction. Builds go through `python build.py` or the build slot (`ENVIRONMENT.md`). Never edit tracked files in the main checkout.

## Output

`assets/research-tear.md` with sections for the four items above, each claim marked known, inferred or guessed, then a recommendation (labelled) and a short list of questions for the owner. Put a gist under `## Answer` here and set `Status: resolved`. Do not edit `map.md`; the coordinator does.

## Answer

Gist (pack: [assets/research-tear.md](../assets/research-tear.md)):

- **Tear is three layers.** Layer 1 drives the real app as a *host* over a JSON-lines protocol (choices, actions, replies, checks at quiet, shrinking, `tpbt1_` replay tokens); Layer 2 is pure property testing in the project's runner (`tear-pbt` in Rust); Layer 3 is the project's own unit tests. Determinism comes from Rings 0-2 around the process (virtual clock, seeded entropy, network jail), not from patching the app.
- **It does not control Tokio.** A Rust model test is a separate host binary, and the one way to get an interleaving is a `StepScheduler` the app's own executor must ask at each yield. Tear's roadmap lists a Tokio task hook as not planned, and its own guides say a native host's OS threads are not scheduled. Chronicler's gate races are exactly that kind: `spawn_blocking` + a `Mutex` + SQLite, already made deterministic in tests by the holdable `ScriptedModel` and `Barrier` in `tests/http/races.rs`.
- **Trial (ran, ~8 min of build).** A `tear-pbt` property over `HistoryCut` in a worktree: planted `KEPT_AFTER_CUT_PERCENT 75 -> 80`, caught, shrunk to `tokens [1,1,1,1,1,1], space 5`, replayed exactly from a token in 1.9 s. Frictions: the gate runs cargo offline, the crates are not on crates.io and force serde/serde_json/syn lock bumps (Tear's pinned serde 1.0.229 is now yanked), `gen` is reserved in edition 2024 so it is `r#gen`, and it writes `.tear-failures/`.
- **Recommendation (labelled): defer; do not adopt a tier now.** The only cheap use is `tear-pbt` beside `proptest`, and only if the owner wants cross-language replay tokens and visibly smaller counterexamples (6 elements against proptest's 12 on the same bug) enough to take a Git dependency, five lock bumps and an offline-fetch step. A model test of `GameWriter` would re-write the gate's rules in a third place beside `VerifyGate.tla` and `docs/specs/` and still depend on the existing hold seam; the browser host would add Bun, npm and Chromium to a repo whose dashboard tier is Rust with Playwright.
- **Owner questions (5)** are in the pack, §"Questions for the owner".
