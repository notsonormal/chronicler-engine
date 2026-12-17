# Drift-check briefs

The lead reads this file at step 4 of `SKILL.md`. It holds the common brief, which the lead copies into the run folder, and one brief per reviewer. Replace each `<PLACEHOLDER>` before you send a brief:

| Placeholder | Value |
|---|---|
| `<NOW>` | the absolute path of the NOW worktree, at the window's head |
| `<THEN>` | the absolute path of the THEN worktree, at the window's base |
| `<BASE>`, `<HEAD>` | the short hashes of the base and the head |
| `<BASE_DATE>`, `<HEAD_DATE>` | their commit dates |
| `<RUN>` | the absolute path of the run folder |
| `<DAYS>` | the window's length in days |
| `<GROUP NAME>`, `<MAPS>`, `<ISSUE NUMBERS>` | a Spec group: its subject (in the report name, lower case with dashes), its map folder names, and its closed one-off issues |
| `<PATCH>`, `<AREA>` | a Standards area: its `p-*.patch` file, or a folder of it, and a short name for the report file |
| `<FILES>` | the files of this brief's area that appear in the tables of `facts.md` |

Above each brief is the role to send it to. Send the quoted text.

## Common brief

Write this to `<RUN>/BRIEF-COMMON.md`.

````markdown
# Common brief: drift check of Chronicler Engine, <BASE_DATE> to <HEAD_DATE>

Read this file first. Your own brief adds your scope and your report path.

## What this is

Chronicler Engine is an interactive fiction engine in Rust: an HTTP server with an HTMX dashboard, LLM-driven narration, and game data from JSON files.
Work lands on many small branches, and each branch gets its own review before it merges. No review sees the <DAYS> days of this window as one whole.
This review does. It looks for what branch reviews cannot see:

- **drift:** structure that got worse step by step, over many small branches;
- **undo:** a later branch that undid, broke or made stale what an earlier branch built;
- **loss:** a deleted test that was the only check of a behaviour.

## Paths

- NOW checkout (read-only): `<NOW>` at `<HEAD>` (<HEAD_DATE>).
- THEN checkout (read-only): `<THEN>` at `<BASE>` (<BASE_DATE>). Use it to tell whether a problem is new in the window or older.
- Inputs in `<RUN>/inputs/`:
  - `facts.md`: lines per module then and now, the largest files, the files the most commits changed, the test counts.
  - `commits.txt`: every commit in the window.
  - `resolved-tickets.txt`: each map ticket that reached an end status in the window, as `<Type> <Status> <path>`.
  - `deleted-tickets.txt`: each map ticket file that the window deleted. The retro bucket deletes a ticket when it resolves.
  - `closed-issues.txt`: each one-off issue closed in the window.
  - `deleted-tests.txt`, `deleted-scenarios.txt`: each test function and spec scenario that a commit in the window removed and that is not back at the head. "added and removed in the window" marks the work that one branch built and a later branch removed. "name also at head in" names where a function of that name exists now: the test moved, or the name is a common one.
  - `p-*.patch`: production changes per area, without `*_tests.rs` and `src/test_support/`. `p-data.patch` holds `data/` (prompts, presets, Worlds), and `p-tooling.patch` holds `build.py` and the Python scripts. `t-*.patch`: test changes. Large: list the files with `grep -n '^diff --git'` and read one file at a time.
  - `duplicates.out`: the duplicate-code pairs in the changed files.
- Reports: `<RUN>/reports/`.

## Documents to read before you judge

In the NOW checkout: `AGENTS.md`, `VISION.md`, `CONTEXT.md` (the glossary: use its words), `CODING_STANDARDS.md`, `docs/AGENTS.md`. For tests: `tests/AGENTS.md`, `tests/STRATEGY.md`. The layout of the work records is in `docs/agents/issue-tracker.md`: maps in `work/wayfinder-maps/<map>/` and `work/_closed/<map>/`, one-off issues in `work/issues/<status>/NN-*.md`.

## Rules

- Change no file except your own report. Do not commit. Run no git command that changes state.
- Read and reason. The gate passed at the head, so run no build and no test. When a finding needs a run to prove it, say so in the finding.
- Check each finding against the code in the NOW checkout before you write it. A claim you did not check is not a finding.
- Skip what the gate already enforces: fmt, clippy, the guardrail tests, Vale, the duplicate-code gate.
- Before you report a problem, search `work/wayfinder-maps/` and `work/issues/pending/` and `work/issues/ready/` for it. When an open record has it, write the record's path in the finding, and say whether the window made it worse.
- Prefer a few findings you are sure of to many small ones.
- Write the report as you go: add each finding to the file when you have checked it. A long session can lose its early notes to compaction, and the file keeps them.

