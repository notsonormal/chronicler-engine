# The Quantifier names added Rooms (ticket 15)

[Build added Rooms on the Quantifier](../issues/15-build-added-rooms-on-the-quantifier.md) builds the decisions of [ticket 04](../issues/04-moves-off-the-map.md). This file gives the reason for each sentence that changed in `data/prompt_presets/quantifier/default.json` and records the measurement.

## Correction (2026-12-15)

**What was wrong.** The measured prompts of `today` and `rewrite1` were built wrongly. `make_versions.py` replaced only the text before the *first* `<available_character_ids>`, which sits inside the old rules, so each of those two prompts held the new preset followed by a stale copy of the old rules: two `</instructions>` and two `<output_format>`, the second one without "or place name". `base` was not affected, because it sends the stored request unchanged. A spec review of jev-quantifier ticket 03 found it. **The shipped preset file (`data/prompt_presets/quantifier/default.json`) and the engine were never affected**; only this measurement was. The Measurement section and its tables below are the corrected re-run (builder fixed, checked on every case, evidence in `remeasure/`). What changed is in the table of old and new numbers, two paragraphs down. The conclusion that the rewrite lifts off-map moves holds and grows; the stays figure moves from 95.1 % to 96.3 %, inside the repeat spread, and its cause is the same case, `c25`.

**The fix.** The new builder replaces everything before the Rooms and Characters data block (the last `<available_character_ids>` that starts a line) and asserts, for every case of every set and version, that the text up to the data block equals the rendered preset exactly, that the data block is unchanged, and that `<output_format>` and `</instructions>` each appear once. A negative control on the old versions file shows 2 and 2. Output: `remeasure/check-output.txt`, `remeasure/negative-control-output.txt`.

**Old and new numbers** (issue 73, 3 repeats, `rewrite1` / `today` / `base`; the `base` column changes only by sampling, since its prompt was right):

| Reading | `rewrite1` old → new | `today` old → new | `base` old → new |
|---|---|---|---|
| Movement right, clear cases | 95.1 → **96.7** | 85.4 → 82.9 | 85.4 → 82.9 |
| Both right, clear cases | 94.3 → 95.9 | 84.6 → 82.9 | 85.4 → 82.9 |
| Characters exact, clear cases | 98.4 → 99.2 | 97.6 → 99.2 | 98.4 → 98.4 |
| Movement, clear cases where the Persona moves | 95.2 → 97.6 | 64.3 → 52.4 | 59.5 → 52.4 |
| Movement, clear cases where the Persona stays | 95.1 → **96.3** | 96.3 → 98.8 | 98.8 → 98.8 |
| Movement, ambiguous cases | 94.9 → 97.4 | 91.5 → 94.0 | 91.5 → 94.0 |
| Off the map (24 answers) | 91.7 → **95.8 %** (22 → 23) | 37.5 → **16.7 %** | 29.2 → **16.7 %** |
| Names with an underscore | 0/25 → 0/26 | 6/9 → 3/4 | 6/7 → 3/4 |
| Off-map answers with a description | 25/25 → 26/26 | 0/9 → 0/4 | 0/7 → 0/4 |
| Invalid answers (of 240) | 4 → 0 | 3 → 1 | 2 → 1 |
| Return cases (12 cases, 5 repeats) | 100 % → 100 % | 100 % → 100 % | 100 % → 100 % |

The repeat spreads overlap on most rows, so a change of 2 points or less between old and new is not a difference. Two changes matter. The baseline of the off-map rise is lower: `today` and `base` read 16.7 % off the map (4 of 24 each), not 29–38 %, so the rise is 16.7 % → 95.8 %. And `today` now reads the same as `base` on every movement row (82.9 % clear movement, 52.4 % where the Persona moves); in the first run its prompt was the old preset followed by a second, stale copy of the old rules, and it read differently from `base` (guessed: the stale copy is the reason; I did not isolate it).

