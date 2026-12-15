# The Quantifier questions, measured on both case sets

Ticket 03 of the jev-quantifier map. The question: which Jev questions give the best Room and Characters answers, and does the answer hold when a threshold is fitted on one case set and scored on the other?

Labels: **known** is measured in this ticket's files or read at a source; **inferred** follows from known numbers; **guessed** is a supposition. The last section lists what I could not verify.

## Short answer

- **Known: Jev's movement is as right as today's Quantifier, not better.** On the clear cases of both sets pooled (96 cases, each set scored with the values fitted on the other), Jev with one Choice over the Rooms is right 91.0 %, Jev with one Noul per Room and a fitted rule 92.0 %, and today's shipped Quantifier (DeepSeek V4.1 Flash, reasoning low) 92.0 %. One case is 1.0 point of 96. [jev-quantifier.md](../../prompt-evals/assets/jev-quantifier.md) found Jev alone 12 points ahead of the Quantifier (90.2 against 78.5 % of the clear cases), but it compared with the preset before [prompt-evals ticket 15](../../prompt-evals/assets/quantifier-added-rooms.md). That rewrite lifted the Quantifier's off-map moves from 29 % (`issue73`) and 46.0 % (`second`) to 100 % on both (this ticket's `base` and `shipped` versions, 3 repeats).
- **Known: Jev's Characters are 6 to 8 points worse than today's Quantifier,** at 91–93 % against 99.0 % of the clear cases pooled. "Both right" is 84–85 % for Jev's best designs and 91.7 % for the shipped Quantifier.
- **Known: one Choice (R1) and one Noul per Room (R2) tie once R2 has a fitted rule, and R2 needs one.** R2 by plain argmax is 86.1 % pooled, because on `second` it is wrong on 31 % of the stay answers (24 of 78). R2 with a fitted stay margin gets 92.0 %, but the margin was fitted on 80 or 84 cases and moved from +0.15 to +0.20 between the two sets. R1 needs no fitted value.
- **Known: the question that names both sides (K2) did not help the Characters.** Pooled, K2 is 92.7 % and 91.3 % against K1's 93.4 % and 92.4 % with R1 and R2. The differences are under 1.2 points and are inside the repeat spread.
- **Known: speed and price are where Jev wins.** A Cycle is one Jev request of 0.24–0.25 s in the median (p90 0.29–0.38 s) at about $0.00009, against 3.6 s (p90 8.1 s) and $0.00024 for the Quantifier as shipped.
- **Recommendation (inferred): use R1 and K1 if Jev answers the Room, and do not give Jev the Characters.** R1 is the simplest design that ties the shipped Quantifier on movement. No tested question brings Jev's Characters within 6 points of the LLM's. How the work is shared is [ticket 05](../issues/05-decide-how-jev-and-an-llm-share-the-quantifier.md)'s decision.

## Method

**The cases.** `quantifier-issue73` (80 cases: 41 clear, 39 ambiguous) and `quantifier-jev-second` (84 cases: 55 clear, 29 ambiguous), both loaded through `scripts/eval/case_sets.py`, which refuses a set whose labels changed since they were frozen. Both sets use the Redmist Estate World and Julian as the Persona ([weaknesses of the second set](second-quantifier-case-set.md)). The clear cases by label: `issue73` 27 stay, 6 map-Room moves, 8 off-map; `second` 26 stay, 8 map-Room moves, 21 off-map.

**The scoring** is `scripts/eval/quantifier.py`, imported and not copied: the engine's name-key lookup (`room_of`, `name_key`; `offmap` is any destination that is not a Room), a label's `alt` counts as right on an ambiguous case, and an invalid answer is wrong. Movement and Characters are scored on every answer; the tables mean the 3 repeats and show the lowest and highest repeat in brackets where they differ.

**The baseline** is `data/prompt_presets/quantifier/default.json` as of this branch (sha256 starts `afe7090d`), run through `python scripts/eval/loop.py run` as a `shipped` version, DeepSeek V4.1 Flash on the Connection `opencode-go-deepseek-v4.1-flash`, `--reasoning-effort low`, `--repeats 3`, `--workers 4`. The loop always replays `base` (the stored older prompt) next to it, so each trial holds two versions; only `shipped` is the baseline.
- Known: I could have reused ticket 15's `rewrite1` on issue73. I checked: the version that `make_versions.py` builds from today's file is, as JSON, identical to ticket 15's `rewrite1`. I ran it again anyway, to get a time from this day. Ticket 15 read 95.1 % movement and 94.3 % both; this run 95.9 % and 95.9 %, inside the repeat spread of both (known). Ticket 15 also read c25 as the repeatable loss; here it is the one clear case the shipped Quantifier misses on `issue73`.
- Known: my scorer reproduces `loop.py score`'s own `results.md` for `shipped` and `base` on both sets, to the digit (for example `second`: 89.1 / 98.8 / 88.5).

**The Jev designs.** Four designs, each one request per Cycle that holds a Room question set and a Characters question set. The state is ticket 12's design C: the Rooms, the Characters, and the stored user message, unchanged. Model `jev-1.14` through OpenCode Go System One; every answer reported `jev-1.14`.

| Name | Question |
|---|---|
| **R1** | One Choice over the Rooms of the request plus `off_map`, and the place named in `<CurrentRoom>` as one more option when it is not a map Room (22 of the 84 `second` cases, 5 of the 80 `issue73` cases). Ticket 12's design C, word for word. No `stay` option: the current Room is the stay. |
| **R2** | One Noul per Room: "Where `<LatestMessage>` ends, the player is in the *Room name*." One for the `<CurrentRoom>` place when it is not a map Room, one for `off_map`. The probabilities are normalised by their sum. |
| **K1** | Today's question, ticket 12's: one Noul per Character, "Where `<LatestMessage>` ends, *X* is in the same room as the player." |
| **K2** | Names both sides, as the Persona control of jev.md did: "Where `<LatestMessage>` ends, *X* is in the same place as the Persona, Julian, rather than somewhere else or only mentioned." |

Each design was one request, so Room and Characters questions travelled together as a Cycle would send them, and the time of a Cycle is the time of one request.

**The rule and its fitted values.** R1 reads the Choice's own answer. R2 reads the normalised probabilities. I also applied one rule to both: the stay option wins when `p(stay) + m ≥ max(p(best other), s · p(off_map))` (`+fit` rows). Characters are named when their Noul is at or above `t`.
- `m` from −0.30 to +0.50 in steps of 0.05, `s` ∈ {0.5, 0.7, 1, 1.4, 2, 3}: maximise the movement answers right over every case of the fit set (clear exactly, ambiguous by any reading the label lists), all 3 repeats pooled; ties go to the least change from (0, 1).
- `t` from 0.05 to 0.95 in steps of 0.05: maximise the Characters answers right the same way; ties go to the middle tied value. Fitted per design, so the same K1 question has two thresholds in R1K1 and R2K1.
- "Fitted on A, reported on B" is the only cross-set number in the tables. In both directions.

**Jobs.** 2 sets × 4 designs × 3 repeats × all cases = 1968 requests, shuffled (seed 3003) through one pool of 6 workers, run after the DeepSeek baseline finished. The frozen job list and its hash are in the evidence folder; the runner rebuilds each prompt and refuses a job whose hash differs. A second run of 160 requests (40 cases, 1 repeat, 4 designs) went one at a time, for an idle time.

## Fitted values

| Design | Fitted on `issue73` | Fitted on `second` |
|---|---|---|
| R1 / K1 | `t` 0.30 · rule m +0.35, s 1.4 | `t` 0.35 (0.30 ties) · rule m +0.35, s 0.5 |
| R1 / K2 | `t` 0.30 · rule m +0.40, s 1.4 | `t` 0.30 · rule m 0.00, s 1.0 |
| R2 / K1 | `t` 0.35 · rule m +0.20, s 1.4 | `t` 0.30 · rule m +0.15, s 1.0 |
| R2 / K2 | `t` 0.30 · rule m +0.20, s 1.4 | `t` 0.35 · rule m +0.20, s 1.0 |

- Known: every Characters threshold is 0.30 or 0.35. Ticket 12's 0.3 carries over to the other set and to the K2 wording, within a few points (the clear-case Characters score is highest at 0.35 on both sets; see the recommendation).
- Known: the Room rule is not stable for R1. The one fitted on `second` (m +0.35, s 0.5) halves `off_map` and costs 33 points of off-map moves on `issue73` (100 → 66.7 %), for a stay gain of 11 points. R2's rule moves less: m +0.15 to +0.20, s 1.0 to 1.4.
- Inferred: s and m trade a stay for an off-map move on cases whose answer is a close call, and neither set has enough close calls to fit both.

## Results

Reported on one set with values fitted on the other. "Clear: movement" is the share of the clear cases whose movement is right; the next three columns split those cases by label. "Both" is movement and Characters both right on the same answer. The figure in brackets is the lowest and highest of the 3 repeats. "Cases that changed" is the share of cases whose reading (Room and Characters) differs between repeats. R1 choice and R2 argmax read no fitted Room value.

### `issue73` (41 clear: 27 stay, 6 map Room, 8 off-map), values fitted on `second`

| Design | Clear: movement | Stay | Map Room | Off-map | Characters | Both | Ambiguous: movement | Ambiguous: Characters | Cases that changed |
|---|---|---|---|---|---|---|---|---|---|
| **Shipped Quantifier** | **95.9** (95.1–97.6) | 95.1 (92.6–96.3) | 94.4 (83.3–100) | 100.0 | **99.2** (97.6–100) | **95.9** (95.1–97.6) | 98.3 | 97.4 | 16.2 % |
| R1 choice / K1 | 90.2 | 85.2 | 100.0 | 100.0 | 93.5 (92.7–95.1) | 85.4 | 94.9 | 87.2 | 8.8 % |
| R1 choice / K2 | 90.2 | 85.2 | 100.0 | 100.0 | 91.9 (90.2–92.7) | 82.1 (80.5–82.9) | 94.9 | 92.3 | 5.0 % |
| R1+fit / K1 (m +0.35, s 0.5) | 91.1 (90.2–92.7) | 96.3 | 100.0 | 66.7 (62.5–75.0) | 93.5 (92.7–95.1) | 84.6 (82.9–85.4) | 92.3 | 87.2 | 6.2 % |
| R2 argmax / K1 | 90.2 | 85.2 | 100.0 | 100.0 | 89.4 (87.8–90.2) | 79.7 (78.0–80.5) | 91.5 | 88.9 | 10.0 % |
| R2 argmax / K2 | 90.2 | 85.2 | 100.0 | 100.0 | 91.1 (90.2–92.7) | 81.3 (80.5–82.9) | 91.5 | 91.5 | 8.8 % |
| R2+fit / K1 (m +0.15, s 1.0) | 93.5 (92.7–95.1) | 90.1 (88.9–92.6) | 100.0 | 100.0 | 89.4 (87.8–90.2) | 82.9 (80.5–85.4) | 89.7 | 88.9 | 7.5 % |
| R2+fit / K2 (m +0.20, s 1.0) | 93.5 (92.7–95.1) | 93.8 (92.6–96.3) | 100.0 | 87.5 | 91.1 (90.2–92.7) | 84.6 (82.9–85.4) | 89.7 | 91.5 | 10.0 % |

### `second` (55 clear: 26 stay, 8 map Room, 21 off-map), values fitted on `issue73`

| Design | Clear: movement | Stay | Map Room | Off-map | Characters | Both | Ambiguous: movement | Ambiguous: Characters | Cases that changed |
|---|---|---|---|---|---|---|---|---|---|
| **Shipped Quantifier** | 89.1 (87.3–90.9) | 84.6 | 75.0 (62.5–87.5) | **100.0** | **98.8** (98.2–100) | 88.5 (85.5–90.9) | 90.8 | 93.1 | 9.5 % |
| R1 choice / K1 | 91.5 (90.9–92.7) | 92.3 | 79.2 (75.0–87.5) | 95.2 | 93.3 (92.7–94.5) | 84.8 (83.6–87.3) | 90.8 | 89.7 | 4.8 % |
| R1 choice / K2 | 92.7 | 92.3 | 87.5 | 95.2 | 93.3 (92.7–94.5) | 86.1 (85.5–87.3) | 93.1 | 88.5 | 4.8 % |
| R1+fit / K1 (m +0.35, s 1.4) | 91.5 (90.9–92.7) | 92.3 | 79.2 (75.0–87.5) | 95.2 | 93.3 (92.7–94.5) | 84.8 (83.6–87.3) | 89.7 | 89.7 | 4.8 % |
| R2 argmax / K1 | 83.0 (80.0–85.5) | 69.2 (65.4–73.1) | 87.5 | 98.4 (95.2–100) | 94.5 | 79.4 (76.4–81.8) | 93.1 | 86.2 | 8.3 % |
| R2 argmax / K2 | 83.0 (81.8–83.6) | 69.2 (65.4–73.1) | 87.5 | 98.4 (95.2–100) | 91.5 (90.9–92.7) | 75.2 (74.5–76.4) | 93.1 | 88.5 | 13.1 % |
| R2+fit / K1 (m +0.20, s 1.4) | 90.9 (89.1–92.7) | 84.6 (80.8–88.5) | 87.5 | 100.0 | 94.5 | 87.3 (85.5–89.1) | 89.7 | 86.2 | 6.0 % |
| R2+fit / K2 (m +0.20, s 1.4) | 91.5 (89.1–92.7) | 85.9 (80.8–88.5) | 87.5 | 100.0 | 91.5 (90.9–92.7) | 83.6 (81.8–85.5) | 88.5 | 88.5 | 10.7 % |

### Both sets pooled, each scored with the values fitted on the other (96 clear cases)

| Design | Clear: movement | Stay (53) | Map Room (14) | Off-map (29) | Characters | Both |
|---|---|---|---|---|---|---|
| Shipped Quantifier | 92.0 (90.6–92.7) | 89.9 | 83.3 (78.6–85.7) | **100.0** | **99.0** (97.9–100) | **91.7** (89.6–92.7) |
| R1 choice / K1 | 91.0 (90.6–91.7) | 88.7 | 88.1 (85.7–92.9) | 96.6 | 93.4 (92.7–94.8) | 85.1 (84.4–86.5) |
| R1 choice / K2 | 91.7 | 88.7 | 92.9 | 96.6 | 92.7 | 84.4 |
| R1+fit / K1 | 91.3 (90.6–91.7) | 94.3 | 88.1 (85.7–92.9) | 87.4 (86.2–89.7) | 93.4 (92.7–94.8) | 84.7 (83.3–86.5) |
| R2 argmax / K1 | 86.1 (84.4–87.5) | 77.4 (75.5–79.2) | 92.9 | 98.9 (96.6–100) | 92.4 (91.7–92.7) | 79.5 (78.1–80.2) |
| R2+fit / K1 | **92.0** (90.6–92.7) | 87.4 (84.9–88.7) | 92.9 | 100.0 | 92.4 (91.7–92.7) | 85.4 (84.4–86.5) |
| R2+fit / K2 | 92.4 (90.6–93.8) | 89.9 (86.8–92.5) | 92.9 | 96.6 | 91.3 (90.6–91.7) | 84.0 (82.3–85.4) |

The rows left out (R1+fit / K2, and the other fit directions of the same designs) are in `results-tables3.md` and `results-score3.txt` of the evidence folder.

### What the tables say

- **Known: on movement no design here beats the shipped Quantifier by more than the spread.** `issue73`: the shipped Quantifier is 4.8 to 5.7 points ahead of every Jev design except R2+fit (2.4 points). `second`: it is 1.8 to 3.6 points behind R1 and R2+fit (one clear case is 1.8 points; its repeat range 87.3–90.9 overlaps R2+fit's 89.1–92.7). The two sets disagree on the order, and I take "tie" as the reading.
- **Known: they fail on different cases.** On `issue73` the shipped Quantifier is wrong in 2 or 3 repeats on one clear case (c25); R1 is also wrong on c35, c64 and c80. All four are labelled stays. R1 answers `off_map` for c25, c35 and c64 in all 3 repeats, and a map Room (the dining room twice, the library once) for c80. The notes of c35 and c64 say a Character steps into the entrance hall or stops at the door. On `second` the shipped Quantifier misses c02, c08, c25, c54, c61, c65; R1 misses c02, c13, c54, c64, c65. Three misses are shared (c02, c54, c65). Jev does better where `<CurrentRoom>` is not a map Room: on the 16 clear `second` cases like that, R1 is 93.8 % and the shipped Quantifier 81.2 % (known; 3 repeats pooled). On the 3 such `issue73` cases it is 100 % and 88.9 %.
- **Known: off-map moves are the shipped Quantifier's strong side now, and Jev is almost there.** The shipped Quantifier is 100 % on all 29 off-map cases (3 repeats), R1 96.6 %, R2+fit 100 %. After ticket 15 the off-map case is not where Jev wins.
- **Known: Jev's Characters are the weak part.** On `second`, 11 of the 11 wrong K1/R1 answers name an extra Character, 3 of them also miss one (the two groups overlap); on `issue73`, 8 of 8 wrong answers miss a Character. The shipped Quantifier is wrong in 1 of 123 and 2 of 165 answers. Guessed: the LLM carries `PreviousCharactersPresent` over where the Narration is silent, and a Noul about the end of the message does not.
- **Known: K2 does not help.** Over the 4 pairs of Room design and fit direction in the tables above, K1 is ahead in two (by 1.6 and 3.0 points), equal in one, and K2 is ahead in one (by 1.7). Pooled, K1 leads by 0.7 and 1.1. The gain K2 shows on ambiguous Characters on `issue73` (87.2 → 92.3 on R1) does not appear on `second` (89.7 → 88.5). Mean Noul distance between K1 and K2 answers is 0.037, against 0.010 between two repeats of one question (known): K2 changes the probabilities and not the verdict.
- **Known: the Room questions in a request do not move the Characters answers.** The mean distance of a Character's Noul between R1K1 and R2K1 (same K1 question, a different Room question set) is 0.0097, and between two repeats of R1K1 it is 0.0100. R1's choice differs between K1 and K2 in 13 of 492 answers, and between two repeats of R1K1 in 8 of 164 cases. The Room and Characters questions can share one request.
- **Known: R1K1 on `issue73` at 0.3 reproduces ticket 12's design C** to a case: movement 90.2 (ticket 12: 90.2), Characters 91.9 (92.7), both 82.1 (82.9). The 0.8 point Characters difference is one answer.

## Repeat spread

- **Known: Jev's repeats are no less steady than the LLM's, and R1's are steadier.** The share of cases whose reading differs between 3 repeats is 4.8–8.8 % for R1, 6.0–13.1 % for R2, and 16.2 % (`issue73`) and 9.5 % (`second`) for the shipped Quantifier. Jev's Choice itself changes in 8 of 164 cases between two repeats (4.9 %), close to the 3.8 % of [jev.md](../../prompt-evals/assets/jev.md).
- Known: the clear-movement range over 3 repeats is 0 to 5.5 points for the Jev designs (R1 at most 1.8; R2 argmax on `second` 80.0–85.5) and 2.5 and 3.6 for the shipped Quantifier.

## Time per Cycle

One Cycle is one Jev request, so "all calls of the design" is one call.

| Design | 6 workers: median | p90 | One at a time: median | p90 | Cost per Cycle |
|---|---|---|---|---|---|
| R1 / K1 | 0.25 s | 0.34 s | 0.25 s | 0.34 s | $0.000089 |
| R1 / K2 | 0.25 s | 0.37 s | 0.25 s | 0.38 s | $0.000091 |
| R2 / K1 | 0.25 s | 0.33 s | 0.25 s | 0.33 s | $0.000091 |
| R2 / K2 | 0.25 s | 0.36 s | 0.24 s | 0.29 s | $0.000093 |
| Shipped Quantifier (4 workers) | 3.62 s | 8.12 s | not measured | | $0.000241 |

- Known: of Jev's 1968 requests at 6 workers, 101 took more than 1 s, and the slowest ten took 10.1 to 36.0 s. In the one-at-a-time run (160 requests) the slowest request took 2.3 s. The client retries on 429 and 5xx without logging it, so I do not know whether those 101 were retries; I did not see an error (0 errors, 0 gave up).
- Known: the shipped Quantifier by set: `issue73` 3.18 s median, 6.82 s p90, slowest 24 s; `second` 4.19 s, 9.12 s, slowest 70.7 s. Guessed: the reasoning tokens (median 136 and 126 per answer) are part of why it is slow.
- Known: R2 asks about 17 Noul questions in place of 6 and R1's one Choice. That changed neither the time nor the price per Cycle to the second digit of the table.
- Guessed: the shipped cost is as `loop.py` measures it, and repeats of one case may hit the provider's prompt cache. Jev's System One answers report no cached tokens (`cache_read` is 0 in all 1968 answers, of 4.26 million input tokens). Inferred: in play the shipped Quantifier costs more than $0.00024.

## Spend

| What | Calls | `list_cost` |
|---|---|---|
| Baseline, `shipped` (both sets, 3 repeats) | 492 | $0.1184 |
| Baseline, `base` (the stored older prompt, run by `loop.py` next to it) | 492 | $0.1284 |
| Jev main run | 1968 | $0.1789 |
| Jev one-at-a-time run | 160 | $0.0148 |
| Two smoke runs of the Jev scripts, in no table | 372 | $0.0345 |
| **Total** | 3484 | **$0.4750** (cap $1.00; two earlier smoke runs counted) |

All from `usage.opencode.list_cost`, never `usage.cost`.

## Recommendation (inferred)

1. **Room: R1, no fitted value.** It ties the shipped Quantifier pooled (91.0 against 92.0, 1 case), it is right on stale `<CurrentRoom>` cases where the LLM is not (93.8 against 81.2 %), and it is right on 96.6 % of off-map moves. R2 with a fitted rule matches it pooled (92.0) and costs 17 questions and two fitted values that moved between sets, so I would not pay for it. R2 without the rule loses 31 % of the `second` stays. The case against R1: it loses 4 stays on `issue73` (c25, c35, c64, c80) in all 3 repeats, and the clear map-Room moves of `second` run at 79–88 %.
2. **Characters: K1, and do not give them to Jev.** K2 buys nothing. Jev's Characters are 93 % against 99 %. If the Quantifier uses Jev for the Room, the LLM call (or the engine's carry-over of `PreviousCharactersPresent`) should still make the Characters call. That is ticket 05's decision and I measured no mixture here.
3. **Threshold: 0.35 for K1.** The fits chose 0.30 on `issue73` and 0.35 on `second` (they count the ambiguous cases too), and the clear-case Characters score is highest at 0.35 on both sets (R1 K1: 93.5 and 94.5 %; R2 K1 the same) and 0.40 is within 0.8 points of it for R1 K1. For R1 K1 the score falls 3.6 to 11.4 points at 0.20 and 5.7 to 6.6 at 0.50. Ticket 12's 0.3 is 1.2 to 1.6 points below it for R1 K1 and 4.1 for R2 K1 on `issue73`.
4. **What this does not show.** Ticket 12's design D (Jev first, then one LLM call after `off_map`) was not re-measured. Its second call, which repaired Jev's false moves, was measured against the old prompt.

## Limits

- Both sets are one World and one Persona. "Fitted on one set, scored on the other" tests the stories, not the map or the Characters. The jev-second set was selected while seeing the engine's stored answers, so the shipped Quantifier's `second` score may be a lower bound (inferred); its labels have one author and a blind second reading of 20 cases.
- 41 and 55 clear cases: a case is 2.4 and 1.8 points. A gap under about 5 points between two designs is not established.
- The map-Room moves are 6 and 8 clear cases, so those columns are 2 or 3 cases.
- The fits use all the cases of the fit set, clear and ambiguous together, so they depend on the ambiguous labels' `alt` readings.
- The K2 wording and the Persona name `Julian` are written into the question; a World with another Persona needs the name from the engine's Persona (not tested).
- The tables show one wording of R2 and one of K2. Another wording may differ.

## What I could not verify

- Why 101 Jev requests took over 1 s (retries, the provider, or this machine). The client does not log retries.
- That the shipped Quantifier's time is the same when run alone. The baseline ran at 4 workers; I did not measure it one at a time.
- Whether System One caches the prompt (`cache_read` is 0 in all 1968 answers, but a repeated state may simply not hit a cache; the docs read in ticket 01 do not say).
- Whether Jev's answers change when the model version changes. Every answer here came from `jev-1.14` on one day.
- That K2's equality with K1 holds on other wordings, or on a World with more Characters.
- The labels. I did not read any Narration or relabel a case; I read the note of each case I name above.
- That the selection of `second` is the reason for the shipped Quantifier's lower score there.

## What I checked by hand

- The scorer reproduces `loop.py`'s `results.md` for `shipped` and `base` on both sets.
- The `shipped` version that `make_versions.py` builds is, as JSON, identical to ticket 15's `rewrite1`.
- The R1K1 numbers on `issue73` reproduce ticket 12's.
- The failing cases and their label notes listed above, read from `labels.jsonl` notes only.

## Data

Evidence, scripts and every raw request and answer: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-03/` (`README.md` lists the run order). `out-main.jsonl` holds the 1968 Jev answers, `baseline-73/` and `baseline-second/` hold `loop.py`'s trials, `results-*.txt` and `results-tables3.md` hold the tables as printed. The Jev questions are `questions3.py`; the scoring is `score3.py` and `analysis3.py`. The key is read by `jev.py` from the pi auth file and is never printed or written.
