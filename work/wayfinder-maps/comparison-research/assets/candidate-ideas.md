# Every candidate idea from the Willison and VibeStack sources

This is the unfiltered list for ticket 08 of the comparison-research map. It ranks nothing, scores nothing and drops nothing. The owner picks from it. A practice that Chronicler already has, or has in a stronger form, is still listed, with what a source says about it.

## Commits read

- Vault `/workspace/mrn-wiki` at `4c2376b1c6b52f8a91c3d17946a26ee6e6d35fe0` ("fix: 7 releases spanned 17 days, not 18"). `git fetch` left `origin/main` at the same commit, so the vault did not move.
- Chronicler checkout at `aa715e6f`. This ticket did not research Chronicler. The "Chronicler today" column only repeats what a source says, with the commit that source read: `4baba0a` (the report and the two wiki pages), `e42069c` (packs of tickets 01 and 02), `1fa05a1c` or `aa715e6f` (packs of tickets 03 to 06).

## Counts

191 ideas: 102 with a `W-` id (Willison) and 89 with a `V-` id (VibeStack).

| Source group | Ideas |
|---|---|
| Willison research report or Willison wiki page (WR, WP) | 67 |
| Other Willison vault pages and the raw articles | 32 |
| VibeStack wiki page, entity page, raw articles and research session | 87 |
| Research packs of this map only (extras that reached no ticket) | 5 |

An idea is counted once, under the first group in the table that its Source cell cites. Many rows cite more sources.

| Dropped by | Ideas |
|---|---|
| `ticket 03` | 5 |
| `ticket 04` | 6 |
| `ticket 05` | 1 |
| `ticket 06` | 5 |
| `page` | 111 |
| `coordinator` | 49 |
| `researcher` | 14 |

How the "Dropped by" value is chosen:

- `ticket NN`: a research ticket of this map covered the idea. The ticket's recommendation is in the "Stated reason" column. A ticket covering an idea does not mean it was dropped; the column name comes from the ticket.
- `page`: the idea is in a source the wiki page was built from (the Willison report, or the VibeStack sources), and the page does not name it anywhere. The place it was dropped is the page's take list: "What transfers" (WP:82-110) or "Take" (VP:35-71).
- `coordinator`: the coordinator built tickets 01 to 06 only from the take lists. So this value marks an idea that the page names outside its take list (for example "Where the repo is clearly ahead" WP:63-80, "Leave" VP:80-93 or "Not checked" VP:95-100; the Stated reason cell quotes the line when there is one), or an idea that sits only in a vault page or raw article that no ticket opened (the game pages, `entities/showboat.md`, `entities/simon-willison.md`, the inflection and Fable 5.2 pages, and the raw articles).
- `researcher`: a research pack of this map names the idea, as a difference, an open question or an extra finding, and no ticket took it up. The Source cell names the pack line.

## Source keys

Vault paths are relative to `/workspace/mrn-wiki`. Pack paths are relative to this folder.

| Key | Path |
|---|---|
| WR | `raw/research-sessions/2026-11-27-willison-dev-workflow/report.md` (the five `axis-*.md` files are slices of it, so its line numbers stand for them) |
| WP | `comparisons/chronicler-engine-vs-willison-workflow.md` |
| GDv | `concepts/vibe-game-development.md` |
| LI | `concepts/llm-inflection-points-willison.md` |
| BD | `entities/battle-drones.md` |
| RH | `entities/raccoon-heist.md` |
| SB | `entities/showboat.md` |
| SW | `entities/simon-willison.md` |
| FQ | `queries/willison-fable-5-2-productivity-check.md` |
| A-bd | `raw/articles/simonwillison-battle-drones-2026-10-20.md` |
| A-cr | `raw/articles/simonwillison-chartroom-datasette-showboat-2026-02-17.md` |
| A-li | `raw/articles/simonwillison-llm-inflection-points-2026-11-24.md` |
| A-mb | `raw/articles/simonwillison-mysterious-beeps-2026-11-09.md` |
| A-mm | `raw/articles/simonwillison-moonlight-mayhem-2026-08-07.md` |
| A-rh | `raw/articles/simonwillison-raccoon-heist-fable-5-2026-08-05.md` |
| A-sr | `raw/articles/simonwillison-showboat-and-rodney-2026-02-10.md` |
| A-vg | `raw/articles/simonwillison-vibe-game-development-2026-10-28.md` |
| VP | `comparisons/chronicler-engine-vs-vibestack.md` |
| VE | `entities/vibestack.md` |
| VA | `raw/articles/lalalune-vibestack-2026-11-28.md` |
| VT | `raw/articles/x-shawmakesmagic-robertpenner-vibestack-2026-11-27.md` |
| VS/ | `raw/research-sessions/2026-11-28-vibestack/` (files `SPEC.md`, `AGENTS.md`, `CONTRIBUTING.md`, `skills/sync-SKILL.md`, `skills/prove-SKILL.md`, `api-github-releases.json`, `api-github-tree.json`) |
| RW | [research-willison-workflow.md](research-willison-workflow.md) (ticket 02) |
| RRI | [research-willison-review-ideas.md](research-willison-review-ideas.md) (ticket 03) |
| RPI | [research-willison-process-ideas.md](research-willison-process-ideas.md) (ticket 04) |
| RV1 | [research-vibestack.md](research-vibestack.md) (ticket 01) |
| RSD | [research-vibestack-spec-drift.md](research-vibestack-spec-drift.md) (ticket 05) |
| RMC | [research-vibestack-model-checks.md](research-vibestack-model-checks.md) (ticket 06) |

