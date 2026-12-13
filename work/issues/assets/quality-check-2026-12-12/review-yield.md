# Review yield: how many problems the reviews and comment passes find

Read-only study, 2026-12-12. Sources: `work/issues/assets/72-review-yield/` (REPORT.md, runs.tsv, step_counts.tsv, findings.tsv), `work/wayfinder-maps/retro-issue-bucket/issues/146-comment-pass-still-cuts-reasons-after-126.md` (cited as **t146**), `work/wayfinder-maps/retro-issue-bucket/map.md`, and the pi session files under `~/.pi/agent/sessions/`.

`known` = read in the record. `inferred` = my judgement from the record. Where a count is missing the table says `—`, not 0.

## The answer in five lines

1. **Findings per read run** (`step_counts.tsv`, 19 runs): 22 raised / 17.5 accepted in 2026-W41, 40 / 34 in W44, 35 / 30 in W46, 60 / 56 in W48, 58 / 50 in W49, 63 / 57 in W50. W43's 112 / 89 is one run (R17, the end of a large branch) and is not a trend.
2. **Trend: flat, with a wide wobble.** Accepted findings per run excluding the comment pass go 16.5 (W41) → 32.5 (W50), about double, but the run-to-run spread inside every period is ±50 %. Serious (weight A) findings per read run, W41→W50: 1.0, 2.0, 5.0, 0.33, 1.5, 1.67, 0.25, 0.0 — no trend, and 1 to 4 runs per point.
3. **Most of the apparent growth is the comment pass, not new defects.** Its reported items per run go 5.2 (P1) → 25–29 (P4–P5), an edit count, because decision 96 (2026-11-14) made the pass cover whole files. Its rejections stay near zero because the lead accepts the edits.
4. **Comment-pass restoration rate does not improve:** 10 % (R57, 2026-12-05), 0–18 % (2026-12-06, five passes), 10–28 % (2026-12-07..09, four passes), 0–19 % (2026-12-12, five passes). Median 14 % per pass, 11 % weighted by edits, flat across ticket 126's fix on 2026-12-05.
5. **Who was right in 12 quoted restorations after 2026-12-05: (a) 11, (b) 1, (c) 0.** The fixer's stated reason is almost always "the name / the call carries it", which is true of the mechanism and false of the reason.

## 1. Trend from the existing study

Data: `runs.tsv` (67 runs, 2026-10-10 to 2026-12-09) and `step_counts.tsv` / `findings.tsv`, which hold rows for the **19 runs that were read in full** only (R01 R03 R13 R17 R21 R24 R27 R30 R36 R39 R44 R46 R51 R55 R57 R61 R63 R65 R66). Every mean below therefore rests on 0 to 4 runs per week. Weeks with no read run (W45, W47) show `—` and are **not** zero.

### 1.1 Per ISO week, read-in-full runs

| Week | Runs in `runs.tsv` | Read in full | Raised / accepted / rejected per read run | Findings A / B / C per week (n) |
|---|---|---|---|---|
| 2026-W41 | 3 | 2 | 22.0 / 17.5 / 4.0 | 2 / 8 / 11 (21) |
| 2026-W42 | 12 | 1 | 25.0 / 20.0 / 3.0 | 2 / 8 / 4 (14) |
| 2026-W43 | 7 | 2 | 112.0 / 89.0 / 6.5 | 10 / 25 / 11 (46) |
| 2026-W44 | 9 | 3 | 40.0 / 34.0 / 4.7 | 1 / 19 / 14 (34) |
| 2026-W45 | 4 | 0 | — | — |
| 2026-W46 | 4 | 2 | 35.5 / 30.0 / 4.5 | 3 / 5 / 10 (18) |
| 2026-W47 | 2 | 0 | — | — |
| 2026-W48 | 9 | 3 | 59.7 / 56.3 / 2.3 | 5 / 16 / 23 (44) |
| 2026-W49 | 13 | 4 | 58.5 / 50.2 / 6.5 | 1 / 23 / 24 (48) |
| 2026-W50 | 4 | 2 | 63.0 / 57.5 / 2.0 | 0 / 10 / 15 (25) |

Source: `runs.tsv` (date, read_in_full), `step_counts.tsv` (sum over non-gate rows), `findings.tsv` (weight column). Note `rejected` counts items the lead turned down, not only comment restorations.

Read: 9 of the 10 weeks have 1 to 4 read runs. The visible rise from 22 to 63 raised per run is (i) the plus-review skill's four parallel reviewers (W43, W44, W48–W50) and (ii) the comment pass reporting more edits, not (iii) more defects.

### 1.2 Per step, by period, mean raised / accepted / rejected per run

Periods are the same date windows as 1.3: P1 = 10-09..10-26 (5 runs: R01 R03 R13 R17 R21), P2 = 10-27..11-10 (3: R24 R27 R30), P3 = 11-11..11-24 (2: R36 R39), P4 = 11-25..12-06 (7: R44 R46 R51 R55 R57 R61 R63), P5 = 12-07..12-12 (2: R65 R66).

