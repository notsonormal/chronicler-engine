# The Quantifier questions, measured on both case sets

Ticket 03 of the jev-quantifier map. The question: which Jev questions give the best Room and Characters answers, and does the answer hold when a threshold is fitted on one case set and scored on the other?

**Corrected 2026-12-15.** The first version of this report compared Jev with a "shipped" Quantifier whose prompt was built wrongly: it held the new preset followed by a stale copy of the old rules (a defect in `make_versions.py`, found by a spec review; it also affected prompt-evals ticket 15's first measurement, now [corrected there](../../../_closed/prompt-evals/assets/quantifier-added-rooms.md#correction-2026-12-15)). The shipped preset file and the engine were never affected. Every number below that involves the shipped Quantifier comes from a re-run with a fixed builder that is checked on every case (`~/.local/share/chronicler-evidence/prompt-evals/ticket-15/remeasure/check-output.txt`). The Jev numbers did not change; they never used that builder.

**Words.** *Jev* is TypeSafe's decision model (`jev-1.14`): one request holds a state and typed questions, and it answers them in a fraction of a second. A *Choice* is one question with several options; Jev gives a probability to each. A *Noul* is a yes-or-no statement; Jev gives the probability that it is true. *shipped* is the Quantifier preset in `data/prompt_presets/quantifier/default.json` (ticket 15's rewrite), sent to DeepSeek V4.1 Flash at reasoning "low"; *base* is the older preset text stored in the case sets, replayed beside it. `issue73` and `second` are the two case sets (`quantifier-issue73`, `quantifier-jev-second`). A *clear* case has one right answer; an *ambiguous* case lists more than one reading. *Stay* is a case where the Persona does not move; *map Room* a move to a Room of the map; *off-map* a move to a place that is not on the map. *argmax* takes the option with the highest probability. *p90* is the time that 90 % of the calls are faster than. *list_cost* is the provider's price per call in `usage.opencode.list_cost`. **R1** is one Choice over the Rooms; **R2** is one Noul per Room; **K1** is today's Characters question, one Noul per Character; **K2** is a Characters question that names both sides. R1, R2, K1 and K2 are defined in full under Method. A *call* here is one Quantifier call, one Jev request or one DeepSeek request. (CONTEXT.md keeps "Cycle" for an Input and its Narration, so this report does not use it for a call.)

Labels: **known** is measured in this ticket's files or read at a source; **inferred** follows from known numbers; **guessed** is a supposition. The last section lists what I could not verify. Parts that go beyond the ticket's question (the stay-margin rule, the extra analyses, the recommendations) are marked "beyond the ticket" in one line each.

## Short answer

- **Known: pooled over both sets, Jev's movement ties the shipped Quantifier.** On the 96 clear cases of both sets (each set scored with the values fitted on the other), Jev with one Choice over the Rooms (R1) is right 91.0 %, Jev with one Noul per Room and a fitted rule (R2+fit) 92.0 %, and the shipped Quantifier 91.7 % (90.6–92.7). One case is 1.0 point of 96. Per set the order flips: on `issue73` the shipped Quantifier is ahead (96.7 % against R1's 90.2 %, 6.5 points = 2.7 cases; one case is 2.4 points and the shipped repeat spread 2.5); on `second` Jev is ahead (R1 91.5 % against 87.9 %, 3.6 points = 2 cases; one case is 1.8 points and the shipped repeat spread 1.8). I read only "ties pooled".
- **Known: Jev's Characters are 5.9 to 8.0 points worse than the shipped Quantifier's.** Pooled clear cases: Jev 91.3–93.4 % against 99.3 %. The best Jev design (R1/K1) is 93.4 %, a gap of 5.9 points. "Both right" is 84–85 % for Jev's best designs and 91.0 % for the shipped Quantifier.
- **Known: R1 and R2 tie once R2 has a fitted rule, and R2 needs one.** R2 by plain argmax is 86.1 % pooled, because on `second` it is wrong on 31 % of the stay answers (24 of 78). R2 with a fitted stay margin gets 92.0 %, but the margin was fitted on 80 or 84 cases and moved from +0.15 to +0.20 between the two sets. R1 needs no fitted Room value (R1/K1 still uses a Characters threshold).
- **Known: the question that names both sides (K2) did not help the Characters.** Pooled, K2 is 92.7 % and 91.3 % against K1's 93.4 % and 92.4 % with R1 and R2. K2 does change which Characters are named more than a repeat does (25 of 492 answers against 4 of 164 between two repeats, at t = 0.30), but the changed answers are not more right.
- **Known: speed and price are where Jev wins.** One at a time, a Jev request takes 0.24–0.25 s in the median (p90 0.27–0.38 s) at about $0.00009 a call. The shipped Quantifier, one call at a time on 40 cases, takes 3.28 s in the median (p90 5.49 s) at $0.00029 a call (over all 492 calls at 4 workers: 2.93 s, p90 5.33 s, $0.00022).
- **Recommendation (beyond the ticket; inferred): if Jev answers the Room, use R1 and K1; do not give Jev the Characters.** R1 is the simplest design that ties the shipped Quantifier on movement pooled. No tested question brings Jev's Characters closer than 5.9 points to the LLM's. How the work is shared is [ticket 05](../issues/05-decide-how-jev-and-an-llm-share-the-quantifier.md)'s decision.

