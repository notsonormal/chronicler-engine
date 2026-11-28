# Draft groups of the candidate ideas

A draft, for the owner to correct. It groups every idea of [the full list](candidate-ideas.md) into 30 groups. Each of the 191 ids is in exactly one group, and no idea is dropped. The groups are in no order of value. "Researched" counts the ideas that tickets 03 to 06 covered.


## Review

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 1 | Second opinions on a change | A second model family or a fresh session checks the work or confirms review findings. | 5 | 2 | W-1, W-2, W-6, W-9, W-75 |
| 2 | How the owner reads a change | Read the doc and spec diff first, line comments, stop reading every line for trusted work, the author reviews first. | 4 | 1 | W-3, W-7, W-8, W-10 |
| 3 | Agent self-review and review reports | A bug-review pass before done, two or three draft passes, a review report with reproductions. | 3 | 0 | W-5, V-1, V-2 |

## Tests and proof

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 4 | Proof that a change works | The agent runs the change itself and keeps the evidence: demo documents, screenshots, videos, contact sheets. | 10 | 2 | W-4, W-15, W-16, W-17, W-18, W-19, W-20, W-21, W-26, W-66 |
| 5 | Test-first and failing proofs | See each test fail first, red/green prompts, never weaken a test, test the checker itself. | 5 | 1 | W-11, W-12, W-13, V-7, V-15 |
| 6 | Session start | Run the tests first in each session, and a start hook that sets up the toolchain. | 3 | 1 | W-14, W-27, W-47 |
| 7 | Browser-driven UI testing | Playwright smoke runs on phone and desktop sizes, a debug API for scripted playthroughs, random browser exploration. | 5 | 0 | W-24, W-25, V-10, V-17, W-65 |
| 8 | Recorded and replayable runs | Recorded HTTP cassettes, replayable input clips, saved counterexamples, fixed seeds, a nightly run. | 5 | 1 | W-22, W-23, V-12, V-13, V-14 |
| 9 | What earns a test its place | A test only for a bug a user would meet, real services over mocks, extend journey tests. | 4 | 0 | V-4, V-5, V-6, V-9 |
| 10 | Property tests | Laws that hold for all inputs (proptest), and tests generated from contract files. | 2 | 1 | V-3, V-16 |
| 11 | Untrusted input to the app | Malformed input is refused and changes nothing, validating parsers for stored data, a checked sender. | 3 | 0 | V-11, V-40, V-41 |

## Specs and models

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 12 | Spec text tied to code and tests | Warn when a quoted spec sentence changes, citation lines on tests, prose and formal rule as one. | 6 | 1 | V-8, V-18, V-19, V-37, V-38, V-39 |
| 13 | A record of what the owner signed off | A ledger of reviewed rules that only the owner clears, and a table of what a green check means. | 4 | 0 | V-20, V-32, V-36, V-43 |
| 14 | Gate model checks | A Job always ends, the writer-call bound, coverage of every guard, a trace driver, steering the search. | 6 | 3 | V-21, V-22, V-23, V-24, V-34, V-46 |
| 15 | Modelling techniques | Naming rules by role, secrets by type, refinement, opaque judgements, a lossy-network model, anti-cheat on proofs. | 10 | 0 | V-25, V-26, V-27, V-28, V-29, V-30, V-31, V-33, V-35, V-42 |
| 16 | Adopt VibeStack itself | Code generated from the model, Quint, the TypeScript stack, Studio, the template. | 6 | 0 | V-44, V-45, V-67, V-77, V-78, V-86 |

## Games

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 17 | Agent playtests and game balance | Overnight simulated playtests, AI-against-AI matches, LLMs that play through a tools plugin, playtests that find stuck quests. | 6 | 0 | W-30, W-31, W-32, W-36, W-37, W-42 |
| 18 | How he builds games | Ask for qualities not features, a deterministic simulation, every version playable, live previews, image generation. | 8 | 0 | W-33, W-34, W-35, W-38, W-39, W-40, W-41, W-43 |

## Agent rules

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 19 | Shape of agent instructions and skills | A minimal AGENTS.md, small skills trimmed by hand, the ownership sentence, a map of where each doc is. | 10 | 0 | W-44, W-46, W-48, W-49, W-50, V-47, V-48, V-62, V-63, V-68 |
| 20 | Lessons turned into rules | Update the instructions after each mistake, encode a repeated lesson as a check, fix root causes, zero tolerance for smells. | 5 | 0 | W-45, W-97, V-54, V-55, V-58 |
| 21 | Agent conduct rules | Restate the goal, act without asking for reversible work, candour, one code path, no comments, type rules, a fixed stack. | 11 | 0 | W-82, V-49, V-51, V-52, V-53, V-56, V-57, V-59, V-60, V-61, V-64 |
| 22 | When the agent stops and what it reports | Give up after five rounds on one failure, a fixed report order, the owner steers mid-run. | 3 | 0 | V-65, V-66, W-88 |

## Git and the build

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 23 | Commit history, branches and session records | A model trailer, why-first bodies, links to the agent session, transcripts, PRs, async branches, a develop branch. | 11 | 1 | W-51, W-52, W-53, W-54, W-55, W-56, W-57, W-58, W-59, W-101, V-69 |
| 24 | Release and packaging checks | A clean-install test, dependent projects' tests, a check that generated docs are current, version checks. | 5 | 1 | W-60, W-61, W-62, W-63, V-84 |
| 25 | The build runner | Quick and full tiers, a report with a next step, caching, receipts, doctor, process groups, lint ratchets, unused-code checks. | 12 | 0 | V-70, V-71, V-72, V-73, V-75, V-76, V-79, V-80, V-81, V-82, V-83, V-85 |
| 26 | Agent-first tools | CLIs whose --help works like a skill, tools the agent builds for itself, fetch raw source, local references. | 7 | 0 | W-64, W-85, W-86, W-87, W-92, W-93, V-74 |

## Safety, models and planning

| # | Group | What it covers | Ideas | Researched | Ids |
|---|---|---|---|---|---|
| 27 | Permissions and safety | Commit approval, the destructive git denies, sandboxes and budgets, deny edits to tool-owned files, supply chain. | 5 | 2 | W-67, W-68, W-69, V-87, V-88 |
| 28 | Models, delegation and cost | Cheaper subagent models, effort levels, spend tracking, parallel and async agents, scouts and speculative prompts. | 10 | 0 | W-70, W-71, W-72, W-73, W-74, W-76, W-77, W-89, W-90, W-91 |
| 29 | Plan before code | A design doc or problem file first, research then critique, ask who it is for, sketch two designs, build from working examples. | 10 | 0 | W-28, W-29, W-78, W-79, W-80, W-81, W-83, W-84, V-50, V-89 |
| 30 | The owner's understanding | Walkthroughs and explanations against cognitive debt, the owner keeps high-level design, risk lanes, no unedited agent prose. | 7 | 0 | W-94, W-95, W-96, W-98, W-99, W-100, W-102 |