| Step | P1 | P2 | P3 | P4 | P5 |
|---|---|---|---|---|---|
| `spec` | 4.8 / 3.2 / 1.0 (4) | 5.0 / 3.0 / 1.0 (1) | 2.5 / 2.0 / 0.5 (2) | 4.5 / 3.8 / 0.3 (6) | 7.0 / 6.0 / 0.0 (1) |
| `standards` | 9.5 / 7.2 / 2.0 (4) | 6.0 / 3.0 / 3.0 (1) | 7.5 / 4.5 / 3.0 (2) | 10.7 / 8.7 / 1.5 (6) | 9.0 / 7.0 / 1.0 (1) |
| `code-review` | 23.0 / 23.0 / 0.0 (1) | 8.5 / 8.5 / 0.0 (2) | — | 12.0 / 10.0 / 1.0 (1) | 6.0 / 5.0 / 1.0 (1) |
| `doc-review` | 15.3 / 14.0 / 0.7 (3) | 16.0 / 14.0 / 2.0 (1) | 24.0 / 22.0 / 1.0 (2) | 14.4 / 13.4 / 0.6 (5) | 17.0 / 16.0 / 0.0 (1) |
| `thermo` | 32.0 / 29.0 / 2.0 (1) | 12.0 / 9.5 / 2.0 (2) | — | 14.0 / 12.0 / 1.0 (2) | 12.0 / 9.0 / 2.0 (1) |
| `antipattern` | 25.0 / 24.0 / 1.0 (1) | 13.0 / 11.0 / 1.0 (2) | — | 11.0 / 10.5 / 0.5 (2) | 12.0 / 10.0 / 0.0 (1) |
| `test-police` | 11.0 / 11.0 / 0.0 (1) | 6.5 / 6.0 / 0.5 (2) | — | 7.0 / 6.5 / 0.5 (2) | 10.0 / 10.0 / 0.0 (1) |
| `plan-check` | 8.0 / 0.0 / 0.0 (1) | 4.0 / 3.5 / 0.5 (2) | — | — | 3.0 / 2.0 / 0.0 (1) |
| `comment-fixer` | 5.2 / 4.8 / 0.4 (5) | 1.3 / 1.3 / 0.0 (3) | 1.5 / 1.5 / 0.0 (2) | 29.0 / 26.7 / 2.3 (6) | 25.0 / 25.0 / 0.0 (2) |

(In brackets: the number of read runs in that period in which the step ran. `step_counts.tsv` rows only.)

What the table says, step by step:

- **`code-review`**: 23.0 / 23.0 (one plus-review run) down to 6.0 / 5.0 (R65). The fall is real but the sample is 1 run per period in three periods.
- **`doc-review`**: flat at 14–24 raised per run; no trend.
- **`standards`**: flat at 6–11 raised; the rejection rate is 2.0, 3.0, 3.0, 1.5, 1.0 — it falls.
- **`spec`**: flat at 2.5–7 raised.
- **`thermo`, `antipattern`, `test-police`, `plan-check`**: P1 holds one run each (R17, 25–32 items, the outlier). From P2 on they sit at 4–14 raised. Flat.
- **`comment-fixer`**: 5.2 → 1.3 → 1.5 → 29.0 → 25.0 raised per run. This is the only step that changes shape, and it is an edit count. The step's scope became whole-file (map.md decision 96, 2026-11-14), and from 2026-12-05 the lead reports every edit as an item.

### 1.3 Weight A findings per read run

| Period | Read runs | A | B | C | A per run |
|---|---|---|---|---|---|
| P1 10-09..10-26 | 5 (R01 R03 R13 R17 R21) | 14 | 41 | 26 | 2.8 |
| P2 10-27..11-10 | 3 (R24 R27 R30) | 1 | 19 | 14 | 0.3 |
| P3 11-11..11-24 | 2 (R36 R39) | 3 | 5 | 10 | 1.5 |
| P4 11-25..12-06 | 7 (R44 R46 R51 R55 R57 R61 R63) | 6 | 39 | 47 | 0.9 |
| P5 12-07..12-12 | 2 (R65 R66) | 0 | 10 | 15 | 0.0 |

`findings.tsv`: 81 rows in P1, 34 in P2, 18 in P3, 92 in P4, 25 in P5. A findings cluster: W43 has 10 (R17, a branch end), W48 has 5. The last two weeks of the study have 1 and 0. `inferred`: A findings arrive with a branch that closes a large piece of work, not with time.

## 2. New runs since R67 (2026-12-09 to 2026-12-12)

### How I looked, and why the unit of a "run" changed

`runs.tsv` ends at R67 (2026-12-09, session `01a25755`, the docs-audit). After that date none of the four skills is loaded by a user message any more. I checked every session file for this project (2071 top-level, 2546 with the sub-agent sessions, `~/.pi/agent/sessions/--workspace-chronicler-engine--/`): the last `<skill name="simple-after-plan">`, `…plus-review`, `code-review` and `chronicler-comment-fixer` loads are 2026-12-07/09. From 2026-12-06 the work moved to a **coordinator** (`chief-of-staff`) session that dispatches the same steps as inline sub-agents, one ticket at a time.

So a "run" after R67 is a **ticket effort**: one coordinator, one implementer, one comment pass, one document review, one two-axis code review and one fix agent. I take each effort's steps from the parent's child sessions (`parentSession` in each session file) and each step's raised count from that step's own final report. The accepted / rejected counts come from the coordinator's own summary entries; where the coordinator did not give a number the cell is `—`.

Seven efforts qualify. Three coordinator sessions that look similar are **not** runs: `01a26772` and `01a264bb` ran prompt trials, investigation readers and prototype work, and `01a2678c` worked on a pi extension. None of them ran a comment pass or a two-axis review.

### The seven runs

