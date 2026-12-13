# Overlap of the 30 candidate groups with the existing work records

**Ticket:** [09 Overlap with the existing work](../issues/09-overlap-with-existing-work.md)
**Groups:** [the 30 draft groups](candidate-groups.md), in the draft's order
**Searched:** all 20 open or closed maps under `work/wayfinder-maps/` except this map, the 19 efforts under `work/_closed/`, and the four status folders under `work/issues/`.

## How to read this file

- One section per group, in the order of the draft.
- A **match** is a work record that names the same practice or the same problem as a candidate idea. A shared word is not a match.
- Each match gives the record's link, its status, and one relation:
  - **Same idea**: the record works on the same practice or the same problem.
  - **Part of it**: the record works on one idea of the group. The idea ids are named.
  - **Decided against**: the owner or a map decided not to do it. The deciding line is quoted.
  - **Related problem**: the record names a neighbouring problem, and its fix would touch this ground, but it is not the same practice.
- Status values are `open`, `claimed`, `resolved`, `closed`, `decided` (a decision record with no status line), and `won't do` (a line of a map's Won't do list). A map's status is read from its own `Status:` line.
- Paths are relative to this file. A line number is given where the claim sits on one line.
- A group with no match says **no match found** and names the search terms tried.

## The searches

`rg -i` at the repo root over `work/`, with `local-only/`, the session digests and the raw comment tables skipped. The terms: second opinion, fresh session, reviewer subagent, self-review, review the diff, owner reads, test first, fails first, tdd, red/green, weaken, tautological, mocks, real service, journey, proptest, replay, cassette, seed, autoplay, walkthrough, cognitive debt, explain, progressive disclosure, instruction budget, lessons, guardrail row, newtype, opaque, secret, refinement, give up, five rounds, stop and report, steer, ask the owner, target_seed, worktree, and the 191 ids of [the full list](candidate-ideas.md).

---

## 1. Second opinions on a change

Ideas: W-1, W-2, W-6, W-9, W-75.

- [Scan the code again with another model family, and compare with the catalogue](../../../_closed/state-machines-next/issues/02-research-scan-again-with-another-model-family.md) — resolved — **Same idea** (W-75): a second model family scans the same code, and the two catalogues are compared.
- [Outside check: run the six-theme audit again](../../invariant-audit/issues/16-research-outside-check.md) — open — **Same idea** (W-1): a fresh run of the audit is the confirmation of the first run's findings.
- [Run the audit again with fresh agents](../../uncomplect-audit/issues/14-research-outside-check.md) — open — **Same idea** (W-1).
- [Research: outside check, a second reader](../../conceptual-integrity/issues/08-research-second-reader.md) — open — **Same idea** (W-1): a second reader checks an asset that a first reader wrote.
- [The outside check of the weekly retro](../../weekly-retro-2026-11-04/assets/findings/outside-check.md) — open — **Same idea** (W-1): a fresh agent re-read every claim of a report and marked it `Holds` or not.
- [Comment audit map](../../comment-audit/map.md) — open — **Part of it** (W-6): the outside check is two fresh agents that must agree on at least 90% of a 60-comment sample (`map.md:18`).

## 2. How the owner reads a change

Ideas: W-3, W-7, W-8, W-10.

**No match found.** Search terms: "owner reads", "review the diff", "read the doc", "line comment", "trusted", every id of the group. No record decides what the owner reads in a diff, or in what order. Two records touch who reads, and neither is the same practice, so neither is counted: [R2 of the weekly retro](../../weekly-retro-2026-11-04/assets/dispositions.md:33) asks what review owns before an effort closes, and [Decide how to read an output trial](../../../_closed/layout-trials/issues/05-read-an-output-trial.md) (resolved) lets the owner read a judge's findings instead of the whole output.

## 3. Agent self-review and review reports

Ideas: W-5, V-1, V-2.