## This report contradicts earlier reports

- **Ticket 12 said Jev was 12 points ahead of the Quantifier on movement. Here, against today's shipped Quantifier, it is not.** Inferred: ticket 12's lead came from comparing Jev (90.2 %) with the Quantifier as it was before ticket 15 and at reasoning "none" (78.5 %, [jev-quantifier.md](../../../_closed/prompt-evals/assets/jev-quantifier.md)). Two causes differ between that comparison and this one, and nothing here isolates which counts for how much: the preset (ticket 12 ran the G2+G3 prompt with the old reading rule, which had no name key; ticket 15 rewrote the preset since) and the reasoning effort (none against low). The like-for-like comparison, on one set (`issue73`), one scorer and one effort (low): the old preset (`base`) reads **82.9 %** of the clear cases (80.5–87.8; the same text read 84.6 % and 85.4 % in two other runs of 3 repeats), Jev R1 reads 90.2 %, and the shipped preset reads **96.7 %**. So Jev is 5 to 7 points ahead of the old preset and 6.5 points behind the shipped one. On `second` the old preset reads 75.8 % (72.7–80.0), R1 91.5 %, the shipped preset 87.9 %.
- **Ticket 12 said Jev's Characters were the best (92.7 % against the Quantifier's 90.2 %).** That 90.2 % was at reasoning "none". At reasoning "low" the Quantifier reads 99.2 % and 99.4 % on the two sets, and Jev's Characters here are 91.3–93.4 %. Jev's Characters are the worse ones.
- **Ticket 12 gave the shipped Quantifier 1.14 s per call (at reasoning none).** At reasoning low it takes 2.6 s (`issue73`) to 3.2 s (`second`) in the median at 4 workers, and 3.28 s one call at a time.
- **Ticket 12's design D (Jev first, then one DeepSeek call after `off_map`) read 96.7 % on movement.** That was measured against the preset before ticket 15, and its second call used its own short DeepSeek prompt, not the shipped preset. The shipped Quantifier alone now reads 96.7 % on the same `issue73` clear cases. D has not been re-measured.
- **Ticket 15's first measurement** (95.1 % stays, 91.7 % off-map) has the same builder defect as this report's first version; see its correction.

## Method

**The cases.** `quantifier-issue73` (80 cases: 41 clear, 39 ambiguous) and `quantifier-jev-second` (84 cases: 55 clear, 29 ambiguous), both loaded through `scripts/eval/case_sets.py`, which refuses a set whose labels changed since they were frozen. Both sets use the Redmist Estate World and Julian as the Persona ([weaknesses of the second set](second-quantifier-case-set.md)). The clear cases by label: `issue73` 27 stay, 6 map-Room moves, 8 off-map; `second` 26 stay, 8 map-Room moves, 21 off-map.

**The scoring** is `scripts/eval/quantifier.py`, imported and not copied: the engine's name-key lookup (`room_of`, `name_key`; off-map is any destination that is not a Room), a label's `alt` counts as right on an ambiguous case, and an invalid answer is wrong. Movement and Characters are scored on every answer; the tables mean the 3 repeats and show the lowest and highest repeat in brackets where they differ.

**The baseline** is `data/prompt_presets/quantifier/default.json` as of this branch (sha256 starts `afe7090d`), version `rewrite1` of the corrected run, DeepSeek V4.1 Flash on the Connection `opencode-go-deepseek-v4.1-flash`, `--reasoning-effort low`, `--repeats 3`, `--workers 4`, through `python scripts/eval/loop.py run`. The loop always replays `base` next to it; each trial also held `today` (the preset before ticket 15), which this report does not use.
- Known: the `issue73` run is ticket 15's corrected re-run (`remeasure/issue73-fixed/`), the same text and the same builder; I ran `quantifier-jev-second` (`remeasure/second-fixed/`) beside it. Both ran after the builder passed its check on all 160 + 168 + 24 (version, case) prompts: the text up to the Rooms and Characters data block equals the rendered preset exactly, the data block is unchanged, and `<output_format>` and `</instructions>` each appear once. The old builder fails the same check (2 and 2).
- Known: my scorer reproduces `loop.py score`'s own `results.md` for `rewrite1` and `base` on both sets to the digit (for example `second`: 87.9 / 99.4 / 87.3 for `rewrite1`).

