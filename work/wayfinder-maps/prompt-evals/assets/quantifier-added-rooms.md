# The Quantifier names added Rooms (ticket 15)

[Build added Rooms on the Quantifier](../issues/15-build-added-rooms-on-the-quantifier.md) builds the decisions of [ticket 04](../issues/04-moves-off-the-map.md). This file gives the reason for each sentence that changed in `data/prompt_presets/quantifier/default.json` and records the measurement.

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

Connection `opencode-go-deepseek-v4.1-flash`, reasoning low, 3 repeats on `quantifier-issue73` (80 cases), 5 repeats on the new `quantifier-added-room-returns` (12 cases). Versions: `base` is the preset text stored in the issue 73 cases, `today` is `quantifier/default.json` on main, `rewrite1` is this branch. The scoring rule is issue 73's, with the engine's lookup: a destination counts as a Room when its id, or its name key, is a Room of the request (`scripts/eval/quantifier.py`, `name_key` and `named_room`, a port of `added_rooms.rs` with its own tests). Evidence: `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/` (`issue73-v1/`, `returns-v1/`, the generators).

### issue 73 (80 cases, 720 answers, $0.19)

| Reading | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Movement right, clear cases | 85.4 (82.9–87.8) | 85.4 (82.9–87.8) | **95.1** (95.1–95.1) |
| Both right, clear cases | 85.4 (82.9–87.8) | 84.6 (80.5–87.8) | **94.3** (92.7–95.1) |
| Characters exact, clear cases | 98.4 | 97.6 | 98.4 |
| Movement right, clear cases where the Persona moves | 59.5 (57.1–64.3) | 64.3 (50.0–71.4) | **95.2** (92.9–100.0) |
| Movement right, clear cases where the Persona stays | 98.8 (96.3–100.0) | 96.3 (92.6–100.0) | 95.1 (92.6–96.3) |
| Movement right, ambiguous cases | 91.5 | 91.5 | 94.9 |

Split by the label of the case (`breakdown.py` in the evidence folder; 8 off-map cases × 3 repeats = 24 answers, 27 stay cases × 3 = 81, 6 map-Room cases × 3 = 18):

| Label | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Off the map | 7/24 (29.2 %) | 9/24 (37.5 %) | **22/24 (91.7 %)** |
| Stay | 80/81 (98.8 %) | 78/81 (96.3 %) | 77/81 (95.1 %) |
| Map Room | 18/18 | 18/18 | 18/18 |

Off-map answers that name a place: 0 of 25 names of `rewrite1` carry an underscore, against 6 of 9 for `today` and 6 of 7 for `base`. Every `rewrite1` off-map answer carries a description (25 of 25); `today` and `base` carry none, as they are not asked.

### Passing rule of the ticket

**Not all of it is met. The stays rule is not met as the ticket wrote it. The owner accepted the trade on 2026-12-14, because the `c25` reading is defensible as another location.**

- **Stays must not fall beyond the repeat spread (98–100 % today): NOT met.** The ticket names 98–100 % for today's preset. On this run `today` read 96.3 % (92.6 / 100.0 / 96.3) and `base` read 98.8 % (100.0 / 96.3 / 100.0). The rewrite reads 95.1 % (96.3 / 92.6 / 96.3 per repeat), at or under every repeat of `base`, and its best repeat only equals the worst repeat of `base`. Most of the loss is `c25` ("Lisette follows him into the corridor; no Room change", labelled a stay): the rewrite answers "Service Corridor" as a new place in 3 of 3 runs. That is a repeatable reading, not noise. `today` gets `c25` wrong 2 of 3 times (other Rooms) and `base` 1 of 3. A corridor that is not in the Room list is the kind of place the new sentence asks for, so this is the price of the option, and the label could be debated. The loss is 3.7 points against `base` and 1.2 against `today`. The owner accepted this on 2026-12-14: "That's probably fine? I mean in principle you could consider that to be another location?"
- **Off-map moves rise well above 0–5 %: met, against a different baseline.** The ticket's "0–5 %" came from the old scorer, which counted only an exact Room id as a Room. Under the name-key scorer of this ticket (`scripts/eval/quantifier.py`, the engine's lookup), today's preset reads 29–38 %, and the rewrite's 91.7 % is measured against that, not against 0–5 %.
- **Return cases find the existing Room:** 12 cases (10 returns to an added Room, 4 of them spelled another way in the Narration, 2 stays), 5 repeats, 180 answers, $0.02: 100 % right in all three versions. These cases show that the model picks a listed id when the place is in the Room list. They do not test the name lookup, because the answer carries the listed id or a spelling the scorer already accepts. Only `added_rooms_tests.rs` tests the name lookup.
- Invalid answers: 4 in `rewrite1`, 3 in `today`, 2 in `base` of 240 each (cut off at 2048 reasoning tokens).

### Two extensions the ticket did not name

- An empty or blank destination is ignored: the answer counts as no movement, in the engine and in the scorer.
- The name key also matches a loose spelling of a Room's id, not only of its name, so `Parsonage_Kitchen` finds the Room with the id `parsonage_kitchen`.

### Real off-map answers of `rewrite1`

Ten read by hand (random draw of the 25): `Parsonage Kitchen`, `Wine Cellar Strongroom`, `Harbour Alley`, `East Strongroom`, `Registry Steps`, `Wick Street Almshouse Day Room`, `Salt Lane Chandlery` (twice), `King Street`, plus one miss: `c07` (a case labelled off the map, the Guildhall and Pell Street), where the model answered `"movement": {"type": null}`, a stay, as it did in 2 of 3 runs. All nine names read as a place on a map. Three descriptions:

- `Salt Lane Chandlery`: "A narrow chandlery under a weathered sign, smelling of rope and tar, with coils of line and dark barrels crowded behind a counter worn pale by decades of hands."
- `Registry Steps`: "Broad worn stone steps descending from a soot-darkened doorway to a cobbled street, where harbour fog drifts past the early-lit lamps and the wind smells of coal smoke and salt."
- `Wick Street Almshouse Day Room`: "A low-ceilinged room that smells of coal smoke and boiled cabbage, its flagstones scuffed and a squat iron stove ticking in the corner. A tin cup and a few worn chairs are the only comforts in it."

The 50 descriptions that `rewrite1` wrote cover all 80 cases, ambiguous ones too, and 25 of them come from clear cases. Across all 50 (median 30 words, longest 49): none names a Character and none runs past two sentences. A few carry ambient motion ("a gull cries somewhere overhead"); none carries an event.

### Notes on the measurement

- The smoke run before the final case set ($0.017) used a first version of `r12` that ended "He turned back toward the house", which two versions read as a move. That is a defect of the case, not of a preset, so the case was rewritten before any measured run and its folder kept as `smoke-returns-v1-before-r12-fix/`.
- Total model spend: about $0.23 of the $1.00 allowed.
