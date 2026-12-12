# Research: what AgNesse is, and how this repo could use it

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What is AgNesse, how does it work, and could Chronicler Engine use it, or an idea from it, for its acceptance tests?

## Context

- Repo: https://github.com/unclebob/agnesse, cloned at `/tmp/research/agnesse/` (`091a89c`, 2026-11-24). Read the README, `AGENTS.md`/`CONTRIBUTING.md` if present, the in-wiki user guide (`AgNesseRoot/AgNesse/UserGuide` or similar), the MCP part, and enough source to confirm claims. Follow each claim to the source that owns it. Note its relation to FitNesse and to Uncle Bob's other tools (this repo already took ideas from crapper, mutator and dryer: [Uncle Bob quality tools](../../../_closed/unclebob-quality-tools/map.md)).
- Chronicler: read `VISION.md`, `CONTEXT.md`, `tests/STRATEGY.md`, `tests/AGENTS.md`, `docs/specs/` (the scenario specs) and how tests map to spec scenarios (`rg -n "scenario" tests/ src/ | head`, `docs/agents/`, the spec-first test rule in [Uncle Bob quality tools](../../../_closed/unclebob-quality-tools/map.md) tickets 28 to 31). Chronicler is Rust; AgNesse's default Slim server is Java. Find out what Slim servers exist for Rust or over HTTP, and whether a page can drive Chronicler's HTTP API.

## What to answer

1. **What it is.** Purpose, the page format, table types, how a run works, CLI and MCP surface, maturity (commits, tests, releases, licence), runtime needs (JVM version, size).
2. **How it could be used here.** Concrete candidate uses, each with a sketch: for example, specs in `docs/specs/` as executable pages, agent-written acceptance tests over the HTTP API, or only an idea to borrow (tables as test data, JSON results for agents) with no adoption of the tool. For each: what it would replace or add, the cost (JVM in the build, a Slim server for Rust, a fixture layer), and fit with `VISION.md`.
3. **Overlap with this repo.** Existing work that covers the same ground: `docs/specs/` scenarios and their tests, the HTTP test tier, the browser tests, the spec-to-test mapping (closed map `work/_closed/http-test-spec-mapping/`), `build.py` steps. List each as "also in", with a path.
4. **Optional trial.** Only if it fits in about 30 minutes and the JVM is available: run AgNesse's own example suite, and record the time. Do not wire it into this repo.

## Output

`assets/research-agnesse.md` with sections for the four items above, each claim marked known, inferred or guessed, then a recommendation (labelled) and a short list of questions for the owner. Put a gist under `## Answer` here and set `Status: resolved`. Do not edit `map.md`; the coordinator does.

## Answer

Pack: [research-agnesse.md](../assets/research-agnesse.md). Read `unclebob/agnesse@091a89c` and Chronicler `8d8edccd`.

AgNesse is a cut-down FitNesse fork by Uncle Bob, 13 days old at that commit: acceptance tests are Markdown pages with JSON front matter and Slim tables, run by a CLI (`-c`, JSON out, exit code = failing pages) or by MCP (`list_pages`, `run`, `get_results`). It has one test system, Slim, plus property and sequence tables with seeds and shrinking. It needs Java 21 (12 MB standalone jar; measured 1m53s Gradle build). It cannot reach this engine: the shipped Rust Slim server is a hand-written simulation with hardcoded method names (`slim/rust/src/lib.rs`), no fixture calls an outside HTTP service (`ResponseRequester` is an in-process mock against the wiki), and tier 1's fake LLM is an in-process port (`ScriptedModel`) that HTTP cannot reproduce. Overlap is total elsewhere: 658 declared spec scenarios, 683 `SCENARIO` tags, `spec-coverage` at 0.79 s with 0 gaps, and `tests/http/races.rs` hand-holds the concurrency cases.

Trial (measured): AgNesse's own suite, 209 pages, 113.8 s, 207 pass and 2 fail — both failures are pages needing `clojure` and `go`, which this host lacks; one small page runs in about 2 s.

Recommendation (labelled as one): reject adoption and add no JVM; borrow at most the `sequence`-with-`threads` shape (prefix, concurrent branches, serial-order search, shrink) as a `proptest-state-machine` decision for `state-machines-next`. The one idea this repo lacks is AgNesse's guide pages being included from the suite, so the docs cannot drift from the tests. Owner questions: is a JVM acceptable at all; may a scenario have an executable second form beside its prose; would he pay for an OpenAI-compatible fake LLM to test a real engine process from outside Rust; and which of the two ideas, if either, becomes a ticket.