**Stays.** The owner accepted a stays result of 95.1 % on 2026-12-14. The corrected `rewrite1` reads 96.3 % (96.3 / 96.3 / 96.3), 1.2 points higher, which is inside the repeat spread (3.7 points for `base`, 0.0 for `rewrite1`), and all 3 misses are `c25` as before. The acceptance was given for 95.1 %; it does not cover 96.3 % by itself, and the owner has not seen the new figure. The ticket's band of 98–100 % is still not met, and the fall of 2.5 points against `base` is inside `base`'s spread of 3.7.

**A second set, for the owner (known, measured in jev-quantifier ticket 03).** On `quantifier-jev-second` (84 cases, 26 clear stays, 3 repeats, same Connection and effort) `rewrite1` reads 84.6 % on the clear stays against 96.2 % for `base`, a loss of 11.6 points (12 of 78 stay answers wrong against 3; `c02`, `c08`, `c25` and `c61` are wrong in 3 of 3 repeats); clear-case movement is 87.9 % against 75.8 %, and off-map moves 100 % against 49.2 %. So the stays cost is larger on that set than on issue 73. Not part of this ticket's pass rule.

## What changed in the preset

Everything else in the preset stays as it was.

| Field | Sentence | Reason |
|---|---|---|
| instructions | "If the player moved to a Room in <available_rooms>, set destination to that Room's id." | Names the one case that worked before, so the next two sentences read as exceptions to it. |
| instructions | "If the player moved to a place that is not one of the Rooms in <available_rooms>, set destination to the name of that place, written as plain words like a place on a map ("Salt Lane Chandlery"), never as an id with underscores." | The off-map option itself. Ticket 01: every version was right 0–5 % of the time on the 8 off-map cases of issue 73. Ticket 12: with an "off the map" line, 6 of 19 names looked like ids (`parsonage_kitchen`). The engine now reads a name, so an id-shaped name only costs a worse Room title. |
| instructions | "Also set new_room_description to one or two sentences about the place itself: how it looks, with no Characters and no events." | The engine has nothing else to show for a new Room. "No Characters, no events" keeps a description true after the next Cycle, because the Room is described once and kept. |
| instructions | "Leave new_room_description out when destination is a Room in <available_rooms>." | The engine reads the description only for a destination that matches no Room. Saying so keeps the answer short for the common move. |
| instructions | One example: "The cab set him down on Salt Lane, outside the chandlery." with a name and a description. | One example of a new place, as the ticket asks. The other examples stay moves and stays on the map. |
| output_format | `"destination": "room_id or place name"` | The format line must allow the name, or it contradicts the rule. `new_room_description` is not in the format line because it only appears for a new place. |

## What the engine does with the answer

- The parser reads `new_room_description` beside the destination. A legacy list form needs the third element (serde reads a struct from a list in full).
- `attempt_movement` looks the destination up in the map Rooms and the added Rooms of the Swipe state. A match is by id, else by name key: lower case, apostrophes dropped, any other character that is no letter or digit read as a space, a leading "the" dropped when other words follow. On a match the player moves there. On no match the engine makes an added Room `added_<slug of the name>` (a number on a clash), titled with the name, described by `new_room_description` or by the old placeholder when the answer has none.
- The Room list the Quantifier sees holds the map Rooms and then the added Rooms in id order.
- The name key drops apostrophes (`'` and `’`) and turns every other character that is no letter or digit into a space, so `Parsonage-Kitchen`, `parsonage/kitchen` and `Parsonage_Kitchen.` all key as `parsonage kitchen`, and `Lisette's Room` keys as `lisettes room`. A letter or digit is a Unicode general category L or N character; a combining mark (category M) joins its letter like an apostrophe. The engine and the eval scorer share one fixture, `scripts/tests/fixtures/eval/added_room_name_keys.jsonl`, and both tests read it. No normalisation runs, so a composed and a decomposed spelling of `é` key differently. Ticket 04 said "punctuation ignored" so that a return finds the same Room under another spelling. A first build deleted punctuation, which merged the words of `Parsonage-Kitchen` into `parsonagekitchen` and missed the Room. The owner's review replaced that rule.
- The stored key of the added Rooms stays `dynamic_rooms` (`#[serde(rename)]`), as `npcs_in_area` stays for the Characters present, so stored Games load and the existing test that the stored keys do not change still holds. The ticket asked for an alias; a rename loads the same Games and also keeps what a Swipe writes readable by the older engine.