## Report format

Markdown, at the path your brief names. Start with a summary of three to five sentences. Then the findings:

```
### <ID>. <one-line title>
- Priority: P1 | P2 | P3
- Kind: drift | undo | loss | defect | stale record
- Origin: new in the window (commit or ticket) | older than the window | changed in the window (worse or better)
- Open record: <path> | none
- Where: <path>:<line> in the NOW checkout
- Evidence: <short quote of the code, test or record>
- Why it matters: <one to three sentences>
- Suggested fix: <a concrete action>
```

Priorities:

- P1: broken behaviour that reaches the owner or a player, lost data, a broken build, a wrong owner decision, or a structural regression that will block or seriously slow the coming work.
- P2: a real fault with less reach: a behaviour with no test, a test that cannot fail, a false statement in a spec or the glossary, a costly design fault, a missing feature that a record asked for.
- P3: names, wording, small tidy-ups.

End the report with the items you checked in depth and the items you only skimmed.

## Your final answer

The report path, the count of findings per priority, and the five most important findings as one line each. Under 200 words.
````

## Architecture: delta

Role `strong-reviewer`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/architecture-delta.md`. You compare the architecture of Chronicler Engine at the head of the window with its architecture at the base.
>
> Then read, in the NOW checkout, `.agents/skills/codebase-design/SKILL.md` and `.agents/skills/improve-codebase-architecture/SKILL.md` for the words (deep and shallow modules, seams, interfaces). Read the architecture docs in `docs/diataxis/explanation/` and `docs/diataxis/reference/architecture_system.md`, and `docs/diataxis/reference/coding_standards/guardrails.md`, so you know what the gate already enforces. Write no HTML.
>
> Agents built most of this code. They solve the local problem well and seldom step back to the long-term shape. Find out whether the structure got worse in the window, where, and how much. Name what got better too. `inputs/facts.md` has the numbers.
>
> Answer:
> 1. Per layer (domain, application, driven adapters, driving adapters, bootstrap): did modules get deeper or shallower? Did a responsibility move into the wrong layer?
> 2. For each file in the "most commits" and "largest" tables of `facts.md`: what made it grow? Read the sequence with `git log <BASE>..<HEAD> -- <file>`. Is the growth one responsibility, or several that tickets layered one by one? Which shape would remove most of it? Which rule or guardrail made that file the only legal place for the code, if any?
> 3. Did a second way to do one thing appear? Did the window leave a migration half done, with the old way and the new way both alive?
> 4. Did `CONTEXT.md` stay aligned with the code? Compare THEN and NOW.
> 5. Which changes improved the structure? Did they finish?
>
> Write a "Trend" section first: one line per layer and per hot file, better, worse or the same, with the evidence. Then the findings. Then the three to five refactors that would undo the most drift, each with its files and its first concrete step. Another reviewer judges the whole system as it is now: keep to the change between THEN and NOW.

## Architecture: whole system

Role `strong-reviewer`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/architecture-whole-system.md`. You judge the architecture of Chronicler Engine as it is at the head of the window, whatever the age of each problem. The goal is long-term strategy: where the structure will hurt the next features, and which refactors pay off most.
>
> Then read, in the NOW checkout, `VISION.md`, `CONTEXT.md`, `.agents/skills/codebase-design/SKILL.md` and `.agents/skills/improve-codebase-architecture/SKILL.md`. Follow the exploration process of `improve-codebase-architecture`, but write Markdown only. Read the architecture docs in `docs/diataxis/explanation/` and `docs/diataxis/reference/coding_standards/guardrails.md`. `inputs/facts.md` has the sizes.
>
> Answer:
> 1. Does the structure fit the product that `VISION.md` describes? For each chosen difference it names, say where it lives in the code and whether that home is clear, deep and in one place.
> 2. Where are the shallow modules, the god modules and the leaky seams? Which concepts live in strings or loose fields? Which state do two places own?
> 3. Is the turn flow (a player Action through the generation gate and the Job to narration, the state update and the dashboard) easy to follow and to change? Where does it branch on mode or on feature flags in many places?
> 4. Can the important behaviours be tested at a deep interface, or do tests reach into internals?
> 5. Which areas will the coming work hurt? Read the open maps in `work/wayfinder-maps/` and the open issues in `work/issues/pending/` and `work/issues/ready/`.
> 6. Which open audit findings (`work/wayfinder-maps/*audit*/`) does the code still show, and which did the window make worse or undo?
>
> Then the five to eight refactors with the best value for their cost, ranked. For each: the problem with evidence, the target shape, the files, the first concrete step, the risk, and the open record that already covers it. Name each refactor that looks attractive but should not be done, and why.

