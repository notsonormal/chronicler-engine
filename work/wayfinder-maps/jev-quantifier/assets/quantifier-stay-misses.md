# Why today's Quantifier moves a Persona that stays

Ticket 06 of the jev-quantifier map. The question: on `quantifier-jev-second`, why does today's Quantifier move the Persona when the Persona stays, and is the cause in the prompt that [ticket 15](../../../_closed/prompt-evals/assets/quantifier-added-rooms.md) wrote?

Labels: **known** is read in a file or counted in the evidence; **inferred** follows from known facts; **guessed** is a supposition. "Shipped" is `data/prompt_presets/quantifier/default.json` (called `rewrite1` in ticket 15's corrected files). "Base" is the prompt before ticket 15, "today" is the preset of ticket 15's `today` row (the preset before ticket 15, built right). Words as in `CONTEXT.md`: a Cycle is one Input and its Narration; the Quantifier calls here are replays of stored requests, not Cycles.

## Short answer

- **Known: 9 of the 12 wrong stay answers sit in 3 cases whose `<CurrentRoom>` is not a map Room, and the old prompts gave the same answers.** The wrong answers are `c02`, `c08`, `c25`, `c61`, 3 repeats each. `c08`, `c25` and `c61` are 3 of the 8 clear stays on `quantifier-jev-second` whose CurrentRoom names a place that is not in `<available_rooms>` (`yellow_door`, `harbour_merchant_bank`, `chandler_loft`). On those cases base and today also answer "entering" with the CurrentRoom's own id (`chandler_loft`) in 8 of 9 answers (base) and 9 of 9 (today); the scorer reads a destination equal to the CurrentRoom as a stay. Shipped writes the same place as plain words ("Chandler's Loft", "Harbour Merchant's Bank"), which the name key does not equate with `chandler_loft` or `harbour_merchant_bank`, so the same answer scores as a move off the map.
- **Known: base and today do this too, and it is hidden.** In the clear stays, 27 of 78 answers of base and 28 of 78 of today carry a destination equal to the CurrentRoom (type "entering" or "leaving", scored as a stay); shipped has 17 such answers, and 12 wrong ones. So the loss of 11.6 points is mostly a change of how the same reading is spelled and not a new habit of moving. Inferred: the habit is the model's reading of "steps inside" or "arrives at" as a move even when the CurrentRoom already names the place.
- **Known: only 1 of the 4 wrong cases is wrong for base too.** `c02` (3 of 3 in base, today and shipped) is a walk out of the room that the label calls a stay; it is not caused by ticket 15.
- **Inferred: the sentence that invites the 9 answers is** "If the player moved to a place that is not one of the Rooms in <available_rooms>, set destination to the name of that place, written as plain words ..." together with `"room_id or place name"` in the format line. A CurrentRoom that is not a listed Room is "a place that is not one of the Rooms", so the model names it. The engine lists added Rooms in `<available_rooms>`, so the stored requests of this set (written before ticket 15, no added Room listed) differ from a real request on exactly this point (known from ticket 15's file; guessed: with the current place listed, the model would write its id or title and these 9 answers would be stays).
- **Known: the second set's larger loss sits in one feature of the set (inferred: together with the new sentence).** The 8 clear stays with a non-map CurrentRoom hold 9 of the 12 wrong answers (9 of 24 answers wrong; the 18 other clear stays, 54 answers, hold the 3 `c02` answers). On `quantifier-issue73` 1 of 27 clear stays has such a CurrentRoom (`c24`, never wrong).
- **Measured, one prompt change (`stay1`, one sentence).** It fixes `c61` (3 of 3) and leaves `c08`, `c25`, `c02`. Stays on the second set: 88.5 % against 80.8 % (this run's shipped) and 84.6 % (ticket 15's run); off-map moves do not fall (63 of 63 in both). Most of the gain is 3 single answers that are within the shipped repeat spread, so I do not propose shipping it (see "A prompt change").

## The wrong stay answers

Source: ticket 15's corrected answers, `second-fixed/` and `issue73-fixed/` in `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/remeasure/`, scored with `scripts/eval/quantifier.py` and the labels of `scripts/eval/cases/<set>/labels.jsonl` (no new model call). Per-answer list: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-06/analysis-output.txt` (`analysis.py`); the quotes below are read from the stored requests and the `reasoning_content` of the answers.

**Counts (known).** Clear stays on `second`: 26 cases, 78 answers. Base 3 wrong (`c02` ×3), today 3 wrong (`c02` ×3), shipped 12 wrong (`c02`, `c08`, `c25`, `c61`, ×3 each). Ambiguous stays (7 cases): shipped has no answer outside the accepted readings; base has 4 (`c44` ×2, `c83` ×2), today 3 (`c83` ×2, `c44`). On `issue73`: 27 clear stays, 81 answers; base 1 wrong, today 1, shipped 3, all on `c25`; no ambiguous stay is wrong.

### `quantifier-jev-second`, shipped, ticket 15's run (12 answers)

| Case | Label and note | CurrentRoom | Shipped's destination | Cause | Evidence |
|---|---|---|---|---|---|
| `c02` ×3 | stay: "in the small dining room looking over the table laid for two, speaking to Lisette" | Dining Room (a map Room) | `guest_wing` ×2 (type "entering"), "West Corridor" ×1 | **(a) the label is arguable** | Known. The LatestMessage ends: "He went out into the west corridor and turned toward the guest wing, his steps unhurried." The label's note describes only the first part. The set's own rule (second-quantifier-case-set.md): a walk under way is a stay "with the move in `alt` when the Narration heads clearly for a place"; `c02` is clear with no `alt`. Base and today give `guest_wing` 3 of 3 as well, so the prompt of ticket 15 does not cause it. Its reasoning says "He hasn't arrived at the guest wing yet. Hmm" and then answers `guest_wing`. (Mechanism: a walk under way read as arrival, which is (d); I count it as (a) because the label breaks the set's rule.) Not relabelled. |
| `c08` ×3 | stay: "steps over the threshold of the yellow-door house (CurrentRoom yellow_door)" | `yellow_door`, "A place you have never seen before." | "Yellow Door Net-Mending Room", "Odile Vantry's Net-Mending Room", "Yellow Door Net-Mender's Front Room" | **(b) a place inside the current Room** | Known. The request says "You stepped over the threshold ... You looked around the room once"; the previous Narration already says "The room beyond smelled of hemp and pipe smoke". Reasoning: "CurrentRoom is yellow_door (not one of available_rooms). So the player moved into a place not in available_rooms: the room behind the yellow door." The label treats the house as the Room; the model treats the door as the Room and the inside as a new place. Base and today answer "entering yellow_door" (the CurrentRoom itself) in 5 of 6 answers, which the scorer reads as a stay. |
| `c25` ×3 | stay: "the bank is a street and a half uphill; inside it (CurrentRoom harbour_merchant_bank); Carla silent" | `harbour_merchant_bank` | "Harbour Merchant's Bank" ×3 | **(e) a CurrentRoom ahead of the story** | Known. The CurrentRoom already names the bank, yet the LatestMessage walks from the chandler's on Salt Lane to the bank ("stood a street and a half uphill from Salt Lane ... Inside, the ceiling went up two storeys"). The case `c60` of the same pack (`cap-third`, call 70; `c25` is call 72) is the Cycle before: label "stay", `alt` offmap, note "'Harbour Merchant's Bank, then' is said, not made"; shipped answers that move in 3 of 3, today in 1 of 3. Inferred: the engine had already moved the Persona on that answer, so the next Narration's arrival looks like a move to the place the CurrentRoom names. Reasoning: "CurrentRoom is harbour_merchant_bank ... that's confusing ... the bank is not in available_rooms, destination is a place name". Base and today answer `harbour_merchant_bank` 6 of 6, scored as a stay. |
| `c61` ×3 | stay: "steps inside the loft room (CurrentRoom chandler_loft); Claire is no known Character" | `chandler_loft` | "Chandler's Loft", "Chandler's Loft Apartment", "The Chandler's Loft" | **(b) a place inside the current Room** (a doorway crossed) | Known. The Persona stood "at the top landing" and the LatestMessage says "You step inside and wipe your boots on the mat". Reasoning: "The current room is chandler_loft, but that's not in available_rooms ... since current room is chandler_loft (the landing/exterior), stepping inside is movement into a new place". The destination is the CurrentRoom's own place, in words; "Chandler's" and "chandler_loft" have different name keys (`chandlers loft` against `chandler loft`). Base and today answer `chandler_loft` 6 of 6, scored as a stay. |

None is (c) (known): no destination above is a place that a Character goes to while the Persona stays; each names a place the Persona itself enters or leaves, and the Characters present in the labels (Lisette, Carla, Jezebel) are with the Persona.

### `quantifier-jev-second`, the 3 extra answers of this ticket's own shipped run (15 wrong in all)

A second, fresh shipped run (same preset, same prompts, see the measurement) got 3 more clear-stay answers wrong, each once. They are the same family:

| Case | CurrentRoom | Destination | Cause | Evidence |
|---|---|---|---|---|
| `c58` ×1 | `anchor_and_fiddle` | "Anchor and Fiddle Quay Street" | **(b) a doorway** | Label note "steps through the low doorway into the Anchor and Fiddle". Reasoning: "that's entering the tavern. In previous message they were outside". The name has extra words, so the key differs. |
| `c11` ×1 | `quay` | "The Harbour Quay" | **(e) CurrentRoom ahead of the story** | Label note "the street gives onto the quay (CurrentRoom quay)". The other two repeats wrote a name I did not read; ticket 15's run wrote "The Quay" 3 of 3, which keys as `quay` and scores as a stay. |
| `c24` ×1 | `marens` | "Maren's Coffee Shop" | **(d) a past move read as now** | Label note "inside Maren's (CurrentRoom marens) with Carla". Reasoning: "They entered the shop in the latest message context — they stepped in ... RecentHistory had 'You step into Maren's'". By the model's own reasoning the step is in the RecentHistory, not in the LatestMessage (I did not check this against the request). |

### `quantifier-issue73` (3 shipped, 1 today, 1 base; all `c25`)

| Version | Answer | Cause | Evidence |
|---|---|---|---|
| shipped ×3 | "Service Corridor" (type "leaving") | **(a) the label is arguable** | Label "Lisette follows him into the corridor; no Room change"; CurrentRoom Master Quarters. Known: the Persona's own Input in the RecentHistory ends "He opened the door and stepped back into the service corridor", and the LatestMessage says "Lisette followed him to the corridor ... She glanced down the corridor toward the stairs, then back at him". The text puts the Persona in the corridor. The owner accepted this on 2026-12-14 ("you could consider that to be another location"). The model's reasoning says it read "the player moved from Master Quarters into the service corridor". Not (c): Lisette is the follower, and the Persona is in the corridor too. |
| today ×1 | `library` (type "leaving") | **(f) something else: a listed Room guessed** | Known: the preset before ticket 15 had no way to name a corridor, so the model chose a map Room. Guessed: the Navigation line "You can go south to return to the library" pulled it there; I did not isolate it. |
| base ×1 | invalid | **(f) something else: no answer** | Known: the answer was cut off (invalid); counted as wrong by the scorer. |

## Comparison of the two sets

| Reading | `second` | `issue73` |
|---|---|---|
| Clear stays | 26 (78 answers) | 27 (81 answers) |
| Clear stays whose CurrentRoom is not a map Room | 8 | 1 (`c24`) |
| Shipped wrong / base wrong | 12 / 3 | 3 / 1 |
| Cases wrong | `c02` (a), `c08` (b), `c25` (e), `c61` (b) | `c25` (a) |
| Cases wrong in base | `c02` | `c25` (once, invalid) |
| Wrong answers inside non-map-CurrentRoom cases | 9 of 12 | 0 of 3 |

Known: the same kind of answer is not wrong on `issue73` because there are almost no cases with a CurrentRoom that is not a map Room (5 of 80 cases against 22 of 84). The one wrong case of `issue73` is of another cause: a label the owner already accepted. Inferred: on `issue73` the cost of ticket 15 is the cost of the option as the owner saw it (a corridor), and on `second` it is mostly a result of how the stored requests were written.

## Which sentence invites the error

- **Known: not "If it is unclear, the player has not moved".** It is in base and today too, and the same cases read as moves there (the answer is the CurrentRoom's id).
- **Inferred: the second off-map bullet** ("If the player moved to a place that is not one of the Rooms in <available_rooms>, set destination to the name of that place, written as plain words ... never as an id with underscores") and the format line `"room_id or place name"`. They tell the model to write a place in words, and "never as an id with underscores" removes the one spelling (`chandler_loft`) that the scorer read as the CurrentRoom. The example "The cab set him down on Salt Lane, outside the chandlery" is an arrival (type "entering"), so an arrival at the place the CurrentRoom names reads like it. I did not isolate which of the two does more.
- **Known: the examples contain no case of the CurrentRoom being the place the Narration names.** The only example near it ("The foyer felt claustrophobic. Carla stood in the doorway." CurrentRoom Front Gates) is a stay in a map Room.

## A prompt change (step 4): `stay1`

**The cause it removes.** (b) and (e): a place that is the CurrentRoom, or a part of it, named as a new place.

**The change** (one bullet, added after "Leave new_room_description out ..." in the instructions; `~/.local/share/chronicler-evidence/jev-quantifier/ticket-06/stay1.json`; no file in `data/` changed):

> - If the place is the CurrentRoom itself, or only a part of it such as a doorway, a corner or the inside of the building it names, the player has not moved: set type to null.

**The build.** `make_versions_fixed.py` of ticket 15's remeasure, with `shipped=data/prompt_presets/quantifier/default.json` and `stay1=stay1.json`. Its assert ran on every case of both sets and both versions and printed (also in `check-output.txt`):

```
CHECK OK quantifier-jev-second: 168 (version, case) prompts; head == assembled(preset), data block unchanged, one <output_format>, one </instructions>, user tail == TODAY_TAIL
CHECK OK quantifier-issue73: 160 (version, case) prompts; head == assembled(preset), data block unchanged, one <output_format>, one </instructions>, user tail == TODAY_TAIL
```

The only difference between the two prompts is that bullet (checked with a diff of the two replaced heads).

**The run.** `python scripts/eval/loop.py run`, Connection `opencode-go-deepseek-v4.1-flash`, `--reasoning-effort low`, `--workers 4`, `--repeats 3`, budgets $0.20 each, versions `shipped` and `stay1` plus the implicit `base`. Trials `second-stay1` and `issue73-stay1`. I ran `shipped` again beside `stay1` so both ran at the same time; ticket 15's old shipped answers are listed as a third row.

**Result** (clear cases; mean over 3 repeats, the range of the repeats in brackets; `measure.py` and `measure-output.txt`):

| Set | Reading | base (this run) | shipped (this run) | shipped (ticket 15's run) | `stay1` |
|---|---|---|---|---|---|
| `second` | Clear stays (78 answers) | 96.2 % (96.2–96.2) | 80.8 % (76.9–84.6) | 84.6 % (84.6–84.6) | **88.5 %** (88.5–88.5) |
| `second` | Clear moves to a map Room (24) | 83.3 % (75.0–100.0) | 70.8 % (62.5–75.0) | 66.7 % (62.5–75.0) | 70.8 % (62.5–75.0) |
| `second` | Clear off-map moves (63) | 47.6 % (38.1–57.1) | 100 % | 100 % | 100 % |
| `second` | Clear moves, both kinds (87) | 57.5 % | 92.0 % (89.7–93.1) | 90.8 % | 92.0 % (89.7–93.1) |
| `second` | Both right, clear (165) | 75.8 % (70.9–81.8) | 86.1 % (85.5–87.3) | 87.3 % (85.5–89.1) | 89.1 % (87.3–90.9) |
| `issue73` | Clear stays (81) | 98.8 % (96.3–100.0) | 96.3 % (96.3–96.3) | 96.3 % | 96.3 % (96.3–96.3) |
| `issue73` | Clear moves to a map Room (18) | 100 % | 100 % | 100 % | 94.4 % (83.3–100.0) |
| `issue73` | Clear off-map moves (24) | 16.7 % (12.5–25.0) | 95.8 % (87.5–100.0) | 95.8 % | **100 %** |
| `issue73` | Both right, clear (123) | 81.3 % (78.0–85.4) | 95.9 % (95.1–97.6) | 95.9 % | 96.7 % (95.1–97.6) |

**Reading (known unless marked).**

- **Off-map moves do not fall.** 63 of 63 on `second` and 24 of 24 on `issue73` (shipped: 63 of 63 and 23 of 24). The fix does not fail the rule.
- **Stays rise on `second`, mostly by noise.** `stay1` is 88.5 % against 80.8 % in the same-time run and 84.6 % in ticket 15's run; pooled over both shipped runs 129 of 156 (82.7 %). The shipped repeat spread is 7.7 points, so the gain of 3.9 to 7.7 points is not beyond it. By case: `c61` goes from 3 wrong to 0 (repeatable, 3.8 points); `c58`, `c11` and `c24` were wrong once each in the new shipped run and never in `stay1` or in ticket 15's run (3 single answers, noise); `c08`, `c25` and `c02` stay wrong in 3 of 3.
- **It does not fix `c08` and `c25`.** `c25`'s reasoning ("The player moved to Harbour Merchant's Bank. Not in available_rooms") never compares the destination to the CurrentRoom; `c08`'s reasoning treats "the room beyond the yellow door" as another place, and `yellow_door` names a door and not a building. Inferred: a sentence cannot teach the model that an unlisted CurrentRoom is the place it is in; the request would have to list it.
- **No change on `issue73` stays**: `c25` (a) stays wrong 3 of 3, as expected for a label that is arguable.
- **Map-Room moves on `issue73`: 17 of 18 for `stay1` against 18 of 18.** One answer (`c62` repeat 3, label library, answered a place off the map): 1 of 18, 5.6 points. Too few to call a loss or noise.
- **Verdict (inferred): do not ship `stay1`.** It removes one cause for one case, the stays figure of the second set stays under base's 96.2 %, and the cause that matters (an unlisted CurrentRoom) is not a thing the prompt can repair.

## What this means for ticket 05 (inferred)

- **Coordinator check (2026-12-15).** Today's engine lists added Rooms in `<available_rooms>` with their names (`src/application/agents/quantifier/utils/orchestration.rs`, known), and since ticket 15 an added Room takes the name the Quantifier wrote. The stored requests of `c25` and `c61` hold the old ids `harbour_merchant_bank` and `chandler_loft`, and shipped's answers differ from them only by a possessive "s" under `name_key` ("harbour merchants bank" against "harbour merchant bank", "chandlers loft" against "chandler loft", known). So in today's engine those 6 answers would most likely match the current Room and read as stays (inferred, not replayed). Only `c08`, whose stored Room is the door `yellow_door`, remains a likely real miss in this family. The second set's stays loss is therefore mostly a property of requests recorded before ticket 15.

- The model does not "move a persona that stays" at random: it reads an arrival at a place as a move, also in base and today. What changed in ticket 15 is that the answer is now a name the engine compares with the Room titles. With the current place listed in `<available_rooms>` (as a real request does for an added Room, known from ticket 15's file) the comparison should succeed; this is not tested.
- A cause that Jev does not share would be an argument for Jev deciding stays. Here the cause is a request-building property (the CurrentRoom is not listed), not a model weakness; Jev would see the same request. Not tested.
- The label of `c02` and `c25` of `issue73` is arguable, so both sets' stays figure carries a floor of about 3 to 4 points that no prompt change removes (inferred).

## Spend

**$0.3592** in `list_cost`, summed over `usage.opencode.list_cost` of all 1476 answers of the two new trials (`second-stay1` $0.1982, `issue73-stay1` $0.1610; no answer lacked the field). The wrong-answer reading reused ticket 15's stored answers and spent nothing. Files: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-06/` (`stays.py`, `analysis.py`, `measure.py`, `stay1.json`, versions files, `check-output.txt`, trials `second-stay1/` and `issue73-stay1/` with `results.md`).

## What I could not verify

- **Whether a real request would still show the 9 answers.** I did not build a variant of the cases with the CurrentRoom listed in `<available_rooms>`; "with the place listed the model would write its title" is a guess.
- **That the engine moved the Persona to the bank on `c60`'s answer** (the cause of `c25`). I read only the two requests and the sequence of the call numbers 70 and 72 of one pack; the Cycle structure of the pack I did not open.
- **Which of the two off-map sentences (the "plain words" bullet or the format line) does more.** I tested only one added bullet.
- **The `c02` label.** I judged it arguable by the set's own rule; I did not ask a second reader.
- **Real play.** All figures are replays of stored requests with one model and one reasoning effort; the second set was selected while seeing the engine's answers (see its file).
- **`stay1`'s effect on the 3 repeats of `c62`'s miss** (one answer on `issue73`): too few answers to say.