## Measurement

Connection `opencode-go-deepseek-v4.1-flash`, reasoning low, 3 repeats on `quantifier-issue73` (80 cases), 5 repeats on the new `quantifier-added-room-returns` (12 cases). Versions: `base` is the preset text stored in the issue 73 cases, `today` is `quantifier/default.json` before this ticket (`git:4e2625a6^`), `rewrite1` is this branch's `default.json`. Both builds replace everything before the Rooms and Characters data block (see the Correction). The scoring rule is issue 73's, with the engine's lookup: a destination counts as a Room when its id, or its name key, is a Room of the request (`scripts/eval/quantifier.py`, `name_key` and `named_room`, a port of `added_rooms.rs` with its own tests). Evidence of the corrected run: `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/remeasure/` (`issue73-fixed/`, `returns-fixed/`, `make_versions_fixed.py`, `check-output.txt`, `breakdown.py`). The first run, with the defective builder, is kept beside it in `issue73-v1/` and `returns-v1/` and is not used.

### issue 73 (80 cases, 720 answers, $0.17; corrected run)

| Reading | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Movement right, clear cases | 82.9 (80.5–87.8) | 82.9 (80.5–85.4) | **96.7** (95.1–97.6) |
| Both right, clear cases | 82.9 (80.5–87.8) | 82.9 (80.5–85.4) | **95.9** (95.1–97.6) |
| Characters exact, clear cases | 98.4 (97.6–100.0) | 99.2 (97.6–100.0) | 99.2 (97.6–100.0) |
| Movement right, clear cases where the Persona moves | 52.4 (42.9–64.3) | 52.4 (50.0–57.1) | **97.6** (92.9–100.0) |
| Movement right, clear cases where the Persona stays | 98.8 (96.3–100.0) | 98.8 (96.3–100.0) | 96.3 (96.3–96.3) |
| Movement right, ambiguous cases | 94.0 (92.3–94.9) | 94.0 (92.3–94.9) | 97.4 (97.4–97.4) |

Split by the label of the case (`breakdown.py` in the evidence folder; 8 off-map cases × 3 repeats = 24 answers, 27 stay cases × 3 = 81, 6 map-Room cases × 3 = 18):

| Label | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Off the map | 4/24 (16.7 %) | 4/24 (16.7 %) | **23/24 (95.8 %)** |
| Stay | 80/81 (98.8 %) | 80/81 (98.8 %) | 78/81 (96.3 %) |
| Map Room | 18/18 | 18/18 | 18/18 |

Off-map answers that name a place: 0 of 26 names of `rewrite1` carry an underscore, against 3 of 4 for `today` and 3 of 4 for `base` (few, because the old preset rarely names a place at all). Every `rewrite1` off-map answer carries a description (26 of 26); `today` and `base` carry none, as they are not asked.

### Passing rule of the ticket

**Not all of it is met. The stays rule is not met as the ticket wrote it (96.3 % against 98–100 %). The owner accepted a result of 95.1 % on 2026-12-14, because the `c25` reading is defensible as another location; the corrected figure is 96.3 %, inside the repeat spread of 95.1 %, and the acceptance is not restated as covering it (see the Correction).**