| # | Date (UTC) | Effort | Coordinator | Step (`session`) | Raised | Acc. | Rej. |
|---|---|---|---|---|---|---|---|
| N1 | 2026-12-09 | Game management, branch `followups` (issues 67, 69, 70, 71) | `01a24b6a` | comment-fixer `01a25cc6-b4d8`: 760 judged, 18 deleted, 7 shortened | 25 edits | 18 | 7 |
| | | | | doc-review `01a25cc6-b502` | 7 | 7 | — |
| | | | | code-review Standards `01a25ce8-b6d3` | 7 | — | — |
| | | | | code-review Spec `01a25ce8-b6f4` | 3 (+2 unasked) | — | — |
| | | | | fix `01a25d25-db9a` | 7 fixes, gate pass | | |
| N2 | 2026-12-09 | Issue 59, Author's Note (worktree `authors-note`) | `01a24bc7` | comment-fixer `01a25cbe-e456`: 332 judged, 15 deleted, 11 rewritten | 26 edits | 22 | 4 |
| | | | | doc-review `01a25cbe-e478` | 21 (1 must-fix) | — | — |
| | | | | code-review Standards `01a25cd2-385b` | 7 (1 hard, 1 soft, 5 judgement) | — | — |
| | | | | code-review Spec `01a25cd2-387d` | 3 (1 doc gap) | 1 | 2 |
| N3 | 2026-12-11 02:13 | Prompt-evals ticket 05, migration 37 (worktree `quantifier-lines`) | `01a25c6f` | comment-fixer `01a262e0-22f0`: 70 judged, 8 deleted, 19 rewritten | 27 edits | 25 | 2 |
| | | | | code-review Standards `01a262e5-7800` | 4 (1 borderline hard) | — | — |
| | | | | code-review Spec `01a262e5-7844` | 2 (notes) | — | — |
| N4 | 2026-12-12 00:43 | Prompt-evals ticket 08, the eval loop (worktree `eval-loop`) | `01a25c6f` | comment-fixer `01a267b4-dc96`: 41 judged, 11 deleted, 4 rewritten | 15 edits | 15 | 0 |
| | | | | code-review Standards `01a267b7-d91a` | ~21 (1 must-fix, ~20 should-fix) | — | — |
| | | | | code-review Spec `01a267b9-1986` | 4 | — | — |
| N5 | 2026-12-12 10:49 | Prompt-evals ticket 07, the judges port | `01a25c6f` | comment-fixer `01a269df-3efa`: 77 judged, 27 deleted, 5 rewritten | 32 edits | 26 | 6 |
| | | | | code-review Standards `01a269e6-6533` | 11 (1 hard, 3 should-fix, 7 nits) | — | — |
| | | | | code-review Spec `01a269e6-6561` | 4 (2 should-fix, 2 nits) | — | — |
| | | | | fix `01a269ea-ebc5` | 10 fixes | | |
| N6 | 2026-12-12 15:28 | Issue 80, LLM messages as engine records | `01a25c6f` | comment-fixer `01a26ade-f795`: 357 judged, 6 deleted, 1 rewritten | 7 edits | 6 | 1 |
| | | | | doc-review `01a26ade-f7c6`: 1 main doc finding, 1 code gap, 3 smaller | 7 | 5 | 2 |
| | | | | fix `01a26ae5-d325` | 8 fixes, all checks pass | | |
| N7 | 2026-12-12 | Prompt-evals ticket 13, the judge prompts | `01a25c6f` | comment pass: 36 judged, 3 deleted, 4 rewritten | 7 edits | 7 | 0 |

Sources, per row: N1 — `t146:72-77`, session `01a25cc6-b4d8` final report ("classified 760, kept 724, rewritten 7, deleted 18"), `01a25ce8-b6d3` ("one hard violation … everything else is a judgement call", 6 further items), `01a25ce8-b6f4` (3 findings + 2 unasked), `01a25d25-db9a` ("All seven fixes are applied"). N2 — `t146:64-70`, `01a25cbe-e456` ("classified 332, kept 291, rewritten 11, deleted 15"), `01a25cbe-e478` ("I found 21 problems"), `01a25cd2-385b`, `01a25cd2-387d`. N3 — `t146:79-84`, `01a262e0-22f0` (70/8/19), `01a262e5-7800`, `01a262e5-7844`. N4 — `t146:86-89`, `01a267b4-dc96` (41/11/4), `01a267b7-d91a` ("1 must-fix, about 20 should-fix items"), `01a267b9-1986` ("four things should be fixed"). N5 — `t146:91-95` and `:99`, `01a269df-3efa` (77/27/5), `01a269e6-6533`, `01a269e6-6561`, `01a269ea-ebc5`. N6 — `t146:98-100`, `01a26ade-f795` (357/6/1), coordinator entry `1797089776633` and the entry before it ("The code gap"), `01a26ae5-d325`. N7 — `t146:101`.

### Per-step totals over the seven runs

| Step | Raised | Accepted | Rejected | Runs |
|---|---|---|---|---|
| comment-fixer (7 passes) | 139 edits | 119 | 20 | 7 |
| doc-review (2) | 28 | 12 | 2 |
| code-review Standards (5) | 50 | — | — | 5 |
| code-review Spec (5) | 16 | — | — | 5 |

`inferred`: the 7 passes deleted 88 comments and rewrote 51; 20 of the 139 edits (14 %) were undone. That rate matches the 2026-12-05..12-10 record in section 3 and does not fall.

### Findings the coordinator judged serious

| Run | Finding | Where |
|---|---|---|
| N1 | Issue 71 only half done: the column list, `from_row` and `settings_columns` still name columns by hand, so a new Game setting can still compile without a column | `01a25ce8-b6d3` |
| N1 | Three browser scenarios describe a state the engine cannot produce (a load that appends a Message with a picture still fetching), so the defect of issue 69 is not tested | `01a25cc6-b502` |
| N2 | `docs/diataxis/reference/frontend/dashboard.md:226` is not updated: it does not say that a World change keeps the Author's Note (`known`, `01a25cd2-387d`) | `01a25cd2-387d` |
| N3 | The migration-37 test builds its input from the same constants the migration uses, so it cannot fail when the stored text drifts | `01a262e5-7800` |
| N3 | The pass cut "The entries hang on the Swipe whose cut wrote them"; the DDL quotes the cascade but not which Swipe owns the entries | `t146:82` |
| N4 | **`provider.py:131-132`: a fragment of the API key can stay in an error text that reaches `outputs.jsonl`.** The body is cut at 300 characters before the key is replaced | `01a267b7-d91a` |
| N5 | A test cannot fail: it asserts the checker's default judge model | `01a269e6-6533` |
| N6 | **A reset can lose an LLM message.** The move and the delete are two steps, and a model call that ends between them writes to the old Game, which is then deleted | doc-review `01a26ade-f7c6`, quoted at coordinator entry `1797089603677` |
| N6 | A doc now lists an LLM message as a record of a Game, which makes two `storage.md` sentences false | doc-review `01a26ade-f7c6` |

Two of these are weight A by the scale of issue 72 (the key fragment, the lost message). Both were found after R67, both by the two-axis review.

## 3. Comment-fixer passes, 2026-10-09 to 2026-12-12

### How I found them

