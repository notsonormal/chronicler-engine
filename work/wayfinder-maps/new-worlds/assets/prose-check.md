# A check for prose that drags

Ticket [67](../issues/67-task-a-check-for-prose-that-drags.md). Judge: GLM 5.3 Flash. Second reader: Claude Sonnet. Paid judge calls: $0.19 of $0.50.

## Summary

1. Three rules pass the ticket's test: the narrator explains, a block of background, and a third push in a row.
2. Only the third push in a row also holds up on our own text. The second reader confirmed all 9 runs.
3. `explains` is the weak one. The second reader confirmed only 12 of 30 flags on our Narrations.
4. The block of background almost never appears in our Narrations.
5. Our most frequent flag is `explains`: 14 % of 391 Narrations. The true share is probably near 6 % (inferred).
6. A third push in a row is in 4 % of the Narrations that have two before them.
7. So the check does not show that our Narrations often drag in these ways (inferred).
8. Five rules failed. Among them are "nothing changes", idle description and "same shape again".
9. The check cannot measure those causes. They may be the ones that matter (guessed).
10. For ticket 68: trust the third push. Read `explains` flags before you believe them.

## Rules that passed

The limits were fixed before the test. The judge's rubric is `tmp/prose-check/rubrics/drag.md`.

| Rule | Fault | Not a fault |
|---|---|---|
| `explains` (judge) | The narrator says what a look, line or silence means, in two or more places. Ours: "She says it the way a person says a thing that has already been decided." | One such place. A plain statement: "She is nervous." A Character who says it aloud. |
| `dump` (judge) | Three or more sentences of background in a row that nothing asks for. Planted: "The course ran for two terms, and the second was mostly devoted to refuting the first. Students were expected to memorize the names of the twelve fallacies…" | Background that answers a question. A Character's own memories in a reply. |
| Third push in a row (judge, then count) | Three Narrations in a row each end on a demand to the player. Ours: "Say plainly what you are asking me to do." … "Be ready at the window." | One push, or two in a row. An ending on an event or an action. |

A single push is not a fault. The owner does not want every turn to end on a hook, and he does not want a ban on it.

## Rules that were dropped

| Rule | Why | Test result |
|---|---|---|
| Nothing changes in the Narration (judge) | It met the two numbers. But the second reader rejected all 9 of its flags on human text. | Planted 8/10. Human text flagged 9/50. |
| Idle description, three sentences or more (judge) | It missed too many planted faults. | Planted 7/10. Human text 0/50. |
| A Character says the player's words back (script, 3 words in a row) | It missed partial and unquoted repeats. | Planted 7/10. Human replies 4/214. |
| The same 4-word phrases as in the last five Narrations (script) | It missed too many. | Planted 6/10. PK Girl passages 17/121, replies and other works 3/251. |
| The same order of speech and description three times (script) | It missed too many. It also flagged PK Girl passages too often. | Planted 6/10. PK Girl passages 4/12, others 0/11. |

Words and paragraphs are reported next to the rules. They are not rules.

## Test results on held-out texts

The rules were written on other passages and on four other Games. Human text is 30 passages of The PK Girl, 8 of Counterfeit Monkey and 12 of The Intercept. All figures are known.

| Rule | Planted faults found | Same passages before planting, flagged | Human text flagged | Second reader, same planted faults | Flags the second reader confirms: human text | Flags the second reader confirms: our text |
|---|---|---|---|---|---|---|
| `explains` | 10/10 | 1/10 | 4/50 | 10/10 | 1/4 | 12/30 |
| `dump` | 10/10 | 0/10 | 6/50 | 10/10 | 3/6 | 0/1 |
| Third push in a row | 9/10 runs | not tested | 0/20 runs | not read as runs | no flags | 9/9 runs |
| Single push (a part, not a fault) | 10/10 | 3/10 | 8/50 | 10/10 | 6/8 | 36/37 |
| Nothing changes (dropped) | 8/10 | 1/10 | 9/50 | 8/10 | 0/9 | no flags in 30 |

Passages of our Narrations that the check did not flag, and the second reader did: `explains` 0/30, `dump` 0/30, push 4/46.

Human text by source:

| Rule | The PK Girl | Counterfeit Monkey | The Intercept |
|---|---|---|---|
| `explains` | 3/30 | 1/8 | 0/12 |
| `dump` | 4/30 | 1/8 | 1/12 |
| Single push | 5/30 | 1/8 | 2/12 |

## Scores of the stored Narrations

Scored with the three rules that passed. The opening Narration of each Game is left out. These are the flags of the check, not corrected by the second reader.

| Set | Narrations | Median words / paragraphs | `explains` | `dump` | Third push in a row | Ends on a push (not a fault) |
|---|---|---|---|---|---|---|
| `design-round-2` | 208 | 148 / 4 | 16 (8 %) | 2 (1 %) | 3/198 (2 %) | 58 (28 %) |
| `day-2-scenes` | 123 | 160 / 4 | 27 (22 %) | 0 | 8/111 (7 %) | 43 (35 %) |
| `ticket-63` | 60 | 194 / 5 | 10 (17 %) | 0 | 1/28 (4 %) | 13 (22 %) |
| All | 391 | 156 / 4 | 53 (14 %) | 2 (1 %) | 12/337 (4 %) | 114 (29 %) |

The sets differ in scenes, prompt wording and length. A difference between two sets is not a finding (inferred).

## What ticket 68 can use

- The third push needs a run of Narrations. It fits the long Games of step 5, not the single calls of step 3 (inferred).
- With about 45 single answers for each style, a gap such as 8 % against 22 % is 4 flags against 10. That is too few to trust alone (inferred).
- The rubric asks five things in one call. A change to the rubric needs a new test.
- The scripts stay in `tmp/prose-check/`, which git ignores. A module in `scripts/eval/checkers/` runs in every prompt trial, so each trial would pay for it.

## Limits

- The check finds faults that writers agree on. It does not say that a story is fun.
- DeepSeek V4.1 Flash planted the faults. It is not the judge, but it got definitions close to the judge's words. Planted faults are probably easier to find than natural ones (inferred).
- The second reader got the same definitions. So its agreement is not fully independent.
- The samples are small: 10 planted faults for each rule, and 1 to 9 flags for some cells.
- The human "runs" are passages in source order, not turns of one Game. The push rule saw no human runs from the other two works.
- Names and markup were removed from the human text. The judge may still know the source (guessed).
- The stored scores include the four Games used to write the rules. The test results do not.
- The judge sometimes returns no readable answer. A second run filled those cases.

## Sources of the human text

| Work | Source | Licence |
|---|---|---|
| Counterfeit Monkey, Emily Short | https://github.com/i7/counterfeit-monkey, commit `26d6784` | CC BY-SA 4.0 |
| The Intercept, inkle | https://github.com/inkle/the-intercept, commit `2a816b5` | MIT |
| The PK Girl | the local copy of the game | no open licence known. Its text stays in the evidence folder |

## Repeat

```bash
cd /workspace/chronicler-engine && python3 tmp/prose-check/score.py
```

It reads cached answers from `~/.local/share/chronicler-evidence/new-worlds/prose-check/`, so a repeat costs nothing. `tmp/prose-check/run_test.py` repeats the held-out test. It needs the two clones in `/tmp/research/`.
