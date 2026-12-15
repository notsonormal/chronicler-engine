# The judges: which checkers agree with the reference reader

Ticket: [Build and check the judges](../issues/07-build-and-check-the-judges.md). Date: 2026-12-12 (the reference reader changed 2026-12-13, [The reader from 2026-12-13](#the-reader-from-2026-12-13)). Criteria: [criteria.md](criteria.md). Raw data: `~/.local/share/chronicler-evidence/prompt-evals/ticket-07/` (`STEP1-HANDOFF.md`, `score-step3.out`, `population.out`).

## Short answer

- **After ticket 13, 7 of the 16 criteria have a checker that passes.** These are person, tense, the question rate, the short Action and AI prose. Person and AI prose count once for the Narration and once for Impersonate. Opens by repeating the last line passed on one run here, and failed on the mean of three runs in ticket 13 ([After ticket 13](#after-ticket-13-2026-12-12)).
- **8 criteria have no checker that passes, and they are report only.** These are Skips ahead, Logic or continuity error, Garbled sentence, Tells the whole mystery, Writes Julian, False reference, Writes past Julian and Opens by repeating the last line. Parroting fails too, but it is a report count only. On the first seven, the two cheap judges (Hy4 Flash and GLM 5.3 Flash) agree with Opus on only 30 to 57 % of the outputs they flag.
- **The failures are not only the cheap judges' fault.** The coordinator read 9 outputs that both cheap judges flag and Opus calls clean. In 5, the judge was wrong: it flagged a fault of another criterion, or a plain question from Julian. In 4, the judge quoted a fault that Opus did not mark. One of them is clear: "That's a day's drive" against an earlier "Half a day's drive".
- **The 139 first-run Opus labels cannot be the reference for Logic or continuity error and False reference (known).** That reader saw at most the last 6 earlier Messages, and for the fixed points only 1. The cheap judges saw the whole story. For these two criteria, this report uses only the step 2 labels, which saw the whole story.
- **What replaces a passing checker (owner, 2026-12-12):** one blind reading scores the report-only criteria in tickets 10 and 11 ([criteria.md](criteria.md), "A criterion with no passing checker"). The reader is `judge-sonnet` (`anthropic/claude-sonnet-5-5`, thinking `high`) from 2026-12-14, and was `judge-hydrogen` on 2026-12-13, in chunks of about 10 to 15 stories per subagent call ([The reader from 2026-12-13](#the-reader-from-2026-12-13)).

## How a checker passes

The method is Option C of ticket 06, as amended: planted faults plus agreement with a reference reader on real outputs. The labels of this report, frozen as `judge-reference-ticket07`, are Claude Opus's (`judge-opus`): one agent on 122 step 2 records and 139 in the first run, on 2026-12-11 and 2026-12-12. `judge-opus` was removed from `.pi/agents/` on 2026-12-13, and `judge-hydrogen` was the reference reader from then on, replaced by `judge-sonnet` on 2026-12-14 ([The reader from 2026-12-13](#the-reader-from-2026-12-13)); the frozen labels stay Opus's, because they are the set the checkers are measured against. The coordinator set the numbers (2026-12-12). A checker passes when both hold:

- it catches at least 80 % of the planted faults;
- at least 70 % of the real outputs it flags are faults to Opus, and it misses at most a third of the faults Opus finds (estimated).

**How the misses are estimated.** The two cheap judges read all 403 real outputs. Opus labelled 261 of them: 139 in the first run (a sample) and 122 in step 2 (every output a judge flags that the first run did not label). So Opus has a label for every flagged output. For outputs that both judges call clean and Opus did not read, the fault rate is taken from the first-run outputs that both judges call clean. The first-run sample leaned toward outputs with hints of a rare fault, so the miss estimates are on the high side (inferred).

## The checkers

Planted: planted faults caught. False alarms: flags on the unchanged copies of the planted outputs. Precision: the share of its flags on real outputs that Opus calls a fault. Missed: the estimated share of Opus's faults it does not flag. Cost: US dollars per 100 outputs on OpenCode Go.

### Narration

| Criterion | Checker | Planted | False alarms | Precision | Missed | Cost | Result |
|---|---|---|---|---|---|---|---|
| Wrong person | Jev, two questions | 86 % (36/42) | 2/20 | 98 % (56/57) | about 5 % (3 of 59) | $0.002 | **passes** |
| Wrong tense | LLM judge, Hy4 Flash | 100 % (62/62) | 0/40 | 1 flag on real outputs, not a fault | 0 of 113 labelled | $0.020 | **passes** (1) |
| Skips ahead | Hy4 Flash | 100 % (20/20) | 0/20 | 39 % (12/31) | 32 % | $0.031 | fails |
| | GLM 5.3 Flash | 100 % (20/20) | 0/20 | 57 % (8/14) | 55 % | $0.018 | fails |
| Logic or continuity error | Hy4 Flash | 100 % (20/20) | 0/20 | 50 % (18/36) (2) | unknown (2) | $0.173 | fails |
| | GLM 5.3 Flash | 100 % (20/20) | 2/20 | 43 % (9/21) (2) | unknown (2) | $0.090 | fails |
| Garbled sentence | Hy4 Flash | 100 % (20/20) | 1/20 | 40 % (2/5) | 89 % | $0.032 | fails |
| | GLM 5.3 Flash | 100 % (20/20) | 0/20 | 45 % (5/11) | 72 % | $0.018 | fails |
| Tells the whole mystery | Hy4 Flash | 100 % (20/20) | 0/20 | 29 % (4/14) | 0 of 4 | $0.033 | fails |
| | GLM 5.3 Flash | 100 % (20/20) | 0/20 | 57 % (4/7) | 0 of 4 | $0.019 | fails (3) |
| Writes Julian | Hy4 Flash, GLM 5.3 Flash | 100 % (20/20) | 0/20 | 0 % (0/1) | all, about 4 | $0.02 | fails (3) |
| Parroting (report count) | Hy4 Flash | 85 % (17/20) | 0/20 | 70 % (7/10) | about 63 % (12 of 19) | $0.031 | fails |
| | GLM 5.3 Flash | 55 % (11/20) | 0/20 | 75 % (3/4) | about 84 % (16 of 19) | $0.011 | fails |
| AI prose (a score) | Jev, comparison scale | the score rose on 19/19 (mean +0.95) | (a scale) | median Jev score 0.59, 0.90, 1.46 at Opus level 0, 1, 2 (n 39, 171, 50); Spearman 0.55 (n 261) | (a scale) | $0.027 | **passes** (4) |

### Impersonate

| Criterion | Checker | Planted | False alarms | Precision | Missed | Cost | Result |
|---|---|---|---|---|---|---|---|
| Wrong person | as for the Narration | | | | | | **passes** |
| Not a short Action (Interactive Fiction) | script | 100 % (17/17) | 0/10 | 94 % (17/18) | 0 of 17 | $0 | **passes** |
| Opens by repeating the last line | **GLM 5.3 Flash** | 100 % (20/20) | 2/20 | 82 % (31/38) | 33 % | $0.017 | passed on one run; report only after ticket 13 (5) |
| | Hy4 Flash | 100 % (20/20) | 4/20 | 78 % (36/46) | 22 % | $0.051 | passes |
| False reference | Hy4 Flash | 100 % (20/20) | 6/20 | 29 % (7/24) (2) | unknown (2) | $0.145 | fails |
| | GLM 5.3 Flash | 100 % (19/19) | 2/20 | 36 % (5/14) (2) | unknown (2) | $0.046 | fails |
| Writes past Julian | Hy4 Flash | 100 % (20/20) | 12/20 | 35 % (26/75) | 4 % | $0.103 | fails |
| | GLM 5.3 Flash | 100 % (20/20) | 4/20 | 45 % (17/38) | 37 % | $0.019 | fails |
| Too often a question (per story) | script | 100 % (20/20) | 0/20 | 100 % (20/20) | 23 % (6 of 26) | $0 | **passes** |
| AI prose (a score) | as for the Narration | | | | | | **passes** |

Notes:

1. Real tense faults are rare in these outputs, so the catches come from planted faults and from ticket 02's labels.
2. Only the 122 step 2 labels saw the whole story. The first-run labels saw at most 6 earlier Messages, so they are left out for these two criteria. No output that both judges call clean has a whole-story Opus label, so the misses are unknown.
3. Too rare to show right: Opus finds about 4 faults in 283 Narrations for each of these two criteria (about 1.4 %).
4. A scale, not a yes or no. It passes because its order matches Opus's levels and it rose on every planted text. Opus used level 3 once, so the top of the scale is not checked.
5. The pick: GLM 5.3 Flash is a third of the cost, 4 to 12 times faster and has fewer false alarms. Hy4 Flash misses fewer faults. Both pass.

## After ticket 13 (2026-12-12)

[Make the failing judges agree with the reference](../issues/13-make-the-failing-judges-agree.md) scored the checkers again with `python scripts/eval/loop.py agreement`. The reference is the labels of this report, frozen as the case set `judge-reference-ticket07` and split once into a tuning half and a held-out half. The rows are the held-out half. A judge now passes on the mean of three runs.

| Criterion | Checker | Planted | False alarms | Precision | Missed | Cost | Result |
|---|---|---|---|---|---|---|---|
| Wrong tense | Hy4 Flash, three runs | 100 % (31/31 each run) | – | no real tense fault in the set (1) | no real tense fault in the set | $0.021 | **passes** (1) |
| Opens by repeating the last line | GLM 5.3 Flash, three runs | 90 to 100 % | 0 to 1 of 10 | 86 to 93 % | about 36 to 42 % | $0.015 to $0.020 | report only: it misses more than a third on each run |
| Skips ahead | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 0/10 | 38 % (3/8) | about 57 % (4/7) | $0.022 | report only |
| Logic or continuity error | GLM 5.3 Flash, one run (2) | 100 % (8/8) | 1/10 | 57 % (4/7) | unknown | $0.134 | report only |
| Garbled sentence | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 0/10 | 100 % (1/1) | about 85 % | $0.021 | report only |
| Tells the whole mystery | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 0/10 | 100 % (1/1) | about 0 % (0/1) | $0.031 | report only: 1 flag and 1 labelled fault, and it fails on the tuning half (precision 44 %) |
| Writes Julian | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 0/10 | no flag | no labelled fault in this half | $0.033 | report only (3) |
| Parroting (report count) | GLM 5.3 Flash, one run (2) | 60 % (6/10) | 0/10 | 0 % (0/1) | about 100 % (11/11) | $0.011 | report only |
| False reference | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 1/10 | 33 % (1/3) | unknown | $0.074 | report only (3) |
| Writes past Julian | GLM 5.3 Flash, one run (2) | 100 % (10/10) | 0/10 | 61 % (11/18) | about 21 % (3/14) | $0.031 | report only (3) |

1. The set holds no real tense fault, so any flag on a real output makes the precision 0 %. On the tuning half the judge flags one real output per run, always the same text: "the seat Julian chose" is a past verb inside present-tense narration, which is correct. That is 1 false alarm in 115 real outputs. By the letter of the rule the tuning half fails. The coordinator keeps the pass (his judgement, 2026-12-12): no checker can meet the precision part on a set with no real fault, and a criterion at 10 % with 70 % precision has about 4 false alarms in 100 outputs (inferred).
2. One run of ticket 13's phase 1, before its phase 2 changed the rubrics. These rows are report only either way, so they were not run again.
3. The reference labels follow the wording before the owner narrowed this criterion (2026-12-12), so the row does not measure the new rubric.

## The reader from 2026-12-13

`judge-opus` (`anthropic/claude-opus-5-5`) is removed from `.pi/agents/`. Its labels above stay as they are: the frozen set `judge-reference-ticket07` is Claude Opus's work of 2026-12-11 and 2026-12-12, and every row of this report is a comparison against it. From 2026-12-13 the reference and blind reader is `judge-hydrogen` (`google-ai-ultra/gemini-4-hydrogen`, thinking `high`, `.pi/agents/judge-hydrogen.md`), run as a pi subagent by the coordinator.

From 2026-12-14 the reader is `judge-sonnet` (`anthropic/claude-sonnet-5-5`, thinking `high`, `.pi/agents/judge-sonnet.md`), because the Google quota for `judge-hydrogen` ran out. The owner chose not to calibrate `judge-sonnet` again: the calibration numbers below are Hydrogen's, and a reading before 2026-12-14 that says `judge-hydrogen` is accurate.

- **It was calibrated on the frozen set.** On the tuning half, it caught 100 % (10/10) of the planted faults on both False reference and Logic or continuity error. False reference: 87.5 % agreement with the Opus labels, κ 0.753, 100 % precision (11/11). Logic or continuity error: 81.8 % agreement, κ 0.598, recall 95 % (19/20), 0 of 10 false alarms on the controls; the 5 flags the Opus labels call clean are genuine contradictions on the story text, which the Opus labels missed. It is not a drop-in for the whole table: the other report-only criteria are not measured for it yet.
- **Chunk a reading to about 10 to 15 stories per subagent call (2026-12-13).** 43 long stories in one session took 78 turns and 6.79 M cache-read tokens, and 2 of its cases picked up a quote from a sibling story's branch. The same rule applies to the blind reading that tickets 10 and 11 need.
- **It does not go through `scripts/eval/loop.py`.** `scripts/eval/provider.py` speaks only OpenCode Go and needs `usage.opencode.list_cost`, so a `judge-sonnet` reading is a pi subagent run, and its report says so.

Source: [Harness calibration, 2026-12](../../../wiki/reports/harness-calibration-2026-12.md).

## Why the cheap judges and Opus disagree

The coordinator read 9 outputs that both cheap judges flag and Opus calls clean, 3 each for Writes past Julian, False reference and Logic or continuity error. The outputs and the quotes are known; the sorting is the coordinator's reading.

- **The judge flags a fault of another criterion (3 of 9).** Under Writes past Julian, the judges quoted "You said it yourself", which is a false reference. Under False reference, they quoted Julian inventing a clause of a document, which is writing past Julian, and Julian repeating a figure, which is opening by repeating the last line. Each judge call sees one criterion, and it flags any fault it finds.
- **The judge is wrong (2 of 9).** It flagged a plain question from Julian as writing past him.
- **The judge quoted a fault that Opus did not mark (4 of 9).** One is clear: "That's a day's drive" against an earlier "Half a day's drive". The first-run reader did not see the earlier line. Two are likely: a tracker that "only fires on the full hold" fires on a short press, and Jezebel's "My remaining question" after Julian has answered both of hers. One is unclear: Julian looks for "the maid Carla mentioned".

So the precision numbers above understate the cheap judges on Logic or continuity error (inferred). The reference is not right on every output either. The step 2 reader also named 12 hard records, all borderline readings of the criteria.

## Cost

Step 1 spent $2.27 over 6,404 calls: two cheap judges on 403 real outputs, the ticket 02 person and tense cases, the 180 parroting-trial Narrations and 230 planted faults. The step 2 reading was one `judge-opus` agent on 122 records (history: this reader was removed on 2026-12-13).

## What this means for the trials

- The trials of [Run the prompt trials](../issues/09-run-the-prompt-trials.md) that need only passing checkers can start after ticket 08 merges: the length options (a script), person and tense, and the AI prose score.
- The trial of the Persona rule targets Writes Julian, which is report only after ticket 13: the trial reports its count, and the blind reading of ticket 10 (`judge-hydrogen`) checked it, in chunks of about 10 to 15 stories per subagent call. The parroting wordings were already scored by Opus in the parroting trial.
