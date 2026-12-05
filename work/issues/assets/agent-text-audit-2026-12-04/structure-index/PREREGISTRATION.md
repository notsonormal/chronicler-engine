# Pre-registration: does the generated structure index help?

Written on 2026-12-04 at about 22:00 UTC, before any run of this test started.

## Question

The root `AGENTS.md` of `long-term-memory-2` holds a generated structure index: one line for each source file, built from the summary comment on line 2 of that file. The audit removed it. This test asks whether an agent does better or costs less with the index when the task does not name the files to change.

A second decision rides on the answer. The summary line on line 2 of each source file exists to feed the index. If the index does not earn its place, the summary lines lose their only reader.

## Conditions

Both conditions come from commit `0ea13ccf` of `long-term-memory-2` and differ in one thing.

| Condition | Root `AGENTS.md` | Tree commit |
|---|---|---|
| H | as committed, 29,480 bytes, with the `## Structure` section (342 lines) | `724f62be72` |
| N | the same file without the `## Structure` section, 5,637 bytes | `8825506f93` |

Everything else is the same in both: the files, the skills loaded (every skill folder, as condition A of the first test), a neutral `.pi/settings.json`, `--no-extensions`, the model `anthropic/claude-sonnet-5-5` at thinking `medium`, a 75-minute cap, three slots, and one fresh clone per run.

## Tasks

The two bugs of the first test, with new issue texts in `index/issue05.md` and `index/issue06.md`. They describe the same defect and the same Done-when items in domain words. They name no file, line number or code symbol, and they drop the source link and the comments, because those lead to records that name the files. The prompt is unchanged: fix the one-off issue at its path.

The first test's issue texts named the files and lines, so the index had nothing to add there. In the logged sessions, the index was the only source of a file name for 13 to 19% of source file opens, so the test uses the case where it can help.

## Runs

Five replicates per task and condition: 20 runs, in a seeded order that interleaves the conditions (seed 20261205).

## Measures

Per run:

- The automated score, 0 to 5, as in the first test: 3 points times the share of bug probes that pass, 1 point times the share of regression guards that pass, 1 point when `python build.py --no-browser` exits 0.
- The judge score, 0 to 5: the median of the same three judges (judge-deepseek, judge-glm, judge-qwen) with the same rubric and the same blinding.
- The composite: the automated score plus the judge score.
- The cost in US dollars at list prices, from the usage the session records. It includes the tokens of the index itself.

Recorded but not part of the rule: turns, tool calls, wall time, search commands by name and for text, and in H the file opens whose name came only from the index.

## Rule

The index earns its place if either holds:

1. On at least one task, the median composite of H is at least the median composite of N plus 1.0.
2. On both tasks, the median cost of H is at most 0.8 times the median cost of N.

Otherwise it does not earn its place. When N beats H by the same margins, the index hurt, and the report says so.

The threshold is 1.0, not the 2.0 of the first test, because this test removes one part, not a whole text set. Rule 2 exists because the claimed benefit of the index is fewer searches, so it should show as a lower cost.

## What follows

- If the index does not earn its place: it stays removed, and I recommend deleting the summary lines on line 2 of each source file, the guardrail check that requires them, and the rule in `CODING_STANDARDS.md`. The DOC anchor on line 1 has its own job and stays.
- If it earns its place: I recommend bringing back the generated index and its freshness check, and keeping the summary lines.

## Known limits

- Five replicates per cell detect only large effects.
- Both tasks are back-end bug fixes in two areas of the code.
- Issue texts with no file names favour the index more than typical work does. In the logged sessions, about half of all file names came from the task or a work record. So a null result is strong evidence, and a positive result overstates the typical benefit.
- One model only. The owner's sessions also use other models.

## Checks before the first run

- Both condition trees pass `python build.py --no-browser` from a clean clone (239 guardrail and 1,825 integration tests pass, 3 skipped).
- On the base tree the T1 bug probe fails and both T1 guards pass. The two T2 bug probes fail and both T2 guards pass.
- The only difference between the two trees is the `## Structure` section of the root `AGENTS.md`.

## Failed first launch

The first launch at 22:03 UTC failed in every run before the agent made one model call. The test's agent folder held a copy of the login file from 2026-12-03, and its refresh token had been rotated since. No run produced any output, so no result was seen. That folder now holds a symbolic link to the main login file, which pi supports with one shared lock. The 20 failed runs are kept in `/workspace/evalruns/index_failed_auth_2203/`, and the queue started again with the same seed and order.

## Container restart

The container restarted at about 22:55 UTC, while three runs were in progress (t1 H rep 1, t2 N rep 1, t1 N rep 2). The cause is unknown. The memory counters reset with the restart. Those three runs never finished and have no result. They are kept in `/workspace/evalruns/index_scored/killed_2255/`, and the queue runs those jobs again from a fresh clone. The two runs that had finished before the restart stay. To lower the peak memory, the queue now uses 2 slots, not 3. That changes the wall time only.

## Judge reruns (recorded 2026-12-05 before unblinding)

Two judge sessions are run again, with the packet key still locked, so no condition is known.

- judge-qwen, T2: the session ended after two tool calls. It wrote its next tool calls as plain text, so it graded nothing and wrote no answer file.
- judge-qwen, T1: the session printed all ten diffs in one command. The output was 53 KB, and the tool kept only the last 50 KB, so the judge never saw packet 0a062d. It scored that packet 0 as an "empty diff". The diff is 8,300 bytes and its gate passed.

The rule applied: a judge that did not see a packet has not judged it. Each rerun gets the same task text plus one added instruction:

- The T2 rerun: make every read a real tool call. It started before the cut output was found. The ten T2 diffs total 37 KB, under the 50 KB limit, so it cannot lose a diff in the same way.
- The T1 rerun: read each diff in its own tool call, and make every read a real tool call.

The first T1 answer is kept in answers/superseded/. The first T2 session wrote no answer.
