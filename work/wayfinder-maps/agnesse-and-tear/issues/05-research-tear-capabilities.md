# Research: every capability of Tear, and where its solution is better

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What can Tear do, all of it? For each capability: does this repo lack it, and would it help? Where this repo has a solution for the same need, which solution is better?

## Why this ticket exists

Ticket 02 answered with overlap as the frame: where the tool covers ground this repo already has, the research stopped there. The owner rejected that frame on 2026-12-11 (see the map's Notes, "Overlap never ends the inquiry"): (a) what does not overlap is still there and needs its own judgement, and (b) where the two overlap, Tear's solution may be the better one. This ticket redoes the research under that rule. It builds on the facts in `../assets/research-tear.md` but not on its verdicts.

## Rules for this ticket

- "This repo already has X" is a fact, never a verdict.
- For each overlap, compare the two solutions on their merits and say which is better, by what measure, with evidence. Then, in a separate column, give the cost of switching or of adding. Never let the cost decide the "better" column.
- Do not read earlier decisions of this repo in order to argue against an idea. Cite one only as a fact that the owner may want to reopen.
- Mark each claim known, inferred or guessed. Measure where a measurement fits in a short run.
- Repo: `/tmp/research/tear/` (read at `0ec1fd4`; record the commit you read). Chronicler: record `git rev-parse HEAD`.

- The trial worktree `/workspace/worktrees/chronicler-engine/tear-trial/` holds a working `tear-pbt` test on `HistoryCut` from ticket 02. Reuse it. Builds go through `python build.py` or the build slot (`ENVIRONMENT.md`). Never edit tracked files in the main checkout.

## What to answer

1. **The full list of capabilities**, from `README.md`, `PRINCIPLES.md`, `DETERMINISM.md`, `skills/tear/SKILL.md`, the book pages, `mbt/`, `pbt/`, `hosts/`, `runners/`, `crates/` and `examples/`. One row each: action-sequence testing against the real app, checks at quiet, the controlled clock, entropy and network around a process, stand-ins for outside services such as an LLM, concurrent rounds, async task ordering, the MySQL statement ordering, the browser host, shrinking of inputs and of action sequences, replay tokens, the replay viewer and `--explore` path coverage, the agent skill and its "prove the test catches a planted bug" step, the multi-language engine, and every other one you find.
2. **For each row that does not overlap:** what it would give Chronicler, a concrete example in this repo (for example the dashboard, an Autoplay run, the LLM transport, the SQLite storage), and whether the idea can be taken without the tool.
3. **For each row that overlaps:** a head-to-head comparison with this repo's solution. Cover at least these:
   - `tear-pbt` against `proptest`: shrinking quality (ticket 02 measured 6 elements against 12 on one bug; measure at least two more properties from the seven `proptest` files), replay against proptest's regression files, speed, API.
   - Tear's checks at quiet and its virtual time against the sleeps and waits in `tests/browser/`. [Browser tests wait on the real event](../../comparison-research/issues/14-browser-tests-wait-on-events.md) kept five sleeps as absence checks that no event could replace. Does Tear's approach solve that?
   - Tear's no-reference-model action testing against `verify-gate` (TLA+, which checks the design) and the hand-written races in `tests/http/races.rs` with `ModelHold` (which check the code). What does each find that the others cannot?
   - Tear's LLM stand-in against `ScriptedModel`.
   - The agent skill's planted-bug step against this repo's mutation testing (`build.py mutants`).
   Say which is better on each measure.
4. **Then, apart:** the cost of each switch or addition, and the smallest step that would take the better solution, including a port of the idea where the tool itself cannot run here (for example the Tokio limit).

## Output

`assets/research-tear-capabilities.md`: one table with a row per capability (columns: capability, overlaps with, which is better and why, evidence, cost of taking it), then a recommendation per row, labelled, and questions for the owner. A gist under `## Answer`, and `Status: resolved`. Do not edit `map.md`.

## Answer

Gist (pack: [assets/research-tear-capabilities.md](../assets/research-tear-capabilities.md)). Read at `tear@0ec1fd4` and Chronicler `b40e265b`; measurements in the trial worktree at `8d8edccd`, whose touched files are identical at both commits.

- **The full list is 29 rows**, each with what overlaps (if anything), which solution is better by what measure, the evidence, and the cost kept apart. Fourteen rows are the model layer (action sequences, concurrent rounds, task scheduling, checks at quiet, the virtual clock, Rings 0-2, systems, fake services, hosts in other languages, the browser, components, Cloudflare, MySQL statement order), nine are the run and evidence layer (shrinking of sequences, tokens, export/pin, failure identity, known-bug masks, multi-failure runs, recording and viewer, `--explore`, run controls), three are property testing, three are the agent skill, the tooling and the determinism method.
- **Where Tear's solution is better, and it is Tear's even when this repo has something:** shrinking of action sequences (this repo has none), the virtual clock and quiet checks that name why an app is not quiet, a standard simple failure identity, replay tokens that travel in a report, a recording a reviewer can step through, and the form of its property tests (labels, targets, coverage requirements, portable tokens). On shrinking `HistoryCut`, Tear is better: **2 tokens against `proptest`'s 6** (ticket 02 measured 6 against 12 on the same property).
- **Where this repo's solution is better, measured:** `proptest` reaches the top of a declared generator range and `tear-pbt` does not. With the body cut planted at 400 bytes, `proptest` failed on its first case and `tear-pbt` stayed green over **2,000 runs**; 4,000 sampled draws of `gen::string_of(…, 0..=400)` gave a median of 5 characters and a maximum of 67 (known cause: the geometric length in `tear-pbt-core/src/gen/collections.rs:143`). On two other properties shrink sizes tie (`{{}}` at 4 characters each; 40 against 42 characters at the same 101-byte boundary). `ScriptedModel` is the better tier-1 LLM fake (strict, in-process) though Tear's stand-in is the only one that can cut a stream.
- **The gate is not a Tear case.** Tear lists a Tokio task hook as not planned, so it cannot order the `spawn_blocking` threads and the `Mutex` where the gate's races live; its no-model sequence test would re-state the gate's rules a third time beside `VerifyGate.tla` and `docs/specs/`, over the same hold seam `tests/http/races.rs` already uses. It is better only on shrinking the sequence, which no failing sequence here currently needs.
- **Do Tear's checks at quiet answer the five browser sleeps?** Yes, and better than a sleep: advance virtual time, then assert nothing happened, so the window is exact and the timers inside it fire. But `playwright-rs` 0.9 has no clock, emulation or CDP-session API, so the answer cannot be ported into this repo's browser tier today. The cheap half stays: each absence check should say what it proves.
- **Recommendation (labelled): reject the dependency; port three ideas.** Take R4 (a wait that names its condition), R18 (a named failure identity) and R27 (one planted bug per property file, beside the mutants rule). Keep `proptest`, and tighten its declared ranges. Revisit Tear only if it gains Tokio scheduling or this repo gains a JS test runner.
- **Seven owner questions** wait in the pack, §5.