## Review

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-1 | After the review subagents report, a judge from a different model family confirms or refutes each P1/P2 finding in a fresh session, from the frozen bundle, without the other reviewers' reasoning. | WR:1029; WR:981-982 (matrix rows 9, 10); WP:84-88 ("the practice behind his best catches"); WR:817 (a fresh Fable session confirmed GPT-5.5's two P1 findings); WR §3.1 (fresh, experiment-backed confirmation as the answer to reviewers that oscillate) | `4baba0a`: four routine reviewers, all Anthropic; four `judge-*` roles "not referenced by any skill" (WR:981). `1fa05a1c`: "0 judge delegates in the week's 86" (ticket 03 answer) | ticket 03 | RRI:52 "Adopt, in the narrow form above: judges confirm P1 findings only" (a recommendation, not a decision) |
| W-2 | Make cross-model review a habit for all work, not only for confirming findings: the best Anthropic model reviews OpenAI's work and the reverse. His prompt: "Review changes since the last RC. Also confirm that the changelog is up-to-date." | WR:264; WR:325 (catalogue row 22, Rule); WR:817; WR:921 | `4baba0a`: reviewers all `claude-opus-5-5` or Sonnet 5.5 (WR:921) | ticket 03 | Ticket 03 took only the confirmation form (W-1). RRI:52 rejects "any version that gives the judge the reviewers' reasoning or lets it raise new findings" |
| W-3 | The human reads the spec and documentation diff first, then the code. "reviewing the documentation edits first is an excellent way to build an initial understanding of what has changed." | WR:324 (row 21, Rule); WR:821; WR:984 (row 12); WR:1035; WP:106-108 | `4baba0a`: agent edits `docs/specs/` at step 8; "No human review order is stated" (WR:984) | ticket 03 | RRI:96 "Adopt. It is one sentence in each of two skills" |
| W-4 | A user-visible change lands with executed evidence (commands run, before/after shots) in a kept place such as the ticket's `assets/`, not the git-ignored `tmp/`. | WR:979 (row 7); WR:1032; WP:97-99; SB:146-153 | `4baba0a`: `chronicler-ui-investigator` saves to `tmp/`; screenshots committed ad hoc; "No convention ties evidence to landing a change" (WR:979). `aa715e6`: 80 tracked PNG files under `work/` (ticket 03 comment) | ticket 03 | RRI:81 "Adopt, limited to UI and other render-visible changes … Defer … the `AGENTS.md` hook" |
| W-5 | An agent writes a review report that says every finding was checked against the code and the worst ones reproduced end to end, and commits it to the repo (sqlite-utils `fable-review-4.0rc1.md`, 375 lines, verdict "do not tag stable yet", deleted the same day). | WR:819; WR:923; WR §1.5 | `4baba0a`: "Findings reported to user; not committed (per step 12 text)" (WR:923) | page | none stated. WR:923 calls it "Partial overlap" |
| W-6 | Run one review prompt in two models from different vendors, as independent reviews (sqlite-utils 4.0). | WR:983 (row 11); WR:922 | `4baba0a`: 4 subagents on a frozen `tmp/review/` bundle (WR:983) | page | WR:983 fit cell: "Overlap in intent … C's fan-out is more structured, W's is cross-model" |
| W-7 | Do the final human review in the GitHub PR interface on a laptop, and leave line comments when needed ("Too much detail here." on datasette PR #3104, which the agent then acted on). | WR:326 (row 23, Rule); WR:985 (row 13); WR:1002; WR §1.5 | `4baba0a`: "Owner reviews; the depth is not recorded" (WR:985) | page | WR:985 fit cell: "Neither does it; W says so openly" |
| W-8 | Stop reading every line for task shapes you trust. Treat a trusted agent like another team's service, "a semi-black box", and name the risk: "normalization of deviance". | WR:344; WR:356; RW:19; RW:58 (D1) | `e42069c`: "lacks a written statement of human reading depth" (RW:58) | researcher | none stated. RW:83 open question 2: "Only the owner can say how much of each diff he reads" |
| W-9 | Start a fresh session with "Review changes made today" to seed it from git history. | WR:225; WR:319 (row 16, Rec) | not checked | page | none stated |
| W-10 | The author of a change owns its first review. "Don't file pull requests with code you haven't reviewed yourself." "Several small PRs beats one big one." Review the agent's PR description too, and attach evidence: notes on how it was tested, screenshots, video, demo links. | WR:221; WR:317 (row 14); WR:823 | `e42069c`: `AGENTS.md` "Do a one-step review of the diff"; `code-review` skill (RW:48, A8) | page | none stated. RW:48: "The scope differs: his rule is about PRs to collaborators" |
| V-1 | A parallel bug-review skill looks for bugs, leaks and state or rendering faults that the checks cannot see. Work is done only after it runs (whole change or diff only), every P0/P1 is resolved, and check, lint and analysis are green after the last fix. | VS/AGENTS.md:118, 404-409; VS/api-github-releases.json (PR #274 "Add parallel bug-review skill, AGENTS.md finish gate") | not checked | page | none stated |
| V-2 | "The first version is a draft. Review it two or three times against these points." A compact pass rereads the code for needless branches, try blocks and wrappers. | VS/AGENTS.md:165-166, 188-189 | not checked | page | none stated |

## Tests and evidence

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-11 | A mechanical red proof: for each new or changed test, break the behaviour, run the test, see it fail, revert, and keep the failing output in the review bundle. | WR:1030; WR:974 (row 2); WP:89-93; WR:1021 | `4baba0a`: `tdd` skill and "Test-First Philosophy" deleted 2026-11-01 (`087f6a0`) (WR:974). `aa715e6`: no rule replaced it (ticket 04 answer) | ticket 04 | RPI:99 "defer. The gap is real, but ticket 23 owns it" |
| W-12 | Use the five-word prompt "Use red/green TDD" as a shorthand for test-first work: "It's important to confirm that the tests fail before implementing the code". | WR:229; WR:305 (row 2, Rec); WR:811; A-sr:152-162; WR §5A (`uv-tdd` skill "watch it fail… watch the test pass") | `e42069c`: no rule file requires red/green order (RW:29, axis 3; RW:61, D4) | coordinator | WP:89-93 keeps only the proof: "put the *proof* back without the skill". WP:134-135 records Kent Beck's "with stubbornness" result |
| W-13 | When manual testing finds a bug, tell the agent to fix it with red/green TDD. | WR:240; WR:307 (row 4, Rule) | not checked | page | none stated |
| W-14 | Start every session against an existing project with "First run the tests", to get a baseline and show the agent how to run the gate. | WR:231; WR:304 (row 1, Rule); WR:973 (row 1); WR:1031; WP:94-96; RPI:160-166 (narrow variants: `--no-browser --no-fmt` with "report, do not fix", or `python build.py clippy`) | `4baba0a`: "No session-start trigger" (WR:973). `aa715e6`: `--no-browser` median 127.9 s, and the command rewrites tracked docs and prunes worktrees (ticket 04 answer) | ticket 04 | RPI:160 "reject as written" |
| W-15 | Agentic manual testing: the agent exercises the change itself with `python -c` on edge cases, `curl` against a dev server, and a browser (Playwright, Rodney, agent-browser). Scratch files go in `/tmp` so they are never committed. "Once the tests pass, start a development server and exercise the new feature using curl." | WR:233-238; WR:306 (row 3, Rule); WR:809; WR:978 (row 6); A-sr:164-168 | `4baba0a`: `chronicler-ui-investigator` on demand and a browser tier; "no explicit 'exercise it by hand' step in the landing workflow" (WR:978); `python -c`/curl rule "not grepped exhaustively" (WR:916) | page | WR:978 fit cell: "Overlap" |
| W-16 | Code proven to work needs two proofs, "Neither is optional": a manual check, and an automated test that "should fail if you revert the implementation". "Don't be tempted to skip the manual test because you think the automated test has you covered". | WR:260; WR:318 (row 15, Rule); WR:361 | `e42069c`: tests tied to scenarios; `correct` skill proves each new check "fails on a real past mistake" (RW:61, D4) | page | none stated |
| W-17 | Put a validation mechanism in every prompt: "Coding agents always work best if they have some kind of validation mechanism". | WR:308 (row 5, Rule) | not checked | page | none stated |
| W-18 | Showboat demo documents: the agent builds a Markdown file with `init`, `note`, `exec` and `image`, where `exec` records the real command and its output, "designed to discourage the agent from cheating". The shape can be copied without the tool. | WR:238; WR:309 (row 6, Rule); WR:805; WR:918; SB:13-49, 129-142, 150-153; A-sr:47-71 | `4baba0a`: "No counterpart in chronicler to command-output-capturing demos" (WR:918); nearest are `chronicler-ui-investigator`, `lavish`, `show-me` and "Ask for proof of work, not a summary" (SB:146-153). `e42069c`: `scripts/trial.py` writes a reading pack (RW:50, A10) | ticket 03 | Covered as the "executed evidence" idea (W-4). RRI:81 "the text record first and the shot second" |
| W-19 | A check that cannot pass is worse than no check: Showboat `verify` compares output as an exact string and skips images, so any timestamp, port or model reply fails it, and he does not trust it. "an unmatched pending `verify` is worse than none, because it looks like a gate". The known hole is that agents edit the demo file directly (showboat issue #12). | SB:51-74; A-sr:47-71, 101 | not checked | coordinator | none stated (no ticket opened `entities/showboat.md`) |
| W-20 | The agent records a video demo of its work with a `shot-scraper` storyboard. | WR:262; WR:310 (row 7, Exp) | not checked | page | none stated |
| W-21 | The agent makes a contact-sheet image to show its work at a glance. | A-bd:278-280 | not checked | coordinator | none stated |
| W-22 | Recorded-HTTP cassettes and snapshot tests (`pytest-recording` with 12 cassette files, `syrupy`) in llm. | WR:815; WR:920 | `4baba0a`: "no cassette equivalent found (only Cargo.toml was grepped)" (WR:920) | page | none stated |
| W-23 | Ask the agent "what's a good way for me to test this?" and build a known-input mode (clap mode), recorded clips with timestamps that can be replayed, and a human label on the real event ("This is the mystery beep"). | A-mb:84-98 | not checked | coordinator | none stated |
| W-24 | The agent smoke-tests in Chromium with Playwright and takes desktop and mobile screenshots. It caught real bugs: an invisible raccoon on mobile, a 2× canvas on real phones, an invisible div that swallowed taps. | A-rh:102, 192-198; RH:29-31 | not checked | coordinator | none stated |
| W-25 | Put a debug API into the app (`window.__rh` with teleport, state and `debug()`) so Playwright can drive scripted playthroughs on several viewports. The fixed flows become regression tests. "desktop DPR-1 tests masked it completely". | A-rh:178-198 | not checked | coordinator | none stated |
| W-26 | An agent that reviews its own screenshots still misses defects: Codex missed a giant floating eyeball sphere, and a human question fixed it ("Why do the raccoons have huge black spheres on them?" then "Fix it"). | A-mm:34-42; RH:46-47 | not checked | coordinator | none stated |
| W-27 | Telling the agent how to run the tests signals that tests matter, and a clean suite with good patterns leads the agent to write good tests. | A-sr:152-162 | not checked | coordinator | none stated |
| V-3 | Law-Driven Development: write laws first, as properties that hold for all inputs, because unit tests are "just examples". In Rust, `proptest` on pure domain functions (parsers, state-update arithmetic, budget counting). | VP:73-78; VT:39-45; VE:80-89 | `aa715e6`: `proptest` in one file, one block and 7 tests (ticket 06 answer) | ticket 06 | RMC:292-297 "Adopt for `HistoryCut` only … Defer the other rows" |
| V-4 | A test earns its place only when its failure is a bug a user would meet and nothing else catches. Never a test: what the spec proves, strings, labels, markup, snapshots, screenshots ("no test compares pictures"), or that a function was called. | VS/AGENTS.md:313-322; VS/CONTRIBUTING.md:383-398 | `e42069c`: "Tautological tests are considered harmful"; a unit test lives in only three places (RV1:62, a match) | page | none stated |
| V-5 | Test against real services. Fake only what costs money, cannot be undone or cannot run locally, once, at the network boundary. "No mocks of your own code." | VS/AGENTS.md:327-332; VS/api-github-releases.json (PR #126 "not a mocked tokens.json") | not checked | page | none stated |
| V-6 | Before adding a test or a file, search the citations and extend an existing journey test. "A bug worth keeping fixed becomes a step of the journey it broke." | VS/AGENTS.md:313-322, 333-337; VS/SPEC.md:583-622 | not checked | page | none stated |
| V-7 | Never weaken a test to pass. The agent may propose deleting a test and lists it in its report, but never deletes one itself. | VS/AGENTS.md:346-348; VS/skills/sync-SKILL.md:107-124 | not checked | page | none stated |
| V-8 | Each test and shell file carries a citation line that names a spec heading. The check fails on an uncited test or a missing heading, notes a spec with no test, and lists code that cites a changed rule. | VS/AGENTS.md:369-378, 390-392; VS/SPEC.md:30; VA:270 | `e42069c`: `validate_feature_spec.py` fails on a gap, an orphan or an untagged test (RV1:61, a match). `4baba0a`: WR:975 "C is ahead" (against Willison) | page | none stated |
| V-9 | A test that reaches only generated code fails, because it restates what the spec proves. | VS/AGENTS.md:379-381; VS/SPEC.md:30 | not checked | page | none stated |
| V-10 | Random browser exploration (Bombadil): clicks, typing, scrolls and reloads in a real browser, checking properties in every state. Defaults: no uncaught exception, no console error, no HTTP error. A broken run is saved and replayed first. Nightly runs explore afresh. | VS/SPEC.md:583-622; VE:33-40 | not checked | page | none stated |
| V-11 | Feed the app malformed input (an unknown event type, `1.5`, `2^53`, missing or extra fields, fields that change on reread). It must refuse each and change nothing. | VS/SPEC.md:534-567; VE:56-65 | not checked | page | none stated |
| V-12 | Shrink every disagreement, save it under `test/counterexamples/`, replay it first on every later run, and commit it as a regression. Never edit a recorded trace or saved counterexample to pass. | VS/SPEC.md:569-574; VS/skills/sync-SKILL.md:76, 82; VE:56-65; VP:64 | not checked | ticket 06 | Part of VP item 4. RMC:237-243 "Reject" the driver |
| V-13 | Seeded, reproducible checks: fixed seeds and budgets in one profile file (normal 1,000 values seed 1, nightly 20,000 seed 2). A failure prints its seed and a replay command. | VS/SPEC.md:662-667; VS/CONTRIBUTING.md:356-371 | not checked | page | none stated |
| V-14 | A nightly run with a larger profile and fresh exploration. Its saved counterexamples become a pull request. | VS/CONTRIBUTING.md:434-436; VS/SPEC.md:583-622 | not checked | page | none stated |
| V-15 | Test the checker: build scratch projects, break one thing at a time, and assert which stage catches each. Add a case for each new kind of mistake caught. | VS/CONTRIBUTING.md:101-103; VS/AGENTS.md:410-413; VS/skills/prove-SKILL.md:155-164 | `e42069c`: verify-gate has 25 mutants that each must break a named rule (RV1:63, a match) | page | none stated |
| V-16 | Generate property tests from schema or contract files. A generated test asserts the contract, never a recorded result. | VS/AGENTS.md:366-368; VS/CONTRIBUTING.md:383-398 | not checked | page | none stated |
| V-17 | Wait for the real event, not a fixed sleep ("Wait for Studio to hear the specs on disk, not for 600 ms"). | VS/api-github-releases.json (PR #114) | not checked | page | none stated |

## Specs and models

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| V-18 | Fingerprint the `docs/specs/` sentence each TLA+ rule quotes, and warn when it moves ("spec moved under rule X"). | VP:37-44; VE:67-70 | `1fa05a1c`: verify-gate hashes 53 Rust functions and no spec text; the drift happened twice (ticket 05 answer) | ticket 05 | RSD:134 "Adopt shape 1: a text search of each quoted fragment, as a warning". RSD:138 "Answer ticket 105 first" |
| V-19 | Extend the same text tie to other places that quote a spec: the 611 `SCENARIO` tags (a reworded scenario passes every tier), the `spec:` facts in `diagrams/scenarios.mjs`, and invariant sentences in `docs/diataxis/reference/`. | RSD:118-123; RSD:148 (question 7) | `1fa05a1c`: tags checked by number only (RSD:120) | researcher | none stated ("reported, not designed", RSD:118) |
| V-20 | A review ledger: `spec/lock.json` fingerprints each rule's prose, its formal half and every definition it relies on. The review lists every dependent rule ("model changed through …"). Only a human `accept` clears it, all or nothing, and only after reading that prose and formal half "say the same thing". | VS/SPEC.md:456-491; VE:67-70, 100-103; VS/AGENTS.md:131-136; RV1:75 (D4); RV1:94 (open question 3) | `e42069c`: "none. The commit approval is verbal in the session" (RV1:75) | researcher | none stated. RV1:94: "The pack gives both facts and no view" |
| V-21 | Add the liveness rule "a Job always ends" with `~>` and `WF_` fairness, LLM calls weakly fair at most. Declare fair only "the events the property waits on … and no others". | VP:46-52; VS/SPEC.md:429-452 | `aa715e6`: the rule does not hold; a cut Job can loop in writer calls (ticket 06 answer) | ticket 06 | RMC:130-136 "Defer … it should be its own ticket with the three repairs" |
| V-22 | Put the writer-call bound into the gate model whatever the liveness decision, because the model allows an unbounded loop the code cannot take. | RMC:308-309 (question 4) | `aa715e6`: "The writer-call loop is unbounded in the model" (RMC:79) | researcher | none stated |
| V-23 | Witness goals and guard coverage: fail when a "sometimes" goal is never reached or a guard never allows its event, because "always rules alone are satisfied by a system that does nothing". In TLC, `-coverage`. | VP:54-59; VS/SPEC.md:408-415 | `aa715e6`: 10 fixed scenario paths; `-coverage 1` works in 2.0 s (ticket 06 answer) | ticket 06 | RMC:188-192 "Adopt the cheap half, and defer the rest" |
| V-24 | A language-neutral conformance driver: a process answers reset and event lines with state lines, so generated paths run against the real gate. | VP:61-71; VS/SPEC.md:534-567; VE:56-65 | `aa715e6`: no read seam carries the holder (ticket 06 answer) | ticket 06 | RMC:237-243 "Reject". VP:65-66: ticket 04 rejected "a test generator only (F)" and "trace validation with TLC in the build (G)" |
| V-25 | A rule's role comes from its definition name: `alwaysX` invariant, `stepX` per step, `sometimesX` reachable, `leadsToX` liveness, `lawX` for all values, `canX` guard, `refines…` refinement, `Secret…` types. | VE:42-48; VS/SPEC.md | not checked | page | none stated |
| V-26 | Refuse near-miss names of the naming rules ("alwayspaid", "CanPay"), so a typo cannot silently drop a rule. | VS/SPEC.md:180-192 | not checked | page | none stated |
| V-27 | Track secrets by type: a `Secret…` value cannot flow to a public place, `declassify…` is the only way out, and the review flags it. The shell keeps secrets out of logs. | VS/SPEC.md:306-320; VE:42-48 | not checked | page | none stated |
| V-28 | Refinement: map the state onto an imported machine, with an obligation on the initial state and every transition. | VS/SPEC.md:324-344 | not checked | page | none stated |
| V-29 | Model a judgement as an opaque function whose laws are assumed, not proved, and simulate it as random tables that satisfy the laws. | VS/SPEC.md:282-302; VE:42-48 | not checked | page | none stated |
| V-30 | A reusable lossy-network model (loses, repeats, reorders messages) that specs import. | VS/SPEC.md:201-219 | not checked | page | none stated |
| V-31 | Guard every partial operation: index, missing key, zero divisor. | VS/SPEC.md:371-375 | not checked | page | none stated |
| V-32 | When a proof fails but simulation passes, a reachability fact is unstated: write it as a rule. Accepting "simulated only" is "the user's decision, never the agent's", and that acceptance is fingerprinted. | VS/SPEC.md:416-421; VS/skills/prove-SKILL.md:15-31; RV1:73 (D2) | `e42069c`: TLC checks one concurrency model (RV1:73) | researcher | none stated |
| V-33 | Model hygiene: keep simulation bounds out of guards, and compute a value once instead of repeating folds. | VS/SPEC.md:422-425 | not checked | page | none stated |
| V-34 | Spec authors steer the search: example paths to a goal (`eval_witness_…`), arguments a guard must refuse (`eval_refuse_…`), sample values per parameter, event weights, and a bound on liveness. | VS/SPEC.md:117-123; VE:50-54 | not checked | page | none stated |
| V-35 | Anti-cheat on proofs: the proof grammar refuses `assume`, `axiom` and trust words; an audit refuses anything assumed; annotations come from an allow-list. A lemma resting on an unproved one is marked. The prover works to a fixed resource limit, not a time limit, "so the answer does not depend on the machine". | VS/skills/prove-SKILL.md:35-44, 62-92, 189-192 | not checked | page | none stated |
| V-36 | Record each rule a check forced as "Discovered by simulation:" or "Discovered by the proof:", with what went wrong without it. These need the person's confirmation most. | VS/skills/sync-SKILL.md:99-102, 107-124 | not checked | page | none stated |
| V-37 | Prose and formal half are two statements of one rule; neither is senior, and "the half that changed last" is meant. Examples show rules whose prose promised more than their formal half checked. | VS/skills/sync-SKILL.md:94-95; RV1:30; VS/api-github-releases.json (PR #68) | not checked | page | none stated |
| V-38 | Spec format: stories as `##` headings, rules as `###` headings holding "one checkable sentence", each with its formal block underneath. | VE:33-40; VS/SPEC.md:69 | not checked | page | none stated |
| V-39 | Every generated definition carries a doc comment that names its rule and spec line. | VS/SPEC.md:507-508 | not checked | page | none stated |
| V-40 | Data from outside or from storage enters only through validating parsers ("never by trusting stored JSON"), and the parser returns a fresh copy. | VS/SPEC.md:512-521; VS/CONTRIBUTING.md:144-149; VS/AGENTS.md:274-309 | not checked | page | none stated |
| V-41 | An event carries its sender (`by`), and the shell must check that sender is authenticated. | VS/SPEC.md:161-167 | not checked | page | none stated |
| V-42 | Spec size and scope: one spec per area, a few hundred lines; "The spec covers the rules, not the plumbing"; prove against definitions, not imports. | VS/SPEC.md:626-631, 656-658 | not checked | page | none stated |
| V-43 | A table of what a green check means: proved, simulated only, model-checked within bounds, runtime-tested, or not verified. | VS/CONTRIBUTING.md:400-411 | not checked | page | none stated |
| V-44 | Generate the code from the model, so the spec is executable: rules become guards, postconditions and proofs, and `replay` compares the generated code with the model. | VP:82-84; RV1:72, 74 (D1, D3); VE:33-40 | `e42069c`: Gherkin specs tied to tests by tags; code not derived from them (RV1:72) | coordinator | VP:82-84 "Making the model the source would invert the architecture" |
| V-45 | Port the gate model to Quint. | VP:85-86 | `4baba0a`: TLA+ with TLC (VP:25-26) | coordinator | VP:85-86 "You'd lose exhaustive TLC, the `/statechart` diagrams … and 24 mutants" |
| V-46 | Try VibeStack's `specs-only` mode with a `driver:` script in a repo without TypeScript. | VP:97; VA:136, 177 | not checked | coordinator | VP:97 "Vibestack was read, not run" |
| W-28 | A large living design spec in the repo instead of a long `AGENTS.md`: battledrones `DESIGN.md` (2,740 lines, 58 revisions) with "Design pillars" and a "Locked-in decisions" table, plus sibling design docs. | WR §1.1 | not checked | page | none stated |
| W-29 | Spec or TODO files as progress trackers in new projects (`spec.md` with markdown TODO lists in `uv-tdd`). | WR:975 (row 3); WR:927; WR §5A | `4baba0a`: `validate_feature_spec.py`, 574 scenarios (WR:975) | coordinator | WP:69-70 "His spec files are TODO lists. `validate_feature_spec.py` is stricter" |

## Game development and playtesting

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-30 | Simulated playtests at scale: "This game isn't fun enough yet. Make it a LOT more fun." An overnight run of 1,000+ simulated playtests was used to rebalance and add features. | WR:827; WR:930; A-bd:144-150, 174-176; BD:29; GDv:23-26, 59-60; LI:56-60 | `4baba0a`: "No counterpart found (not searched)" (WR:930) | page | none stated. WR:930 overlap cell: "Unknown" |
| W-31 | An AI-vs-AI mode to watch the game without playing it, and balance numbers from 1,200 such matches (undecided after 25 minutes fell from 14% to 0.9%; wins from 800+ scrap behind rose from 24% to 46%). | A-bd:120, 174-176; BD:27, 38-40 | not checked | coordinator | none stated |
| W-32 | Agent battles: LLMs play the game through a tools plugin, which pauses every five seconds so they can read the state and give orders. Matches are recorded and replayed, with a separate replay debug viewer that accepts copied match JSON. | A-bd:260-264, 350; BD:33, 48-49; A-vg:126 | not checked | coordinator | none stated |
| W-33 | Ask for qualities, not features: "Think hard about how to make sure it is both fun and beautiful", "surprise and delight the user frequently", "make it really good", "a plot that isn't too cliche". | GDv:57-58; A-vg:60, 96-100, 154; A-li:75 | not checked | coordinator | none stated |
| W-34 | A deterministic simulation for replays and multiplayer. The agent replaced `Math.sin`/`cos` because Chrome and Safari differ. Random maps are seeded. | A-bd:274-276, 318; BD:34, 57-58; GDv:61-62 | not checked | coordinator | none stated |
| W-35 | Every version stays playable at its own path (`/v1/` … `/v12/`). | BD:22 | not checked | coordinator | none stated |
| W-36 | Take design input from watching play: the in-game AI rarely used the new infantry and transports, which prompted a map built to give "different strategic incentives". | A-bd:196-198 | not checked | coordinator | none stated |
| W-37 | Playtesting finds story-state faults that leave a quest uncompletable: "a character not being in the right place to complete a quest because a different story element had caused them to move". | A-vg:96-100; GDv:41 | not checked | coordinator | none stated |
| W-38 | Live preview while the agent works: point GitHub Pages at the agent's branch; have it commit an `index.html` title screen early and "Commit and push as often as possible so I can preview". | WR:980 (row 8); WR:1011; A-rh:42-78; GDv:53-54; RH:37-38 | `4baba0a`: "Local dashboard only" (WR:980) | page | WR:980 fit cell: "Low fit: C is a local engine plus dashboard, not static pages" |
| W-39 | Give the agent an image-generation API key. It can view the images it made and refine its prompts. | A-bd:106, 314; A-rh:72, 82; GDv:55-56; BD:26 | not checked | coordinator | none stated |
| W-40 | The vibe-game recipe: start in chat with "Build a mobile-friendly three.js game where…", then move to Codex or Claude Code after the proof of concept; static HTML/JS with Three.js or Phaser. | GDv:49-52; A-vg:62, 196 | not checked | coordinator | none stated |
| W-41 | Use games as a low-stakes testbed to see what the agent itself contributes. | A-rh:218; GDv:73-76; LI:92-94 | not checked | coordinator | none stated |
| W-42 | Human taste and play are the judge: "I've reviewed almost none of the code … I've playtested it quite a bit though"; "I want somebody to have used the thing". | A-bd:94; A-rh:204-216; A-vg:176-178; WR:336 (row 33); WR:354; RW:47 (A7) | `e42069c`: `PRODUCT.md` says the author plays and tunes "often for a long time" (RW:47) | page | none stated |
| W-43 | After a fault that harms the player (the sound modem gave his wife a headache), add a warning, then build an alternative. | A-bd:338-340; BD:35-36 | not checked | coordinator | none stated |

## Agent instructions and skills

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-44 | Keep `AGENTS.md` minimal (5 to 69 lines, mostly runnable commands) and let the agent read the code tree. | WR:280-285; WR:332 (row 29); WR:988 (row 16); WR §5B | `4baba0a`: 419 lines, mostly a generated index (WR:988) | coordinator | WP:77-79 "The evidence for that (an ETH Zurich summary, Low tier) was not verified, and a generated index is not the same artefact" |
| W-45 | The compound loop: after each project or mistake, update the instructions; add the rule in the same commit as the bug it prevents. | WR:316 (row 13, Rec); WR:987 (row 15); WP:30 | `4baba0a`: `correct` and `retro` skills; "Strong overlap; C codifies it" (WR:987) | coordinator | WP:72-73 "strong overlap, nothing to take" |
| W-46 | A few tiny generic process skills. Claude drafts a skill, then the human trims it ("Edited to better fit my taste, plus made it shorter"). | WR §5A (lines 759-779); WR:989 (row 17) | `4baba0a`: 41 skills, 15 vendored, 26 local (WR:989) | coordinator | WP:74-75 "Both are coherent" |
| W-47 | A `SessionStart` hook in `.claude/settings.json` (remote sessions only) that installs the toolchain and starts the database. | WR §5B; WR:912 | `4baba0a`: git pre-commit hook regenerates indexes; "Different events" (WR:912) | page | none stated |
| W-48 | A process-only `AGENTS.md` for async research agents: a folder per task, append to `notes.md`, write a `README.md` report, no full copies of fetched code, link published demo URLs. | WR §5B; WR:282 | not checked | page | none stated |
| W-49 | The ownership sentence "You are the owner and long-term maintainer of this codebase", which Anthropic's docs say lifts consolidation of duplicated code from under 10% to about 75% of runs. | FQ:120-123 | `e42069c`: `AGENTS.md` speaks to the agent as "the owner and long-term maintainer" (RW:27) | coordinator | none stated |
| W-50 | Check a skill collection's authorship from its commit history before citing it (`simonw/skills-1` is OpenAI's catalogue). | SW:24-30 | not checked | coordinator | none stated |
| V-47 | Read `AGENTS.md` in full before any work. A skill's name and description are only for finding it: read the whole `SKILL.md` before the work. Apply imported skills within the repo's own rules. | VS/AGENTS.md:48-56; VS/CONTRIBUTING.md:3; RV1:34 | not checked | page | none stated |
| V-48 | A "Where the rest is" table in `AGENTS.md` that maps each document to the work it covers. | VS/AGENTS.md:111-120 | not checked | page | none stated |
| V-49 | The first message of a task restates the goal, the problem and the smallest change. The goal is restated in subagent briefs and the final report. Stop if the evidence rules out the asked change. | VS/AGENTS.md:15-21; RV1:34 | not checked | page | none stated |
| V-50 | Name the data shape first, and for code that crosses a function boundary, sketch two or more independent designs (architect and arena skills; "Exhaust the Design Space"). | VS/AGENTS.md:22-26, 58-65, 198-264 | not checked | page | none stated |
| V-51 | Default toward acting: "Just do it" for reversible work, "Never Block on the Human", and session overrides such as "Don't stop". | VS/AGENTS.md:27-31; VE:72-76; RV1:78 (D7) | `4baba0a`: agent does not touch git without supervision (VP:89-90) | coordinator | VP:89-91 "conflict with the repo's rule that an agent doesn't touch git without supervision" |
| V-52 | "No is an acceptable answer": candour over agreement. | VS/AGENTS.md:32-36 | not checked | page | none stated |
| V-53 | "Never create new Markdown documents"; guidance lives in one place. | VS/AGENTS.md:124-125; VE:72-76 | not checked | coordinator | VP:90-91 "conflicts with the Diátaxis tree" |
| V-54 | "Satisfy a check; never get past it": no trust or skip annotations, no edits to the tools, and never weaken or delete a rule without telling the user which and why. | VS/AGENTS.md:135-140; VE:72-76; VP:32 | `4baba0a`: "do not weaken the rule or the model until it passes" (VP:32) | coordinator | none stated |
| V-55 | Fix root causes: "A guard is a fix only when the state it handles is legitimate." Attack the premise: when two fixes share a premise, test the premise. | VS/AGENTS.md:147-148, 198-264 | not checked | page | none stated |
| V-56 | One path: replace old code; "No feature flags, environment variables or settings for a change"; migrate callers, then delete the legacy API. | VS/AGENTS.md:156-157, 198-264 | `e42069c`: "Do not preserve backward compatibility unless the user asks" (RW:46, A6) | page | none stated |
| V-57 | "No code comments", enforced by lint, except tool directives, spec citations and generator doc comments. A lint disable must name the rule and say why. | VS/AGENTS.md:167-176; RV1:79 (D8); VS/api-github-releases.json (PR #132) | `e42069c`: comments that explain a non-obvious WHY are allowed (RV1:79) | researcher | none stated |
| V-58 | "Encode Lessons in Structure": the same instruction given a second time becomes a lint, a flag, a runtime check or a script. | VS/AGENTS.md:198-264; VA:34 | `4baba0a`: `correct` skill (WR:987) | page | none stated |
| V-59 | The rest of the pstack principle set, each a named section: Laziness Protocol, Foundational Thinking, Redesign from First Principles, Subtract Before You Add, Minimize Reader Load, Outcome-Oriented Execution, Experience First, Boundary and Type System Discipline, Make Operations Idempotent, Separate Before Serializing Shared State, Prove It Works ("Verify against the real artifact, not a proxy"), Sequence Work into Verifiable Units, Test Behavior Not Implementation, Explain the Number, Guard the Context Window. | VS/AGENTS.md:198-264; VA:34 | not checked | page | none stated |
| V-60 | Type rules: brand primitives as newtypes, derive types from the authoritative schema, check exhaustiveness, and emit structured telemetry. | VS/AGENTS.md:274-309 | not checked | page | none stated |
| V-61 | Front-end code-shape lints: barrel exports enforced without inline disables; no `useEffect` or `setTimeout` workarounds. | VS/AGENTS.md:126-127, 160-164 | not checked | page | none stated |
| V-62 | Canonical skills live in `.agents/skills/`; per-agent links are generated and git-ignored; `CLAUDE.md` links to `AGENTS.md`. | VS/AGENTS.md:40-46; VS/api-github-releases.json (PRs #83, #84) | `e42069c`: `AGENTS.md` plus `.agents/skills/` (RV1:62, a match) | page | none stated |
| V-63 | `AGENTS.md` as a product: it ships in the package and is written into each user's project as a managed block. | RV1:80 (D9); VA:146-151, 305 | `e42069c`: internal to one repo (RV1:80) | researcher | none stated |
| V-64 | A prescribed stack with a "Use / Never" table; the agent may not choose another, and "a second model of the same state" is a "Never". | VS/AGENTS.md:86-98; RV1:77 (D6) | `e42069c`: the instructions do not restrict the stack (RV1:77) | researcher | none stated |
| V-65 | A sync loop skill: iterate on the check until only review items remain, then stop and report. "Give up and report after five rounds on the same failure." A table maps every failure message to what the agent does, and "do not work around it" when a tool is missing. | VS/skills/sync-SKILL.md:12-90; VE:100-103; VA:117 | not checked | page | none stated |
| V-66 | The stop report has a fixed order: rules added, rules discovered, rules changed, proved by hand, tests (and tests proposed for deletion), not proved, could not formalize. Then it asks the user to read the diff and run accept. | VS/skills/sync-SKILL.md:107-124; VA:278 | not checked | page | none stated |
| V-67 | Agent-first install: one prompt, "Read https://vibestack.fun/SKILL.md and create a new project". | VE:29; VA:66-76 | not checked | page | none stated |
| V-68 | The 35-entry skill inventory beyond the principles: architect (with design red flags, a rationale template and a runner prompt), arena, benchmark-checklist, bug-review, design and a `why` skill. | VA:34; VS/api-github-tree.json | not checked | page | none stated |

## Git and commits

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-51 | A trailer on agent commits that names the model, set by a `prepare-commit-msg` hook. Variant: name the provider too. | WR:991 (row 19); WR:1034; WP:103-105; RPI:268-271; RPI:331-332 (question 4) | `aa715e6`: 0 `Co-Authored-By:` across 949 commits; 2 `Co-authored-by` lines name the harness "Sisyphus" (ticket 04 answer and comment) | ticket 04 | RPI:268 "adopt a `prepare-commit-msg` hook" |
| W-52 | The agent writes the commit messages, and history is "a deliberately authored story", not a record of what happened. | WR:225; WR:320 (row 17); WR:343 | not checked | page | none stated |
| W-53 | Commit bodies explain why first, end with "Refs #N", and the changelog is updated with each change. | WR §1.4 (lines 142-157); WR:992 (row 20) | `4baba0a`: CHANGELOG deleted 2026-10-05 (`cb04be7`); 50% of the last 100 bodies empty (WR:992) | page | WR:992 fit cell: "Different model. C's is coherent but relies on tickets surviving" |
| W-54 | Link each commit to its agent session (`Claude-Session:` URL), and keep a verbatim log of each session's prompt (`web-session-prompts.md`) linked from the commits. | WR §1.1; WR §1.4; WR:1042 | not checked | page | none stated |
| W-55 | Share the full agent transcript in the repo or a Gist (`transcript.md`, an HTML transcript export). | A-mm:46; A-rh:94; RW:31 (axis 5, `W9`) | not checked | coordinator | none stated |
| W-56 | The PR is the unit of work: a human-written opener, then the agent's essay inside `<details><summary>` labelled with model and effort. | WR:258; WR:327 (row 24); WR:994 (row 22) | `4baba0a`: 3 of 22 merges are PRs; local tracker under `work/` (WR:994) | coordinator | WP:79-80 "the local `work/` tracker fits a solo operator better" |
| W-57 | Refactors run in an async agent on a branch and are judged as a PR: "If it's good, land it … If it's bad, throw it away." | WR:219; WR:315 (row 12) | not checked | page | none stated |
| W-58 | A commit holds the implementation, its tests, the docs update and the demo update together. | A-cr:149-164; WR §5A (`uv-tdd`) | not checked | page | none stated |
| W-59 | Git prompts for the agent: "Sort out this git mess for me", reflog recovery, and agent-driven `git bisect`. | WR:225 | not checked | page | none stated |
| V-69 | Work lands on a develop branch first, and audited, accepted develop is promoted to main. | VS/api-github-releases.json (PRs #75, #90) | not checked | page | none stated |

## Tools and the build

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-60 | A clean-install smoke tier that starts the packaged artefact, after the sqlite-utils 4.2.1 import crash led to `test-no-dev-dependencies`. | WR:986 (row 14); WR:1036; WP:109-110 | `aa715e6`: packaging never starts the binary (ticket 04 answer) | ticket 04 | RPI:318 "adopt, as one gate step after packaging, marked report-only" |
| W-61 | Run the release candidates against the test suites of dependent projects. Conventional gates, not AI review, caught the 4.0 regressions. | WR:986 (row 14); WR:1019 | `4baba0a`: "No dependents" (WR:986) | page | WR:986 fit cell: "Partial fit: a 'clean-install smoke' step is the transferable part" |
| W-62 | A gate that fails when generated docs are out of date (`cog --check`, `cogapp-markdown` skill). | WR:813; WR:919 | `4baba0a`: generated indexes plus `validate-docs`; "Chronicler is broader" (WR:919) | page | WR:919: "Overlap (generation + check)" |
| W-63 | Conventional CI only: pytest matrices, black, ruff, mypy, pyright, ty, codespell, Playwright, codecov, with nothing architectural. | WR §1.2 (lines 65-79); WR:976 (row 4) | `4baba0a`: `arch-lint.toml`, guardrail walkers, clippy `-D warnings` (WR:976) | coordinator | WP:67-68 "He has ruff/mypy and nothing architectural" |
| W-64 | Agent-first CLIs whose `--help` text "acts a bit like a Skill", so the instructions cannot go stale apart from the tool. | WR:311 (row 8); WR:910; SB:35-39, 155-158; A-sr:75-83; A-cr:41 | `4baba0a`: `python build.py --help`, `scripts/cdp.mjs`; "No counterpart to a published agent-first CLI" (WR:910). Vendored `lavish` already uses the trick (SB:155-158) | page | none stated |
| W-65 | Rodney: a browser automation CLI "not designed to be used by humans", used for accessibility audits ("Use showboat and rodney to perform an accessibility audit of …"). | WR:807; WR:917; A-sr:103-148; SB:113-115 | `4baba0a`: `chronicler-ui-investigator` over CDP and a Playwright tier; "Strong overlap" (WR:917) | page | none stated |
| W-66 | Stream the evidence document while the agent works (`SHOWBOAT_REMOTE_URL`), so the owner can comment on screenshots mid-run. Tools join by a loose rule: anything that prints an image path feeds `image`, anything that prints text feeds `exec`. Chartroom adds charts with alt text. | A-cr:43-53, 95-143, 172-176; SB:108-127 | not checked | coordinator | none stated |
| V-70 | Two command tiers: a quick local run over changed packages and a full CI run. | VA:187-188; VS/CONTRIBUTING.md:28-29 | `aa715e6`: step mode `python build.py clippy`, about 12 s (RPI:162-164) | page | none stated |
| V-71 | The check report gives each stage a passed, failed or skipped mark with the reason for a skip, supports `--json` (one line per result) and `--timings`, ends with a `next:` line that names what to do first, and reports errors at `path:line:col`. | VS/SPEC.md:17-35, 92; VS/skills/sync-SKILL.md:12-16; VS/CONTRIBUTING.md:99-101, 122-129; VA:182 | not checked | page | none stated |
| V-72 | Content-addressed caching: only what a change reaches is checked again; a prose edit reruns no proofs; the check is never skipped whole; caches are kept 30 days within 256 MiB. | VS/SPEC.md:635-655; VS/CONTRIBUTING.md:37-40, 325-326; VS/api-github-releases.json (PRs #98, #109, #115) | not checked | page | none stated |
| V-73 | A pass is remembered as a receipt until its inputs change, and only when the tool reached an answer; acceptance and nightly runs work afresh. | VS/AGENTS.md:355-358; VS/CONTRIBUTING.md:208-212; VS/api-github-releases.json (PR #278 "fix receipt poisoning") | not checked | page | none stated |
| V-74 | "Build the Lever": operations live in the project CLI as typed subcommands with `--json`, not as ad hoc scripts; "The tool is the artifact a reviewer reruns". | VS/AGENTS.md:177-185, 198-264; VA:186; VS/api-github-releases.json (PR #277) | not checked | page | none stated |
| V-75 | A `doctor` command checks the toolchain and installs what is missing. | VA:179 | not checked | page | none stated |
| V-76 | `init` never overwrites, and `upgrade --dry-run` refreshes managed files without clobbering local edits. The check writes a failing stub or scaffold for a missing driver or lemma and never replaces one. | VA:136, 146-151, 177, 305; VS/SPEC.md:39-42, 575-579; VS/skills/prove-SKILL.md:149-151 | not checked | page | none stated |
| V-77 | Studio: a GUI with stories, live layout previews and interactive state graphs, where checks run and sign-off happens in the browser. | VA:132 | not checked | coordinator | VP:87-88 lists Studio under "Leave": "They add a second toolchain and prove things only about TS" |
| V-78 | Adopt the VibeStack stack itself (Node 26, pnpm, Dafny, VibeLang, React), as Penner suggests for a greenfield project. | VP:17-19, 87-88; VT:39-45 | not checked | coordinator | VP:17-18 "don't adopt Vibestack. Its proofs, codegen and shell are TypeScript-only" |
| V-79 | Static analysis for unused files and exports (Knip), import cycles (Madge), and duplicated code (jscpd fails on any duplicated block). | VS/CONTRIBUTING.md:34, 425-426 | not checked | page | none stated |
| V-80 | Lint ratchets: per-file counts of a lint may stay, one more fails, and a cleaner file lowers its entry. | VS/CONTRIBUTING.md:413-423; VS/api-github-releases.json (PR #274) | not checked | page | none stated |
| V-81 | Each tool runs in its own process group, and nothing outlives the check. | VS/CONTRIBUTING.md:200-208 | not checked | page | none stated |
| V-82 | Deterministic generation that writes a file only when its bytes change, and a table of what writes what and what Git keeps. | VS/CONTRIBUTING.md:158-170, 179-182 | not checked | page | none stated |
| V-83 | A self-test checks each document against every file it names. | VS/CONTRIBUTING.md:104 | `1fa05a1c`: `validate_docs.py` has `DOC` anchors "for paths, not for quoted text" (RSD:122) | page | none stated |
| V-84 | A release check that every package version matches the tag. | VS/CONTRIBUTING.md:133-140 | not checked | page | none stated |
| V-85 | CI hygiene: one run per branch with the newest commit replacing a waiting one, skip work whose prerequisites failed, retire pending work on merge, shard simulations by longest-processing-time bin packing, keep counterexamples as artefacts of a failing run, and show task timings and cache hits. | VS/CONTRIBUTING.md:439-443, 461-463, 497-500; VS/api-github-releases.json (PRs #140, #152, #212) | not checked | page | none stated |
| V-86 | Fold fixes made in projects back into the template. | VS/api-github-releases.json (PR #112) | not checked | page | none stated |

## Permissions and safety

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-67 | Enforce commit approval, or reword it into a testable list of commands that need approval ("ask, then run it yourself"). | WR:990 (row 18); WR:1033; WP:100-102; RPI:203-207 | `aa715e6`: `5142f1d` removed 28 git rules including `"git commit": "allow"` (ticket 04 answer) | ticket 04 | RPI:218 "adopt Option B" (the reword) |
| W-68 | Restore the destructive git denies (`reset`, `rebase`, `clean -f` and others) removed in `5142f1d`. | RPI:218-221; RPI:329-330 (question 3) | `aa715e6`: "every destructive command is now allowed" (ticket 04 answer) | ticket 04 | RPI:218 "plus the restore of the destructive-command denies from `5142f1d`" |
| W-69 | Run agents in a sandbox "on someone else's computer", with test-only credentials and "a tight budget limit"; YOLO mode only when malicious instructions cannot reach the context; an external sandbox with an allow-list proxy and credential replacement. | WR:287-294; WR:333 (row 30); WR:347; WR:913; WR:990 (row 18) | `4baba0a`: "C has neither a sandbox nor an enforced commit gate" (WR:990). `e42069c`: container with a 3-CPU quota; network and credential limits not stated (RW:30) | page | none stated |
| V-87 | A mechanical deny on editing tool-owned files (`gen/`, `spec/lock.json`, `.spec-cache/`), "a change there could make a check pass that should not", and an "ask" before `accept`, which runs only when the user asks. | VS/AGENTS.md:128-136; RV1:76 (D5); VS/api-github-tree.json (`.agents/claude-settings.json`); VE:72-76 | `e42069c`: "no such file at the repo root" (RV1:76) | researcher | none stated |
| V-88 | Supply-chain care: install a pinned verifier checked against its SHA-256, treat a shared cache as public because forks can read it, and keep credentials out of the repo and out of every fingerprint. | VS/CONTRIBUTING.md:466, 478, 501-503 | not checked | page | none stated |

## Models, delegation and cost

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-70 | Let the agent pick a cheaper subagent model: "use your judgement to decide an appropriate lower power model and run that in a subagent". | WR:266; WR:322 (row 19, Exp); WR:346 | not checked | page | none stated |
| W-71 | Let a frontier model judge test scope instead of dictating it. | WR:266; WR:323 (row 20, Rec) | not checked | page | none stated |
| W-72 | Use subagents to keep the root context (code reviewer, test runner that hides full output, debugger), but do not go "overboard" with specialists. | WR:227; WR:321 (row 18); WR:362 | `e42069c`: "each new subagent pays again to load the context" (RW:49, A9) | page | none stated |
| W-73 | Track spend per session (AgentsView, about $12.11 for one session) and argue for default hard budget caps. | WR:268; WR:328 (row 25); A-mm:48 | not checked | page | none stated |
| W-74 | Choose the effort level per task, and use a long-running mode (Ultracode dynamic workflows, scripts that run many subagents) for multi-hour or multi-day runs. | WR:270-278; WR:348; A-bd:144-150; BD:54-55; GDv:59-60 | not checked | page | none stated |
| W-75 | Run the same prompt through a second model or agent and compare. Test a model on your own work: a fully described backlog item, two models in fresh sessions with the ownership sentence, diffs compared blind. | A-mm:16; A-vg:112; A-rh:220; RH:40-45; FQ:125-131 | not checked | coordinator | none stated |
| W-76 | A time-boxed prompt to use the rest of a weekly allowance: "You have 45 minutes to build this! Be creative." | A-bd:274-276; BD:34 | not checked | coordinator | none stated |
| W-77 | Run parallel agents, including async cloud agents started from a phone, partly because they cannot damage the local machine. | WR:256; WR:341; A-cr:61; A-sr:172-176 | not checked | page | none stated |

## Planning and prompting

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-78 | Spec or plan first for work you mean to keep: ask clarifying questions, write a spec for approval, then build ("Code that started from your own specification is a lot less effort to review"). For long autonomous builds, a brainstorm chat produces a committed `SPEC.md` first. | WR:296; WR:334 (row 31, Rec); A-cr:149-164; A-bd:102-104; A-vg:152; RW:45 (A5) | `e42069c`: wayfinder skill and plan-mode folder (RW:45, an agreement) | page | none stated |
| W-79 | Write a `problem.md` before any code, and let the agent research the problem (it read the 2007 BeepBeep paper) into that file. | A-mb:52-62 | not checked | coordinator | none stated |
| W-80 | "First research and then critique this design. Only build after we have agreed on any modifications." | A-bd:214; BD:32 | not checked | coordinator | none stated |
| W-81 | Brainstorm prompts with "Don't overthink this yet", then a proposal document (`AGENT-BATTLES.md`), then the build. | A-bd:228-236, 260 | not checked | coordinator | none stated |
| W-82 | "Work independently - do not ask me to make any further design decisions", and append to a `notes.md` with each commit. | A-rh:66-78; RH:20-23 | not checked | coordinator | none stated |
| W-83 | Define a goal and provide the right tools: "Give it a goal, give it the right tools, and watch it cook." | A-li:48-55; LI:35-36 | not checked | coordinator | none stated |
| W-84 | Hoard working examples (blog, TILs, 1,000+ repos) and tell the agent to build something new "by combining two or more existing working examples", including a working proof of concept on another repo's branch. | WR:212-217; WR:313 (row 10); A-bd:288; BD:35 | not checked | page | none stated |
| W-85 | Clone reference repos to `/tmp` so reference code never enters the commit. | WR:215; WR:248; WR:312 (row 9); A-cr:153 | not checked | page | none stated |
| W-86 | Tell the agent to fetch raw source with `curl`, "because Claude Code defaults to using a WebFetch tool which summarizes the page content". | WR:213 | not checked | page | none stated |
| W-87 | Point the agent at local sibling repos and docs as references ("Consult ~/dev/llm/docs and include notes"). | WR:214; A-bd:262 | not checked | page | none stated |
| W-88 | Watch the agent and inject follow-ups mid-flight. | WR:331 (row 28, Rule); SB:126-127 | not checked | page | none stated |
| W-89 | "Send out a scout": give the agent a hard task with no intention of landing its code. | WR:335 (row 32, Exp) | not checked | page | none stated |
| W-90 | Fire off a speculative prompt in an async session even when unsure it is worth it. | WR:314 (row 11, Rec) | not checked | page | none stated |
| W-91 | An async research prototype in a research repo before a project is spun out. | A-sr:115; WR §5B | not checked | coordinator | none stated |
| W-92 | Probe feasibility before building: the agent built a Radio Probe to measure the audio channel first. Prompt debugging tools into existence freely ("Tools are effectively free"): a 3D model browser, a replay debugger, a level editor. | A-bd:292, 324; BD:59; A-vg:106 | not checked | coordinator | none stated |
| W-93 | Give the agent ways to perceive the world: it builds its own screenshot tool and a localhost logging server, runs code that listens through microphones ("giving Claude Code ears"), and gets a mechanism to hot-swap code on running devices so it can iterate live. | A-mb:66-72, 112-122; A-li:51; LI:37-38; FQ:89-90 | not checked | coordinator | none stated |
| V-89 | Ask what to build, who it is for and the main workflows before building. | VA:247 | not checked | page | none stated |

## Comprehension and docs

| # | Idea | Source | Chronicler today | Dropped by | Stated reason |
|---|---|---|---|---|---|
| W-94 | Linear walkthroughs: the agent writes a walkthrough of code the person does not know, quoting it with `sed`, `grep` or `cat` so no snippet is copied by hand. | WR:242; WR:329 (row 26, Rec); SB:41-49; RW:66 (D9) | `e42069c`: "no named step" after a change; `show-me` and `teach` exist (RW:66) | researcher | none stated |
| W-95 | Interactive or animated explanations to pay down "cognitive debt". | WR:244; WR:330 (row 27, Rule); RW:66 (D9) | `e42069c`: as W-94 (RW:66) | researcher | none stated |
| W-96 | No AI-written prose under his own name; LLMs only proofread, draft alt text and find quotes. | WR:250; WR:353; RW:64 (D7) | `e42069c`: style rules and `vale`, "no authorship rule" (RW:64) | researcher | none stated |
| W-97 | Documentation reflects the current state, and "zero tolerance" for small smells, because agents can clean them. | WR:210; WR:219; RW:43, 46 (A3, A6) | `e42069c`: `docs/AGENTS.md` "Direction of edits"; after-plan step 8 (RW:43, 46, agreements) | page | none stated |
| W-98 | A team load-balances cognitive capacity: "a team of one is a very badly designed team". | RW:32; RW:62 (D5) | `e42069c`: one author identity, 945 of 946 commits (RW:62) | researcher | none stated |
| W-99 | The person keeps high-level design ("deciding on high-level architecture"). | RW:28; RW:63 (D6) | `e42069c`: `AGENTS.md` gives design to the agent, the maps give design questions to the owner; "The repo does not say which governs" (RW:63) | researcher | none stated |
| W-100 | Name risk lanes: vibe coding for games and toys, agentic engineering for libraries, and treat each lane differently. | WR:993 (row 21); WP:60-61 | `4baba0a`: `prototype` skill and two weights of after-plan pass; "no named lane for `tools/`" (WR:993) | coordinator | WR:993 fit cell: "Overlap" |
| W-101 | The agent writes the release notes. | A-bd:156 | not checked | coordinator | none stated |
| W-102 | Do not publish agent research reports without "serious editing and verification". | WR:357 | not checked | page | none stated |

## Notes on the count

- Ids are stable labels, not ranks. Within a theme they follow reading order.
- The VibeStack page's "Leave" list also names "the 90% QA testimonial used as evidence" (VP:92, from the Shaw post in `api-fxtwitter-shawmakesmagic.json`). It is a claim, not a practice, so it has no row.
- The open questions in the packs of tickets 01 and 02 (RV1:92-100, RW:82-92) are questions about how to write the wiki pages. Only RV1 question 3 names a practice, and it is merged into V-20. The "Questions for the owner" in the packs of tickets 03 to 06 refine ideas in this list. Two of them name a new idea, and those are rows V-19 and V-22. The rest are cited in the rows they refine.
- The report's non-recommendation "dropping the mechanical gates" (WR:1038) is not a practice of either source, so it has no row.
- Ticket 08 says nine `simonwillison-*` raw articles. The vault at `4c2376b` holds eight. All eight were read.

## Sources not fully read

- `raw/research-sessions/2026-11-28-vibestack/api-github-tree.json` (4,456 lines): read as its list of 573 paths, not line by line, because it is a JSON tree of paths and hashes.
- `raw/research-sessions/2026-11-28-vibestack/api-github-releases.json` (522 lines): the release notes were read in full. The JSON fields around them (asset lists, URLs, ids) were not.
- `raw/research-sessions/2026-11-27-willison-dev-workflow/html/` and `txt/`: not read, as the ticket allows. They are only for checking a quote.