**The Jev designs.** Four designs, each one request per call that holds a Room question set and a Characters question set. The state is ticket 12's design C: the Rooms, the Characters, and the stored user message, unchanged. Model `jev-1.14` through OpenCode Go System One; every answer reported `jev-1.14`.

| Name | Question |
|---|---|
| **R1** | One Choice over the Rooms of the request plus `off_map`, and the place named in `<CurrentRoom>` as one more option when it is not a map Room (22 of the 84 `second` cases, 5 of the 80 `issue73` cases). Ticket 12's design C, word for word. No `stay` option: the current Room is the stay. 6 questions in all: 1 Choice and 5 Character Nouls. |
| **R2** | One Noul per Room: "Where `<LatestMessage>` ends, the player is in the *Room name*." One for the `<CurrentRoom>` place when it is not a map Room, one for `off_map`. The probabilities are normalised by their sum. 17 questions in all: 12 Room Nouls (11 Rooms and `off_map`) and 5 Character Nouls; 18 when `<CurrentRoom>` is not a map Room. |
| **K1** | Today's question, ticket 12's: one Noul per Character, "Where `<LatestMessage>` ends, *X* is in the same room as the player." |
| **K2** | Names both sides, as the Persona control of jev.md did: "Where `<LatestMessage>` ends, *X* is in the same place as the Persona, Julian, rather than somewhere else or only mentioned." |

The questions say "the player" because the shipped prompt does; this report means the Persona. Each design was one request, so the Room and Characters questions travelled together as one Quantifier call would send them, and the time of a call is the time of one request.

**The rule and its fitted values.** R1 reads the Choice's own answer. R2 reads the normalised probabilities. *Beyond the ticket:* I also applied one stay-margin rule to both: the stay option wins when `p(stay) + m ≥ max(p(best other), s · p(off_map))` (the `+fit` rows). Characters are named when their Noul is at or above `t`.
- `m` from −0.30 to +0.50 in steps of 0.05, `s` ∈ {0.5, 0.7, 1, 1.4, 2, 3}: maximise the movement answers right over every case of the fit set (clear exactly, ambiguous by any reading the label lists), all 3 repeats pooled; ties go to the least change from (0, 1).
- `t` from 0.05 to 0.95 in steps of 0.05: maximise the Characters answers right the same way; ties go to the middle tied value. Fitted per design, so the same K1 question has two thresholds in R1K1 and R2K1.
- Every Jev row in the tables is fitted on one set and scored on the other, in both directions. The shipped Quantifier has no fitted value.