- **Stays must not fall beyond the repeat spread (98–100 % today): NOT met as written.** The ticket names 98–100 % for today's preset. On the corrected run `today` and `base` both read 98.8 % (`today` 96.3 / 100.0 / 100.0, `base` 100.0 / 100.0 / 96.3 per repeat). The rewrite reads 96.3 % (96.3 / 96.3 / 96.3), 2.5 points under `base`, which is inside `base`'s repeat spread of 3.7 points, but under the ticket's band. All 3 misses are `c25` ("Lisette follows him into the corridor; no Room change", labelled a stay): the rewrite answers "Service Corridor" as a new place in 3 of 3 runs. That is a repeatable reading, not noise. `today` gets `c25` wrong 1 of 3 times (the library) and `base` once with an invalid answer. A corridor that is not in the Room list is the kind of place the new sentence asks for, so this is the price of the option, and the label could be debated. The owner accepted the first run's 95.1 % on 2026-12-14: "That's probably fine? I mean in principle you could consider that to be another location?" The new 96.3 % differs from 95.1 % by 1.2 points, less than the spread, with the same cause; the acceptance is recorded for 95.1 %, and I do not restate it as covering 96.3 %.
- **Off-map moves rise well above 0–5 %: met, against a different baseline.** The ticket's "0–5 %" came from the old scorer, which counted only an exact Room id as a Room. Under the name-key scorer of this ticket (`scripts/eval/quantifier.py`, the engine's lookup), today's preset reads 16.7 % (4 of 24, both `today` and `base`; 29–38 % in the first run), and the rewrite's 95.8 % is measured against that, not against 0–5 %.
- **Return cases find the existing Room:** 12 cases (10 returns to an added Room, 4 of them spelled another way in the Narration, 2 stays), 5 repeats, 180 answers, $0.02 (corrected run: $0.018): 100 % right in all three versions, in both runs. These cases show that the model picks a listed id when the place is in the Room list. They do not test the name lookup, because the answer carries the listed id or a spelling the scorer already accepts. Only `added_rooms_tests.rs` tests the name lookup.
- Invalid answers: 0 in `rewrite1`, 1 in `today`, 1 in `base` of 240 each (cut off at 2048 reasoning tokens); the first run had 4, 3 and 2.

### Two extensions the ticket did not name

- An empty or blank destination is ignored: the answer counts as no movement, in the engine and in the scorer.
- The name key also matches a loose spelling of a Room's id, not only of its name, so `Parsonage_Kitchen` finds the Room with the id `parsonage_kitchen`.

### Real off-map answers of `rewrite1` (first run, read by hand; the corrected run's names are listed below)

Ten read by hand (random draw of the 25 of the first run): `Parsonage Kitchen`, `Wine Cellar Strongroom`, `Harbour Alley`, `East Strongroom`, `Registry Steps`, `Wick Street Almshouse Day Room`, `Salt Lane Chandlery` (twice), `King Street`, plus one miss: `c07` (a case labelled off the map, the Guildhall and Pell Street), where the model answered `"movement": {"type": null}`, a stay, as it did in 2 of 3 runs (1 of 3 in the corrected run). All nine names read as a place on a map. Three descriptions:

- `Salt Lane Chandlery`: "A narrow chandlery under a weathered sign, smelling of rope and tar, with coils of line and dark barrels crowded behind a counter worn pale by decades of hands."
- `Registry Steps`: "Broad worn stone steps descending from a soot-darkened doorway to a cobbled street, where harbour fog drifts past the early-lit lamps and the wind smells of coal smoke and salt."
- `Wick Street Almshouse Day Room`: "A low-ceilinged room that smells of coal smoke and boiled cabbage, its flagstones scuffed and a squat iron stove ticking in the corner. A tin cup and a few worn chairs are the only comforts in it."

In the corrected run `rewrite1` wrote 51 descriptions, 26 of them from clear cases (`remeasure/descriptions.py`). Across all 51 (median 37 words, longest 53): none runs past two sentences and none repeats a Character or Room name from the request (a first-word match, not a reading). I did not re-read the 51 for events; the first run's reading (a few ambient motions, no event) was of the first run's 50. The ten names the corrected run's breakdown printed read as places on a map: Parsonage Kitchen, East Strongroom (twice), Harbour Alley Yard, Registry Steps, Wick Street Almshouse Day Room, Salt Lane Chandlery (twice), King Street, Guildhall Steps Pell Street.

### Notes on the measurement

- The smoke run before the final case set ($0.017) used a first version of `r12` that ended "He turned back toward the house", which two versions read as a move. That is a defect of the case, not of a preset, so the case was rewritten before any measured run and its folder kept as `smoke-returns-v1-before-r12-fix/`.
- Total model spend: about $0.23 of the $1.00 allowed for the first run, and $0.18 for the corrected re-run of issue 73 and the return cases (`remeasure/`).
