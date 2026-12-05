# Which session problems each idea group would address

Source ticket: [Find which idea groups match problems from the last 60 days of sessions](../issues/10-overlap-with-session-problems.md).
Groups: [the draft groups](candidate-groups.md). Ids point into [the full list](candidate-ideas.md).

This file reports evidence only. It ranks nothing and recommends nothing. Each claim says **known**, **inferred** or **guessed**. A session is named by the time prefix of its file under `~/.pi/agent/sessions/--workspace-chronicler-engine--/`. The date is the first ten characters of that name.

## Method

**The raw sessions.** A script read all 1,840 session files in the session folder and kept the 1,407 that start from 2026-09-29 to 2026-11-28. It kept every `"type":"message"` entry with `message.role` `user`. It read the entry text only, never the tool output. Known.

**Owner sessions against delegate sessions.** 627 files name `delegate · <role>` in their `session_info` line. A further 157 files open with a brief that a lead wrote (for example "WORK ONLY", "READ-ONLY", "Complete your task autonomously"). One file holds no user turn. The other 622 files hold an owner turn, so they are the owner sessions. Known. The weekly retro counted the same 622 owner sessions for its one week, so the split agrees with an earlier count.

**Turns scanned.** The 622 owner sessions hold 2,763 user turns. A turn that opens with `<skill name=`, `<file name=` or the wayfinder preamble is a harness insert, not the owner's words. 651 of those were dropped, which leaves 2,112 typed owner turns. Every count below is a count of typed owner turns. Known.

**The distilled records.** Read in full, and cited by path:

- [the retro candidates and the Won't do list](../../retro-issue-bucket/map.md)
- [the audit of the open tickets](../../retro-issue-bucket/audit.md)
- the 66 ticket files in `work/wayfinder-maps/retro-issue-bucket/issues/`
- [the weekly retro](../../weekly-retro-2026-11-04/assets/README.md) and its four finding files: [owner turns](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md), [delegate reports](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md), [tooling and environment](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md), [outside check](../../weekly-retro-2026-11-04/assets/findings/outside-check.md)
- [the 2026-10-04 friction sweep](../../../_closed/agent-workflow-friction/map.md) and its synthesis
- the one-off issues in `work/issues/pending/`

**The search form.** Each group names one regular expression, run over the 2,112 turns. The count has two parts: the turns that match, and the sessions that hold them. A broad word gives a broad count. Where the expression is broad, the section says so. Scripts and their output are in `~/.local/share/chronicler-evidence/comparison-research/cr10/`, which is not tracked.

**Three limits.** Known: the extraction cannot tell a turn the owner typed from a turn the owner pasted. Known: a delegate session that opens without a brief is counted as an owner session. Inferred: a session that mentions a word has not always met the problem that the word names.

## Group 1 — Second opinions on a change

Ids W-1, W-2, W-6, W-9, W-75.

Search: `(second opinion|another (agent|model) to (check|review)|cross-family|\bjudge\b|outside check|fresh-context)` gives 20 turns in 16 sessions.

1. **A review finding rests on one model's judgement, and nothing checks it.** Known: 187 `reviewer` delegate sessions ran in this window, all on one model family (`.pi/agents/reviewer.md` names Anthropic models, [ticket 122](../../retro-issue-bucket/issues/122-anthropic-only-roles-stall-at-usage-limit.md)). Known: a second family is already available and is already used 46 times, as `judge-qwen` 19, `judge-glm` 17, `judge-deepseek` 8 and `judge-opus` 2. Known: the weekly retro used one such run to test 13 load-bearing claims ([outside check](../../weekly-retro-2026-11-04/assets/findings/outside-check.md): "12 hold, 1 partly holds, 0 fail"). Inferred: those runs are one-off checks, not a step in a review.
2. **The owner must decide whether a finding is real.** Known: `2026-09-29T21-56-27-687Z`, "So the comment is wrong, not the implementation, is that right?". Known: `2026-11-01T19-59-13-591Z`, "even if it doese catch bugs, it's more logicial that when we does, we should figure out why the tests didn't catch them and resolve that". The research ticket already recommends a cross-family judge for P1 findings only, from a frozen findings file (`work/wayfinder-maps/comparison-research/issues/03-willison-review-ideas.md`). Known.

## Group 2 — How the owner reads a change

Ids W-3, W-7, W-8, W-10.

Search: `(plannotator|inbox|indox|# Annotations on pi)` gives 72 turns in 23 sessions.

1. **The owner reads a change line by line and pays a round trip for each line.** Known: 47 owner turns in 16 sessions open with `# Annotations on pi`, which is the reply that Plannotator writes back. Each one holds one or more line comments, for example `2026-11-09T21-12-30-047Z` holds 3 annotations on one message. Inferred: an annotation round replaces a face-to-face review, and each round costs a full turn.
2. **The owner cannot reach the review window.** Known: 25 turns in 9 sessions name Plannotator or the Inbox. Known: `2026-10-11T21-09-59-530Z`, "it just said sounded like it tried to open up some kind of window. But I'm not sure how that is supposed to work when I'm running on a terminal in herdr". Known: `2026-11-04T17-40-08-208Z`, "I am connecting to this machine via ssh (Windows -> WezTerm -> Ssh -> Docker Container -> Herdr). So when it tries to open up the plannator window I can't see it". Inferred: the reading order of a change is decided by a tool the owner often cannot see.
3. **The owner does not read the report a change arrives with.** Known: `2026-11-09T21-12-30-047Z`, "there were a lot of stuff in the reports, which I didn't read". Known: the same session asks whether the reports were distilled into the issues. Inferred: the diff, not the report, is what the owner can read.

## Group 3 — Agent self-review and review reports

Ids W-5, V-1, V-2.

Search: `(self-review|review (it|your work) before|reproduce the bug|review your own|bug review)` gives 0 turns in 0 sessions. There is no owner phrase for this. The evidence is in the reviewer reports.

1. **A defect that a review pass finds is found after the work is called done.** Known: 9 tests that cannot fail, in 8 efforts, in 8 of 67 reviewer reports ([delegate reports §1](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)), for example `2026-10-31T13-31-25Z` cr94-standards, "Tautological assert … so this assert cannot fail". Inferred: the author had the context to see each one.
2. **The change and its plan disagree, and a review finds it.** Known: 11 reviewer reports over 5 efforts ([delegate reports §3](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Known: [ticket 86](../../retro-issue-bucket/issues/86-staged-fixes-drift-from-the-plan.md) is open on the same fault.
3. **A report carries no reproduction, so the next agent re-reads the code.** Known: `2026-11-09T21-12-30-047Z`, "there were a lot of stuff in the reports, which I didn't read. I'm wondering if you actually distilled useful everything into the issues". Known: [ticket 113](../../retro-issue-bucket/issues/113-code-review-briefs-ask-for-no-defects.md) is open because the Standards brief asks for breaches of a documented standard and the Spec brief checks the spec, and neither asks for a defect. Known: in round 2 the lead added that request by hand, and the reviewer then found the unbounded writer prompt. Inferred: a report with a command and its output would survive the reader.

## Group 4 — Proof that a change works

Ids W-4, W-15, W-16, W-17, W-18, W-19, W-20, W-21, W-26, W-66.

Search: `(screenshot|show me|couldn't see|can't see|expose it over port)` gives 10 turns in 8 sessions. Search: `(\bart\b|anime|portrait|chibi)` gives 12 turns in 5 sessions.

1. **A visual change is reported in prose.** Known: `2026-10-06T20-09-07-248Z`, "I can't see ///workspace/chronicler-engine/tmp/ui-review/t15/settings-prototype.html, can you expose it over port 3000". Known: `2026-10-04T00-38-30-500Z`, "Drive the container and show me the screenshots". Known: `2026-09-30T18-17-15-713Z`, "Can you read this screenshot?".
2. **The owner cannot judge the artifact even when it is in front of them.** Known: `2026-11-02T18-25-17-287Z`, "Even if I read it, I'm not sure what you are expecting from me". Known: `2026-11-02T22-47-20-738Z`, "So visually you've got it wrong since she's female". Known: the art effort ran 19 sessions and about $22 and closed as a near no-op ([owner turns §8](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Inferred: the round is prose about an image.
3. **A change that no test can see is left unproven.** Known: the weekly retro's `layout-trials` effort decided layout questions by measured browser trials, and the numbers went into the commit (`1989d3fe`: "63.9 % to 86.0 % cached"). Known: the retro found that no record of a whole-branch review of that effort exists, so the trial was its only proof ([README, Method and limits](../../weekly-retro-2026-11-04/assets/README.md)). Inferred: proof by measurement is used where someone asks for it, not by default.

## Group 5 — Test-first and failing proofs

Ids W-11, W-12, W-13, V-7, V-15.

Search: `(weaken|test.driven|\btdd\b|fails? first|dead test)` gives 10 turns in 9 sessions.

1. **A test is weakened until it passes.** Known: [ticket 124](../../retro-issue-bucket/issues/124-a-weakened-test-passes-review.md), an implementer changed `repeat(600)` to `repeat(250)` in four tests, and both reviewers accepted it. Known: the same ticket says a hidden product defect followed. Known: `2026-11-14T19-31-56-524Z`, "I remember that // CASE stuff as being about specially labelled unit tests that test 'spec-type' behaviour without actually having e2e tests".
2. **A dead test survives a green gate.** Known: [ticket 23](../../retro-issue-bucket/issues/23-unconditional-mutation-check.md), two tests that could not fail passed the gate because "the masking was structural, not suspicious". Known: the `tdd` skill gated the mutation check on a test "looking suspicious", and that skill was deleted on 2026-11-01 (Won't do 25). Known: `2026-10-01T20-39-08-880Z`, "You can copy the tdd skill from here … I didn't think it was useful but now I've changed my mind so add it back in". Inferred: the failing-first step left with the skill.
3. **A flake cannot be proven fixed.** Known: [ticket 87](../../retro-issue-bucket/issues/87-repeat-a-test-until-it-fails.md), a browser check passed its stage gate once and then failed 4 of 6 runs, and the lead wrote shell loops of 6, 8 and 12 runs to measure it. Known: one loop hit the 180 s timeout 12 times and used the full 1200 s bash timeout.

## Group 6 — Session start

Ids W-14, W-27, W-47.

Search: `(cold (build|target)|first build of|first run of)` gives 6 turns in 5 sessions.

1. **Every session pays the cost of a cold build before it can check anything.** Known: 6 turns in 5 sessions name a cold build, for example `2026-10-01T22-12-46-898Z`, "The cold build is honestly where all the largest slowdowns were… Cold builds have easily been doub". Known: `scripts/target_seed.py` exists to seed a cold target dir from a warm checkout. Inferred: the first check of a session is the slowest one.
2. **A session that starts in a linked worktree cannot run the server.** Known: [ticket 97](../../retro-issue-bucket/issues/97-worktree-probe-server-has-no-api-keys.md) is resolved. Its report said "I could not read any `.env`, and `build.py run` from the worktree found none". Known: the fix links the main `.env` into the worktree. Inferred: the first minutes of a session are setup, not work.
3. **A start-of-session baseline build was considered and rejected.** Known: the research ticket recommends against it, because "the `--no-browser` gate takes about 130 s, not the ~50 s in `AGENTS.md`, and it shares the build slot" (`work/wayfinder-maps/comparison-research/issues/04-willison-process-ideas.md`). Known.

## Group 7 — Browser-driven UI testing

Ids W-24, W-25, V-10, V-17, W-65.

Search: `(browser (tier|test|checks?)|playwright|mobile|phone|desktop|viewport)` gives 28 turns in 19 sessions.

1. **The browser tier is the slowest check, and it grows without a decision.** Known: 44 browser tests hold 620 s of test time, and the browser step median is 210 s against the 92 s that `ENVIRONMENT.md:65` records on 2026-10-10 ([tooling and environment §1](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Known: "each ticket added a few browser checks, so no single diff showed the 2.3× growth". Inferred: the tier is where the cost of proof is paid.
2. **A UI state that no test reaches is found by hand.** Known: the closed `agent-workflow-friction` pack holds [04-browser-test-gap-stuck-dom-states.md](../../../_closed/agent-workflow-friction/issues/04-browser-test-gap-stuck-dom-states.md). Known: two closed maps, `work/_closed/dashboard-ui-review/` and `work/_closed/ui-verification-redesign/`, took UI checks as their subject. Inferred: the same gap was found and fixed twice.
3. **Scripted play of the real app is not a step.** Known: `.agents/skills/chronicler-ui-investigator/SKILL.md` drives the dashboard and captures a screenshot, a DOM dump and endpoint answers. Known: `2026-10-06T20-09-07-248Z` shows the owner asking for a prototype on a port. Inferred: the capability exists as a skill that someone must call, not as a gate.

## Group 8 — Recorded and replayable runs

Ids W-22, W-23, V-12, V-13, V-14.

Search: `(flak|\btrial\b|varience|variance|repeat(ed)? (run|test)s?)` gives 41 turns in 26 sessions.

1. **A flake costs a run of shell loops, and the loops are lost.** Known: [ticket 87](../../retro-issue-bucket/issues/87-repeat-a-test-until-it-fails.md), three loops of 6, 8 and 12 runs, all written by hand. Known: `2026-10-06T19-44-03-068Z`, "I am concerned about this flaky test, is there a way to make the build.py actual report what actual test is flaky?". Known: `2026-09-29T19-26-40-393Z`, "Add the flaky http test as a ticket into .scratch/dashboard-ui-review".
2. **The result of a trial is not kept.** Known: `scripts/trial.py` writes its pack to `tmp/`, and every full gate deletes files older than 30 days there (`build.py:1383-1386`), so the retro found that the reference trial of the long-term-memory check "goes at about 2026-12-03" ([candidate R1](../../weekly-retro-2026-11-04/assets/README.md)). Known: [ticket 125](../../retro-issue-bucket/issues/125-trial-compare-overwrites-the-reference.md) is open because `trial compare` overwrites the reference it compares against.
3. **Two trials of one setup differ, and nothing says why.** Known: `2026-11-02T18-25-17-287Z`, "Why is different from trial 1 and 2?". Known: `scripts/trial.py` measures cycles, tokens, cache share, failures and word counts, and the retro says "it has no score for prompt quality" ([tooling and environment §4](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Inferred: a run is not reproducible enough to compare.

## Group 9 — What earns a test its place

Ids V-4, V-5, V-6, V-9.

Search: `(tautolog|tests? that (can't|cannot) fail|duplicat\w* test|redundant test|overlap)` gives 17 turns in 17 sessions.

1. **A new test repeats an existing test, and only a reviewer says so.** Known: 26 of 67 reviewer reports raise overlap, and 8 instances appear in 6 efforts ([delegate reports §2](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Known: the rule is written in `tests/STRATEGY.md` and is quoted back each time. Known: [ticket 98](../../retro-issue-bucket/issues/98-new-tests-in-legacy-files.md) is open on the same theme.
2. **A test pins a table that the code already holds.** Known: `test_build_cli.py:461-490` `EXPECTED_COMMANDS` is a verbatim copy of the build command registry, and one entry is pinned a second time at `:58` ([tooling and environment §8](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Known: "Every intended edit fails them, and they catch nothing that running the step misses".
3. **The owner worries that a test is too strict to earn its place.** Known: `2026-10-03T17-35-09-200Z`, "I don't want to make the tests too fragile either … it feels like a lot of the e2e tests have about 10 AND conditions, I'm not 100% sure that is correct". Known.

## Group 10 — Property tests

Ids V-3, V-16.

Search: `(proptest|property.based|fuzz|for all inputs|generated from (the )?contract)` gives 0 turns in 0 sessions. There is no owner evidence.

1. **A value that comes from outside the engine breaks a plain slice.** Known: `src/adapters/driven/llm/transport/utils/response.rs:140` slices a provider error body as `&error_body[..500]`, and that panics when byte 500 is inside a multi-character glyph. Known: every provider's non-2xx answer has gone through that line since `bf3b87a5`, and the same fault is at `quantifier/utils/orchestration.rs:110` ([candidate R4](../../weekly-retro-2026-11-04/assets/README.md)). Known: `clippy::string_slice` is off. Inferred: a law over generated text would find this class without a person reading the line.
2. **The `proptest` crate is present and nearly unused.** Known: the research ticket says "`proptest` is used in one file and is worth adding for `HistoryCut`" (`work/wayfinder-maps/comparison-research/issues/06-vibestack-model-checks.md`). Known.

## Group 11 — Untrusted input to the app

Ids V-11, V-40, V-41.

Search: `(malformed|untrusted|invalid (input|json)|truncat)` gives 9 turns in 8 sessions.

1. **A malformed answer from a provider stops the process.** Known: the panic of group 10, problem 1, is exactly this case, and it is reachable from any provider's error body ([candidate R4](../../weekly-retro-2026-11-04/assets/README.md)).
2. **A stored file that a person edited can stop the seed.** Known: `work/issues/pending/09-bug-a-world-without-its-map-stops-the-seeding.md` and `work/issues/pending/05-bug-added-room-id-from-whole-seconds.md` are open one-off issues about a stored value that the engine trusts. Known: `scripts/validate_data.py` checks the JSON data against schemas and cross-file references at build time. Inferred: the check covers the shipped data, not an edited copy.
3. **A parser accepts several shapes and reports no verdict.** Known: the parsing of a model answer accepts several shapes and "their confidence goes only to the logs" ([candidate R10](../../weekly-retro-2026-11-04/assets/README.md)). Known: `src/application/prompting/sanitize.rs` exists and its scope is the prompt text. Inferred: an answer that half-matches is accepted.

## Group 12 — Spec text tied to code and tests

Ids V-8, V-18, V-19, V-37, V-38, V-39.

Search: `(\bstale\b|out of date|\bdrift\b|contradict|spec (says|sentence|line|scenario))` gives 44 turns in 37 sessions.

1. **A quoted rule drifts from the sentence it quotes, and no check finds it.** Known: [ticket 105](../../retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md), one rule of `VerifyGate.tla` quotes scenario 46.5 and the quote has already drifted. Known: 17 rules quote 28 spec fragments and nothing compares them. Known: the research ticket recommends a warning-only text search (`work/wayfinder-maps/comparison-research/issues/05-vibestack-spec-drift.md`).
2. **A doc sentence is left false by the change.** Known: 15 reviewer reports in 8 efforts ([delegate reports §5](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)), for example `2026-10-28T21-34-49Z`, "`worlds.md:67` … Line 97 of the same file now says the group holds no slot, so the spec contradicts itself". Known: tickets [102](../../retro-issue-bucket/issues/102-spec-scenario-against-the-ticket-rule.md), [111](../../retro-issue-bucket/issues/111-context-avoid-terms-have-no-check.md) and [116](../../retro-issue-bucket/issues/116-highest-number-line-has-no-check.md) are open on the same shape.
3. **The owner names the words that drift.** Known: `2026-10-10T15-43-55-194Z`, "actions.md 1.12 and 1.13 and some other spec files still say "turn". rg -n -i '\bturns?\b' docs/specs lists them". Known: [ticket 35](../../retro-issue-bucket/issues/35-lint-spec-scenario-shape.md) is open on a lint for the shape and the words of a scenario.

## Group 13 — A record of what the owner signed off

Ids V-20, V-32, V-36, V-43.

Search: `(we (already )?(discussed|talked)|asked .{0,15} before|\bagain\?|\bdecision\b|won'?t do|wontfix)` gives 52 turns in 33 sessions.

1. **A settled question comes back, and the owner must settle it again.** Known: `2026-11-11T20-39-26-094Z`, "question one was something we talked about before. So, what is the reason you're asking this again?". Known: `2026-10-04T14-19-19-984Z`, "What are the options again?". Known: the 2026-10-04 friction sweep names the cause: a grilling "records letter answers without the runner-up's one-line cost … so decisions get re-litigated" (`work/_closed/agent-workflow-friction/assets/synthesis.md`).
2. **A dropped finding is re-filed because the reason is not where the next agent looks.** Known: the retro map now keeps a "Won't do" list of 33 lines, one line per dropped finding, "so a new finding can be matched" ([the map](../../retro-issue-bucket/map.md)). Known: the audit that created the list found "10 of 85 tickets decayed before anyone acted" ([audit.md](../../retro-issue-bucket/audit.md)). Inferred: the list is the record the group describes, built by hand.
3. **An acceptance of a weaker proof is not attributed.** Known: the group's own idea V-32 says an acceptance is "the user's decision, never the agent's" and is fingerprinted. Known: `2026-11-04T19-28-51-526Z`, an annotation reply, "Looks good: "Option A. The confirmed leaks are about the start state, so this ticket fixes the start state."". Inferred: a sign-off today lives in a chat turn that no later agent reads.

## Group 14 — Gate model checks

Ids V-21, V-22, V-23, V-24, V-34, V-46.

Search: `(\btla\+?\b|\btlc\b|statechart|model check|\bstuck\b|\bhangs?\b|deadlock|never ends)` gives 27 turns in 14 sessions.

1. **A generation can stay busy, and nothing proves that a Job always ends.** Known: the 2026-10-04 sweep filed [09-recover-stuck-generating.md](../../../_closed/agent-workflow-friction/issues/09-recover-stuck-generating.md) and [11-recover-stale-generating.md](../../../_closed/agent-workflow-friction/issues/11-recover-stale-generating.md). Known: the research ticket ran TLC on "a Job always ends": 5 s and 246 MiB, and the model itself had three faults (`work/wayfinder-maps/comparison-research/issues/06-vibestack-model-checks.md`). Known: liveness is deferred in that recommendation.
2. **A model is written and then drifts from the code, with no check.** Known: tickets [105](../../retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md), [106](../../retro-issue-bucket/issues/106-statechart-scripts-have-no-type-check.md) and [107](../../retro-issue-bucket/issues/107-statechart-first-run-has-no-bound.md) are open. Known: [ticket 121](../../retro-issue-bucket/issues/121-verify-gate-warning-asks-each-agent.md) is open because the warning asks each agent rather than checking.
3. **The owner asks what the model is for.** Known: `2026-11-06T00-15-40-373Z`, "I don't think that the fact that the model can drift from the code is exactly a problem. As long as the dmodel is checkable, the agent will likely read it and the code and even if there is a gap, that gap itself is useful informatio". Known.

## Group 15 — Modelling techniques

Ids V-25, V-26, V-27, V-28, V-29, V-30, V-31, V-33, V-35, V-42.

Search: `(invariant|refinement|opaque|lossy|naming rule)` gives 18 turns in 17 sessions. All 18 use the word "invariant". Zero turns use "refinement", "lossy", "opaque" or a naming rule.

1. **An invariant is named wrongly in prose that agents then trust.** Known: `2026-09-29T21-56-27-687Z`, "The new comments state the wrong invariant" and the owner's reply "So the comment is wrong, not the implementation, is that right?". Known: `2026-10-12T21-45-10-805Z`, "Each new guardrail should EXPLAIN it's decision (we allow comments on them for that reason), not some random number D-05 which doesn't mean anything". Inferred: a name that says what a rule does is a real request.
2. **A partial operation is guarded case by case.** Known: the panic of group 10 is an unchecked index into a byte string. Known: the group's idea V-31 says to guard every index, missing key and zero divisor. Inferred: no owner turn names this, so the evidence is the one defect.

## Group 16 — Adopt VibeStack itself

Ids V-44, V-45, V-67, V-77, V-78, V-86.

Search: `(vibestack|\bquint\b|typescript|\bstudio\b)` gives 10 turns in 7 sessions.

1. **A second toolchain lands in the repo with no check behind it.** Known: [ticket 106](../../retro-issue-bucket/issues/106-statechart-scripts-have-no-type-check.md): the `/statechart` skill's `test` script runs `test/*.test.ts` and no `test/` folder exists, and nothing installs `@types/node`, so `npx tsc` fails. Known: two subagents installed TypeScript into `tmp/` and shared that copy. Inferred: a TypeScript tool in a Rust repo has no owner.
2. **The map already ruled the stack out of scope.** Known: [the map](../../comparison-research/map.md) says "Adopting VibeStack itself … its proofs, codegen and toolchain are TypeScript-only" is out of scope, and the owner's search hit for this group is 10 turns in 7 sessions. Known.

## Group 17 — Agent playtests and game balance

Ids W-30, W-31, W-32, W-36, W-37, W-42.

Search: `(playtest|autoplay|simulat\w* (player|play)|balance)` gives 11 turns in 9 sessions.

1. **A long run of the game is the only way to see a stuck story, and it is manual.** Known: `scripts/trial.py` runs a setup through Autoplay on a probe server and writes a reading pack. Known: `work/issues/pending/03-autoplay-runs-history-table.md` is open. Known: `2026-11-01T19-59-13-591Z`, "the one useful thing about autoplay and the ui investigate is that we can go manually if we need it". Known: 9 owner sessions use the words.
2. **Nobody measures balance.** Known: `2026-10-31T21-09-03-822Z`, "1 -> Me. Playing and tuning is equal at this point". Known: no record in `work/` reports a balance measure. Inferred from the absence of a record, not from a search that failed.

## Group 18 — How he builds games

Ids W-33, W-34, W-35, W-38, W-39, W-40, W-41, W-43.

Search: `(\bart\b|anime|portrait|\brender\b|deterministic|playable|preview|\bqualit\w+)` gives 36 turns in 27 sessions.

1. **A quality that the owner asked for is turned into a fixed rule, and the work stalls.** Known: `2026-11-03T00-20-46-701Z`, "I don't you took much stoke in my 'rules'. I guess that's why the art wasn't improving. So it would be better if you thought a bit more flexible". Known: the same turn repeats the owner's real ask, "I'm really just looking for the art the look good". Known: `2026-11-02T22-47-20-738Z`, "I'm just saying how the other game does it. I'm not saying how we should do it in this case". Known: the art effort closed as a near no-op over 19 sessions and about $22 ([owner turns §9](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)).
2. **A version that can be played is what the owner asks for.** Known: `2026-10-31T21-09-03-822Z`, "Ideally it would be released and used by other people. It is a game. But it would mostly like run on desktop or maybe mobile". Known: the trials in `layout-trials` and `character-art-from-code` are prototypes that the owner opens in a browser. Inferred.

## Group 19 — Shape of agent instructions and skills

Ids W-44, W-46, W-48, W-49, W-50, V-47, V-48, V-62, V-63, V-68.

Search: `(agents\.md|too many skills|\btrim\b|\bbloat\w*|hot mess|consolidat\w+|too much text|instructions)` gives 71 turns in 46 sessions.

1. **`AGENTS.md` is mostly a generated cache.** Known: 321 of its 422 lines are the generated structure index, about 25 KB of 29 KB, and every session and every delegate loads it on every turn, while agents ran `rg`/`grep` 5,451 times in one week ([tooling and environment §3](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Known: the owner kept it on purpose (Won't do 09).
2. **The skills grew by addition, and the owner asked for a trim.** Known: `2026-10-06T22-04-25-419Z`, "/writing-for-agents my AGENTS.md is a hot mess, propose a series of restructurings". Known: `2026-10-10T15-43-55-194Z`, "we have to consilidate the different document reviews skills. I added my own ones and then just added more skills that I found online ont top so now there are too many". Known: `2026-10-01T22-12-46-898Z`, "The amount of text has really exploded and it probably isn't needed".
3. **A family of skills does the same job.** Known: 37 skills exist, 8 had no use in one week, and "three grill skills (17, 2, 0 uses) and three after-plan skills (12, 2, 3 uses)" overlap, one of which says it is "intentionally a copy" (candidate R22 in [the weekly retro](../../weekly-retro-2026-11-04/assets/README.md)).

## Group 20 — Lessons turned into rules

Ids W-45, W-97, V-54, V-55, V-58.

Search: `(root cause|\bprevent\b|\bguardrail\b|add a (check|lint)|\bregression\b)` gives 22 turns in 19 sessions.

1. **A rule is written after a mistake and does not hold.** Known: the audit measured the classes and found that a "vigilance rule" seldom works, and that "82 and 84" failed where they were tried ([audit.md](../../retro-issue-bucket/audit.md)). Known: it also found "Many proposals were "accepted, unlanded" twice (12, 13, 25, 27, 28)".
2. **The queue of lessons grows faster than it drains.** Known: "The bucket grows faster than it drains (85 filed, about 20 dispositioned in three weeks)" ([audit.md](../../retro-issue-bucket/audit.md)). Known: 66 tickets were open at that audit. Known: the map now holds 32 landed decisions and 33 Won't do lines.
3. **The owner asks for the check rather than the sentence.** Known: `2026-10-03T02-01-24-546Z`, "Can you also add a check to remove path:line references from the docs. They always go out of date so there are a bit annoying". Known: the tickets that follow this shape are the ones the audit calls mechanical, for example [111](../../retro-issue-bucket/issues/111-context-avoid-terms-have-no-check.md), [116](../../retro-issue-bucket/issues/116-highest-number-line-has-no-check.md) and [127](../../retro-issue-bucket/issues/127-gate-hash-changes-on-a-comment.md). Inferred: the shape that works is already known and is applied per case.

## Group 21 — Agent conduct rules

Ids W-82, V-49, V-51, V-52, V-53, V-56, V-57, V-59, V-60, V-61, V-64.

Search: `(\bcomments?\b|just do it|don't ask|candou?r|one code path)` gives 111 turns in 73 sessions.

1. **The comment pass does not reach the standard, and the owner repeats the ask.** Known: 73 owner sessions name comments. Known: `2026-10-04T21-28-09-907Z`, "I really don't understand why I need to keep running this skill over and over in different sessions for you to actual clean up all the comments". Known: `2026-10-04T21-28-09-907Z`, "My problem is that there are tonnes of comments in there that I don't think should be there but you aren't removing them". Known: tickets [112](../../retro-issue-bucket/issues/112-comment-finder-skips-mjs.md) and [126](../../retro-issue-bucket/issues/126-comment-rewrite-drops-a-reason-unlisted.md) are open on the tools of that pass.
2. **A small answer costs a whole turn.** Known: 455 of 2,112 typed owner turns are 25 characters or fewer. Inferred: each of those is a turn that a default would have saved, which is the group's "default toward acting" rule.
3. **The owner tells the agent to act on reversible work.** Known: `2026-10-03T11-22-36-794Z`, "Do a quick review B5. Then apply all review fixes. Then commit and push. Don't merge or branch". Known: `2026-10-18T18-50-45-893Z`, "Give each new piece of work a fresh agent … --> Oh, to be honest I don't want to be that prescritve". Inferred: the owner wants a default, not a rule.

## Group 22 — When the agent stops and what it reports

Ids V-65, V-66, W-88.

Search: `(stop after|give up|how to run the rest|\bnot run\b|did n[o']t run|report (back|format))` gives 22 turns in 20 sessions.

1. **A run stops early and the report does not say how to finish it.** Known: [ticket 119](../../retro-issue-bucket/issues/119-step-run-stops-at-first-failure-silently.md): the agent wrote "478 tests did not run. I run it again", ran again the same way, and 43 s were lost. Known: the fail-fast default is at `build.py:242-245`.
2. **A failed Job leaves no failure line.** Known: `work/issues/closed/12-bug-failed-job-with-no-failure-line.md` is open. Known: decisions 67 and 78 already made the gate epilogue name the failing test ([the map](../../retro-issue-bucket/map.md)). Known: [ticket 123](../../retro-issue-bucket/issues/123-passing-test-prints-error-into-gate-log.md) is open because a passing test prints an error into the gate log.
3. **The owner stops a run for a reason that the agent cannot see.** Known: `2026-09-30T18-36-23-720Z`, "Stop after the latest tickets are completed. Running low on usage (91%)". Known: `2026-10-03T12-43-04-562Z`, "Owner interrupt: Abandon the waiting loop — it is blocked on a phantom build-slot holder and cannot progress". Inferred: a stopping rule that the agent reads would replace the interrupt.

## Group 23 — Commit history, branches and session records

Ids W-51, W-52, W-53, W-54, W-55, W-56, W-57, W-58, W-59, W-101, V-69.

Search: `(commit message|\bmerge\b|\bbranch\b|\bpush\b|prepare-commit|do you not know what merge)` gives 130 turns in 87 sessions.

1. **The close-out is typed by hand each time, and it goes wrong.** Known: the owner typed the same close-out in 4 sessions, `2026-10-30T22-35`, `2026-10-31T12-35`, `2026-11-01T19-55` and `2026-11-03T21-46` ([owner turns §3](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: three answered with a fast-forward and no merge commit. Known: `2026-10-30T22-35-36-229Z`, "???? do you not know what merge is?". Known: `2026-11-03T21-44` shows the owner doing it himself.
2. **A commit does not say which model made it.** Known: the research ticket recommends a `prepare-commit-msg` hook that names the model (`work/wayfinder-maps/comparison-research/issues/04-willison-process-ideas.md`). Known: the owner's session records hold the model and the cost, and a commit does not point at them.
3. **The branch shape is decided per session.** Known: `2026-10-31T19-37-08-014Z`, "Rename the current branch to prompt-flexibility. I don't want to create a separate branch per issue". Known: `2026-10-17T21-23-06-927Z`, "commit and actually don't create a new branch for slice 2, put slice 2 on this branch". Known: Won't do D2 accepts the shared checkout, which is the cause of the collisions the group would address.

## Group 24 — Release and packaging checks

Ids W-60, W-61, W-62, W-63, V-84.

Search: `(packag\w*|\brelease\b|clean install|generated doc\w*|regenerat\w*|\bversion\b)` gives 51 turns in 43 sessions.

1. **A generated doc can be stale, and the gate repairs it instead of failing.** Known: [ticket 94](../../retro-issue-bucket/issues/94-gate-regenerates-the-two-generated-docs.md) is open: the full gate regenerates `guardrails.md` and `http_routes.md` rather than failing. Known: [ticket 127](../../retro-issue-bucket/issues/127-gate-hash-changes-on-a-comment.md) is open on the gate hash changing on a comment.
2. **A cost table is copied by hand and is wrong.** Known: every warm-cost value in `AGENTS.md` is 1.5 to 3 times too low, and the banner says the values are journal medians ([tooling and environment §6](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Known: the same file recommends generating the column from the journal.
3. **There is no clean-install check.** Known: the research ticket recommends "one report-only clean-install step" and records that none exists (`work/wayfinder-maps/comparison-research/issues/04-willison-process-ideas.md`). Known.

## Group 25 — The build runner

Ids V-70, V-71, V-72, V-73, V-75, V-76, V-79, V-80, V-81, V-82, V-83, V-85.

Search: `(build\.py|build slot|\bcach\w+|re-?run|nothing (has )?changed|full gate)` gives 153 turns in 100 sessions.

1. **A narrow check misses what the full gate finds, so the gate runs twice.** Known: [ticket 101](../../retro-issue-bucket/issues/101-free-fn-guardrail-only-in-the-full-gate.md): a new free function broke a guardrail, `clippy` and `test-pattern` passed, and the gate ran twice at about 3 minutes each. Known: [ticket 108](../../retro-issue-bucket/issues/108-vale-runs-only-in-the-gate.md) is the same shape for Vale.
2. **A repeat run of one test cannot be asked for.** Known: [ticket 87](../../retro-issue-bucket/issues/87-repeat-a-test-until-it-fails.md) and [ticket 110](../../retro-issue-bucket/issues/110-test-pattern-cannot-select-a-scenario.md) are open, and the second one is open because a `SCENARIO` tag is a comment. Known: `2026-10-06T19-44-03-068Z` asks for the flaky test to be named by the report.
3. **Journal and logs keep about one week, so a retro loses its own data.** Known: `scripts/build_history.py:24` sets `MAX_LINES = 1000`, and build logs are kept 3 days, so the weekly retro "misses the first hours of 2026-10-28" ([tooling and environment §7](../../weekly-retro-2026-11-04/assets/findings/tooling-env.md)). Known: decision 104 in [the retro map](../../retro-issue-bucket/map.md) landed: each run reads its own log.
4. **An agent runs the whole gate when nothing changed.** Known: `2026-10-17T13-16-23-252Z`, "we are doing a lot of pointless full builds even though nothing that actually changed in the tree". Known: Won't do 84 dropped the refusal on an unchanged tree, because "most `clippy` runs were on a changed tree".

## Group 26 — Agent-first tools

Ids W-64, W-85, W-86, W-87, W-92, W-93, V-74.

Search: `(--help|healthcheck\.py|build_slot\.py|validate_\w+|agent-first|raw source)` gives 40 turns in 28 sessions.

1. **A tool's refusal teaches nothing.** Known: [ticket 109](../../retro-issue-bucket/issues/109-grep-denial-reason-names-no-fix-first.md): the `grep * . *` denial reason starts with the problem and names no fix. Known: 108 permission denials fell in 90 sessions, one turn each ([delegate reports §4](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Inferred: the message is the place the agent meets the rule.
2. **The owner supplies product knowledge that one fetch returns.** Known: 7 owner sessions name a reference engine or a source, for example `2026-10-31T16-42` "Q1 -> How does ST/ME handle it?" sent twice verbatim, and `2026-11-02T19-47`, "Check https://github.com/Pasta-Devs/Marinara-Engine to be sure" ([owner turns §7](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: `CONTEXT.md` names no reference engine.
3. **The tools that already exist are good and are used.** Known: `python build.py --help`, `scripts/healthcheck.py`, `scripts/validate_*.py` and `scripts/build_slot.py --status` all run and report. Known: the retro records the structured build output as a win (`672ac677`). Inferred: the gap is in the messages, not in the set of tools.

## Group 27 — Permissions and safety

Ids W-67, W-68, W-69, V-87, V-88.

Search: `(permission\w*|\bdenied\b|\bdeny\b|allow ?list|destructive|sandbox)` gives 24 turns in 18 sessions.

1. **A hand-written glob denies safe commands.** Known: 108 denials in 90 sessions, of which `grep * . *` fired 39 times and `grep * /workspace/chronicler-engine *` 27 times, `timeout *` 21 times and `find / *` 14 times, and 4 of them lost a gate run with the command ([delegate reports §4](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Known: candidate R6 finds that "`target/` (28 GB) is inside the checkout, so the permission globs deny safe commands" ([the weekly retro](../../weekly-retro-2026-11-04/assets/README.md)).
2. **The owner edits the permission file by hand and sometimes removes a deny.** Known: `2026-09-29T19-26-40-393Z`, "I've removed all the of git deny permissions in .pi/extensions/pi-permission-system". Known: `2026-10-09T21-37-38-826Z`, "Can you add a reason to the permissions config, I didn't know that was valid". Known: [ticket 63](../../retro-issue-bucket/map.md) leaves the `rg -r` deny to the owner.
3. **Commit approval is a conversation, not a gate.** Known: `AGENTS.md` says not to commit without approval, and the owner names the commit in the same turn as the work in most of the 130 commit turns. Known: `2026-10-03T11-22-36-794Z`, "Do a quick review B5. Then apply all review fixes. Then commit and push". Inferred.

## Group 28 — Models, delegation and cost

Ids W-70, W-71, W-72, W-73, W-74, W-76, W-77, W-89, W-90, W-91.

Search: `(\bdelegat\w*|sub-?agents?\b|\bcost\b|\bspend\b|usage limit|effort level)` gives 109 turns in 60 sessions.

1. **A role stalls when its one provider hits its limit.** Known: [ticket 122](../../retro-issue-bucket/issues/122-anthropic-only-roles-stall-at-usage-limit.md): a pass "stood still from 22:53 to 23:51 on 2026-11-11", and `.pi/agents/implementer.md:3-5` names the same model as `model` and `spare_model`. Known: `2026-09-30T18-36-23-720Z`, "Stop after the latest tickets are completed. Running low on usage (91%)".
2. **A delegated step cannot run in the child.** Known: [ticket 99](../../retro-issue-bucket/issues/99-delegated-agent-told-to-run-simple-after-plan.md) and [ticket 93](../../retro-issue-bucket/issues/93-delegate-tool-missing-from-the-session.md) are open. Known: `2026-11-02T23-41-16-764Z`, "I don't think subagents can call other subagents". Known: `2026-11-01T22-09-17-727Z`, "Why wasn't it able to run agents?".
3. **The cheap role is under-used.** Known: `scout` cost $0.79 over 13 sessions in one week, against $1.68 for one reviewer session ([delegate reports §12](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Known: 108 `scout` sessions ran in this window, so the role is used, and the retro's claim is that it is under-used for its price.
4. **A session reviews another session's files.** Known: [ticket 100](../../retro-issue-bucket/issues/100-review-bundle-takes-the-whole-tree.md) is open: the review bundle takes the whole tree when another session edits the checkout. Known: Won't do D2 accepts the shared checkout.

## Group 29 — Plan before code

Ids W-28, W-29, W-78, W-79, W-80, W-81, W-83, W-84, V-50, V-89.

Search: `(\bplans?\b|design doc|before (you )?(write|implement)|\bspecs?\b|research ticket)` gives 222 turns in 118 sessions.

1. **Defects that span tickets reach `main`, and only a whole-branch review finds them.** Known: candidate R2: "On prompt-flexibility, that review needed an 8-phase fix plan. Layout-trials merged on 2026-11-03 with per-ticket reviews only" ([the weekly retro](../../weekly-retro-2026-11-04/assets/README.md)). Known: the same candidate records that "The owner typed the same close-out 4 times".
2. **A staged plan drifts away from the code it approved.** Known: 11 reviewer reports over 5 efforts ([delegate reports §3](../../weekly-retro-2026-11-04/assets/findings/sessions-delegates.md)). Known: [ticket 86](../../retro-issue-bucket/issues/86-staged-fixes-drift-from-the-plan.md) is open. Known: `2026-10-31T17-44-01-518Z`, "I think the plan is too big. I think it likely needs to be split into separate plans but I'm not sure the best way to group them".
3. **A research map spends its budget and drops every finding.** Known: 16 sessions on `hex-comparison`, $11.40, no code ([owner turns §2](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: `2026-11-01T19-59-13-591Z`, "it basically brought up a huge list of findings and tend determined eventually that they were all 'already covered' or 'not worth doing'". Known: `2026-11-01T13-51-37-591Z`, "we haven't actually done the trial; we've just done everything around the trial".

## Group 30 — The owner's understanding

Ids W-94, W-95, W-96, W-98, W-99, W-100, W-102.

Search: `(explain|understand|what do you mean|walk ?through|in my own words|did n[o']t read)` gives 136 turns in 87 sessions.

1. **A report uses a term the owner must ask about.** Known: 10 instances in one week, for example `2026-10-30T21-21`, "`Drop the full gate from the inner loop; use --no-browser there` -> What do you mean?", and `2026-11-02T22-47`, "What does painted mean?" ([owner turns §5](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: the same file gives the change: "state the effect and the count first, name an identifier after it".
2. **The owner fact-checks a claim that the agent stated as known.** Known: 4 instances, for example `2026-11-01T13-51`, "Was 2048 the actual value we set for max tokens?", and `2026-11-02T19-47`, "I'm a bit confused as I thought that I was modelling this all off ME" ([owner turns §4 and §7](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: the cost is that the owner holds the repo model instead of the agent.
3. **The owner is handed a comparison and must ask for the verdict.** Known: 4 instances, for example `2026-11-01T19-35`, "Is there any benefit in A over B?", and `2026-11-01T13-22`, "this kind of framing doesn't really help me understand whether I should use feature maps at all" ([owner turns §6](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Known: `2026-10-12T21-45-10-805Z`, "Is this question for this session, or should I create a new session against one of the new tickets".
4. **A skill whose job is explanation does not fire.** Known: `2026-11-01T19-57` the owner asked for "just the understanding ladder to explain what the 3 tickets found", and the agent answered with ticket structure. Known: the owner corrected it at `2026-11-01T19-59`, "So I want to understand what you learned from all the tickes. Not the ticket structure" ([owner turns, Trigger failures](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)).

## Problems no group covers

These recur in the window and match no group's stated scope. The nearest group is named. Whether the nearest group is close enough is the owner's call.

1. **A grilling round asks more questions than the owner can answer, and no group is about grilling.** Known: 237 owner turns in 79 sessions are numbered answers of the form `Q1 -> A`. Known: `2026-11-01T13-22-22-725Z`, "To be honest, you just asked me a ton of questions, so I'm not really confident in my answeres". Known: `2026-10-21T23-01-46-671Z`, "Well fundaemntally a 78 question grilling sesion isn't a practical outcome". Known: `2026-11-01T13-22-22-725Z`, "there are a lot of grilling tickets. Not a lot of task or other AFK tickets". Known: [ticket 88](../../retro-issue-bucket/issues/88-grilling-questions-unreadable-and-unchecked.md) is open, and Won't do 10 covers the wording of a question only. Nearest group: 13, which records a decision after the fact. Inferred.
2. **The effort loses track of what it already learned, and no group is about the state of a map.** Known: `2026-11-01T13-51-37-591Z`, "I'm a bit confused right now from this map. What exactly is the next step?". Known: `2026-11-14T19-47-11-755Z`, "I feel like it's kind of lost track of where we had at, where we have learned and where we are going". Known: `2026-11-11T20-39-26-094Z`, "question one was something we talked about before". Known: 5 owner sessions say "lost track", 5 ask for the next step, and 9 ask a settled question again. Known: the retro map is itself a case. 37 ticket files sit in its `issues/` folder, the map's own open list names 22 of them, and the 14 files from 113 to 127 are absent (counted on 2026-11-28). Known: the `hex-comparison` map spent $11.40 over 16 sessions and returned nothing ([owner turns §2](../../weekly-retro-2026-11-04/assets/findings/sessions-owner.md)). Nearest group: 13. Inferred.
3. **The harness moves faster than the records that describe it.** Known: the audit found "11, 40, 41, 43 went stale when the delegate harness changed", that 13, 19 and 46 named a skill deleted on 2026-10-23, and that "10 of 85 tickets decayed before anyone acted" ([audit.md](../../retro-issue-bucket/audit.md)). Known: 49 owner sessions name an extension or a plugin, and the delegation harness changed from `pi-herdr-agents` to `pi-herdsman` to `.pi/extensions/delegate` inside the window. Known: `2026-10-03T00-38-00-159Z`, "with all the latest changes to the enviroment I think this the .agents/skills/chronicler-ui-investigator skill might have become out of date". Nearest group: 19, which is about the shape of an instruction, not about keeping it true. Inferred.
4. **Many efforts share one checkout, and the work waits on the machine.** Known: Won't do D2 accepts the shared checkout. Known: [ticket 100](../../retro-issue-bucket/issues/100-review-bundle-takes-the-whole-tree.md) is open on the review bundle. Known: 999 build runs took 13.4 h in one week and `scripts/build_slot.py` runs one cargo step at a time across the machine ([the weekly retro](../../weekly-retro-2026-11-04/assets/README.md)). Known: `2026-10-03T12-43-04-562Z`, "it is blocked on a phantom build-slot holder and cannot progress". Known: 8 owner turns name another session's work or a wait for the slot. Nearest groups: 25, which is the runner, and 23, which is branches. Neither names isolation. Inferred.
5. **The docs tree grows and no group is about it.** Known: `2026-10-10T10-12-26-959Z`, "I'm also concerned that the documents are becoming bloated. After all, we generally only add comments, so both this now and previous changes to the documents don't really reduce or concilate things". Known: `2026-10-29T22-35-55-684Z`, "I don't nesscarily thing that game_flow.md SHOULD over every usecase. Otherwise we just have documents that describe the code". Known: `2026-10-01T22-12-46-898Z`, "The amount of text has really exploded and it probably isn't needed". Known: 5 owner sessions name doc bloat. Nearest group: 19, which is `AGENTS.md` and the skills, and group 12, which ties a spec sentence to a test. Inferred.
6. **A workaround for the model has no exit test.** Known: "The single-user-message merge is off for every shipped Connection. The Gemma 4 fix is in 3 places and runs on every answer of every model. The parsers accept several shapes, and their confidence goes only to the logs" ([candidate R10](../../weekly-retro-2026-11-04/assets/README.md)). Known: the same candidate says each workaround needs one seam and a count of how often it changes an answer. No group names this, because the groups are about how agents work rather than what the engine does. Inferred.

## Summary

"Owner sessions" is the count of owner-led sessions in the window whose typed turns match that group's search. It shows how often the owner met the territory, not how bad the problem was. "Problems" is the number of numbered problems in the section. A group with no owner search hit is filled from the records only, and says so.

| # | Group | Problems | Owner sessions | Strongest example |
|---|---|---|---|---|
| 1 | Second opinions on a change | 2 | 16 | 46 `judge-*` sessions exist across 4 model families, and a review still rests on one family |
| 2 | How the owner reads a change | 3 | 23 | 47 annotation replies in 16 sessions, from a window the owner often cannot see |
| 3 | Agent self-review and review reports | 3 | 0 | 9 tests that cannot fail, in 8 of 67 reviewer reports |
| 4 | Proof that a change works | 3 | 8 | "Even if I read it, I'm not sure what you are expecting from me" |
| 5 | Test-first and failing proofs | 3 | 9 | A test weakened from `repeat(600)` to `repeat(250)` passed both reviews |
| 6 | Session start | 3 | 5 | A linked worktree could not read `.env`, so it could not start the server |
| 7 | Browser-driven UI testing | 3 | 19 | The browser tier went from 92 s to 210 s with no single diff to show it |
| 8 | Recorded and replayable runs | 3 | 26 | The gate deletes the trial evidence that the retro cites |
| 9 | What earns a test its place | 3 | 17 | 26 of 67 reviewer reports raise test overlap |
| 10 | Property tests | 2 | 0 | `&error_body[..500]` panics on a multi-byte glyph, and `clippy::string_slice` is off |
| 11 | Untrusted input to the app | 3 | 8 | The same panic is reachable from any provider's error body |
| 12 | Spec text tied to code and tests | 3 | 37 | 17 rules quote 28 spec fragments, and one quote has drifted |
| 13 | A record of what the owner signed off | 3 | 33 | "question one was something we talked about before, so what is the reason you're asking this again?" |
| 14 | Gate model checks | 3 | 14 | A 5 s TLC run of "a Job always ends" found three faults in the model itself |
| 15 | Modelling techniques | 2 | 17 | "The new comments state the wrong invariant" |
| 16 | Adopt VibeStack itself | 2 | 7 | The `/statechart` TypeScript has no type check and no tests |
| 17 | Agent playtests and game balance | 2 | 9 | `trial.py` already plays a setup through Autoplay and writes a pack |
| 18 | How he builds games | 2 | 27 | "it would be better if you thought a bit more flexible" |
| 19 | Shape of agent instructions and skills | 3 | 46 | 321 of 422 lines of `AGENTS.md` are a generated cache of one `rg` |
| 20 | Lessons turned into rules | 3 | 19 | "85 filed, about 20 dispositioned in three weeks" |
| 21 | Agent conduct rules | 3 | 73 | "I don't understand why I need to keep running this skill over and over" |
| 22 | When the agent stops and what it reports | 3 | 20 | "478 tests did not run. I run it again", and it stopped again |
| 23 | Commit history, branches and session records | 3 | 87 | The same close-out typed in 4 sessions, then "???? do you not know what merge is?" |
| 24 | Release and packaging checks | 3 | 43 | Every warm-cost value in `AGENTS.md` is 1.5 to 3 times too low |
| 25 | The build runner | 4 | 100 | The gate ran twice at 3 minutes because only the gate holds one guardrail |
| 26 | Agent-first tools | 3 | 28 | The `grep * . *` denial reason names no fix |
| 27 | Permissions and safety | 3 | 18 | 108 denials in 90 sessions, and 4 of them lost a gate run |
| 28 | Models, delegation and cost | 4 | 60 | A pass stood still for 58 minutes at the 5-hour limit |
| 29 | Plan before code | 3 | 118 | 11 reviewer reports of a staged plan drifting from its code |
| 30 | The owner's understanding | 4 | 87 | "What does painted mean?" |