**Jobs.** 2 sets × 4 designs × 3 repeats × all cases = 1968 requests, shuffled (seed 3003) through one pool of 6 workers, run after the DeepSeek baseline finished. The frozen job list and its hash are in the evidence folder; the runner rebuilds each prompt and refuses a job whose hash differs. A second run of 160 requests (40 cases, 1 repeat, 4 designs) went one at a time, for an idle time. The shipped Quantifier was also timed one call at a time: the first 20 cases of each set, 1 repeat, `rewrite1` and `base` in turn, 80 calls (a different sample of cases from the 40 of Jev's one-at-a-time run).

## Fitted values

| Design | Fitted on `issue73` | Fitted on `second` |
|---|---|---|
| R1 / K1 | `t` 0.30 · rule m +0.35, s 1.4 | `t` 0.35 (0.30 ties) · rule m +0.35, s 0.5 |
| R1 / K2 | `t` 0.30 · rule m +0.40, s 1.4 | `t` 0.30 · rule m 0.00, s 1.0 |
| R2 / K1 | `t` 0.35 · rule m +0.20, s 1.4 | `t` 0.30 · rule m +0.15, s 1.0 |
| R2 / K2 | `t` 0.30 · rule m +0.20, s 1.4 | `t` 0.35 · rule m +0.20, s 1.0 |

- Known: the thresholds agree. Every Characters threshold fitted on either set is 0.30 or 0.35, and for R1/K1 the cross-fitted value scored 0 and 1.2 points below the best value on the set it was reported on (91.9 % at 0.30 and 93.5 % at 0.35 on `issue73`, 93.3 % and 94.5 % on `second`; see the recommendation). For R2/K1 on `issue73` it was 4.1 points below (0.30 against 0.35). The cross-fitted values are the result: reported on `issue73` with the value fitted on `second`, R1/K1 uses 0.35; reported on `second` with the value fitted on `issue73`, 0.30.
- Known, in-sample: 0.35 is also the best value read directly on both sets (clear-case Characters score, R1/K1: 93.5 % on `issue73`, 94.5 % on `second`). That reading is in-sample, because the same cases pick and score it.
- Known (beyond the ticket): the Room rule is not stable for R1. The one fitted on `second` (m +0.35, s 0.5) halves `off_map` and costs 33 points of off-map moves on `issue73` (100 → 66.7 %), for a stay gain of 11 points. R2's rule moves less: m +0.15 to +0.20, s 1.0 to 1.4.
- Inferred: s and m trade a stay for an off-map move on cases whose answer is a close call, and neither set has enough close calls to fit both.

## Results

Reported on one set with values fitted on the other. "Clear: movement" is the share of the clear cases whose movement is right; the next three columns split those cases by label. "Both" is movement and Characters both right on the same answer. The figure in brackets is the lowest and highest of the 3 repeats. "Cases that changed" is the share of cases whose reading (Room and Characters) differs between repeats. R1 choice and R2 argmax read no fitted Room value; `t` is the Characters threshold fitted on the other set.

### `issue73` (41 clear: 27 stay, 6 map Room, 8 off-map), values fitted on `second`

| Design | Clear: movement | Stay | Map Room | Off-map | Characters | Both | Ambiguous: movement | Ambiguous: Characters | Cases that changed | `t` |
|---|---|---|---|---|---|---|---|---|---|---|
| **Shipped Quantifier** | 96.7 (95.1–97.6) | 96.3 | 100.0 | 95.8 (87.5–100.0) | 99.2 (97.6–100.0) | 95.9 (95.1–97.6) | 97.4 | 98.3 | 13.8 % | none |
| R1 choice / K1 | 90.2 | 85.2 | 100.0 | 100.0 | 93.5 (92.7–95.1) | 85.4 | 94.9 | 87.2 | 8.8 % | 0.35 |
| R1 choice / K2 | 90.2 | 85.2 | 100.0 | 100.0 | 91.9 (90.2–92.7) | 82.1 (80.5–82.9) | 94.9 | 92.3 | 5.0 % | 0.30 |
| R1+fit / K1 (m +0.35, s 0.5) | 91.1 (90.2–92.7) | 96.3 | 100.0 | 66.7 (62.5–75.0) | 93.5 (92.7–95.1) | 84.6 (82.9–85.4) | 92.3 | 87.2 | 6.2 % | 0.35 |
| R1+fit / K2 (m +0.00, s 1.0) | 90.2 | 85.2 | 100.0 | 100.0 | 91.9 (90.2–92.7) | 82.1 (80.5–82.9) | 94.9 | 92.3 | 5.0 % | 0.30 |
| R2 argmax / K1 | 90.2 | 85.2 | 100.0 | 100.0 | 89.4 (87.8–90.2) | 79.7 (78.0–80.5) | 91.5 | 88.9 | 10.0 % | 0.30 |
| R2 argmax / K2 | 90.2 | 85.2 | 100.0 | 100.0 | 91.1 (90.2–92.7) | 81.3 (80.5–82.9) | 91.5 | 91.5 | 8.8 % | 0.35 |
| R2+fit / K1 (m +0.15, s 1.0) | 93.5 (92.7–95.1) | 90.1 (88.9–92.6) | 100.0 | 100.0 | 89.4 (87.8–90.2) | 82.9 (80.5–85.4) | 89.7 | 88.9 | 7.5 % | 0.30 |
| R2+fit / K2 (m +0.20, s 1.0) | 93.5 (92.7–95.1) | 93.8 (92.6–96.3) | 100.0 | 87.5 | 91.1 (90.2–92.7) | 84.6 (82.9–85.4) | 89.7 | 91.5 | 10.0 % | 0.35 |

### `second` (55 clear: 26 stay, 8 map Room, 21 off-map), values fitted on `issue73`

| Design | Clear: movement | Stay | Map Room | Off-map | Characters | Both | Ambiguous: movement | Ambiguous: Characters | Cases that changed | `t` |
|---|---|---|---|---|---|---|---|---|---|---|
| **Shipped Quantifier** | 87.9 (87.3–89.1) | 84.6 | 66.7 (62.5–75.0) | 100.0 | 99.4 (98.2–100.0) | 87.3 (85.5–89.1) | 89.7 | 94.3 | 15.5 % | none |
| R1 choice / K1 | 91.5 (90.9–92.7) | 92.3 | 79.2 (75.0–87.5) | 95.2 | 93.3 (92.7–94.5) | 84.8 (83.6–87.3) | 90.8 | 89.7 | 4.8 % | 0.30 |
| R1 choice / K2 | 92.7 | 92.3 | 87.5 | 95.2 | 93.3 (92.7–94.5) | 86.1 (85.5–87.3) | 93.1 | 88.5 | 4.8 % | 0.30 |
| R1+fit / K1 (m +0.35, s 1.4) | 91.5 (90.9–92.7) | 92.3 | 79.2 (75.0–87.5) | 95.2 | 93.3 (92.7–94.5) | 84.8 (83.6–87.3) | 89.7 | 89.7 | 4.8 % | 0.30 |
| R1+fit / K2 (m +0.40, s 1.4) | 91.5 (90.9–92.7) | 92.3 | 79.2 (75.0–87.5) | 95.2 | 93.3 (92.7–94.5) | 84.8 (83.6–85.5) | 89.7 | 88.5 | 4.8 % | 0.30 |
| R2 argmax / K1 | 83.0 (80.0–85.5) | 69.2 (65.4–73.1) | 87.5 | 98.4 (95.2–100.0) | 94.5 | 79.4 (76.4–81.8) | 93.1 | 86.2 | 8.3 % | 0.35 |
| R2 argmax / K2 | 83.0 (81.8–83.6) | 69.2 (65.4–73.1) | 87.5 | 98.4 (95.2–100.0) | 91.5 (90.9–92.7) | 75.2 (74.5–76.4) | 93.1 | 88.5 | 13.1 % | 0.30 |
| R2+fit / K1 (m +0.20, s 1.4) | 90.9 (89.1–92.7) | 84.6 (80.8–88.5) | 87.5 | 100.0 | 94.5 | 87.3 (85.5–89.1) | 89.7 | 86.2 | 6.0 % | 0.35 |
| R2+fit / K2 (m +0.20, s 1.4) | 91.5 (89.1–92.7) | 85.9 (80.8–88.5) | 87.5 | 100.0 | 91.5 (90.9–92.7) | 83.6 (81.8–85.5) | 88.5 | 88.5 | 10.7 % | 0.30 |

### Both sets pooled, each scored with the values fitted on the other (96 clear cases)

| Design | Clear: movement | Stay (53) | Map Room (14) | Off-map (29) | Characters | Both |
|---|---|---|---|---|---|---|
| Shipped Quantifier | 91.7 (90.6–92.7) | 90.6 | 81.0 (78.6–85.7) | 98.9 (96.6–100.0) | 99.3 (99.0–100.0) | 91.0 (90.6–91.7) |
| R1 choice / K1 | 91.0 (90.6–91.7) | 88.7 | 88.1 (85.7–92.9) | 96.6 | 93.4 (92.7–94.8) | 85.1 (84.4–86.5) |
| R1 choice / K2 | 91.7 | 88.7 | 92.9 | 96.6 | 92.7 | 84.4 |
| R1+fit / K1 | 91.3 (90.6–91.7) | 94.3 | 88.1 (85.7–92.9) | 87.4 (86.2–89.7) | 93.4 (92.7–94.8) | 84.7 (83.3–86.5) |
| R1+fit / K2 | 91.0 (90.6–91.7) | 88.7 | 88.1 (85.7–92.9) | 96.6 | 92.7 | 83.7 (83.3–84.4) |
| R2 argmax / K1 | 86.1 (84.4–87.5) | 77.4 (75.5–79.2) | 92.9 | 98.9 (96.6–100.0) | 92.4 (91.7–92.7) | 79.5 (78.1–80.2) |
| R2 argmax / K2 | 86.1 (85.4–86.5) | 77.4 (75.5–79.2) | 92.9 | 98.9 (96.6–100.0) | 91.3 (90.6–91.7) | 77.8 (77.1–78.1) |
| R2+fit / K1 | 92.0 (90.6–92.7) | 87.4 (84.9–88.7) | 92.9 | 100.0 | 92.4 (91.7–92.7) | 85.4 (84.4–86.5) |
| R2+fit / K2 | 92.4 (90.6–93.8) | 89.9 (86.8–92.5) | 92.9 | 96.6 | 91.3 (90.6–91.7) | 84.0 (82.3–85.4) |

The pooled thresholds and rules are the cross-fitted ones of the two per-set tables. The per-set rows and the pooled rows come from `results-report-tables.md` and `results-analysis3-fixed.txt` of the evidence folder.

### What the tables say

- **Known: pooled, no design beats the shipped Quantifier's movement by more than the spread; per set the order flips.** `issue73`: the shipped Quantifier is ahead of every Jev design (3.2 points ahead of the best, R2+fit; 6.5 of R1); its range 95.1–97.6 touches R2+fit's 92.7–95.1 at 95.1 and does not reach R1's 90.2. `second`: R1 and R2+fit are 3.0 to 3.6 points ahead of the shipped Quantifier (87.3–89.1 against R1's 90.9–92.7; one case is 1.8 points, so 2 cases). The two sets disagree on the order, and the pooled tie is the reading I hold.
- **Known: they fail on different cases.** On `issue73` the shipped Quantifier is wrong in 2 or 3 repeats on one clear case (c25); R1 is also wrong on c35, c64 and c80. All four are labelled stays. R1 answers `off_map` for c25, c35 and c64 in all 3 repeats, and a map Room (the dining room twice, the library once) for c80. The notes of c35 and c64 say a Character steps into the entrance hall or stops at the door. On `second` the shipped Quantifier misses c01, c02, c08, c25, c61 and c65; R1 misses c02, c13, c54, c64 and c65. Two misses are shared (c02, c65).
- **Lead, not a result (beyond the ticket): Jev does better where `<CurrentRoom>` is not a map Room.** On the 16 clear `second` cases like that, R1 is 93.8 % and the shipped Quantifier 81.2 %: 2 cases of 16, in a subgroup I chose after seeing the failures. On the 3 such `issue73` cases both are 100 %. It would need a case set built for it.
- **Known: off-map moves are close to 100 % for both.** The shipped Quantifier is 98.9 % on all 29 off-map cases pooled (3 repeats; 95.8 % on `issue73`, 100 % on `second`), R1 96.6 %, R2+fit 100 %. After ticket 15 the off-map case is not where Jev wins.
- **Known: the shipped Quantifier keeps its stays on `issue73` and loses them on `second`.** Its clear stays are 96.3 % on `issue73` and 84.6 % on `second` (4 stay cases wrong in all 3 repeats: c02, c08, c25, c61), against 96.2 % for `base` on `second`. R1's stays are 85.2 % and 92.3 %.
- **Known: Jev's Characters are the weak part.** On `second`, 11 of the 11 wrong K1/R1 answers name an extra Character, 3 of them also miss one (the two groups overlap); on `issue73`, 8 of 8 wrong answers miss a Character. The shipped Quantifier is wrong in 1 of 123 and 1 of 165 answers. Guessed: the LLM carries `PreviousCharactersPresent` over where the Narration is silent, and a Noul about the end of the message does not.
- **Known: K2 does not help, though it changes the answers.** Over the 4 pairs of Room design and fit direction in the tables above, K1 is ahead in two (by 1.6 and 3.0 points), equal in one, and K2 is ahead in one (by 1.7). Pooled, K1 leads by 0.7 and 1.1. A recount at t = 0.30 (`recount_k2.py`, R1): K1 and K2 name a different Characters list in 25 of 492 answers; the same K1 question asked twice names a different list in 4 of 164 cases between repeat 1 and 2, and in 12 of 492 over all three repeat pairs. So K2 changes the lists more than a repeat does. It does not make them more right: the clear-case answers with a wrong list are 10 for K1 and 10 for K2 of 123 on `issue73`, and 11 and 11 of 165 on `second` (R2: 13 and 9, 11 and 14).
- **Known (beyond the ticket): the Room questions in a request do not move the Characters answers.** The mean distance of a Character's Noul between R1K1 and R2K1 (same K1 question, a different Room question set) is 0.0097, and between two repeats of R1K1 it is 0.0100. R1's choice differs between K1 and K2 in 13 of 492 answers, and between two repeats of R1K1 in 8 of 164 cases. The Room and Characters questions can share one request.
- **Known: R1K1 on `issue73` at 0.3 reproduces ticket 12's design C** to a case: movement 90.2 (ticket 12: 90.2), Characters 91.9 (92.7), both 82.1 (82.9). The 0.8 point Characters difference is one answer.

