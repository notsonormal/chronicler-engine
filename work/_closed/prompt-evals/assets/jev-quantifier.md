# A Quantifier that asks Jev first

Ticket 12. The question: is a Quantifier that asks Jev first, and calls an LLM only when Jev says the player left the map, as right as the LLM Quantifier, and how much faster and cheaper is it?

Short answer (known, measured on issue 73's 80 labelled cases, 3 repeats each, $0.072): yes, and it is faster. The design that asks Jev first and calls DeepSeek only after Jev's `off_map` answer is the best of the four on movement: 96.7 % of the clear cases right, against 78.5 % for the Quantifier as shipped and 93.5 % for the same Quantifier with an "off the map" line.

- **Jev alone is not enough.** Jev with one Choice and an `off_map` option gets 90.2 % of the clear cases right on movement, better than the shipped Quantifier, but it loses 4 of the 27 stay cases. It is right on every one of the 8 clear off-map moves.
- **The second call earns its place.** It turned 47 of Jev's 93 `off_map` answers into a stay, and 12 of those were wrong before and right after. The stays rise from 85.2 % to 96.3 %.
- **The speed gain is large on the Cycles that stay on the map, and it is gone on the Cycles that leave it.** A Cycle is 0.29 s in the median for the two-step design, against 1.14 s for the shipped Quantifier. On the 38.8 % of the Cycles where the second call ran, the Cycle took 1.73 s in the median, which is slower than the shipped Quantifier.
- **Cost does not decide this.** In play (inferred), 100 Cycles cost about $0.019 for the shipped Quantifier, $0.009 for Jev alone and $0.012 for the two-step design. All of them are small.
- **The new place names are sensible.** Both designs name the place the story went to, in the words of the message: `Salt Lane chandlery`, `parsonage kitchen`, `Guildhall steps on Pell Street`, `caretaker's day room`. Six of the 19 names of the one-line design are snake_case (`lime_yards`, `day_room`), because the model copies the shape of the Room ids. The name becomes the name of the new Room, so that spelling would show in the game.

| Design | What it does | Clear: movement | Clear: both | Stays | Off-map moves | Median Cycle | $ per 100 Cycles, in play |
|---|---|---|---|---|---|---|---|
| **A** | DeepSeek V4.1 Flash, the prompt as shipped (issue 73's 5 repeats) | 78.5 | 71.2 | 99.3 | 2.5 | 1.14 s | 0.019 |
| **B** | A plus one "off the map" line | 93.5 | 83.7 | 100.0 | 66.7 | 1.57 s | 0.019 |
| **C** | Jev alone: one Choice, one Noul for each Character | 90.2 | 82.9 | 85.2 | 100.0 | 0.24 s | 0.009 |
| **D** | C, then one short DeepSeek call after `off_map` | **96.7** | **89.4** | 96.3 | 95.8 | **0.29 s** | 0.012 |

## Method

**The cases.** Issue 73's 80 stored Quantifier requests and its frozen labels (`cases.jsonl`, `labels.jsonl`; both hash to the values in `labels.sha256` and the check runs at every start). 41 are clear (27 stay, 6 move to a map Room, 8 move off the map) and 39 are ambiguous. I labelled nothing: every label was frozen by issue 73 before its first call, and this ticket reuses them unchanged.

**The reading.** Issue 73's `score.py` rule, copied in `cases.room_of`: no destination is a stay; a destination that is a map Room id is a stay when it is the current Room and a move otherwise; a destination equal to the current Room's name is a stay; anything else is off the map. A Character set counts when it equals the label's set, or one of its alternatives on an ambiguous case.

**The four designs.**

- **A** is today's prompt. That is not assumed: `variants.py check_against_today()` builds A from each stored request with issue 73's G2+G3 edit and compares the role, the instructions and the output format with `data/prompt_presets/quantifier/default.json`. It matched on all 80 cases.
- **B** is A plus one line in the Rules of `<instructions>`: "The player may leave the Rooms in `<available_rooms>` for a place that is not in that list; then set destination to a short name for that place." Nothing else changed.
- **C** is the design [jev.md](jev.md) recommended: one Choice over the map's 11 Rooms plus one `off_map` option, and one Noul for each of the 5 Characters, read at a threshold of 0.3. On the 5 cases whose `<CurrentRoom>` is not a map Room (c04, c24, c30, c40, c67) that Room is added as a twelfth Room option, so the question can name it. Ticket 02 ran this design once at a threshold of 0.5 and got 80.5 % of the clear cases right on both; C here gets 82.9 %, and the two changes are the threshold of 0.3 and the extra Room option on those 5 cases.
- **D** is C, and when C answers `off_map` one short DeepSeek call follows. Its prompt is the current Room, the Room list and the latest message, and nothing else. It may answer with a Room id, with "did not move", or with a short name for the new place. Its answer is the destination and Jev's Characters are kept.

**The calls.** 720 jobs (A, B and C, 80 cases x 3 repeats) were shuffled with seed 12012 and run through one pool of 6 workers, so the three designs interleaved in one session on this machine. D's second calls depend on C's answers, so they ran as a second, short burst (93 calls, 26 s) with the same pool size, in the same session. The order is in `jobs-abc.jsonl` and `jobs-d2.jsonl`, each with its hash in `freeze.txt`, and `run.py` rebuilds every prompt and refuses to call when a hash differs.

- 906 calls in total (the 720 of A, B and C, D's 93 in each of its two forms), 0 errors, 0 retries, 0 answers cut off at `max_tokens`. Every output file was checked against its job list (id for id, count for count) before scoring.
- The DeepSeek calls send the stored payload: model `deepseek-v4.1-flash`, `max_tokens` 2048, `reasoning_effort` `none`, no temperature. A's payload is byte-identical to issue 73's stored request on all 80 cases (checked field for field).
- Jev's answers changed the Choice on 2 of the 80 cases over the 3 repeats. A and B changed their answer text on 60 of their 160 case-and-design pairs. So each design has a spread, which the table shows in brackets.

## The scores of Test 1

Mean over the repeats, with the lowest and the highest repeat in brackets, where they differ. A is scored twice: from issue 73's own 400 answers (5 repeats, reused as the ticket asked) and from the 240 answers of this session. The two A rows measure the same thing and disagree by up to 5 points, which is how much one session moves: the rebuilt A request is byte-identical to issue 73's stored request for all 80 cases (checked field for field), so only the sampling and the session differ. A's "both right" was 70.7 to 73.2 in issue 73's five repeats and 61.0 to 70.7 in mine.

| Design | Clear: movement | Clear: Characters | Clear: both | Ambiguous: movement | Ambiguous: Characters | Stays | On-map moves | Off-map moves |
|---|---|---|---|---|---|---|---|---|
| A, issue 73, 5 repeats | 78.5 (75.6-80.5) | 89.8 (85.4-92.7) | 71.2 | 93.3 (89.7-97.4) | 82.6 (76.9-89.7) | 99.3 (96.3-100.0) | 86.7 (66.7-100.0) | 2.5 (0.0-12.5) |
| A, this session, 3 repeats | 76.4 (75.6-78.0) | 87.8 (82.9-90.2) | 65.9 | 90.6 (82.1-97.4) | 84.6 (79.5-92.3) | 98.8 (96.3-100.0) | 77.8 (66.7-83.3) | 0.0 (0.0-0.0) |
| B, DeepSeek + off-map line | 93.5 (92.7-95.1) | 90.2 (87.8-92.7) | 83.7 | 95.7 (94.9-97.4) | 84.6 (82.1-87.2) | 100.0 (100.0-100.0) | 100.0 (100.0-100.0) | 66.7 (62.5-75.0) |
| C, Jev alone | 90.2 (90.2-90.2) | 92.7 (90.2-95.1) | 82.9 | 94.9 (94.9-94.9) | 87.2 (84.6-89.7) | 85.2 (85.2-85.2) | 100.0 (100.0-100.0) | 100.0 (100.0-100.0) |
| D, Jev then one call | 96.7 (95.1-97.6) | 92.7 (90.2-95.1) | 89.4 | 96.6 (94.9-97.4) | 87.2 (84.6-89.7) | 96.3 (96.3-96.3) | 100.0 (100.0-100.0) | 95.8 (87.5-100.0) |

No invalid answer in any design (0 of 240; A's issue 73 run 0 of 400). No answer fell back to the engine's text scan.

- Known: D is the best design on the clear cases, on movement and on "both right". It is 3.7 points behind B on the stay cases (26 of 27 against 27 of 27) and 29.1 points ahead of it on the off-map moves.
- Known: the one "off the map" line is worth 17.1 points of clear-case movement to DeepSeek against the shipped prompt measured in the same session (76.4 to 93.5), and 17.8 points of "both right" (65.9 to 83.7). The model was not the reason. On the 8 clear off-map cases, and without the line, DeepSeek answers "no movement" 12 times and names a map Room 27 times out of issue 73's 40 answers, and this session answers "no movement" 10 times and names a map Room 14 times out of 24; the line takes the off-map moves to two thirds. The line moves that column, not the model.
- Known: Jev alone misses 4 stay cases (c25, c35, c64, c80) in all 3 repeats. None of them has an off-map `<CurrentRoom>`, so this is Jev calling a move that did not happen. D's second call repairs 3 of the 4 (c25, c35, c64) and never repairs c80.
- Known: B's off-map misses are c07 and c31, where it answers "no movement" in all 3 repeats, and c38, where it names a map Room in 2 of 3. So the one line makes DeepSeek *able* to leave the map but not reliable at it, while Jev with an `off_map` option never misses a clear off-map move.
- Known: the Character scores are close, and Jev's is the best (92.7 against 90.2). This is the column the "off the map" line does not touch.

**The first form of D's second call.** The first prompt I wrote showed a format whose `destination` key is always present, and the model answered "did not move" with `"destination": ""` 18 times. The engine would make a Room with an empty name from that string (known, `attempt_movement`); the score reads it as off the map, which is what the table below shows. I then copied the shipped Quantifier's own way of saying it ("set type to null: `{"movement": {"type": null}}`", no destination) and ran the 93 calls again. No label was read before that change. The second form is D everywhere in this report; the first form is here so that the size of that defect is on the record.

| Design | Clear: movement | Clear: both | Stays | Off-map moves |
|---|---|---|---|---|
| C | 90.2 (90.2-90.2) | 82.9 | 85.2 | 100.0 |
| D, first form of the call | 93.5 (90.2-97.6) | 86.2 | 90.1 (85.2-96.3) | 100.0 |
| D, second form of the call | 96.7 (95.1-97.6) | 89.4 | 96.3 (96.3-96.3) | 95.8 (87.5-100.0) |

## Time and cost

All of it from one session, with 6 calls in flight and both providers mixed, so the designs competed for the same machine and the same network.

| Design | Calls a Cycle | Median | 90th percentile | Max |
|---|---|---|---|---|
| A, DeepSeek as shipped | 1 | 1.14 s | 1.37 s | 1.84 s |
| B, DeepSeek + off-map line | 1 | 1.57 s | 2.10 s | 3.67 s |
| C, Jev alone | 1 | 0.24 s | 0.36 s | 1.45 s |
| D, the second call alone | 1 (when it runs) | 1.46 s | 2.08 s | 2.96 s |
| D, a whole Cycle | 1.39 | 0.29 s | 2.02 s | 3.20 s |
| D, a Cycle where the second call ran (93) | 2 | 1.73 s | 2.48 s | — |
| D, a Cycle where it did not (147) | 1 | 0.24 s | 0.37 s | — |

Known: the two-step design pays Jev's 0.24 s and then DeepSeek's 1.46 s, so a Cycle that leaves the map is about 0.6 s slower than the shipped Quantifier, not faster. The gain is on the other Cycles, which are about 4.8 times faster. B is 0.43 s slower than A in the median, with one line more in the prompt and about the same tokens; I do not know why. The difference is measured, but 3 repeats cannot tell it from the noise of one session, so treat it as unexplained (guessed: the longer answers of the one-line prompt cost a little).

| Design | Tokens in a Cycle | of them cached | Tokens out | Measured $ a Cycle | Measured $ 100 Cycles | In play $ 100 Cycles |
|---|---|---|---|---|---|---|
| A | 1924 | 1477 | 25 | 0.000086 | 0.0086 | 0.0186 |
| B | 1960 | 1514 | 25 | 0.000087 | 0.0087 | 0.0191 |
| C | 2224 | 0 | 221 | 0.000093 | 0.0093 | 0.0093 |
| D | 2462 | 142 | 227 | 0.000112 | 0.0112 | 0.0119 |

- Known: this ticket's 906 calls cost $0.0722 in total, from the providers' own `list_cost`.
- Known: two prices, fitted from the calls themselves (residual under $6e-9, so exact): DeepSeek V4.1 Flash $0.150 per million input tokens, $0.003 per million cached, $0.600 per million output; Jev $0.042 per million input, output free.
- Known: the measured column is what this trial paid, and it is not what a game pays, because the trial repeats one case and so caches most of the prompt. Issue 73's own 5-repeat session was cheaper again ($0.000063 a call for design A, against $0.000086 here) for the same reason.
- Inferred: the "in play" column assumes only the fixed system prompt of a call is cached (about 800 tokens for the Quantifier, about 250 for D's short call) and the story text is not, which is how a game would hit the cache. It is the column to quote for a game.
- Inferred: cost is a wash between A and B, and the two-step design sits between them. Jev is half the price of DeepSeek for this job because it bills input only and the output is free, and it costs no cache to lose.

## The second call in D

| Figure | Value |
|---|---|
| Cycles where it ran | 93 of 240 (38.8 %), on 32 of the 80 cases |
| Turned Jev's `off_map` into a stay | 47 of 93 (50.5 %) |
| Turned it into a listed Room | 0 of 93 |
| Kept `off_map` and named the place | 46 of 93 (49.5 %) |
| Changed Jev's answer | 47 of 93 calls, so 19.6 % of all Cycles |
| Right before the change, and wrong after | 2 (c31 in 1 repeat of 3, c74 in 1 repeat of 3) |
| Wrong before, right after | 12 (c19, c25, c35, c64; 3 repeats each) |
| On the 47 it changed: Jev's reading right | 74.5 % |
| On the 47 it changed: D's reading right | 95.7 % |
| On the 46 it left off the map: right | 100.0 % |

- Known: every change went one way, from a move to a stay. The reverse cannot happen in this design, because the second call only runs after Jev says `off_map`. To catch a false stay, the call would have to run on every Cycle, which costs the whole speed gain.
- Known: both turns it broke are cases where the second call said "did not move" when the story moved (c31 leaves the records room for the steps, c74 rides up the gravel drive). Both were right in their other two repeats, so this is the model's own noise, not a fixed error.
- Known: when the second call agreed that the player was off the map, it was right every time. So the destination names are not where D loses points.

## The names of new places

The 8 clear off-map cases, with what the label says and what each design gave (all 3 repeats, unless a count is given). A name that is not a map Room id is read as an off-map move, which is right for these cases.

| Case | The label's place | B, the one-line prompt | D, the second call |
|---|---|---|---|
| c02 | the chandlery on Salt Lane | `salt_lane`, `Salt Lane chandlery`, `chandlery` | `Salt Lane chandlery` x3 |
| c06 | the strongroom below the stables | `wine cellar` x2, `east strongroom` | `wine cellar`, `Wine Cellar` |
| c07 | Guildhall and Pell Street | no movement x3 (wrong) | `Guildhall steps on Pell Street` x2, `Guildhall steps` |
| c10 | the harbour yard gate | `harbour yard` x3 | `Harbour Yard`, `alley by harbour`, `alley by rope works` |
| c30 | the parsonage kitchen | `parsonage_kitchen` x2, `parsonage` | `parsonage kitchen` x3 |
| c31 | the steps, out of the records room | no movement x3 (wrong) | `Library Steps`, `Outside Financial Office`, no movement (wrong) |
| c38 | King Street | `King Street`, `front_gates`, `entrance_hall` | `King Street` x3 |
| c47 | the almshouse day room | `almshouse_day_room` x2, `day_room` | `caretaker's day room` x2, `day room` |

- Known: every name is a place the story went to, and it is taken from the words of the message. `Salt Lane chandlery`, `parsonage kitchen`, `Guildhall steps on Pell Street` and `King Street` are as good as a name a person would write. `caretaker's day room` gets the building slightly wrong, but it is still a place.
- Known: 6 of the 19 names the one-line prompt gave look like a Room id (`lime_yards`, `parsonage_kitchen`, `almshouse_day_room`, `day_room`, `salt_lane`, `service_corridor`) and the rest look like a name (`harbour yard`, `King Street`, `wine cellar`). The second call writes names, not ids, and it is more exact: `Guildhall steps on Pell Street` against nothing at all, `caretaker's day room` against `day_room`.
- Known: both designs give one place more than one name over the repeats (B: `service_corridor` and `service corridor`, `day_room` and `day room`; D: `Osric's shop` and `Osric's Shop`, `Marenna Oakes' office` and `Marenna Oakes's office`).
- Inferred: the name should be shown to the player, so the engine needs a rule or a normaliser for it. `Room::new_dynamic` puts the string into the Room's name and makes the id from a timestamp (`src/domain/model/map.rs`), so nothing joins two spellings of one place, and each spelling would add a Room.

## Limits

- One World (`redmist_julian`), one case set of 80, 3 repeats (5 for A, reused), 2 model versions. Nothing here covers a second World or a longer game.
- The same design moves about 5 points between sessions (known, from A's two runs above), and one wrong case is worth 2.4 points of the 41 clear cases. So a gap under about 5 points between two designs here is not established, and the D-against-B gaps on the Character and stay columns are that small.
- The case set over-samples moves off the map: 27 of the 80 labels are off the map, 19 of them ambiguous, and only 8 are clear. 38.8 % is a figure for this set, not a rate of normal play. A game that stays in one Room for most Cycles would call the second call far less often.
- **An off-map stretch changes the picture (inferred from the code).** The Room list of the prompt comes from the map only (`all_rooms` in `src/application/agents/quantifier/utils/orchestration.rs`), so an added Room is never in `<available_rooms>`. Once the story leaves the map, every following Cycle is off the map by construction, so Jev would say `off_map` on each of them and D would make the second call on each of them, at 1.73 s a Cycle. The 0.29 s median is not what a game would see in those stretches. Only a whole-game run measures this ([Run one whole game with the kept changes](../issues/11-whole-game-check.md)).
- The threshold of 0.3 for the Character Nouls and the `off_map` option were fitted on these same 80 cases in ticket 02, so the Character column and "both right" are optimistic for C and D by a few points (inferred). The `off_map` option is also why the shipped Quantifier's model was not the cause of its losses.
- The reading rule is issue 73's and it is frozen, so a model that answers with a name instead of an id is scored "off the map" even when the name is the current Room's place. The 5 cases whose current Room is not a map Room (c04, c24, c30, c40, c67) are where this bites. For the same reason, an answer that repeats the current off-map Room's own name would be read as a stay, but the engine would make a new Room from the string (`walk` fails on a name). No call of 573 did that here.
- The time figures are one machine, 6 calls in flight, both providers mixed. The provider's latency floor dominates: a 30-token test call took 1.48 s. Quote the ratio, not the second.
- D's second-call prompt is mine, and its format cost one round of 93 calls to get right. Another wording may score differently; the effect of the change I made was +3.2 points of clear movement and +3.2 of "both right".
- The 5 Characters of this World are all in every prompt, so the Noul count is small. A World with 20 Characters makes a bigger request, and nobody has measured what that does to Jev's time or to the answer.
- Not measured: what the Game rules do with a name, and whether a second off-map Cycle should reuse the Room the first one made. That is [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md), which this report informs and does not decide.

## What I hand-checked

- My Python copy of the engine's answer reader reproduces the engine's own reading (destination, movement type, Characters, refusal, JSON error) on all 400 of issue 73's G2+G3 answers, and A rescored from those readings gives issue 73's published row to the digit (78.5, 89.8, 71.2, 93.3, 82.6, 99.3, 86.7, 2.5).
- Design A's prompt equals the shipped preset, checked field by field for all 80 cases.
- The 2 answers where D broke a right answer, and the 12 where it fixed one.
- The names of the 8 clear off-map cases, for both designs, and the 18 empty destinations of the first form of D's call.
- Nothing else was read line by line.

## Data

Under `~/.local/share/chronicler-evidence/prompt-evals/ticket-12/`:

| File | What it holds |
|---|---|
| `freeze.txt` | The hashes of every script, job list and the frozen labels of issue 73, written before the first call. |
| `cases.py` | The cases, the map, the frozen-hash check, and `room_of`, issue 73's reading rule. |
| `variants.py` | Design A and B as text edits, with the check against the shipped preset. |
| `questions.py` | The state and the questions of design C, and the two forms of D's second call. |
| `jev.py`, `llm.py` | The two clients. The key is read at start and never printed or written. |
| `make_jobs.py`, `run.py` | The frozen 720-job list and the mixed 6-worker pool. |
| `make_d_jobs.py`, `run_d.py` | The same for D's second calls (93 jobs, both forms). |
| `parse_ds.py` | The engine's `read_answer` in Python. |
| `score.py`, `analyze.py`, `fit_price.py` | Every table in this report, and the price fit. |
| `out-abc.jsonl`, `out-d.jsonl`, `out-d2.jsonl` | 906 calls: the request, the whole response, the parsed reading, the seconds and the usage. |
| `results-score.txt`, `results-time.txt`, `results-price.txt` | The tables as printed. |
| `scored.json`, `NOTES.md` | Every scored answer, and the working notes. |

## Problems of the environment

1. OpenCode Go's chat completions answers **400 MissingSessionID** without an `x-opencode-session` header. The body names the header but not the shape of its value. The engine sends `<game uuid>:<agent>` (`session_header` in `src/domain/model/llm_backend.rs`, `session_header_value` in `src/adapters/driven/llm/providers/chat_completions.rs`), which nothing in the ticket says. I sent `ticket-12:A`, `ticket-12:B` and `ticket-12:quantifier-namer`. Because the header also decides the prompt cache, the cost a session reports depends on how many repeats share it.
2. `opencode.ai` still answers **403** to Python's default user agent (ticket 02's finding), so both clients send a curl-like agent.
3. `numpy` is not installed, so the price fit is a 3x3 normal-equation solve in plain Python. The residual shows it is exact, so this costs nothing but time.

## Reasoning low against none (2026-12-11)

The owner wants every DeepSeek Connection in `data/settings.json` to send `reasoning_effort: "low"` instead of `"none"`. The Narration Connection and the Quantifier Connection are the same Connection, so the Quantifier would change with it. This section measures that one field on the Quantifier, and nothing else.

**Short answer (known, measured on the same 80 labelled cases, 3 repeats each, 480 calls, $0.0749): "low" does not move the movement score. It does make the Character list much better. It costs about twice the time.**

- Known: on the clear cases the movement score is 80.5 % at `low` and 78.9 % at `none`. Two sessions of this same prompt already differ by up to 5 points on this column (§ The scores of Test 1), so 1.6 points is not a difference.
- Known: the Character score goes from 85.4 % to 99.2 % of the clear cases. In the same session `low` is better on 9 cases and worse on 0. The three `none` repeats all give 85.4, and the `low` repeats give 97.6 to 100.0, so the two ranges do not touch.
- Known: "both right" goes from 67.5 % to 79.7 % of the clear cases, almost all of it the Character gain.
- Known: `low` is the same or better on the stays (100.0 % against 98.8 %) and on the on-map moves (100.0 % against 83.3 %). It is worse on the off-map moves (0 of 24 against 2 of 24), and both numbers are a failure of the shipped prompt.
- Known: a median call goes from 1.38 s to 2.66 s, the 90th percentile from 1.70 s to 5.59 s, and the slowest call of the 240 is 13.84 s. So a Cycle that waits for the Quantifier waits about 1.3 s longer, and one in ten waits 3.9 s longer.
- Inferred: in play 100 Cycles cost $0.0186 at `none` and $0.0279 at `low`, by the same assumption as the row of A above (only the fixed system prompt is cached). The measured cost of the same calls, where all 6 calls of a case share the cache, is $0.0106 and $0.0206.
- Known: no failure came with it. 0 errors, 0 retries, 0 answers cut off at `max_tokens`, 0 answers that fell back to the text scan, and every `finish_reason` is `stop` in both arms.

| Effort | Clear: movement | Clear: Characters | Clear: both | Stays | On-map moves | Off-map moves | Ambiguous: movement | Ambiguous: Characters | Median s | p90 s | Reasoning tokens a call (median) | $ per 100 Cycles, in play |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `none` | 78.9 | 85.4 | 67.5 | 98.8 | 83.3 | 8.3 | 94.0 | 84.6 | 1.38 | 1.70 | 0 | 0.019 |
| `low` | 80.5 | **99.2** | **79.7** | **100.0** | **100.0** | 0.0 | 90.6 | **97.4** | 2.66 | 5.59 | 96 | 0.028 |

Each accuracy figure is the mean of the 3 repeats, computed a repeat at a time, exactly as the tables above. The full spread is in `results-score.txt`.

### Method

- Known: the prompt is design A of this ticket, which is today's shipped Quantifier. The two arms differ in one field of the request body and in nothing else: model `deepseek-v4.1-flash`, `max_tokens` 2048, `stream` false, no temperature, same messages, same reading rule (`cases.room_of`). The prompt of every case hashes to the same value as that case's prompt in `jobs-abc.jsonl`, so the text is byte-identical to the A of the tables above.
- Known: 480 calls (80 cases x 3 repeats x 2 efforts) were shuffled with seed 12111 into one list and run through one pool of 6 workers, so both efforts interleaved in one session on one machine and competed for the same network. The 240 `none` calls cost $0.0254 and the 240 `low` calls $0.0494, from `usage.opencode.list_cost`. `usage.cost` reads 0 and is not used. The prices fitted from these calls are the same three as above ($0.150, $0.003 and $0.600 per million tokens, residual under $4e-9).
- Known: the client is a copy of `llm.py` with the reasoning effort as an argument. It sends the same `x-opencode-session` value for all 480 calls, `ticket-12:reasoning-low`, so the prompt cache is shared by both arms and neither arm gets an advantage from it. Mean cached input tokens: 1346 of 1924 at `none`, 1297 of 1950 at `low`.
- Known: the provider accepts `reasoning_effort: "low"` and returns the reasoning in `message.reasoning_content`. It bills those tokens as output tokens: a 317-token completion with 299 reasoning tokens is priced as 317 output tokens.

### What changed, case by case

- Known: `low` is better on movement in 3 cases (c04, c25, c62) and worse in 1 (c30). c04 and c62 are on-map moves the `none` answers sometimes miss, c25 is a stay. c30 leaves the vestry for the parsonage kitchen, which is not on the map: `none` named `parsonage_kitchen` and `parsonage` in two repeats and was right, and `low` answered `kitchen` 3 of 3 times, which the reading rule takes as the map's own `kitchen` Room, so `low` is wrong there.
- Known: `low` is better on Characters in 9 cases (c02, c14, c17, c29, c30, c44, c47, c72, c75) and worse in none. The `none` errors are all over-inclusion: it keeps a Character who has left the scene, or adds one who is a bodyguard somewhere else (`carla,jezebel` where the label is `carla`; `carla,louise` where the label is `carla`; `carla,gabriella` where the label is nothing). The `low` reasoning reads the last message for who is present and drops the rest.
- Known: the Character error is not "says less". Over all 80 cases and 3 repeats, `characters_present` is empty in 38 of 240 `low` answers against 23 of 240 `none` answers, so `low` also empties the list more often; it just empties it where the label is empty.
- Known: on the 8 clear off-map cases the failure changes shape. At `none` the Quantifier invents a listed Room (c02 `front_gates`, c06 `staff_quarters`, c47 `entrance_hall`) or says `stay`; at `low` it answers `stay` in 18 of 24 answers and a listed Room in the other 6. It never names the new place, because the shipped prompt has no way to say it.
- Known: the one clear case where `low` looks at an off-map place and does not take it is c47. Its reasoning says "the player entered the almshouse day room which isn't in the list ... destination must be a room_id from the list ... I'll say movement null". The reasoning sees the move and the prompt refuses it.

### Time and cost

| Figure | `none` | `low` | Ratio |
|---|---|---|---|
| Median seconds a call | 1.38 | 2.66 | 1.9x |
| 90th percentile seconds | 1.70 | 5.59 | 3.3x |
| Slowest call, of 240 | 2.33 s | 13.84 s | — |
| Median seconds, clear cases (123 calls) | 1.39 | 2.29 | 1.6x |
| Median seconds, ambiguous cases (117 calls) | 1.37 | 3.02 | 2.2x |
| Reasoning tokens a call: median / p90 / max | 0 / 0 / 0 | 96 / 344 / 1037 | — |
| Tokens out a call | 25 | 174 | 7.0x |
| Visible answer tokens a call | 25 | 25 | 1.0x |
| In play $ a Cycle | 0.000186 | 0.000279 | 1.5x |
| In play $ per 100 Cycles | 0.0186 | 0.0279 | 1.5x |
| Measured $ per 100 Cycles | 0.0106 | 0.0206 | 1.9x |

- Known: the extra time is the reasoning, not the answer. The visible answer is 25 output tokens either way. Over the 240 `low` calls the reasoning tokens and the seconds have a correlation of 0.99. Calls with under 50 reasoning tokens take 1.79 s in the median, 50 to 150 take 2.49 s, 150 to 400 take 4.57 s, and the 16 calls over 400 take 8.50 s (one at 13.13 s).
- Known: the long reasoning runs are the ambiguous cases: the median is 71 reasoning tokens on a clear case and 128 on an ambiguous one, and the 6 slowest calls are all ambiguous.

### Failures and stability

- Known: 0 errors, 0 retries, 0 answers cut off at `max_tokens`, 0 empty answers, 0 answers that needed the engine's text scan. Every `finish_reason` is `stop`, 240 of 240 in each arm. So `max_tokens` 2048 leaves room for the reasoning at this effort: the largest completion used 1070 tokens, 1037 of them reasoning.
- Known: `low` repeats itself more. Over its 3 repeats a case keeps one answer text in 57 of 80 cases at `low` and 46 of 80 at `none`; it keeps one reading (Room plus Character set) in 64 of 80 at `low` and 54 of 80 at `none`. `none` produced 125 distinct answer texts over the 80 cases and `low` 107.
- Inferred: part of `none`'s instability is the same over-inclusion above, so the two figures are not independent of the accuracy gain.
- Not measured: whether this holds at a larger `max_tokens` budget or on a case whose message is longer than these 2000-token prompts. All 80 cases are one length band.

### Five `low` reasoning texts

I read 5 of the 240 reasoning texts, one line each on whether it looks at the right thing.

- c44 (a clear on-map move): it reads the pushed door and the marble hall, sees that Louise is in the kitchen and drops her. Right thing, and it is the reason the Character answer is right here and wrong at `none`.
- c62 (a clear on-map move): it reads the move into the study and names the three who went. Right thing.
- c29 (a clear stay, Characters all three): it works out who is still in the library from the last two messages and includes all three. Right topic, but it decides from "likely nearby" rather than from the message, so this one is a guess that happens to land.
- c31 (a clear off-map move): it reads "on the steps outside the Registry", notices that `<CurrentRoom>` says Financial Office, and concludes there is no move into a new Room. It looks at the right thing and then follows the list, so the reading rule scores it as a wrong stay.
- c47 (a clear off-map move): it sees the day room, checks the Room list, finds no match, and answers `null` with empty Characters. Right observation, wrong conclusion, and the conclusion is forced by the shipped prompt.

### What this means for the change

- Known: switching the Quantifier to `low` is not an accuracy risk on movement, and it is a clear gain on the Character list, at roughly twice the time on the Quantifier's own call. The Narration call is the same Connection and is not measured here, so the game's turn will take longer than 1.3 s more; this section only sizes the Quantifier's share.
- Known: `low` will not help the off-map work ([Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md)). It reasons its way to the new place and then obeys the list, so the design that needs a name still needs the prompt change of B, or Jev, or both.
- Inferred: at 2048 `max_tokens` the reasoning has room. A longer prompt or a story turn with more Characters makes longer reasoning, and this measure cannot say how close the longest of the 240 (1070 completion tokens) comes to a cut-off.
- Note (coordinator, 2026-12-11): the owner chose "low" for the Quantifier too, on this measure. The Game rules count the visits of a Character from the Characters present, and the Triggers read those counts (`docs/diataxis/reference/game_flow.md`), so the gain of 13.8 points on Characters matters more than the doubled time. The Job saves the Narration before the Quantifier runs (`src/application/pipeline/job.rs`, `generate`), so the player can probably read the Narration while the Quantifier works (inferred, not checked in the dashboard).

Data for this section: `~/.local/share/chronicler-evidence/prompt-evals/ticket-12/reasoning-low/` (`README.md` lists the run order; `calls.csv` is one row a call; `results-*.txt` are the tables as printed). The existing files of `ticket-12/` were not changed.