## Spec: one group of resolved work

Role `reviewer`. One brief per group.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/spec-<GROUP NAME>.md`. You are the Spec reviewer for one group of the work that resolved in the window. Then read `.agents/skills/code-review/SKILL.md` in the NOW checkout, step 4, "Spec sub-agent prompt". Do that review yourself, and write the report that the common brief asks for in place of its word limit.
>
> Your group: `<GROUP NAME>`.
> Map tickets: the lines of `inputs/resolved-tickets.txt` and `inputs/deleted-tickets.txt` for the maps `<MAPS>`.
> One-off issues: `<ISSUE NUMBERS>` (`work/issues/*/NN-*.md`).
> Hot files of this group: `<FILES>`.
>
> The Status column decides what to check. For each `build` or `task` ticket that is `resolved`, `closed` or `completed`, and each issue: read what it asked for (Done when, acceptance criteria, Answer, owner decisions in comments). Then check the code, tests and `docs/specs/` at NOW. For `research`, `grilling` and `prototype` tickets, check only the decisions that say code, prompts or docs must change. For a `wontfix` or `out-of-scope` ticket, check only that nothing built what it refused.
>
> A line of `deleted-tickets.txt` names a file that is gone at the head. Read it with `git show <commit>^:<path>`, and take its Type from its text. It was resolved or dropped, and its text gives the reason.
>
> Report:
> - (a) requirements that are missing or partial.
> - (b) **undo:** behaviour that one change in the window built and a later change undid, broke or contradicted. This matters most, because no branch review can see it. Look hardest at the hot files, and at the lines of `inputs/deleted-tests.txt` and `inputs/deleted-scenarios.txt` marked "added and removed in the window". For each such removal, check the reason its record gives, and whether that reason is true.
> - (c) requirements that look implemented, where the implementation looks wrong.
> - (d) work that a record defers or promises to file, with no open record for it now.
> - (e) **stale record:** an open ticket or issue that cites code, tests or scenarios that the window deleted or changed.
>
> Quote the record line for each finding. Read every title first, then go deep on the items with player-visible behaviour.

## Standards: one area of production code

Role `reviewer`. One brief per Standards area.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/standards-<AREA>.md`. You are the Standards reviewer for one area of the window. Then read `.agents/skills/code-review/SKILL.md` in the NOW checkout: step 3 has the smell baseline, and step 4 "Standards sub-agent prompt" is your brief. Do that review yourself, and write the report that the common brief asks for in place of its word limit. Apply its "Extra lens" (`.agents/skills/antipattern-checker/SKILL.md`) to each fix you suggest.
>
> Standards sources: `CODING_STANDARDS.md`, every file in `docs/diataxis/reference/coding_standards/`, `CONTEXT.md` (each name maps to a glossary word), and the smell baseline.
>
> Your area: `inputs/<PATCH>`. Read the whole NOW file when a hunk is not enough, and the THEN file to see the shape before. Hot files: `<FILES>`.
>
> Also look for:
> - **layered fixes:** a function that several commits in a row changed, each adding a special case or a guard, with no cleanup after (`git log -p <BASE>..<HEAD> -- <file>`).
> - hack markers new in the window: `#[allow(`, `.unwrap()` or `.expect(` outside tests, swallowed errors (`let _ =`, `.ok()`, `unwrap_or_default` that hides a failure), test-only branches in production code, magic numbers and strings.
> - the pairs of `inputs/duplicates.out` in your area: which are real duplication that should share one helper.
> - **two patterns for one job**: if the newer one is better, name the older code that should move to it.

## Thermo-nuclear: the busiest area

Role `reviewer`. Use it for the one area that `SKILL.md` step 4 picks.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/thermo-<AREA>.md`. Then read and follow `.agents/skills/thermo-nuclear-code-quality-review/SKILL.md` in the NOW checkout, with its "Extra lens" skills. Its "current branch" is the range `<BASE>..<HEAD>`: many small branches in a row.
>
> Your area: `<FILES>`. Read the sequence of commits on each file (`git log -p <BASE>..<HEAD> -- <file>`). Judge whether the growth is one design or layered special cases, and which "code judo" move makes it much simpler. Give the target shape concretely: the types, the modules, and what disappears. The Standards reviewers cover the smaller faults of this area. Report only what changes its shape.

## Docs made false

Role `reviewer`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/docs-false.md`. You find the docs that the window made false. Then read, in the NOW checkout, `.agents/skills/document-review/SKILL.md`, `.agents/skills/chronicler-docs-hygiene/SKILL.md` and `docs/AGENTS.md`, "Where a fact lives".
>
> Scope: `docs/specs/*.md`, `docs/diataxis/**`, `CONTEXT.md`, the `AGENTS.md` files, `ENVIRONMENT.md`, `tests/STRATEGY.md`, and the `.agents/skills/` files that name code paths. Not `work/`: records are history. Start with the docs whose subject changed most: compare `git diff --stat <BASE> <HEAD> -- src assets data` with the subject of each doc.
>
> Each false statement (behaviour, name, route, setting, invariant, file path) is a finding. Also report three more kinds. Behaviour that the window added and no spec describes. Glossary words that the code uses with another meaning. Code concepts that the docs need and the glossary lacks. Quote the doc line and the code that contradicts it.

## Change list

Role `scout`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/changes.md`. You may write only your report file. Write a complete, accurate list of every change to Chronicler Engine in the window. Use the words of `CONTEXT.md`.
>
> Sources: `git log --first-parent <BASE>..<HEAD>` and `inputs/commits.txt`. The maps opened and closed in the window, with their Destination and "Decisions so far". `inputs/resolved-tickets.txt`, `inputs/deleted-tickets.txt` and `inputs/closed-issues.txt`. The diffs of `CONTEXT.md`, `docs/specs/`, `data/`, `assets/`, `build.py`, `scripts/` and `.agents/skills/`.
>
> Sections:
> 1. Summary: five to eight plain sentences.
> 2. Player-facing changes: Features added, Features changed, Features removed, Bugs fixed. One line each, in plain words: what a player or the owner now sees or can do. Then the references: record, short commit hash, date.
> 3. Engine and code: refactors, removals, new modules, storage and migrations, prompt and preset changes, model and Connection changes.
> 4. Tests: what was added and removed, with the numbers of `inputs/facts.md`.
> 5. Build, tooling and agent process: `build.py` steps, guardrails, scripts, skills and agent roles.
> 6. Work records: maps opened and closed, issues closed, issues still open.
> 7. Timeline: one or two lines per day.
>
> Each item traces to a commit or a record you read. When something is unclear, write "unclear" and the commit. A record's closing commit is not always the commit that built the change: give the commit that built it.

## Test police: Rust tests

Role `implementer`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/test-police-rust.md`. REPORT ONLY: change no file except your report. Then read and follow `.agents/skills/test-police/SKILL.md` in the NOW checkout, with `tests/AGENTS.md`, `tests/STRATEGY.md` and `docs/diataxis/reference/coding_standards/integration_test_standards.md`. Where the skill says "fixed or reported", report, with the fix you propose.
>
> Scope: the Rust tests in `tests/http/`, `tests/storage/`, `tests/bootstrap/`, `tests/llm/` and `src/**/*_tests.rs`, `src/test_support/`. Diffs: the `t-*.patch` files.
>
> Main task, **loss:** go through the Rust lines of `inputs/deleted-tests.txt` file by file. Skip helpers that only set up a test. A line that says "name also at head in" is most often a moved or renamed file: confirm the move, then go on.
>
> For each deleted test, find the behaviour it checked, in the production code at NOW, and whether a test at NOW still checks it. Report each behaviour that lost its only test, with the commit that deleted it and the reason its record gives. A behaviour on the exception list of `tests/STRATEGY.md`, or one that a spec scenario reaches, is covered.
>
> Also report the disabled-test forms the skill names, tests that cannot fail, and tests that check the same behaviour twice.

## Test police: browser tests, guardrails and tooling

Role `implementer`.

> Read `<RUN>/BRIEF-COMMON.md` first. Write your report to `<RUN>/reports/test-police-browser-guardrails.md`. REPORT ONLY: change no file except your report. Then read and follow `.agents/skills/test-police/SKILL.md` in the NOW checkout, with `tests/AGENTS.md` and `tests/STRATEGY.md`. Where the skill says "fixed or reported", report, with the fix you propose.
>
> Scope: `tests/browser/`, `tests/infrastructure/`, `tests/test_utils/`, `tests/helpers/`, and the Python tests in `scripts/tests/`.
>
> Main task, **loss:** go through every line of `inputs/deleted-scenarios.txt`, and the browser and guardrail lines of `inputs/deleted-tests.txt`. For each deleted scenario or check, find the behaviour it checked and whether a test at NOW still checks it. When its record says it repeats another scenario, read that scenario and say whether the claim is true. Report each behaviour that lost its only test.
>
> Also report:
>
> - guardrail rules that the window deleted or weakened.
> - rules that cannot fail, because they scan no files or their allow-list covers everything.
> - browser waits that hide failures, such as fixed sleeps and retries.
> - Python tests that mock so much that they cannot fail.