## Repeat spread

- **Known (beyond the ticket): R1 is steadier than the shipped Quantifier on both sets. R2 is also steadier on both against the corrected shipped run, by less in places (against the first, defective run it looked mixed).** The share of cases whose reading differs between 3 repeats: shipped 13.8 % (`issue73`) and 15.5 % (`second`); R1 4.8–8.8 % (`issue73` 5.0–8.8, `second` 4.8); R2 7.5–10.0 % (`issue73`) and 6.0–13.1 % (`second`). R2 argmax/K2 on `second` (13.1 %) is the nearest to the shipped figure. Jev's Choice itself changes in 8 of 164 cases between two repeats (4.9 %), close to the 3.8 % of [jev.md](../../../_closed/prompt-evals/assets/jev.md).
- Known: the clear-movement range over 3 repeats is 0 to 2.5 points for R1 (R1+fit/K1 on `issue73`, 90.2–92.7, is the widest), up to 5.5 points for R2 argmax on `second` (80.0–85.5), and 2.5 and 1.8 points for the shipped Quantifier on `issue73` and `second`.

## Time per call

One Jev request is one Quantifier call, so "all calls of the design" is one call.

| Design | 6 workers: median | p90 | One at a time: median | p90 | Cost per call |
|---|---|---|---|---|---|
| R1 / K1 | 0.25 s | 0.34 s | 0.25 s | 0.33 s | $0.000089 |
| R1 / K2 | 0.25 s | 0.36 s | 0.25 s | 0.38 s | $0.000091 |
| R2 / K1 | 0.25 s | 0.32 s | 0.25 s | 0.31 s | $0.000091 |
| R2 / K2 | 0.25 s | 0.36 s | 0.24 s | 0.27 s | $0.000093 |
| Shipped Quantifier | 2.93 s (4 workers) | 5.33 s | 3.28 s | 5.49 s | $0.000217 (4 workers); $0.000287 (one at a time) |