I took every session file under `~/.pi/agent/sessions/--workspace-chronicler-engine--/` (including the sub-agent sessions one and two folders deep), and kept the sessions whose **first user message asks for the comment pass** ("Run the comment pass", "Run the skill /chronicler-comment-fixer", a `task.md` whose text is the pass brief). That gives **96 passes**. It excludes: (i) the comment-fixer skill being *read* by an implementer that then cleans comments inline (map.md decision 80's slice mode, and many 2026-10-10/11 passes), (ii) passes whose session file is gone, and (iii) the prompt-evals ticket 13 pass, which has no session of its own (it exists only as `t146:101`).

Model per row = the `model` field of the fixer session's assistant entries. It matches the role list in the brief at both boundaries: `claude-sonnet-5-5` up to 2026-12-07, `deepseek-v4.1-flash` from 2026-12-08. One exception is worth naming: two October passes ran on `claude-opus-5-5` (`01a1730e-8599` on 2026-10-25 and `31109738-17b1` on 2026-11-09), and one on `claude-haiku-5-5` (`c45e8559-674f`, 2026-10-22, a retro scan).

"Deleted" and "rewritten" are the fixer's own count from its final report. `judged` is the number of comment lines the fixer classified. A `—` means the report did not give that number in a form I could read (a per-file table, a percentage, or no count at all).

### Summary by month

| Month | Passes | Comment lines judged | Deleted | Rewritten | Deleted + rewritten per pass |
|---|---|---|---|---|---|
| 2026-10 | 46 | 15 306 | 1 620 | 830 | 53 |
| 2026-11 | 27 | 6 215 | 608 | 275 | 33 |
| 2026-12 (to 12-12) | 23 | 5 006 | 411 | 173 | 25 |

October's 46 passes include 8 parallel per-file agents on 2026-10-25 (`bc17ea73` … `9c4f0b62`) and 5 on 2026-10-11 (`01a12d47-*`, `01a12d48-*`), so the "per pass" figures are per agent, not per effort. From 2026-12-05 one pass per ticket is the rule.


### Every pass (96)

| Date | Fixer session | Model | Judged | Deleted | Rewritten | Restored | Source of restoration | Parent |
|---|---|---|---|---|---|---|---|---|
| 2026-10-10 | `01a1254a-73fc` | deepseek-v4.1-flash | — | — | — | — |  |  |
| 2026-10-10 | `01a1254b-b457` | deepseek-v4.1-flash | — | 29 | — | — |  |  |
| 2026-10-10 | `01a1254b-d4b0` | deepseek-v4.1-flash | — | 9 | — | — |  |  |
| 2026-10-10 | `01a1254b-f623` | deepseek-v4.1-flash | — | — | — | — |  |  |
| 2026-10-10 | `01a12675-d647` | deepseek-v4.1-flash | 40 | 18 | 16 | — |  |  |
| 2026-10-11 | `01a12adb-ccbc` | deepseek-v4.1-flash | 17 | 3 | 6 | — |  |  |
| 2026-10-11 | `01a12c59-8ad9` | deepseek-v4.1-flash | — | 81 | 18 | — |  |  |
| 2026-10-11 | `01a12caa-9998` | deepseek-v4.1-flash | — | — | — | — |  |  |
| 2026-10-11 | `01a12cac-2925` | deepseek-v4.1-flash | 592 | 38 | 44 | — |  |  |
| 2026-10-11 | `01a12d26-ae8a` | deepseek-v4.1-flash | 506 | 28 | 28 | — |  |  |
| 2026-10-11 | `01a12d46-9ca5` | deepseek-v4.1-flash | — | — | — | — |  |  |
| 2026-10-11 | `01a12d47-ac6b` | deepseek-v4.1-flash | 95 | 31 | 14 | — |  |  |
| 2026-10-11 | `01a12d47-ce5a` | deepseek-v4.1-flash | 103 | 14 | 24 | — |  |  |
| 2026-10-11 | `01a12d47-ddce` | deepseek-v4.1-flash | 67 | 13 | 6 | — |  |  |
| 2026-10-11 | `01a12d47-ef22` | deepseek-v4.1-flash | 98 | 10 | 11 | — |  |  |
| 2026-10-11 | `01a12d48-0362` | deepseek-v4.1-flash | 93 | 8 | 10 | — |  |  |
| 2026-10-17 | `01a14a0f-241f` | deepseek-v4.1-flash | 411 | 90 | 38 | — |  |  |
| 2026-10-17 | `01a14aed-3bc6` | deepseek-v4.1-flash | 748 | 81 | 35 | — |  |  |
| 2026-10-17 | `01a14b4e-bf51` | deepseek-v4.1-flash | 278 | 35 | 9 | — |  |  |
| 2026-10-17 | `01a14b8f-7fe7` | deepseek-v4.1-flash | 321 | 58 | 46 | — |  |  |
| 2026-10-17 | `01a14bde-6060` | deepseek-v4.1-flash | 577 | 112 | 21 | — |  |  |
| 2026-10-18 | `01a14ea1-b3c6` | deepseek-v4.1-flash | 427 | 44 | 28 | — |  |  |
| 2026-10-18 | `01a14eea-6fce` | deepseek-v4.1-flash | 98 | 28 | 16 | — |  |  |
| 2026-10-18 | `01a14f5c-6337` | deepseek-v4.1-flash | 810 | 99 | 34 | — |  |  |
| 2026-10-18 | `01a14fb2-757d` | deepseek-v4.1-flash | 344 | 107 | 87 | — |  |  |
| 2026-10-18 | `01a14ff0-46f4` | deepseek-v4.1-flash | 419 | 103 | 82 | — |  |  |
| 2026-10-18 | `01a15061-7c0f` | deepseek-v4.1-flash | 499 | 83 | 53 | — |  |  |
| 2026-10-18 | `db4bee86-29f4` | deepseek-v4.1-flash | 467 | 30 | 12 | — |  |  |
| 2026-10-19 | `9ebdeda7-129f` | deepseek-v4.1-flash | 1009 | 17 | 13 | — |  |  |
| 2026-10-20 | `f62f72f9-d890` | ? | — | — | — | — |  |  |
| 2026-10-22 | `c2b24a46-369a` | claude-sonnet-5-5 | 189 | 24 | 9 | — |  |  |
| 2026-10-24 | `f32aeab7-0d6e` | claude-sonnet-5-5 | 1751 | 2 | 15 | — |  |  |
| 2026-10-25 | `56aa25d9-1753` | claude-sonnet-5-5 | — | — | — | — |  |  |
| 2026-10-25 | `01a1730e-8599` (lead + 8 sub-agents) | claude-opus-5-5 | — | — | — | 6 | lead, before commit (session text) |  |
| 2026-10-25 | `bc17ea73-a3ad` | claude-sonnet-5-5 | 450 | 20 | 0 | — |  |  |
| 2026-10-25 | `44a6b323-c753` | claude-sonnet-5-5 | 358 | 19 | 0 | — |  |  |
| 2026-10-25 | `048803fb-874b` | claude-sonnet-5-5 | 261 | 16 | 0 | — |  |  |
| 2026-10-25 | `15475be4-1d74` | claude-sonnet-5-5 | 590 | 43 | 0 | — |  |  |
| 2026-10-25 | `16c1cd1f-f028` | claude-sonnet-5-5 | 662 | 6 | 0 | — |  |  |
| 2026-10-25 | `f4ef7224-0501` | claude-sonnet-5-5 | 691 | 29 | 0 | — |  |  |
| 2026-10-25 | `3a49a1a7-6932` | claude-sonnet-5-5 | 492 | 39 | 1 | — |  |  |
| 2026-10-25 | `9c4f0b62-947d` | claude-sonnet-5-5 | 785 | 99 | 0 | — |  |  |
| 2026-10-25 | `2bc7dc97-9343` | claude-sonnet-5-5 | — | 35 | 20 | — |  |  |
| 2026-10-29 | `37229ddb-2a54` | deepseek-v4.1-flash | — | 70 | — | — |  |  |
| 2026-10-30 | `db6713bb-c2f4` | deepseek-v4.1-flash | 806 | 49 | 132 | — |  |  |
| 2026-10-31 | `24d3d072-1f91` | deepseek-v4.1-flash | 252 | 0 | 2 | — |  |  |
| 2026-11-01 | `663d0ccc-4a00` | deepseek-v4.1-flash | 591 | 97 | 52 | — |  |  |
| 2026-11-01 | `97d1ef00-ab72` | deepseek-v4.1-flash | 41 | 17 | 7 | — |  |  |
| 2026-11-01 | `86b9449e-cffc` | claude-sonnet-5-5 | 14 | 0 | 1 | — |  |  |
| 2026-11-02 | `dc4d3b3c-1c13` | claude-sonnet-5-5 | 7 | 1 | 0 | — |  |  |
| 2026-11-02 | `43fd9d06-163f` | claude-sonnet-5-5 | 90 | 22 | 15 | — |  |  |
| 2026-11-03 | `63d0be75-f006` | claude-sonnet-5-5 | 28 | 8 | 0 | — |  |  |
| 2026-11-08 | `364f8736-cad1` | claude-sonnet-5-5 | 41 | 1 | 0 | — |  |  |
| 2026-11-09 | `31109738-17b1` | claude-opus-5-5 | 79 | 33 | 22 | — |  |  |
| 2026-11-09 | `2bd10fd6-5dea` | claude-sonnet-5-5 | 125 | 24 | 22 | — |  |  |
| 2026-11-09 | `2ae9af82-57b3` | claude-sonnet-5-5 | 177 | 113 | 58 | — |  |  |
| 2026-11-09 | `f4d7c890-3d8b` | claude-sonnet-5-5 | 22 | 1 | 0 | — |  |  |
| 2026-11-11 | `fda95175-61d3` | claude-sonnet-5-5 | 360 | 22 | 6 | — |  |  |
| 2026-11-11 | `8e517da2-ec01` | claude-sonnet-5-5 | 109 | 24 | 7 | — |  |  |
| 2026-11-12 | `5a2d0b17-72cd` | claude-sonnet-5-5 | 830 | 4 | 11 | — |  |  |
| 2026-11-22 | `0b31cf73-df47` | claude-sonnet-5-5 | — | 5 | 5 | — |  |  |
| 2026-11-22 | `b4a64dd0-376c` | claude-sonnet-5-5 | — | 21 | 21 | — |  |  |
| 2026-11-23 | `5532fe78-e149` | claude-sonnet-5-5 | 262 | 23 | 16 | — |  |  |
| 2026-11-28 | `45b88294-7278` | claude-sonnet-5-5 | 110 | 23 | — | — |  |  |
| 2026-11-28 | `0e7c9f6c-5827` | claude-sonnet-5-5 | 1724 | 20 | 7 | — |  |  |
| 2026-11-29 | `7b1b947a-a5c4` | claude-sonnet-5-5 | 76 | 4 | 1 | — |  |  |
| 2026-11-29 | `8611a408-e6c2` | claude-sonnet-5-5 | — | 1 | — | — |  |  |
| 2026-11-29 | `c46bd973-d23c` | claude-sonnet-5-5 | 650 | 25 | 11 | — |  |  |
| 2026-11-29 | `4e26d94b-c5cd` | claude-opus-5-5 | — | 0 | 0 | — |  |  |
| 2026-11-29 | `63b5649c-309a` | claude-sonnet-5-5 | 340 | 49 | 4 | — |  |  |
| 2026-11-29 | `9ab49dc5-5255` | claude-sonnet-5-5 | 281 | 34 | — | — |  |  |
| 2026-11-29 | `252edd1a-1aff` | claude-sonnet-5-5 | 95 | 12 | 3 | — |  |  |
| 2026-11-30 | `3664fab5-ebaa` | claude-sonnet-5-5 | 163 | 24 | 6 | — |  |  |
| 2026-12-02 | `5e927af6-0218` | claude-sonnet-5-5 | 81 | 10 | 1 | — |  |  |
| 2026-12-05 | `01a245d6-a95d` | claude-sonnet-5-5 | 163 | 18 | 3 | — |  | parent `01a238c8-607f` |
| 2026-12-05 | `01a245d6-a986` | claude-sonnet-5-5 | 124 | 12 | 7 | — |  | parent `01a238c8-607f` |
| 2026-12-05 | `01a2467d-470f` | claude-sonnet-5-5 | 50 | 22 | 11 | — |  | parent `01a238c8-607f` |
| 2026-12-05 | `01a2474e-5e97` | claude-sonnet-5-5 | 56 | 21 | 15 | — |  | parent `01a233a2-6e45` |
| 2026-12-05 | `01a2483a-4c57` | claude-sonnet-5-5 | 156 | 40 | 9 | — |  | parent `01a24807-d8fe` |
| 2026-12-06 | `01a248d5-9319` | claude-sonnet-5-5 | 270 | 63 | 11 | 5 | t146:15-17 | parent `01a2474f-182b` |
| 2026-12-06 | `01a24b69-3902` | claude-sonnet-5-5 | 206 | 15 | 6 | — |  | parent `01a248cb-b700` |
| 2026-12-06 | `01a24b7f-52ac` | claude-sonnet-5-5 | 30 | 4 | 9 | — |  | parent `01a248cb-b700` |
| 2026-12-06 | `01a24ba6-379c` | claude-sonnet-5-5 | 44 | 1 | 1 | — |  | parent `01a248cb-b700` |
| 2026-12-06 | `01a24bbc-d3da` | claude-sonnet-5-5 | 51 | 10 | 6 | 0 | t146:26-30 | parent `01a24b6a-0d6b` |
| 2026-12-06 | `01a24c5f-a0fc` | claude-sonnet-5-5 | 469 | 22 | 11 | 4 | t146:30 | parent `01a24b6a-0d6b` |
| 2026-12-06 | `01a24cd6-8e2f` | claude-sonnet-5-5 | 944 | 32 | 9 | 6 | t146:31 | parent `01a24b6a-0d6b` |
| 2026-12-06 | `01a24d76-b109` | claude-sonnet-5-5 | 95 | 3 | 1 | 0 | t146:39-40 | parent `01a24b6a-0d6b` |
| 2026-12-06 | `01a24db5-2428` | claude-sonnet-5-5 | 391 | 31 | 10 | 4 | t146:47 | parent `01a24b6a-0d6b` |
| 2026-12-08 | `01a25356-09ca` | deepseek-v4.1-flash | 167 | 15 | 9 | — |  | parent `01a25333-8b76` |
| 2026-12-09 | `01a25c78-ac57` | deepseek-v4.1-flash | 72 | 7 | 7 | 2 | t146:59-62 | parent `01a25755-22d5` |
| 2026-12-09 | `01a25cbe-e456` | deepseek-v4.1-flash | 332 | 15 | 11 | 4 | t146:66-70 | parent `01a24bc7-a859` |
| 2026-12-09 | `01a25cc6-b4d8` | deepseek-v4.1-flash | 760 | 18 | 7 | 7 | t146:74-76 | parent `01a24b6a-0d6b` |
| 2026-12-11 | `01a262e0-22f0` | deepseek-v4.1-flash | 70 | 8 | 19 | 2 | t146:81-84 | parent `01a25c6f-6b2c` |
| 2026-12-12 | `01a267b4-dc96` | deepseek-v4.1-flash | 41 | 11 | 4 | 0 | t146:88 | parent `01a25c6f-6b2c` |
| 2026-12-12 | `01a269df-3efa` | deepseek-v4.1-flash | 77 | 27 | 5 | 6 | t146:94,99 | parent `01a25c6f-6b2c` |
| 2026-12-12 | `01a26ade-f795` | deepseek-v4.1-flash | 357 | 6 | 1 | 1 | t146:100 | parent `01a25c6f-6b2c` |

### The passes where a check on the damage is recorded, and the rate

Only these passes have a recorded count of what the lead or a reviewer put back. Everything else in the table above has no such record, and I did not infer one from the diff.

| Date | Pass session | Deleted | Rewritten | Restored / undone | Rate | Who found it | Source |
|---|---|---|---|---|---|---|---|
| 2026-10-11 | R03, pass run inside the run session `01a12cf3-c68e` | 28 | 28 | 1 incident (the pass also deleted 2 code-marker lines; the browser tier failed until they were put back) | — | the gate (build), not a reviewer | `step_counts.tsv` R03 comment-fixer row; `findings.tsv` R03 note |
| 2026-10-18 | R13, pass inside the run session `01a14a01-a154` | — | — | 2 of 4 items | — | the lead | `step_counts.tsv` R13 ("TODO deletion lost a task record") |
| 2026-10-25 | `01a1730e-8599` (lead session, 8 `implementer` sub-agents) | — | — | 6 (the reason comments in `src/lib.rs`) | — | the pre-commit hook, not a reviewer | session text: "The pre-commit hook needs a `//` reason above each clippy lint in `src/lib.rs` … The agent had deleted 6 of those reason comments." |
| 2026-12-05 | `01a2483a-4c57` (R57) | 40 | 9 | 4 | **10 %** | the lead | `step_counts.tsv` R57 (raised 25, accepted 21, rejected 4) |
| 2026-12-06 | `01a248d5-9319` (spec-test-checks) | 63 | 11 | 5 (1 lead + 4 Standards) | **8 %** | lead + standards | `t146:15-17` |
| 2026-12-06 | `01a24bbc-d3da` (ticket 02) | 10 | 6 | 0 | **0 %** | nobody flagged one | `t146:26-30` |
| 2026-12-06 | `01a24c5f-a0fc` (ticket 07) | 22 | 11 | 4 (1 lead + 3 Standards) | **18 %** | lead + standards | `t146:30`; fixer report "deleted 22 … Quotes for deleted reasons" |
| 2026-12-06 | `01a24cd6-8e2f` (ticket 08) | 32 | 9 | 6 | **19 %** (15 % of 41 edits) | the lead | `t146:31` |
| 2026-12-06 | `01a24d76-b109` (ticket 06) | 3 | 1 | 0 | **0 %** | nobody flagged one | `t146:39-40` |
| 2026-12-07 | `01a24db5-2428` (ticket 09) | 31 | 10 | 4 | **10 %** | the lead | `t146:47` |
| 2026-12-09 | `01a25c78-ac57` (docs-audit, R67) | 7 | 7 | 2 (1 wrong rewrite, 1 cut reason) | **14 %** | standards + lead | `t146:59-62` |
| 2026-12-09 | `01a25cbe-e456` (issue 59) | 15 | 11 | 4 (2 lead + 2 standards) | **15 %** | lead + standards | `t146:66-70` |
| 2026-12-09 | `01a25cc6-b4d8` (followups) | 18 | 7 | 7 (6 lead + 1 standards) | **28 %** | lead + standards | `t146:72-77` |
| 2026-12-11 | `01a262e0-22f0` (ticket 05) | 8 | 19 | 2 (1 reason, 1 rewrite) | **7 %** | spec review + lead | `t146:79-84` |
| 2026-12-12 | `01a267b4-dc96` (ticket 08) | 11 | 4 | 0 | **0 %** | both reviews found none | `t146:86-89` |
| 2026-12-12 | `01a269df-3efa` (ticket 07) | 27 | 5 | 6 of 32 edits | **19 %** | lead 3 + standards 3 | `t146:91-95`, corrected at `t146:99` |
| 2026-12-12 | `01a26ade-f795` (issue 80) | 6 | 1 | 1 | **14 %** | the lead | `t146:98-100` |
| 2026-12-12 | ticket 13 pass | 3 | 4 | 0 (the lead restored one, then deleted it again) | **0 %** | the lead, on rereading the KEEP test | `t146:101` |

Rate over time, using the passes above that have both a deletion count and a recorded check:

| Window | Passes | Restored / changes | Rate |
|---|---|---|---|
| 2026-10-11 .. 2026-10-25 | 3 (one has no denominator) | 6 / 68 edits | 9 % |
| 2026-12-05 | 1 (R57) | 4 / 49 edits | 8 % |
| 2026-12-06 | 5 | 15 / 168 edits | 9 % |
| 2026-12-07 .. 2026-12-09 | 4 | 17 / 106 edits | 16 % |
| 2026-12-10 .. 2026-12-12 | 5 | 9 / 88 edits | 10 % |

**Read:** the rate is 8–28 % per pass from 2026-12-05 to 2026-12-12, median 14 % over all passes in the window (11 % weighted by edits: 45 of 411), and it does not fall after ticket 126 (2026-12-05) or after the brief line that forbids deleting a reason (2026-12-06). `inferred`: the rate has no trend in this window; the two 0 % passes are both on new code written in one session, and the two 19 % and 28 % passes are on older files that the change touched lightly (decision 96's whole-file scope).

### The reverse direction

The lead does not always side against the fixer. Two recorded cases go the other way:

- **R65 (2026-12-07).** The passes' 24 items were all accepted, and the lead "judged reviewers wrong on restoring deleted comments" (`step_counts.tsv` R65 comment-fixer). `inferred`: some reviewers apply the KEEP test less strictly than the fixer.
- **`with_texts_replaced` (2026-12-12).** The lead restored the comment, then deleted it again after reading the fixer's KEEP test, and wrote that its own restore was wrong (`t146:99`, `t146:101`).

`inferred` from both: the "restored" count is a lower bound on wrong deletions and an upper bound on the fixer being wrong. Part of the damage count belongs to the reviewers, not to the pass (`t146:102`).

## 4. Who was right in the disagreements

Twelve restorations from passes after 2026-12-05, with the deleted text, the fixer's stated reason and the lead's reason. Class: **(a)** the comment held a real reason the code does not show — the lead was right; **(b)** the comment restated the code — the fixer was right; **(c)** unclear.

The twelve are taken from the restorations that `t146` records as wrong deletions. That is a filtered sample: it cannot contain a deletion that nobody disputed. The (a) share is therefore an **upper bound**, and I say so again under Limits.

| # | Comment (quoted) | Fixer's stated reason | Lead's reason to restore | Class |
|---|---|---|---|---|
| 1 | `gate.rs:178`: "The busy state is memory only, so its change counters are raised here" | "the `raise_busy_changes` call in `hold` carries it" (`01a24c5f-a0fc`, "Quotes for deleted reasons") | "the call shows what happens, not why" (`t146:30`) | **a** |
| 2 | `assets/dashboard-dialog.js`, Rename opener: "An opener such as Rename asks for the whole text of the first field, so typing replaces it." | "The `data-select-text` attribute and `field.select()` carry 'whole text of the first field'. 'Typing replaces it' is derivable." (`t146:48`) | Restored after ticket 08, deleted again by ticket 09, restored again (`t146:47`, `t146:75`); the attribute shows the mechanism, not what the player sees | **a** |
| 3 | `job.rs` `run`: "Runs on the calling thread, so the run's loop starts no second Job before this one ends" | "`-> JobEnd` return type carries 'runs to completion'" (`t146:67`) | The return type shows the end, not the serialisation rule (`t146:69`) | **a** |
| 4 | `job.rs` `write_entries`: "The writer is best effort … the Job goes on" | "the `Err` arm logs and returns `Ok(Vec::new())`" (`t146:68`) | The arm shows the result, not that the Job is meant to continue (lead, `t146:69`) | **a** |
| 5 | `job.rs` `EntriesLand::step`: "Only the write ahead saves into a Swipe the Job already saved" | "`step()` body maps land → Step" (`t146:68`) | The body shows the mapping, not which writer may save (lead, `t146:69`) | **a** |
| 6 | `agent.rs` `Cast`, cut inside a rewrite: "The Characters present are not the cast" | rewrite only (no deletion reason given) (`t146:67`) | The rewrite lost the distinction between the two sets | **a** |
| 7 | `create_memory_entries`: "The entries hang on the Swipe whose cut wrote them" | the DDL `swipe_id … ON DELETE CASCADE` "carries it" (`t146:82`) | The cascade shows that a delete cascades, not which Swipe owns the entries (`t146:82`) | **a** |
| 8 | `tests/http/swipe_new.rs:11.9`: "the redo starts from the state before … that movement" | not quoted in the record (found by the Standards review of the same run) | The test's setup does not show why the state must be the pre-movement one (`t146:16`, `known` as a restoration; the reason is `inferred`) | **a** |
| 9 | `tests/http/settings.rs` `slot_settings`: "each Connection has its own model name" | not quoted in the record (Standards review) | Same: a fixture fact no symbol carries (`t146:16`) | **a** |
| 10 | `src/application/prompting/assembler_tests.rs` `unreserved_history_space`: "the empty history is why the tolerance applies" | not quoted (Standards review) | The empty history is the reason the tolerance is safe; the fixture does not say it (`t146:16`) | **a** |
| 11 | `scripts/trial.py` `STORY_CALL_LABELS`: "The pack lists the kinds of story call in this order." | not quoted; the pass listed the deletions with their carrier symbol (`01a26ade-f795`) | The order of the report rows follows it; the list does not show that (`t146:100`) | **a** |
| 12 | `scripts/eval/case_sets.py` `with_texts_replaced`: "one kind of text moves to a new key, and the other kind keeps its key" | "the ten-line body shows it" (lead's own words when it deleted the comment again, `t146:99`, `t146:101`) | The lead first restored it, then agreed with the fixer | **b** |

**Split: a = 11, b = 1, c = 0.**

What the twelve have in common, in the lead's words: every wrong deletion said "the name X carries it" or "the call shows it" (`t146:32`, `t146:69`). The name or the call carries the subject or the mechanism; the reason is what the code cannot show. The one (b) case is a comment that only said which key moves where, which the body does show.

`inferred` correction: over the same window the record also holds (i) one restoration that was itself wrong (#12), (ii) R65, where the lead sided with the fixer against reviewers who wanted comments back (`step_counts.tsv` R65), and (iii) `t146:102`'s note that part of the "wrong" count comes from reviewers who do not apply the KEEP test. So "the lead is right most of the time when it restores" is **supported**; "the fixer is wrong 1 time in 5" is **not** established by this table alone.

## Limits

- **`step_counts.tsv` and `findings.tsv` cover 19 runs, not 67.** Both files have rows only for the runs `REPORT.md` read in full. Every per-week mean in section 1 therefore rests on 0 to 4 runs, and W45 and W47 have no rows at all. `runs.tsv` has 67 rows but no counts.
- **No after-build skill run exists after R67.** Section 2's seven efforts are coordinator-driven ticket efforts, not `simple-after-plan` runs. Their step set differs (no plan check, no thermo, no test police, and the comment pass is an `implementer`-style sub-agent), so they cannot be added to the 67 rows.
- **Accepted / rejected for the new runs is often unknown.** The coordinator usually reports what it accepted in prose ("I accept most of them and reject five"), not as a count per step. The `—` cells in section 2 are that, not zero.
- **Restoration counts exist for 20 of 96 passes** (the 18 in section 3's table, plus R61 and R63 from `step_counts.tsv`). The other 76 have no recorded check, and I did not reconstruct one from diffs: a restored comment often reappears inside a later edit, which a diff cannot attribute.
- **Many early passes were run inside a larger session** (the `simple-after-plan` runs), so their "pass session" is the run session and the deleted/rewritten counts mix pass work with the lead's own edits. R03 and R13 in section 3 are like that.
- **The ticket 146 file changed while I read it.** It had 95 lines when I first read it at 16:0x, and 103 lines at 16:16, when another agent added the ticket 13 / issue 80 sections and a correction ("6 of 32, not 7"). My citations use the 103-line version. Two numbers in it differ from the fixer's own report: ticket 08's pass is "33 deleted + 8 sentences cut" in `t146:31` but "deleted 32, rewritten 9" in the fixer's report; I use the fixer's numbers.
- **18 of the 96 passes are missing at least one of the three counts:** 6 have no `deleted`, 13 no `rewritten`, 16 no `judged`. Those cells say `—`.
- **The `parent` column is empty for 74 of the 96 passes, all up to 2026-12-02.** Those ran as `herdr` delegate agents whose session files carry no `parentSession`, so I could not link a pass to the lead that judged it. The one restoration I could still read for that period (`01a1730e-8599`) is a lead session, not a delegate.
- **Weight A/B/C is issue 72's judgement, not a measurement.** I reused its weights and did not re-weigh the 49 findings I cite from it.
- **The 12 rows in section 4 are a filtered sample** (only disputed deletions). See the note at the end of section 4.

## Environment problems I hit

1. **No `session_list`, `session_search` or `session_read` tool in this agent.** The brief names them; my toolset is `read`, `ls`, `find`, `grep`, `bash`. I parsed the JSONL files directly with Python. That worked, but every count in sections 2–4 came from hand-written extraction code, and its mis-parse risk is on me, not on a tool.
2. **The first session scan missed every sub-agent.** `glob('*.jsonl')` on the project folder returns only top-level sessions; one level down are the direct sub-agents, and two levels down (`<session>/tasks/*.jsonl`) the older delegate agents. My first tree had `children=0` everywhere. Fixed by a recursive glob, and by treating `parentSession` as either a bare id (old files) or an absolute path (new files).
3. **The session folder layout is not documented anywhere I could find,** and it changed during the period: the herdr delegate sessions (Oct–Nov) have ids like `db4bee86-…` and no parent; the inline sub-agent sessions (Dec) sit inside the parent's own folder.
4. **`column` is not installed** in this container. I formatted tables in Python instead.
5. **`grep -c` with no match exits 1,** which killed a `&&` chain and a `wc` call twice. Worked around with `|| true` and by splitting commands.
6. **Timestamp types differ between entries.** Older session files store `message.timestamp` as an integer (ms), newer ones as an ISO string, so a naive `[:19]` slice raised `TypeError`. Fixed by `str()`-ing first.
7. **A 2.9 MB session with 11 compactions** (`01a25c6f`) loses its earlier text to the compaction summaries. Counts I quote from it are from entries that survived; earlier steps of the same session may be summarised by the model rather than quoted.
8. **`work/wayfinder-maps/retro-issue-bucket/issues/146-…md` was edited by another agent during this study** (16:0x → 16:16). Any citation of it is a citation of a moving target; I re-read it before writing and cite the 103-line version.
9. **Two sessions are mine and one is a sibling** inside the same parent (`01a26b04-53e5` = this study, `01a26b04-53e9` = a sibling code-quality study). I excluded both from every count; a naive scan of "sessions after 2026-12-09" would have counted them.
