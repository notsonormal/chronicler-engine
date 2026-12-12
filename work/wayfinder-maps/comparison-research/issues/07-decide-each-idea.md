# Decide adopt, reject or defer for each idea

Type: grilling (HITL)
Status: resolved
Blocked by: 03, 04, 05, 06, 08

## Question

For each idea that the owner picks from [the full list of candidate ideas](08-list-every-candidate-idea.md), and each idea that the four research tickets cover, does the owner adopt, reject or defer it? For each adopted idea, where does it go next?

## Context

- The research is in [the review ideas](03-willison-review-ideas.md), [the process and safety ideas](04-willison-process-ideas.md), [spec drift](05-vibestack-spec-drift.md) and [the model and property checks](06-vibestack-model-checks.md). Each pack ends with questions for the owner. Read those first.
- Decide each idea here, on its merit. Other work on the same ground is shown as "also in" and does not decide it (see the map's Notes). Two ideas have an open decision ticket on another map, and they are still decided here:
  - Make each new test fail once, as proof. Also in: [Make the mutation check unconditional](../../retro-issue-bucket/issues/23-unconditional-mutation-check.md), deferred by the owner on 2026-10-25.
  - The spec-drift warning. Also in: [A rule quote in a TLA+ model drifts from its spec scenario, and no check finds it](../../retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md). Adopting it means reopening part of [Decide the role of the statechart skill](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md).
- The owner first picks from the full list which ideas get a decision here and which need research first. The table below holds only the ideas that tickets 03 to 06 researched.
- The other eleven researched ideas, with the research recommendation for each (recommendations, not decisions):

| # | Idea | Research recommends |
|---|---|---|
| 1 | A cross-family judge confirms each P1 review finding | Adopt, P1 only, from a frozen findings file |
| 2 | Screenshots of a render-visible change kept in the ticket's `assets/` | Adopt; defer the `AGENTS.md` hook |
| 3 | The owner reads the spec and doc diff first | Adopt, one line in both after-plan workflows |
| 4 | A baseline build at session start | Reject as written |
| 5 | Commit approval | Reword the rule, and restore the denies for destructive git commands |
| 6 | A trailer that names the model on each agent commit | Adopt, as a `prepare-commit-msg` hook |
| 7 | A clean-install smoke step | Adopt, report-only |
| 8 | Liveness: "a Job always ends" | Defer: TLC finds three model faults first |
| 9 | Witness goals | Adopt the TLC coverage report; defer reachability goals |
| 10 | A driver protocol for trace tests | Reject; statechart ticket 04 still stands |
| 11 | Property tests for pure domain functions | Adopt for `HistoryCut`; defer the rest |

- Idea 5 changes what an agent may do with git, and only the owner rules on that. Idea 10 and the spec-drift warning touch a decision that only the owner reopens.
- Ask one idea at a time (`/grilling`). Group ideas that touch the same file, for example ideas 1 and 3 (the after-plan workflows) or ideas 8 and 9 (`verify-gate`).

## Output

The answer records one line per idea: the decision, the owner's reason when it differs from the recommendation, and the "also in" records. Each adopted idea gets its own ticket on this map that links the "also in" records. Each deferred idea keeps its reason and what would bring it back. Close this map when every idea has a decision.

## Answer

All 191 candidate ideas have a decision, taken in six batches of groups with the owner in chat on 2026-11-28. 26 adopted decisions became tickets 11 to 36 of this map (first written as pending one-off issues 28 to 53, moved here the same day at the owner's request), each with an "Also in" list that informs and does not decide. Ticket 24 was widened in batch 4. The build cost table of `AGENTS.md` was fixed in place. Every deferred idea names what brings it back; every rejected idea gives its reason. A script checked that each id of [the list](../assets/candidate-ideas.md) appears below.

### Batch 1: testing and games, groups 7, 8, 10, 17 and 18 (owner, 2026-11-28: "Ok" to every recommendation)

Adopted, each with its own ticket on this map:

- W-30, W-36, W-37: run many Autoplay games to find story faults. [Ticket 11](11-autoplay-story-fault-trials.md).
- W-34: a deterministic Game run. [Ticket 12](12-deterministic-game-run.md).
- W-39: the agent generates images and judges them. [Ticket 13](13-agent-generates-and-judges-images.md).
- V-17: browser tests wait on events. [Ticket 14](14-browser-tests-wait-on-events.md). The guardrail already refuses a sleep without a reason; five reasoned sleeps remain.
- W-22: tests replay recorded LLM answers. [Ticket 15](15-tests-replay-recorded-llm-answers.md).
- V-12, V-13: save failing generated cases, fixed seeds. [Ticket 16](16-saved-failing-cases-and-seeds.md).
- V-3: property tests for `HistoryCut`. [Ticket 17](17-history-cut-property-tests.md).

Deferred, with what brings each back:

- Balance numbers (group 17): the game has none yet. Back when a system with numbers lands, such as combat or resources.
- W-42, human play is the judge: the owner does not play by hand (fable audit D16). Back when the owner plays.
- W-24, W-25, phone and desktop sizes and a debug API for scripted playthroughs: back when the dashboard must work on a phone.
- V-10, random browser exploration: back when the browser tier is fast enough to carry it (92 to 210 s today).
- V-14, a nightly run: back when a test is too slow for the gate.

Rejected:

- W-31, W-32 (AI against AI, an LLM plays through a tools plugin): Autoplay is already the product form.
- W-35, W-38, W-40, W-41, W-43 (every version playable, branch previews, the three.js recipe, games as a testbed, a sound-harm warning): they suit static browser games, not a local engine.
- W-33 (ask for qualities, not features): a prompting habit, not a practice to record.
- W-65 (Rodney): the UI investigator already gives the agent a browser.
- W-23 (known-input mode and audio clips): made for a sound project.
- V-16 (tests from contract files): Chronicler has no contract files.

### Batch 2: review, proof and test-first, groups 1 to 5 (owner, 2026-11-28: "ok" to every recommendation)

Adopted, each with its own ticket on this map:

- W-1, W-5: a judge from another model family confirms each P1 finding, from a kept findings file. [Ticket 18](18-cross-family-judge-of-review-findings.md).
- W-75: run both models on one real item before a role moves. [Ticket 19](19-compare-models-before-a-role-moves.md).
- W-3: the owner reads the spec and doc diff first. [Ticket 20](20-owner-reads-spec-and-doc-diff-first.md).
- V-1: the review briefs ask for defects. [Ticket 21](21-review-briefs-ask-for-defects.md).
- W-4, W-15, W-18, W-16 (manual half), with W-19 and W-26 as cautions: executed evidence kept with the ticket. [Ticket 22](22-executed-evidence-kept-with-the-ticket.md).
- W-11, W-12, W-13, W-16 (revert half): each changed test fails once. [Ticket 23](23-each-changed-test-fails-once.md). This reverses the owner's deferral of retro ticket 23 (2026-10-25).
- V-7: never weaken a test. [Ticket 24](24-never-weaken-a-test.md).

Deferred:

- W-2, W-6, a second family reviews every change: back when ticket 18 shows the second family catches findings the first missed.
- W-20, W-21, W-66, video demos, contact sheets, streamed evidence: back when a screenshot cannot show a change.

Not decided:

- W-8, stop reading every line of trusted kinds of work: the owner's own practice, with no recommendation. Ask again at the end.

Rejected:

- W-9 (a fresh "Review changes made today" session): the review subagents already start fresh.
- W-7 (line comments in a pull request): there is no pull-request flow, and pending issue 22 rejects one.
- W-10 (the author reviews first, small pull requests): the after-plan workflows review before the hand-off; the evidence part is ticket 22.
- V-2 (review the draft two or three times): the review loop already runs passes.
- W-17 (a validation mechanism in every brief): `AGENTS.md` already says "Ask for proof of work, not a summary".
- V-15 (test the checker): the guardrails have their own tests, and the gate model has 25 mutants.

### Batch 3: session start, test placement, untrusted input, spec ties, sign-off, groups 6, 9, 11, 12 and 13 (owner, 2026-11-28: "ok" to every recommendation)

Adopted, each with its own ticket on this map:

- V-6: extend an existing journey test first. [Ticket 25](25-extend-a-journey-test-first.md).
- V-11: malformed input is refused and changes nothing. [Ticket 26](26-malformed-input-is-refused.md).
- V-40: storage data only through a validating parser. [Ticket 27](27-validated-reads-from-storage.md).
- V-18: warn when a quoted spec sentence changes. [Ticket 28](28-warn-when-a-quoted-spec-sentence-changes.md). This reopens one case of [statechart ticket 04](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md), noted in its Comments.
- V-43: one table of what each build step proves. [Ticket 29](29-what-a-green-build-step-proves.md).

Deferred:

- V-19, the text tie for the 611 `SCENARIO` tags: back when ticket 28 has run for a while without false warnings.
- V-20, a ledger of reviewed rules: back when ticket 28 exists, since its fingerprints are the base.
- V-36, note each rule a check forced: back when TLC forces new rules into the gate model.

Rejected:

- W-14 (run the tests first in each session): about 130 s per run, every session would queue on the build slot, and the run rewrites two generated docs.
- W-27 (tell the agent how to run the tests): the `AGENTS.md` build table does it.
- W-47 (a session-start hook): made for remote sessions; the worktree start step already links `.env`.
- V-4 (test only bugs a user would meet): already in `CODING_STANDARDS.md`.
- V-5 (real services, fakes only at the network boundary): already practice.
- V-9, V-39 (rules about generated code): Chronicler has no generated code.
- V-41 (each event names its sender): a local app with one user.
- V-8 (each test cites its spec): `validate_feature_spec.py` and the `CASE` tags do it.
- V-37, V-38 (VibeStack's spec format): Chronicler's specs are Gherkin, and the gate model already quotes them.
- V-32 (unproved facts become rules): TLC searches every state.

### Batch 4: models, VibeStack itself and agent rules, groups 14, 15, 16 and 19 to 22 (owner, 2026-11-28: "ok" to every recommendation)

Rule of this batch: a conduct rule with no count behind it, and not already in the repo, is deferred until a count shows the problem.

Adopted:

- V-23, coverage half: the TLC coverage report. [Ticket 30](30-tlc-coverage-report.md).
- V-22: bound the writer-call loop in the gate model. [Ticket 31](31-bound-the-writer-call-loop-in-the-gate-model.md).
- V-51, narrow: the agent decides reversible choices. [Ticket 32](32-agent-decides-reversible-choices.md). Counted: 237 numbered answers in 79 sessions.
- V-54: joined to [ticket 24](24-never-weaken-a-test.md), which now covers every check.

Deferred:

- V-21, a Job always ends: back when ticket 31 lands.
- V-34 and the witness half of V-23: back when coverage shows steps never reached.
- V-30, a lossy-network model: back when a bug from a repeated request appears. Not checked whether the model already repeats requests.
- W-46, trim the skills by hand: back when a count shows the skill list costs context or misleads.
- V-55, fix root causes: back when a review count shows symptom fixes.
- V-49, restate the goal: back when a count shows agents drift from the goal.
- V-65, give up after five rounds: back when a count shows agents loop on one gate failure.

Rejected:

- V-24, V-46 (a trace driver): no read seam carries the holder or the failure line (ticket 06).
- V-25 to V-29, V-31, V-33, V-35, V-42: Quint and proof conventions that already hold in TLA+ or do not apply.
- V-44, V-45, V-67, V-77, V-78, V-86: VibeStack's proofs, codegen and shell are TypeScript-only.
- W-44 (a minimal `AGENTS.md`): the owner's retro Won't do 09 still holds; no new evidence.
- W-49, V-48, V-62, W-45, W-97, V-58, V-52, V-56: already rules or practice here.
- W-48, W-50, V-47, V-63, V-68: text with no problem behind it.
- W-82, V-53, V-57: clash with existing rules (stop and say so, the docs tree, WHY comments).
- V-59, V-60, V-61, V-64: VibeStack's whole principle set, a general type style, React lints, a Use/Never stack table.
- V-66 (a fixed stop-report order): the after-plan workflows set their own hand-off.
- W-88 (steer mid-run): pi already allows it.

### Batch 5: git, release, the build, tools and permissions, groups 23 to 27 (owner, 2026-11-28: "ok" to every recommendation)

Adopted:

- W-51, W-54: commit trailers name the model and the pi session. [Ticket 33](33-commit-trailers-name-model-and-session.md).
- W-60: a report-only step that starts the packaged binary. [Ticket 34](34-clean-install-smoke-step.md).
- W-68: restore the destructive git denies. [Ticket 35](35-restore-the-destructive-git-denies.md).
- W-67: commit approval as a list of commands. [Ticket 36](36-commit-approval-as-a-command-list.md).
- Not a listed idea: the build cost table of `AGENTS.md` was 1.5 to 3 times too low (ticket 04). Fixed in place on 2026-11-28 from the passing runs of 2026-11-14 to 2026-11-28.

Deferred:

- V-71, a structured build report: back when a count shows agents misread the build log.
- V-72, V-73, check only what a change reaches and remember a pass: back when the build-slot waits are counted.
- V-79, V-80, V-81, V-82: back when a count shows the problem. Correction after the decision: `python build.py duplicates` already finds copied code with jscpd, so V-79 is partly in place.
- V-74, operations as typed subcommands: back when a count shows trouble from the loose scripts.
- V-87, a hard deny on editing check files: back when the rule of ticket 24 is broken.
- W-69, a sandbox with test-only keys: back when the container setup is known.

Rejected:

- W-56, W-57, V-69 (PRs, branch refactors, a develop branch): no remote review flow; worktrees allow throwaway work. Also in pending issue 22.
- W-53 (why-first bodies and a changelog): the changelog was deleted on purpose (`cb04be7`).
- W-52, W-58, W-59, W-101, W-55: already practice, a habit, no releases, or 1.4 GB of sessions.
- W-62: the generated-doc check exists.
- W-61, W-63, V-84: no dependents, the opposite of this repo's choice, no tags.
- V-70, V-75, V-83, V-85, V-76: the tiers, the setup checks and the doc path checks exist; no CI; template features.
- W-64, W-93, W-85, W-86, W-87, W-92: the tools exist or the agents already follow the habit.
- V-88 (verifier hashes, public caches): a local build with `Cargo.lock`.

### Batch 6: models and cost, planning, the owner's understanding, groups 28 to 30 (owner, 2026-11-28: "that's fine")

No new issues.

Deferred:

- W-73, spend per session and a hard budget cap: back when a count shows spending the owner did not expect.
- W-28, one living design spec: back when a count shows settled decisions coming back.
- W-94, W-95, a walkthrough of each change: back when a count shows the owner asking what a change did.
- W-100, named risk levels: back when a kind of work gets the wrong weight of review.
- W-8, how much of a change the owner reads (batch 2 left it open): back when a fault reaches the code that the owner's reading would have caught. No count today; the known weakened test passed two agent reviews and is in ticket 24.

Rejected:

- W-70, W-71, W-72, W-74: `AGENTS.md` and the roles already set model, effort and when to delegate.
- W-89: the `prototype` skill builds throwaway code.
- W-76, W-77, W-90, W-91, W-84, W-83: personal habits, not repo practices.
- W-78, W-79, W-80, W-81, V-89, W-29, V-50: maps, grilling, plan mode, the `work/` tracker and the design skills already do this.
- W-96, W-98, W-102: agents write the docs by design, one person cannot balance a team, and publishing reports belongs to the wiki.
- W-99, the owner keeps high-level design, as a separate idea: the counted part (237 numbered answers in 79 sessions) is in ticket 32.