One at a time, the Jev designs take 0.24–0.25 s in the median (p90 0.27–0.38 s), 40 requests each. The shipped Quantifier takes 3.28 s (p90 5.49 s) on 40 calls, about 13 times longer in the median; over all 492 calls at 4 workers `issue73` is 2.59 s and `second` 3.17 s in the median.
- Known: of Jev's 1968 requests at 6 workers, 101 took more than 1 s, and the slowest ten took 10.1 to 36.0 s. In the one-at-a-time run (160 requests) the slowest took 2.3 s. The client retries on 429 and 5xx without logging it, so I do not know whether those 101 were retries; I did not see an error (0 errors, 0 gave up).
- Known: R2 asks 17 questions (12 Room Nouls and 5 Character Nouls; 18 when `<CurrentRoom>` is not a map Room) and R1 asks 6 (1 Choice and 5 Nouls). The median time differs by under 0.002 s (0.248 s and 0.249 s at 6 workers) and the cost by $0.000002 a call ($0.000091 against $0.000089, 2 %).
- Known: the shipped Quantifier's cost per call differs by how much of the prompt the provider has cached. Cached input tokens were 74.3 % (`issue73`, 4 workers, 3 repeats of each case) and 77.3 % (`second`) of the shipped Quantifier's input tokens in the corrected runs, and 68.2 % and 30.9 % in the one-at-a-time sample (one repeat of 20 cases each). Jev's answers report `cache_read` 0 in all 2128 answers of the main and one-at-a-time runs (4.6 million input tokens). Inferred: in play the shipped Quantifier is nearer the one-at-a-time figure of $0.00029 than the cache-friendly $0.00022 when a Game's prompts do not repeat.

