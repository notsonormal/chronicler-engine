# What each after-build review step finds

Step 1 of issue 72. A read-only study of the after-build runs from 2026-10-09 to 2026-12-09.

## Answer

Most of the unique value comes from two steps: `/code-review` and, in `simple-after-plan`, the document review.

- **Code review finds most of the serious defects.** It found 15 of the 18 serious findings (weight A) that no other step found. Ten of the 15 came from its Spec reviewer. The Spec reviewer reads the issue and the code together, and finds behaviour that does not match the issue.
- **Document review finds a different kind of fault.** It is the only step that reads the docs against the code. It found 1 unique A finding and 13 unique B findings. Almost all of them are false statements in specs, glossary entries or skills. In two runs it also found tests that could not fail.
- **The three extra reviewers of the plus-review skill add little beyond code review.** The thermo-nuclear review, the antipattern checker and the test police found no unique A finding in 6 runs. The thermo-nuclear review and the antipattern checker often found the same thing as code review or as each other. More than half of their B findings were shared (18 of 31). The test police found 6 unique B findings: tests that cannot fail, and rules with no test. It is the cheapest of the three.
- **The plan check found no unique finding of weight A or B** in 4 runs.
- **The comment fixer makes many small edits, and sometimes it causes damage.** Almost all of its edits are wording (weight C). In 5 of 18 runs it deleted something needed. In one run it deleted two code lines, and the gate caught it. In four runs it deleted comments that give a reason, and the lead put them back.
- **The full gate is a safety net, not a finder.** It failed 4 times in 19 runs: once on a fault that the comment fixer caused, once on a flaky test, and twice on Vale. It found no A finding.
- **The mutation run found nothing in the after-build step.** It ran to the end once in the 19 runs (0 survivors), and could not start twice because another run held the slot. Some December runs were not read in full. In them, every after-build mutation run that ended also had 0 survivors (R53, R58). Mutation testing did find 3 survivors once (R56). But there it was the build's own check of a ticket that deleted tests, not the after-build step. The cost of a mutation run is wall time: 15 minutes to 3 hours.
- **The lead's own checks matter.** The lead is the main agent that runs the skill. It found 2 serious defects that no step found. In R44, the mutation command tested changed lines instead of changed functions. In R55, an old pre-commit hook would break every commit after the merge.

The cost of a run is mostly the lead, not the reviewers. A `simple-after-plan` run cost $8.80 on average, and a plus-review run cost $19.90. The lead session was about half of that, because the lead checks each finding and makes most fixes.

## Per step

The numbers come from the 19 runs that were read in full (see Method). "Unique" means that no other step of the same run, and not the gate, found it. "Shared" means that at least one other step found it too. A row counts each distinct finding once. A finding that names several small items, such as "4 comments reworded", is one row.

| Step | Skill | Runs read | Accepted items | Unique A | Unique B | Unique C | Shared A or B | Cost per run | Median wall time |
|---|---|---|---|---|---|---|---|---|---|
| Code review: Spec + Standards | both | 19 | 204 | 15 | 41 | 36 | 7 | $1.99 | 2 min per reviewer, run in parallel |
| Document review | simple | 12 | 183 | 1 | 13 | 19 | 2 | $1.22 | 3 min |
| Thermo-nuclear review | plus-review | 6 | 81 | 0 | 9 | 3 | 13 | $2.31 | 6 min |
| Antipattern checker | plus-review | 6 | 77 | 0 | 4 | 2 | 7 | $2.10 | 5 min |
| Test police | plus-review | 6 | 46 | 0 | 6 | 1 | 5 | $0.92 | 22 min |
| Plan check | plus-review | 4 | 9 | 0 | 0 | 1 | 0 | $2.09 | 6 min |
| Comment fixer | both | 18 | 241 edits | 0 | 1 | 15 | 2 | $0.31 | 3.5 min |
| Full gate | both | 19 | not counted | 0 | 2 | 2 | 0 | no model cost | about 4 min (measured in R66 only) |
| Mutation run | both, from 2026-12-01 | 3 | 0 | 0 | 0 | 0 | 0 | no model cost | 15 min to 3 h |
| Lead's own checks | both | 19 | not counted | 2 | 1 | 1 | 0 | part of the lead | not measured |

