# Research: every capability of AgNesse, and where its solution is better

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What can AgNesse do, all of it? For each capability: does this repo lack it, and would it help? Where this repo has a solution for the same need, which solution is better?

## Why this ticket exists

Ticket 01 answered with overlap as the frame: where the tool covers ground this repo already has, the research stopped there. The owner rejected that frame on 2026-12-11 (see the map's Notes, "Overlap never ends the inquiry"): (a) what does not overlap is still there and needs its own judgement, and (b) where the two overlap, AgNesse's solution may be the better one. This ticket redoes the research under that rule. It builds on the facts in `../assets/research-agnesse.md` but not on its verdicts.

## Rules for this ticket

- "This repo already has X" is a fact, never a verdict.
- For each overlap, compare the two solutions on their merits and say which is better, by what measure, with evidence. Then, in a separate column, give the cost of switching or of adding. Never let the cost decide the "better" column.
- Do not read earlier decisions of this repo in order to argue against an idea. Cite one only as a fact that the owner may want to reopen.
- Mark each claim known, inferred or guessed. Measure where a measurement fits in a short run.
- Repo: `/tmp/research/agnesse/` (read at `091a89c`; record the commit you read). Chronicler: record `git rev-parse HEAD`.

## What to answer

1. **The full list of capabilities**, from the user guide (`AgNesseRoot/AgNesse/UserGuide` and the pages it includes), the README, and the CLI and MCP sources. One row each: table types (decision, query, script, scenario, property, sequence with threads, and every other one), symbols, includes and suite set-up, the MCP tools, JSON results, the guide that the suite proves, the agent workflow it is built for, the human-readable page format.
2. **For each row that does not overlap:** what it would give Chronicler, a concrete example in this repo's domain (for example a decision table for the game rules, or a page the owner could read and write), and whether the idea can be taken without the tool or the JVM.
3. **For each row that overlaps** (for example `docs/specs/` with `SCENARIO` tags and `spec-coverage`, the tier-1 HTTP tests, the `proptest` tests, `tests/http/races.rs`): a head-to-head comparison. Who can read and write it (the owner, an agent), how a spec and its test stay the same text, how a failure reads, how fast an agent's loop is, how strong the check is. Say which is better on each measure.
4. **Then, apart:** the cost of each switch or addition, and the smallest step that would take the better solution.

## Output

`assets/research-agnesse-capabilities.md`: one table with a row per capability (columns: capability, overlaps with, which is better and why, evidence, cost of taking it), then a recommendation per row, labelled, and questions for the owner. A gist under `## Answer`, and `Status: resolved`. Do not edit `map.md`.

## Answer

Read at `agnesse@091a89c`, Chronicler `b40e265b`. AgNesse has 28 capabilities, across pages, 14 table types, a cell language, a runner, a result document, an MCP server and a browser wiki. This repo's solution is better in full on 16 of them. AgNesse's is better in full on 2 (a guide that is the suite, and the baseline table shape) and better on a named measure in 10 more: a property's pinned clock and its domain generators, sequence and race discovery, secret masking, refusing an empty test, a partial report on stop, rerun-failures, the MCP contract and tag selection.

Four measures where AgNesse is clearly ahead, measured: its guide's 20 pages **are** the tests and pass in 28.6 s, while nothing here parses the Gherkin of a spec; a property table pins and replays `now`, while this repo reads the clock at 17 production sites and injects none; its generator vocabulary (partition, span, monotonic meter, adversarial text) is written and shrinks; and its `threads` table found and shrank a check-then-act seat race in one page, 172 ms, where this repo has hand-written races only.

Adopting the tool is still not worth its cost (JVM, a Slim server that cannot reflect into Rust, a fixture layer, a second source of truth). Five small takes need no JVM: an executable-doc step, a clock port, a `proptest` strategy module, a redacting `Debug` for `LlmConnection`, and two `build.py` selection steps (rerun the failures, run the tests that cite one spec). Pack: [research-agnesse-capabilities](../assets/research-agnesse-capabilities.md).