## Spend

| What | Calls | `list_cost` |
|---|---|---|
| Jev main run | 1968 | $0.1789 |
| Jev one-at-a-time run | 160 | $0.0148 |
| Two smoke runs of the Jev scripts, in no table | 372 | $0.0345 |
| First baseline (`shipped` and `base`, defective builder; superseded) | 984 | $0.2468 |
| Corrected re-run: issue 73 (`base`, `today`, `rewrite1`) | 720 | $0.1657 |
| Corrected re-run: return cases | 180 | $0.0183 |
| Corrected re-run: `second` (`base`, `today`, `rewrite1`) | 756 | $0.2002 |
| Corrected one-at-a-time timing (`base` and `rewrite1`, 20 cases of each set) | 80 | $0.0241 |
| **Total** | 5220 | **$0.8834** (first round $0.4750; this round $0.4084, of a $0.60 cap; cap of the whole ticket $1.00) |

All from `usage.opencode.list_cost`, never `usage.cost`. The `today` version cost $0.0619 + $0.0766 and was not needed for this report; it is ticket 15's.

## Recommendation (beyond the ticket; inferred)

1. **Room: R1, no fitted Room value.** It ties the shipped Quantifier pooled (91.0 against 91.7, under 1 case), and it is steadier. It is better on `second` and worse on `issue73`. The case against R1: it loses 4 stays on `issue73` (c25, c35, c64, c80) in all 3 repeats, and the clear map-Room moves of `second` run at 79–88 %. R2 with a fitted rule matches R1 pooled (92.0) and costs 17 questions and two fitted values that moved between sets, so I would not pay for it. R2 without the rule loses 31 % of the `second` stays.
2. **Characters: K1, and do not give them to Jev.** K2 buys nothing. Jev's Characters are 91–93 % against 99 %. If the Quantifier uses Jev for the Room, the LLM call (or the engine's carry-over of `PreviousCharactersPresent`) should still make the Characters call. That is ticket 05's decision and I measured no mixture here.
3. **Threshold: keep 0.30 for K1.** The cross-fitted values are 0.35 and 0.30. 0.35 beats 0.30 by less than one case (2 answers of 123 on `issue73`, 2 of 165 on `second`; a case is 3 answers), was picked in-sample, and ties 0.40 on `second` (94.5 % at both). The useful range is 0.30–0.40: for R1/K1 the clear-case Characters score is 91.9–93.5 % on `issue73` and 93.3–94.5 % on `second` over it. It falls 3.6 to 11.4 points at 0.20 and 5.7 to 6.6 at 0.50.
4. **What this does not show.** Ticket 12's design D (Jev first, then one LLM call after `off_map`) was not re-measured, and its 96.7 % was against the preset before ticket 15 with a short DeepSeek prompt of its own. The shipped Quantifier alone reads 96.7 % on `issue73` now.