- [Won't do 27](../../retro-issue-bucket/map.md:104) — won't do — **Decided against** (V-2): "Review findings carry no evidence class, so the lead applies all. Step 12 of the after-plan skill already says to verify each finding."
- [The briefs of `/code-review` do not ask for defects](../../retro-issue-bucket/issues/113-code-review-briefs-ask-for-no-defects.md) — open — **Related problem** (V-2): a review pass reports no defects because its brief never asks for one.
- [A test that was weakened to pass gets through both reviews](../../retro-issue-bucket/issues/124-a-weakened-test-passes-review.md) — open — **Related problem** (W-5): two review passes miss a defect, so a self-review step before done would have to be a separate pass.
- [Decide how an effort closes and what review owns](../../weekly-retro-2026-11-04/issues/03-grilling-effort-close-and-review.md) — open — **Related problem** (V-1): decides whether a review of the whole change exists at all, and where it sits.

## 4. Proof that a change works

Ideas: W-4, W-15, W-16, W-17, W-18, W-19, W-20, W-21, W-26, W-66.

- [Fable audit map](../../fable-audit/map.md) — open — **Same idea** (W-16, W-18): every finding carries how it was proved, and the four labels are "ran it", "read it", "measured" and "scout only" (`map.md:15`).
- [Decide the role of the UI investigator's probe server](../../../_closed/agent-workflow-friction/issues/07-isolated-probe-server.md) — closed — **Same idea** (W-15, W-66): the agent drives the running dashboard and keeps a shot, the DOM and the endpoint answers as the evidence.
- [UI verification redesign](../../../_closed/ui-verification-redesign/map.md) — closed — **Part of it** (W-24 in group 7, W-66 here): the proof of a UI change is a green browser tier, not a picture.
- [Decide how to read an output trial](../../../_closed/layout-trials/issues/05-read-an-output-trial.md) — resolved — **Related problem** (W-19, W-20): a change is judged from a saved pack and a judge's findings, and the record states that no person compares the two stories.

## 5. Test-first and failing proofs

Ideas: W-11, W-12, W-13, V-7, V-15.

- [Prompt flexibility map](../../../_closed/prompt-flexibility/map.md) — closed — **Same idea** (W-12): "Each one is test first (`/tdd`)" (`map.md:24`).
- [Fable audit decisions, D18](../../fable-audit/decisions.md:30) — decided — **Same idea** (W-11): "Each change has its failing test first".
- [Invariant audit map](../../invariant-audit/map.md) — open — **Same idea** (W-11): "The breaking test fails first, then passes" (`map.md:38`).
- [A test that was weakened to pass gets through both reviews](../../retro-issue-bucket/issues/124-a-weakened-test-passes-review.md) — open — **Same idea** (V-7): the record asks for a review step that judges each changed test as possibly weakened.
- [Make the mutation check unconditional for state-repair tests and fixtures](../../retro-issue-bucket/issues/23-unconditional-mutation-check.md) — open — **Part of it** (W-13, V-15): "break the behaviour, watch it fail" is made unconditional, and the checker itself is the subject.
- [Outside check, finding C8](../../weekly-retro-2026-11-04/assets/findings/outside-check.md:19) — open — **Related problem**: the records still tell tickets to use a `/tdd` skill that was deleted on 2026-11-01, so the practice has no skill behind it today.

## 6. Session start

Ideas: W-14, W-27, W-47.

- [Parallel ticket runs without commits](../../../issues/pending/22-parallel-ticket-runs-without-commits.md) — open — **Related problem** (W-14): "Each implementer ran the full gate. Five full gates (about 5 minutes each with the browser tier) queued on the build slot" (`22-parallel-ticket-runs-without-commits.md:17`).
- [A probe server in a worktree has no API keys](../../retro-issue-bucket/issues/97-worktree-probe-server-has-no-api-keys.md) — resolved — **Related problem** (W-27): a fresh tree needs a start step that links `.env` (`_link_main_env`), and that step was missing.
- **No match found** for W-14's "run the tests first in each session" and for V-47's "read `AGENTS.md` in full before any work": no record asks for either. Search terms: "session start", "first run", "warm", "target seed", "setup".

## 7. Browser-driven UI testing

Ideas: W-24, W-25, V-10, V-17, W-65.

- [UI verification redesign](../../../_closed/ui-verification-redesign/map.md) — closed — **Same idea** (W-24, V-17): the browser tier is the verification, and the map ends on five consecutive green full-gate runs with the flake mechanisms removed.
- [Isolate the UI investigator's probe server](../../../_closed/agent-workflow-friction/issues/07-isolated-probe-server.md) — closed — **Same idea** (W-65, V-10): the skill starts its own probe server and drives it through a scripted path over Chrome DevTools.
- [A Playwright click that scrolls closes the error popover it opens](../../retro-issue-bucket/issues/92-click-scroll-closes-the-error-popover.md) — open — **Related problem** (W-24): a browser test finds the fault only because a real click runs.
- [Won't do 31](../../retro-issue-bucket/map.md:99) — won't do — **Decided against** (V-17): "Skip the browser tier when its inputs are unchanged. `--no-browser` covers it; the skip would have saved no run."
- **No match found** for W-25 (phone and desktop sizes): no record names a viewport size. Search terms: "phone", "mobile", "viewport", "390".

## 8. Recorded and replayable runs

Ideas: W-22, W-23, V-12, V-13, V-14.

- [Long-term memory map, the replay rule](../../long-term-memory-and-state/map.md:37) — open — **Same idea** (W-22, V-13): the seam case `memory-replay-measured-answers` replays recorded writer answers through the engine's reader.
- [Build the scene entries](../../../_closed/long-term-memory-and-state/issues/17-build-scene-entries.md) — resolved — **Part of it** (W-22): the recorded answers found that the engine's reader is stricter than the tool that measured them.
- [Decide how to read an output trial](../../../_closed/layout-trials/issues/05-read-an-output-trial.md) — resolved — **Related problem** (W-23): a stored trial story is what a judge reads, and the record names no clip or input replay.
- [Won't do 64](../../retro-issue-bucket/map.md:114) — won't do — **Decided against** (V-14): a script that prints one stored scenario by number was "Skipped by the user".

## 9. What earns a test its place

Ideas: V-4, V-5, V-6, V-9.

- [The concepts the docs name](../../code-concepts/assets/research-09-docs.md:118) — resolved — **Related problem** (V-5): the record already argues the real SQLite with a failure-injection decorator over a fake, because "a fake would only mimic" the rollback.
- [New tests land in legacy-list files, and no check stops them](../../retro-issue-bucket/issues/98-new-tests-in-legacy-files.md) — open — **Related problem** (V-6): where a new test goes is a rule of `tests/STRATEGY.md`, and only a review holds it.
- [A tier-1 test that reads state through `Storage` is caught only by review](../../retro-issue-bucket/issues/120-tier1-storage-reads-only-caught-by-review.md) — open — **Related problem** (V-4, V-9): the record states that a test in the wrong place passes the gate.
- **No match found** for V-4's "a test earns its place only when its failure is a bug a user would meet". The rule exists in `CODING_STANDARDS.md`, and no work record decides it.

## 10. Property tests

Ideas: V-3, V-16.

- [Apply the rule to the server Game state](../../state-machines-next/assets/03-dispositions.md:96) — open — **Part of it** (V-3): generated sequences from `proptest` drive `GameWriter` through the routes and compare the view after each step.
- [The concepts in the test bodies](../../code-concepts/assets/research-08-test-bodies.md:19) — resolved — **Related problem** (V-3): `game_rules_tests.rs` is "the only `proptest` file", so the practice exists in one place.
- **No match found** for V-16 (tests generated from a contract file). Search terms: "generate", "from the model", "oracle", "contract file".

## 11. Untrusted input to the app

Ideas: V-11, V-40, V-41.

- [Cut provider text by characters, not by bytes](../../invariant-audit/issues/06-task-cut-provider-text-by-characters.md) — open — **Same idea** (V-11): a byte slice panicked at 500, and the record fixes the reading of outside text.
- [Decide the runtime World validation, and the role of `validate_data.py` after it](../../invariant-audit/issues/02-grilling-runtime-world-validation.md) — open — **Same idea** (V-40): stored JSON is read through a check instead of being trusted.
- [Decide storage and data: old stored data, seeds and transactions](../../nuance-audit/issues/02-grilling-storage-and-data.md) — open — **Related problem** (V-40): old stored rows that no parser can read are one of the four sites the ticket decides.
- **No match found** for V-41 (an event carries its sender, and the shell checks it). The nearest records are about Game-bound routes (`invariant-audit/assets/http.md:48`), which is a different rule.

## 12. Spec text tied to code and tests

Ideas: V-8, V-18, V-19, V-37, V-38, V-39.

- [A rule quote in a TLA+ model drifts from its spec scenario, and no check finds it](../../retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md) — open — **Same idea** (V-8, V-38): the record is the drift between quoted rule text and its source.
- [Lint a spec scenario's shape and vocabulary](../../retro-issue-bucket/issues/35-lint-spec-scenario-shape.md) — open — **Part of it** (V-39): a check over the spec text itself.
- [A spec scenario that the ticket's rule changes stays as it was](../../retro-issue-bucket/issues/102-spec-scenario-against-the-ticket-rule.md) — open — **Related problem** (V-18): a change lands without its spec scenario, and only the Spec review finds it.
- [Statechart models map](../../../_closed/statechart-models/map.md) — closed — **Same idea** (V-37): 15 rules quoted from the spec, each with a mutant, and 18 mutants when a covered function changes (`map.md:36`).

## 13. A record of what the owner signed off

Ideas: V-20, V-32, V-36, V-43.

- [Fable audit decisions, D1 to D31](../../fable-audit/decisions.md:13) — decided — **Part of it** (V-20): a ledger of 31 owner answers, each with the alternative that was not taken and the tickets it produced. Nothing in it makes the owner clear a rule before a check passes.
- [Dispositions of the weekly retro](../../weekly-retro-2026-11-04/assets/dispositions.md:3) — open — **Part of it** (V-20): "Each grilling ticket fills the `Decision` column of its rows."
- [Decide the rule that chooses a disposition, and a limit on TLA+ models](../../../_closed/state-machines-next/issues/01-grilling-decide-the-disposition-rule.md) — resolved — **Related problem** (V-32): a rule the owner approved is then applied by ticket, and the record keeps the reading the owner approved.
- [Statechart models map](../../../_closed/statechart-models/map.md) — closed — **Related problem** (V-43): the map records what a green `verify-gate` check does and does not cover (coverage by function, a hash over the covered functions), which is the material of a "what a green check means" table.

## 14. Gate model checks

Ideas: V-21, V-22, V-23, V-24, V-34, V-46.

- [Statechart models map](../../../_closed/statechart-models/map.md) — closed — **Same idea** (V-21, V-22, V-23): `VerifyGate.tla` with 15 spec-quoted rules, 24 mutants, coverage by function, and a warning in the gate when a covered function changes.
- [State machines next map](../../../_closed/state-machines-next/map.md) — open — **Same idea** (V-46): the map lists 53 machines and asks which one earns a model, a model test, a diagram or nothing (`map.md:12`).
- [The first TLC run of `/statechart` has no bound](../../retro-issue-bucket/issues/107-statechart-first-run-has-no-bound.md) — open — **Related problem** (V-34): the search has no bound, which is the state-explosion question.
- [The gate-model hash changes when only a comment changes](../../retro-issue-bucket/issues/127-gate-hash-changes-on-a-comment.md) — open — **Related problem** (V-24): keeping the model and the code in step is the record's subject.

## 15. Modelling techniques

Ideas: V-25, V-26, V-27, V-28, V-29, V-30, V-31, V-33, V-35, V-42.

- [Write the verify skill of the gate, and do its first run](../../../_closed/statechart-models/issues/07-task-write-the-verify-skill-of-the-gate.md) — resolved — **Part of it** (V-25, V-42): rules named by role and quoted from the spec, in a skill that reads the model.
- [Ids are used as opaque uniqueness tokens](../../unclebob-quality-tools/assets/03-mutation-engines.md:169) — resolved — **Related problem** (V-29): a judgement the record leaves as a value with no law, which is the idea's ground.
- [Fable audit decisions, D22](../../fable-audit/decisions.md:34) — decided — **Related problem** (V-27): a stored API key is written into the form, and the owner kept it; nothing types a secret.
- [The newtype or raw id meeting point](../../code-concepts/assets/research-02-domain.md:60) — resolved — **Related problem** (V-25, V-26): the record asks where a newtype is worth it, and names both poles.
- **No match found** for V-28 (refinement), V-30 (a reusable lossy-network model) and V-35 (anti-cheat on proofs). Search terms: "refine", "lossy", "network model", "assume", "axiom", "trust".

## 16. Adopt VibeStack itself

Ideas: V-44, V-45, V-67, V-77, V-78, V-86.

- [What Chronicler can learn from Hex](../../../_closed/hex-comparison/map.md) — closed — **Related problem**: the same question was asked of another project, and the answer is "No Hex practice is adopted" (`map.md:8`).
- [Compare our card and World format with ST and ME](../../../_closed/prompt-flexibility/issues/04-card-and-world-format.md) — resolved — **Related problem**: a prior comparison of an outside tool's model against this one, decided field by field.
- **No match found** for V-44 (generate the code from the model), V-45, V-67, V-77, V-78 and V-86 (the Studio, the template). Search terms: the ids, "Quint", "Studio", "generate the code".

## 17. Agent playtests and game balance

Ideas: W-30, W-31, W-32, W-36, W-37, W-42.

- [Decide how to read an output trial](../../../_closed/layout-trials/issues/05-read-an-output-trial.md) — resolved — **Same idea** (W-30, W-42): a run of trials is read by a judge, and the owner reads the findings and decides.
- [Measure a short form of the story memory](../../../_closed/long-term-memory-and-state/issues/18-short-form-memory-test.md) — open — **Same idea** (W-30): measured trials on stored stories decide a change.
- [Story damage and the false screen](../../fable-audit/assets/story-damage-and-false-screen.md) — open — **Same idea** (W-37): the faults are found in Autoplay runs, and they are the faults a player would meet.
- [Fable audit decisions, D16](../../fable-audit/decisions.md:28) — decided — **Related problem** (W-42): the owner would not play by hand, so every report keeps the limit "measured in Autoplay only".
- **No match found** for W-31 (AI-against-AI matches) and W-32 (LLMs play through a tools plugin). Search terms: "match", "player agent", "tools plugin", the ids.

## 18. How he builds games

Ideas: W-33, W-34, W-35, W-38, W-39, W-40, W-41, W-43.

- [Prototype parts drawn by an agent](../../character-art-from-code/issues/07-prototype-agent-drawn-parts.md) — claimed — **Part of it** (W-39): an agent draws the art pieces itself and the owner keeps or rejects them.
- [Prototype a conversion of the painted pictures](../../character-art-from-code/issues/08-prototype-convert-painted-pictures.md) — claimed — **Part of it** (W-39).
- [Isolate the UI investigator's probe server](../../../_closed/agent-workflow-friction/issues/07-isolated-probe-server.md) — closed — **Related problem** (W-38): a live view of the running app while the agent works.
- **No match found** for W-33 (ask for qualities), W-34 (a deterministic simulation for replays), W-35 (every version playable at its own path), W-40, W-41 and W-43.

## 19. Shape of agent instructions and skills

Ideas: W-44, W-46, W-48, W-49, W-50, V-47, V-48, V-62, V-63, V-68.

- [Won't do 09](../../retro-issue-bucket/map.md:68) — won't do — **Decided against** (W-44): "Restructure `AGENTS.md` or move the generated Structure block out of it. The always-loaded file, with the block, has value now."
- [Won't do 16](../../retro-issue-bucket/map.md:72) — won't do — **Decided against** (W-46): "Validate a skill edit with a clean-context run. Not required; the first real run of the skill is its test."
- [R22 unused and overlapping skills](../../weekly-retro-2026-11-04/assets/dispositions.md:37) — open — **Part of it** (W-46, V-68): 37 `SKILL.md` files, three of them unused or a copy, and a proposal to delete them.
- [Skills inventory of the fable audit](../../fable-audit/assets/leads/d1-skills-inventory.md) — open — **Same idea** (V-47, V-68): every skill read at one commit, with the contradictions between a skill and `AGENTS.md` (line 433).
- [Decide where the names are written and how skills find the folder](../../../_closed/work-records/issues/08-names-in-docs-and-skills.md) — resolved — **Part of it** (V-48): the folder each record lives in, and how a skill names it.

## 20. Lessons turned into rules

Ideas: W-45, W-97, V-54, V-55, V-58.

- ["Remember to check X" rules](../../retro-issue-bucket/map.md:74) — won't do — **Decided against** (V-54, V-58): "A rule in a skill or a brief does not hold, and the review already caught each case." Five findings (24, 34, 51, 75, 84) were dropped on that reason.
- [Retro issue bucket map](../../retro-issue-bucket/map.md) — open — **Same idea** (W-45): each retro finding becomes a ticket in the same bucket, with a check of that bucket's own Won't do list before a new one is filed (`map.md:15`).
- [Confirm primary vulnerability and derive the single actionable rule](../../../_closed/metacognitive-audit/issues/07-confirm-vulnerability-and-derive-rule.md) — open — **Same idea** (W-45, V-58): a repeated failure in the owner's sessions becomes one rule, and this map is closed except for it.
- [Comment audit map](../../comment-audit/map.md) — open — **Part of it** (V-58): a repeated comment finding is turned into a guardrail or a rule sentence (`map.md:14`).
- [Won't do 82](../../retro-issue-bucket/map.md:71) — won't do — **Related problem** (V-58): turning a recurring review finding into a lint was measured and refused: "a lint would have saved 0 of 10 fix rounds".

## 21. Agent conduct rules

Ideas: W-82, V-49, V-51, V-52, V-53, V-56, V-57, V-59, V-60, V-61, V-64.

- [Nuance audit map](../../nuance-audit/map.md) — open — **Part of it** (V-49, V-52, V-56, V-60): 44 sites where an agent can make two defensible choices (`map.md:13`), each to be settled by deleting the other form, by a type, or by one rule sentence (`map.md:8`).
- [Decide the agent rules: the "better pattern" clause and the commit](../../nuance-audit/issues/01-grilling-agent-rules.md) — open — **Same idea** (V-49): the instruction the agent follows when the code and the brief disagree.
- [Uncomplect audit map](../../uncomplect-audit/map.md) — open — **Part of it** (V-52, V-56): 29 findings, each a second path, a second plan or a second writer, with a fence for each (`map.md:8`).
- [Comment audit map](../../comment-audit/map.md) — open — **Decided against** (V-57): the map decides which comments stay, against the "No code comments" rule (`map.md:8`).
- [Set up the toolchain and the two pstack skills](../../../_closed/statechart-models/issues/06-task-set-up-the-toolchain-and-the-pstack-skills.md) — resolved — **Same idea** (V-59): the pstack principles are installed as skills, and [their list](../../../_closed/code-concepts/assets/pstack-principles.md) is a record in this work tree.
- [The mutation engines record](../../../_closed/unclebob-quality-tools/assets/03-mutation-engines.md) — resolved — **Related problem** (V-64, V-52): a fixed stack and one engine are chosen and measured rather than declared.

## 22. When the agent stops and what it reports

Ideas: V-65, V-66, W-88.

- [Per-stage implement, review and fix loops move the code away from the approved plan](../../retro-issue-bucket/issues/86-staged-fixes-drift-from-the-plan.md) — open — **Related problem** (V-65): a loop with no stop rule is the record's subject.
- [R15 grilling rounds too large](../../weekly-retro-2026-11-04/assets/dispositions.md:36) — open — **Part of it** (V-65): a cap on rounds exists (the owner set 3, the skill still says 5), which is the same "stop after N" rule.
- [Grilling skill: questions in application terms](../../../../.agents/skills/grilling/SKILL.md) — decided — **Related problem** (W-88): the owner gives a go or no-go on a concrete implementation, and the coordinator states the design detail instead of asking for it by opinion (`:7`).
- **No match found** for V-66 (a fixed report order). The delegation rules of `AGENTS.md` list what a report must hold, and no work record asks for an order.

## 23. Commit history, branches and session records

Ideas: W-51 to W-59, W-101, V-69.

- [Parallel ticket runs without commits](../../../issues/pending/22-parallel-ticket-runs-without-commits.md) — open — **Decided against** (W-56, W-57): "The integration-branch and draft-PR flow of `implement-spec` is rejected" (`:25`), and "Commits happen only after the owner reviews the merged tree and approves the commit" (`:9`).
- [Decide how an effort closes and what review owns](../../weekly-retro-2026-11-04/issues/03-grilling-effort-close-and-review.md) — open — **Related problem** (W-55, W-101): what a close-out records, and whether the merge is the record.
- [Architecture review of the rebuild, Opus](../../../_closed/rust-rebuild-build/issues/14-architecture-review-opus.md) — closed — **Part of it** (W-51, W-59): a review is tied to an exact commit, and the ticket names it (`:12`).
- **No match found** for W-51 (a model trailer in the commit), W-53 (a link to the agent session), W-54 and W-101 (transcripts). The research of this map counts two `Co-authored-by` lines in 946 commits, and no work record asks for either.

## 24. Release and packaging checks

Ideas: W-60, W-61, W-62, W-63, V-84.

- [Fable audit decisions, D2](../../fable-audit/decisions.md:14) — decided — **Decided against** (W-60, W-62): "The first release: **No release is planned yet.** The release rows wait".
- [Hex: the release boundary](../../../_closed/hex-comparison/assets/research-06-branch-to-installed-app.md:127) — closed — **Related problem** (V-84): the record lists Hex's release check and its own row reads "Release | Secrets split off, signed, published, rolled out by sequence | None".
- [The `?v=` version marker that nothing reads](../../invariant-audit/assets/http.md:102) — open — **Related problem** (W-63): "No test, no script, no guardrail row mentions `?v=`".
- **No match found** for W-61 (the tests of dependent projects). Search terms: "install", "packaging", "version", "tag", "clean install".

## 25. The build runner

Ideas: V-70 to V-76, V-79 to V-83, V-85.

- [Unclebob quality tools map](../../../_closed/unclebob-quality-tools/map.md) — open — **Same idea** (V-79, V-80): the CRAP report, the mutation engine and jscpd are measured on this codebase, with a value bar set by the owner after seeing the output.
- [Build: production-first jscpd summary and a gate on new production duplicates](../../../_closed/unclebob-quality-tools/issues/08-build-jscpd-summary-and-gate.md) — claimed — **Same idea** (V-79).
- [The build journal records which step failed](../../fable-audit/issues/08-task-failed-step-in-the-build-journal.md) — open — **Same idea** (V-71): one more column in the journal, which is the report the idea asks for.
- [A step run of the tests stops at the first failure and does not say how to run the rest](../../retro-issue-bucket/issues/119-step-run-stops-at-first-failure-silently.md) — open — **Same idea** (V-71): the record is the missing "what to do next" line.
- [The full gate regenerates the two generated docs instead of failing on them](../../retro-issue-bucket/issues/94-gate-regenerates-the-two-generated-docs.md) — open — **Same idea** (V-82): a generated file that is written whether or not its bytes change.
- [Won't do 31](../../retro-issue-bucket/map.md:99) — won't do — **Decided against** (V-72, V-73): "Skip the browser tier when its inputs are unchanged."
- [The free-fn guardrail fails only in the full gate](../../retro-issue-bucket/issues/101-free-fn-guardrail-only-in-the-full-gate.md) — open — **Related problem** (V-70): which tier owns a check, and why a narrow run cannot see it.
- [The `pkill -f` record](../../retro-issue-bucket/issues/90-pkill-f-kills-its-own-shell.md) — open — **Related problem** (V-81): a process outlives its run, which is the process-group idea.

## 26. Agent-first tools

Ideas: W-64, W-85, W-86, W-87, W-92, W-93, V-74.

- [Work records map](../../../_closed/work-records/map.md) — open — **Part of it** (V-74): the operations of the work records live in `scripts/move_issue.py` and `scripts/validate_work_records.py`, which an agent reruns (`map.md:54`).
- [Probe feasibility: measure the isolation mechanism](../../pi-explain/issues/04-isolation-mechanism-prototype.md) — open — **Same idea** (W-92): measure the mechanism before building on it.
- [Prototype parts drawn by an agent](../../character-art-from-code/issues/07-prototype-agent-drawn-parts.md) — claimed — **Part of it** (W-92, W-93): the agent builds the tool that makes what it needs.
- [The `grep * . *` denial costs a turn because its reason starts with the problem](../../retro-issue-bucket/issues/109-grep-denial-reason-names-no-fix-first.md) — open — **Related problem** (W-64): the tool's refusal text is the only instruction the agent gets.
- [The `test-pattern` flag cannot select the tests of a spec scenario](../../retro-issue-bucket/issues/110-test-pattern-cannot-select-a-scenario.md) — open — **Related problem** (W-64): the agent's own CLI is the interface, and it does not cover the common case.

## 27. Permissions and safety

Ideas: W-67, W-68, W-69, V-87, V-88.

- [Close the key leak and the links in the story log](../../fable-audit/issues/01-task-security.md) — open — **Same idea** (V-88, W-69): keep a credential out of what the server serves, and out of what the model writes.
- [Fable audit decisions, D6](../../fable-audit/decisions.md:18) — decided — **Same idea** (W-69): "Close the leak, keep the listen address. One route layer refuses a request from another site."
- [Hex risk gate, line rules](../../../_closed/hex-comparison/assets/findings.md:45) — closed — **Related problem** (V-87, W-67): the record lists new URLs, process spawns, `unsafe` and secret env reads as a rule, and says "No step sorts a diff by risk" for this repo.
- [The `grep * . *` denial costs a turn](../../retro-issue-bucket/issues/109-grep-denial-reason-names-no-fix-first.md) — open — **Related problem** (V-87): a deny rule exists, and its text is the only thing that teaches the fix.
- **No match found** for V-88's supply chain (a pinned verifier checked against a SHA-256, a shared cache treated as public). Search terms: "supply chain", "checksum", "pin", "cache".

## 28. Models, delegation and cost

Ideas: W-70 to W-74, W-76, W-77, W-89, W-90, W-91.

- [Every writing and reviewing role runs on the Anthropic plan and stalls at its 5-hour limit](../../retro-issue-bucket/issues/122-anthropic-only-roles-stall-at-usage-limit.md) — open — **Same idea** (W-70): which model or plan each role runs on is the record's subject.
- [R2 of the weekly retro, the cost of a review](../../weekly-retro-2026-11-04/assets/dispositions.md:44) — open — **Same idea** (W-72): "A reviewer session costs $1.68 on average... The most expensive efforts of the week cost $20 to $104."
- [Long-term memory map run: a subagent cannot start subagents](../../../wiki/long-term-memory-map-run.md:15) — decided — **Related problem** (W-76): the depth of delegation, and who runs the reviews.
- [Scan the code again with another model family](../../../_closed/state-machines-next/issues/02-research-scan-again-with-another-model-family.md) — resolved — **Part of it** (W-75).
- [Parallel ticket runs without commits](../../../issues/pending/22-parallel-ticket-runs-without-commits.md) — open — **Part of it** (W-89, W-90): parallel agents in worktrees, and the queue on the build slot.
- [The delegate tool is missing, so the subagent steps of the after-plan skills cannot run](../../retro-issue-bucket/issues/93-delegate-tool-missing-from-the-session.md) — open — **Related problem** (W-73): a delegated run that silently does not happen.

## 29. Plan before code

Ideas: W-28, W-29, W-78 to W-81, W-83, W-84, V-50, V-89.

- [Write the build plan for the engine changes](../../../_closed/prompt-flexibility/issues/09-build-plan.md) — resolved — **Same idea** (W-28): the design is written before the engine tickets are cut.
- [Write the build plan of the response](../../../_closed/rust-rebuild-build/issues/27-write-the-build-plan-of-the-response.md) — closed — **Same idea** (W-78, W-80): the plan is checked by a reviewer subagent before the work starts (`:37`).
- [Build the scene entries](../../../_closed/long-term-memory-and-state/issues/17-build-scene-entries.md) — resolved — **Same idea** (W-79): "Write a short plan under `~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm17/plan.md`... If a decision above does not fit the code, stop and report it before you build" (`:31`).
- [State machines next map](../../../_closed/state-machines-next/map.md) — open — **Same idea** (W-84): "Plan, don't do. The tickets make decisions. The work goes to `work/issues/pending/`" (`map.md:14`).
- [Decide the direction of the Game tab](../../dashboard-design/issues/03-choose-the-direction.md) — open — **Same idea** (W-81): options are scored before one is chosen and built.
- **No match found** for V-50 ("ask who it is for"). Search terms: "who it is for", "the reader", "audience".

## 30. The owner's understanding

Ideas: W-94, W-95, W-96, W-98, W-99, W-100, W-102.

- [Pi Explain Panel map](../../pi-explain/map.md) — open — **Same idea** (W-94, W-95): `/explain` returns Markdown, a Mermaid diagram, or a self-contained HTML page in a side panel (`map.md:9`).
- [Metacognitive audit: confirm the vulnerability and derive the rule](../../../_closed/metacognitive-audit/issues/07-confirm-vulnerability-and-derive-rule.md) — open — **Same idea** (W-99, W-102): the audit measures how much of an AI-authored named concept the owner actually understood, and asks for a rule against it.
- [Hex risk gate](../../../_closed/hex-comparison/assets/findings.md:43) — closed — **Part of it** (W-100): a diff sorted into `clean`, `flagged` or `dax` is a risk lane, and the same record says "No step sorts a diff by risk" for this repo (`findings.md:48`).
- [Research: worked case on `CONTEXT.md`](../../conceptual-integrity/issues/06-prototype-worked-case-context.md) — open — **Related problem** (W-102): whether a written entry makes a writer align, which is the question under "the owner's understanding of what the agent wrote".
- **No match found** for W-96 (no AI-written prose under the owner's name). Search terms: "authorship", "unedited", "proofread", "under his own name", the id.

---

## Summary

`match` counts the records listed above. Some records serve two groups; each is counted in each group it serves.

| # | Group | Matches | Strongest relation |
|---|---|---|---|
| 1 | Second opinions on a change | 6 | Same idea |
| 2 | How the owner reads a change | 0 | no match found |
| 3 | Agent self-review and review reports | 4 | Decided against |
| 4 | Proof that a change works | 4 | Same idea |
| 5 | Test-first and failing proofs | 6 | Same idea |
| 6 | Session start | 2 | Related problem |
| 7 | Browser-driven UI testing | 4 | Same idea |
| 8 | Recorded and replayable runs | 4 | Same idea |
| 9 | What earns a test its place | 3 | Related problem |
| 10 | Property tests | 2 | Part of it |
| 11 | Untrusted input to the app | 3 | Same idea |
| 12 | Spec text tied to code and tests | 4 | Same idea |
| 13 | A record of what the owner signed off | 4 | Part of it |
| 14 | Gate model checks | 4 | Same idea |
| 15 | Modelling techniques | 4 | Part of it |
| 16 | Adopt VibeStack itself | 2 | Related problem |
| 17 | Agent playtests and game balance | 4 | Same idea |
| 18 | How he builds games | 3 | Part of it |
| 19 | Shape of agent instructions and skills | 5 | Decided against |
| 20 | Lessons turned into rules | 5 | Decided against |
| 21 | Agent conduct rules | 6 | Part of it |
| 22 | When the agent stops and what it reports | 3 | Related problem |
| 23 | Commit history, branches and session records | 3 | Decided against |
| 24 | Release and packaging checks | 3 | Decided against |
| 25 | The build runner | 8 | Same idea |
| 26 | Agent-first tools | 5 | Part of it |
| 27 | Permissions and safety | 4 | Same idea |
| 28 | Models, delegation and cost | 6 | Same idea |
| 29 | Plan before code | 5 | Same idea |
| 30 | The owner's understanding | 4 | Same idea |

Groups with at least one match: 29 of 30. The group with none is 2, how the owner reads a change.

The sections name 36 ideas that found no match at all: W-3, W-7, W-8, W-10 (the whole of group 2); W-14, V-47; W-25; V-4 (its one rule); V-16; V-41; V-28, V-30, V-35; V-44, V-45, V-67, V-77, V-78, V-86; W-31, W-32; W-33, W-34, W-35, W-40, W-41, W-43; V-66; W-51, W-53, W-54, W-101; W-61; V-88; V-50; W-96. An idea that a section does not name has a match in that section's list.