Notes on the table:

- "Accepted items" is the count that the lead reported. A reviewer item is one finding. A comment-fixer item is one edit.
- "Cost per run" is the subagent cost over all 67 runs, divided by the runs that had that step. It does not include the lead's time to check and fix.
- In `simple-after-plan` the code review ran as two subagents: Standards and Spec. In plus-review it usually ran as one subagent.
- Of the unique code-review findings, the Spec reviewer found 10 A and 18 B. The Standards reviewer found 2 A, 17 B and 27 C. The one-subagent form found 3 A and 6 B.
- Of the 9 unique B findings of the thermo-nuclear review, 5 were deferred to a later ticket, not fixed. Most came from one large run (R17).
- In one run (R17) the lead gave the "AI slop and duplication" check of the plus-review skill to three cheap scout agents. They cost $0.28 and found 4 unique B findings. This is one run only.
- The retro step is not a check of the code, so this study did not count it. It cost $11 over 67 runs.

## How much the findings mattered

Each accepted finding got one weight. The weight is my judgment from the run text (inferred, not measured).

- **A:** a defect that would have reached the owner as broken behaviour, lost data, a broken build or commit, or a broken owner decision.
- **B:** a real fault with less reach. Examples are a test that cannot fail, a rule with no test, a false statement in a spec, and a costly design fault.
- **C:** wording, names, style and small tidy-ups.

11 of the 19 runs had at least one A finding. All 18 unique A findings:

| Run | Step | Finding | Result |
|---|---|---|---|
| R01 | Code review | The Settings connection test failed for reasoning models that work | fixed |
| R03 | Code review (Spec) | Room name disagreed with the restored Snapshot after a swipe switch | new ticket |
| R13 | Code review | The dock showed the notice and the offered set together | fixed |
| R13 | Code review | Reset could leave the active Game pointing at a deleted Game | fixed |
| R17 | Code review | `Job::player_text` used any message type. A refused state update said "could not be saved" | deferred |
| R17 | Code review | A stop with a failed dock read left the Game idle without its stop unit | deferred |
| R17 | Code review | Reset with no active Game answered 500, not 400 | deferred |
| R21 | Code review (Spec) | The Quantifier failure text said the opposite of what the engine does | fixed |
| R21 | Code review (Spec) | A renamed prompt tag broke presets that players had edited | fixed |
| R39 | Document review | The summary call ignored the Connection limit on answer length | fixed |
| R39 | Code review (Spec) | After that fix, the prompt still asked for 600 words, so most answers hit the limit | fixed |
| R39 | Code review (Spec) | The summary call took all Messages, so an old Game overflowed the context | fixed |
| R44 | Code review | A change with no mutant crashed the mutation command | fixed |
| R44 | Code review | Another run could get past the one-run lock and kill the first run | fixed |
| R44 | Lead | The changed-code run tested changed lines, not changed functions | fixed |
| R46 | Code review | The delegate queue lost a place on a cancel. The limit was per parent, not global | deferred |
| R51 | Code review | The new `tmp/` cleanup would delete 22 saved Games by age | fixed |
| R55 | Lead | An old pre-commit hook called a deleted script, so every commit would fail | fixed |

The 6 shared A findings were all in plus-review runs R17 and R24. In each, two or more of these found the same defect: code review, the thermo-nuclear review, the antipattern checker and the R17 scouts.

## Damage done by a step

- **Comment fixer, 5 of 18 runs.** R03: it deleted two marker lines inside string literals, and the browser tests failed until the lead put them back. R13: it deleted the only record of an open TODO. R57, R61 and R63: it deleted 4 to 5 comments that gave a reason, and the lead put them back. R63 deleted a comment that R61 had already put back.
- **A review fix can add a defect.** In R39 the fix for a document-review finding caused the 600-word defect that the Spec reviewer then found.
- **The rejection rate is low.** Over the 19 runs, the lead rejected few items. Code review: 37 of 253. Thermo-nuclear review: 10 of 96. Document review: 9 of 199. Antipattern checker: 4 of 85. The usual reasons were "already true before this change" and "not worth the cost".