## Limits

- Both sets are one World and one Persona. "Fitted on one set, scored on the other" tests the stories, not the map or the Characters. The `second` set was selected while seeing the engine's stored answers, which the old preset gave; the effect of that selection on the shipped preset's score is of unknown direction (guessed: it may help or hurt), and its labels have one author and a blind second reading of 20 cases.
- 41 and 55 clear cases: a case is 2.4 and 1.8 points. A gap under about 5 points between two designs is not established.
- The map-Room moves are 6 and 8 clear cases, so those columns are 2 or 3 cases.
- The fits use all the cases of the fit set, clear and ambiguous together, so they depend on the ambiguous labels' `alt` readings.
- The K2 wording and the Persona name `Julian` are written into the question; a World with another Persona needs the name from the engine's Persona (not tested).
- The tables show one wording of R2 and one of K2. Another wording may differ.
- The shipped one-at-a-time timing is 40 calls, the first 20 cases of each set; Jev's one-at-a-time run is 40 other cases.

## What I could not verify

- Why 101 Jev requests took over 1 s (retries, the provider, or this machine). The client does not log retries.
- Whether System One caches the prompt (`cache_read` is 0 in all 2128 answers, but a repeated state may simply not hit a cache; the docs read in ticket 01 do not say).
- Whether Jev's answers change when the model version changes. Every answer here came from `jev-1.14` on one day.
- That K2's equality with K1 holds on other wordings, or on a World with more Characters.
- The labels. I did not read any Narration or relabel a case; I read the note of each case I name above.
- That the selection of `second` helps or hurts the shipped Quantifier there (direction unknown).
- Which of the two causes (the old preset, or reasoning none) made ticket 12's lead; this report cannot separate them.
- Why `base` on `issue73` reads 82.9 % here and 84.6 % and 85.4 % in two other runs of the same text: it is inside the spread (80.5–87.8), which is all I know.

## What I checked by hand

- The corrected builder: every (version, case) prompt equals the rendered preset up to the data block; the old builder fails the same assertion (`check-output.txt`, `negative-control-output.txt`).
- The scorer reproduces `loop.py`'s `results.md` for `rewrite1` and `base` on both sets.
- The R1K1 numbers on `issue73` reproduce ticket 12's.
- The failing cases and their label notes listed above, read from `labels.jsonl` notes only.

## Data

Jev evidence, scripts and every raw request and answer: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-03/` (`README.md` lists the run order). `out-main.jsonl` holds the 1968 Jev answers; `results-*.txt`, `results-report-tables.md` and `results-recount-k2.txt` hold the tables and recounts as printed; `recount_k2.py`, `timing_cache_report.py`, `analysis3_fixed.py` and `report_tables.py` produce them. The corrected shipped runs are in `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/remeasure/` (`issue73-fixed/`, `second-fixed/`, `timing-73/`, `timing-second/`, `make_versions_fixed.py`, `run_remeasure.sh`, `run_rest.sh`). The first, defective baseline is kept in `baseline-73/` and `baseline-second/` and is not used. The key is read by `jev.py` from the pi auth file and is never printed or written.
