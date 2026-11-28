# Research: what VibeStack does, against Chronicler Engine

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What does `lalalune/vibestack` actually do: which part of a project owns the rules, what is generated and what is hand-written, which claims a machine checks and by what, what its agent reads and may change, and what the person signs off — and for each of those, what does Chronicler Engine do instead?

## Context

- **The subject and its pin.** `https://github.com/lalalune/vibestack`, the project at `https://vibestack.fun`. Record the commit SHA and its date at the moment of reading, and read the tree at that SHA, not at `main` as it moves. A second reading at a later SHA is a new asset, not an edit.
- **Read the sources, not the marketing page.** The README, `AGENTS.md`, `SPEC.md`, `CONTRIBUTING.md` (its architecture section covers caching, test policy and CI), `.agents/skills/`, `spec/` in `template/`, one `examples/` project end to end, and `https://vibestack.fun/SKILL.md`, which is the file it tells a model to read. Where the README and the tree disagree, the tree wins and the pack says so.
- **The Chronicler side.** Read this checkout, and record `git rev-parse HEAD` in the asset. Do not use the vault entity: it is pinned to 2026-09-30. The parts that a comparison will need are the rules and specs (`docs/specs/`, `docs/AGENTS.md`, `CODING_STANDARDS.md`, `CONTEXT.md`), the build gate (`build.py` and the steps it runs), the generated indexes and the guardrails doc, the verify skills and their models under `.agents/skills/verify-*`, and the agent instructions in `AGENTS.md`.
- **The axes to cover.** At least these, and each one as a row that both sides fill:
  1. Where the source of truth for behaviour lives, and who may edit it.
  2. What is generated from what, and what a person writes by hand.
  3. Which claim a machine checks, and by which tool: simulation, proof, types, tests, conformance, exploration.
  4. What stops a bad change: the check, the sign-off, or neither.
  5. What the agent is told to read, and what it is forbidden to do.
  6. The cost that a solo maintainer pays: which tools must be installed, and what runs on each check.
  7. The size of the thing being built, and whether the approach assumes a product or a library.
- **Epistemic status.** Mark each claim `known` with its source, or `inferred` or `guessed`. A claim with no source does not go in the pack. A quote from the tree carries its path; a quote from a page carries its URL and date.
- **Do not judge.** The pack states what each side does and where they differ. Where a comparison needs a verdict, write the question in the pack under "Open questions for the page" and stop.
- **Scope limits.** No installation, no live run, no `create-vibestack`. A guessed cost of the toolchain is marked `guessed` and is not presented as a measurement.

## Output

`assets/research-vibestack.md`:

- **What VibeStack is**, in one paragraph, at the recorded SHA.
- **The axes table.** One row per axis above, three columns: VibeStack, Chronicler Engine, and the source of each cell.
- **What each side calls the same thing under a different name**, where the two words differ, such as a spec, a check, a sign-off.
- **Where the two genuinely differ**, each with the source on both sides.
- **Open questions for the page.** Each one a question that a judgement would answer.
- **Sources**, with the SHA, the URL and the date of each.

## Answer

VibeStack at commit `2c8af93` (2026-11-28) is a tool, an agent manual and four examples in one repo. Chronicler Engine was read at `e42069c` (2026-11-23). Nothing was installed or run.

- Stories and rules live in `spec/**/*.md`. Each rule has a sentence and a Quint model. A tool generates the code core, an Effect adapter, React hooks and Dafny text into `gen/`. Git does not track `gen/`.
- `pnpm check` runs ten stages: simulation, Dafny proof, types, tests with citations, conformance traces, browser exploration and a review list. The docs say that effects and async code are tested, not proved.
- The person signs off with `pnpm accept`, which records fingerprints in `spec/lock.json`. The tool does not check who runs it. The guard is the instruction, plus a Claude Code `ask` permission.
- Chronicler has no generated runtime code, no proofs and no sign-off ledger. Its specs are Gherkin scenarios that tests cover by tag. Its one model is a bounded TLA+ check of the generation gate.
- The two match on test-to-spec traceability, narrow test rules, `AGENTS.md` with skills, and testing the checkers by breaking them.
- The words "spec", "story", "agent", "model" and "gate" mean different things on each side. The pack has a table of them.
- The live `https://vibestack.fun/SKILL.md` is older than the copy in `main`.
- The pack has seven axes, a table of names, nine differences and nine open questions for the page.

[the pack](../assets/research-vibestack.md)

## Comments

- 2026-11-28 (coordinator): The map was redrawn after this ticket was resolved. The first charting read a stale clone of the vault, so this ticket researched a subject that the vault had already covered. The ticket is now under **Out of scope** on the map. See the map Notes, "Redrawn".