## Method

- **Runs.** A run starts with a user message that loads one of the three skills, or asks for it by name. I found 67 runs: 57 of `simple-after-plan` and 10 of `chronicler-after-plan-workflow-plus-review`. `chronicler-after-plan-workflow` had no run in the period. Its last run was on 2026-10-08. `runs.tsv` lists each run with its session, its line range, its cost and its subagent steps.
- **Skill version.** For each run, `runs.tsv` gives the last commit of the skill file before the run started (from `git log -- <SKILL.md>`). The 19 runs that were read in full cover 11 versions:

| Run | Date | Skill | Skill commit | Total cost |
|---|---|---|---|---|
| R01 | 2026-10-10 | simple | `c47f5c77` | $5.97 |
| R03 | 2026-10-11 | simple | `c47f5c77` | $9.16 |
| R13 | 2026-10-18 | simple | `c47f5c77` | $13.02 |
| R17 | 2026-10-19 | plus-review | `c05e2395` | $23.87 |
| R21 | 2026-10-24 | simple | `d417f446` | $13.43 |
| R24 | 2026-10-29 | plus-review | `4c4ec91e` | $20.04 |
| R27 | 2026-10-31 | simple | `d417f446` | $6.04 |
| R30 | 2026-11-01 | plus-review | `4c4ec91e` | $18.77 |
| R36 | 2026-11-09 | simple | `d417f446` | $10.01 |
| R39 | 2026-11-12 | simple | `ec323d14` | $19.62 |
| R44 | 2026-11-29 | simple | `dafcf56c` | $17.07 |
| R46 | 2026-11-28 | plus-review | `ff9be650` | $13.00 |
| R51 | 2026-11-29 | simple | `dafcf56c` | $10.55 |
| R55 | 2026-12-05 | plus-review | `03af198d` | $19.58 |
| R57 | 2026-12-05 | simple | `c394407b` | $5.59 |
| R61 | 2026-12-06 | simple | `a7a55f76` | $13.55 |
| R63 | 2026-12-06 | simple | `a7a55f76` | $13.61 |
| R65 | 2026-12-07 | plus-review | `ac21f660` | $25.91 |
| R66 | 2026-12-08 | simple | `a7a55f76` | $2.79 |

- **Which runs were read in full.** I read 19 runs in full: the lead's text and the final text of each subagent. They are 6 of the 10 plus-review runs and 13 of the 57 simple runs, spread over the period and the skill versions. I did not read 4 plus-review runs. R22 had no full set of reviewers. R18, R20 and R23 come from the same week and skill version as a run that I read.
- **Findings.** For each read run, I took the lead's list of accepted and rejected findings. I compared each accepted finding with the output of the other steps of the same run, and with the gate result. `findings.tsv` has one row per finding with its step, weight, result and the other steps that also found it. `step_counts.tsv` has the counts per step per run.
- **Cost.** The cost is the cost that pi recorded in each session file. Wall time is from the first to the last entry of each subagent session.

## Limits

- **Weight and overlap are judgments (inferred).** I judged both from the run text. Another reader could weigh some B findings as C, or the reverse.
- **Step order hides overlap in `simple-after-plan`.** The comment fixer and the document review run first, and the lead fixes their findings before code review starts. So code review cannot find again what the document review already fixed. This can make the document review look more unique and code review look less unique than they are. In plus-review the four reviewers run in parallel on the same code, so their overlap numbers are fair.
- **A step that did not run cannot show overlap.** The plus-review runs had no document review, and the simple runs had no thermo-nuclear review. So this study cannot say whether the thermo-nuclear review would find the document-review faults, or the reverse.
- **48 runs were not read in full.** For them I only counted the lines that look like findings in each subagent's final text. The counts are at the same level as in the 19 read runs, but I did not judge overlap or weight for them.
- **Small numbers.** The plus-review numbers come from 6 runs, and one run (R17, the end of a large branch) gives many of them.
