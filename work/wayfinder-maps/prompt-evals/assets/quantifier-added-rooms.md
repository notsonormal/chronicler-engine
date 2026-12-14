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
- The name key drops apostrophes (`'` and `’`) and turns every other character that is no letter or digit into a space, so `Parsonage-Kitchen`, `parsonage/kitchen` and `Parsonage_Kitchen.` all key as `parsonage kitchen`, and `Lisette's Room` keys as `lisettes room`. Ticket 04 said "punctuation ignored" so that a return finds the same Room under another spelling. A first build deleted punctuation, which merged the words of `Parsonage-Kitchen` into `parsonagekitchen` and missed the Room. The owner's review replaced that rule.
- The stored key of the added Rooms stays `dynamic_rooms` (`#[serde(rename)]`), as `npcs_in_area` stays for the Characters present, so stored Games load and the existing test that the stored keys do not change still holds. The ticket asked for an alias; a rename loads the same Games and also keeps what a Swipe writes readable by the older engine.

## Measurement

Connection `opencode-go-deepseek-v4.1-flash`, reasoning low, 3 repeats on `quantifier-issue73` (80 cases), 5 repeats on the new `quantifier-added-room-returns` (12 cases). Versions: `base` is the preset text stored in the issue 73 cases, `today` is `quantifier/default.json` on main, `rewrite1` is this branch. The scoring rule is issue 73's, with the engine's lookup: a destination counts as a Room when its id, or its name key, is a Room of the request (`scripts/eval/quantifier.py`, `name_key` and `named_room`, a port of `added_rooms.rs` with its own tests). Evidence: `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/` (`issue73-v1/`, `returns-v1/`, the generators).

### issue 73, clear cases (720 answers, $0.19)

| Reading | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Movement right, clear cases | 85.4 (82.9–87.8) | 85.4 (82.9–87.8) | **95.1** (95.1–95.1) |
| Both right, clear cases | 85.4 (82.9–87.8) | 84.6 (80.5–87.8) | **94.3** (92.7–95.1) |
| Characters exact, clear cases | 98.4 | 97.6 | 98.4 |
| Movement right, clear cases where the Persona moves | 59.5 (57.1–64.3) | 64.3 (50.0–71.4) | **95.2** (92.9–100.0) |
| Movement right, clear cases where the Persona stays | 98.8 (96.3–100.0) | 96.3 (92.6–100.0) | 95.1 (92.6–96.3) |
| Movement right, ambiguous cases | 91.5 | 91.5 | 94.9 |

Split by the label of the case (`tmp/breakdown.py` in the evidence folder; 8 off-map cases × 3 repeats = 24 answers, 27 stay cases × 3 = 81, 6 map-Room cases × 3 = 18):

| Label | `base` | `today` | `rewrite1` |
|---|---|---|---|
| Off the map | 7/24 (29.2 %) | 9/24 (37.5 %) | **22/24 (91.7 %)** |
| Stay | 80/81 (98.8 %) | 78/81 (96.3 %) | 77/81 (95.1 %) |
| Map Room | 18/18 | 18/18 | 18/18 |

Off-map answers that name a place: 0 of 25 names of `rewrite1` carry an underscore, against 6 of 9 for `today` and 6 of 7 for `base`. Every `rewrite1` off-map answer carries a description (25 of 25); `today` and `base` carry none, as they are not asked.

### Passing rule of the ticket

- **Off-map moves rise well above 0–5 %:** yes, 29–38 % → 91.7 %. (Today's preset scores more than 0–5 % here because the scorer now accepts a name or a spelling of an id as the Room, as the engine does.)
- **Stays do not fall beyond the repeat spread:** met, narrowly. `rewrite1` is 3.7 points under `base` and 1.2 under `today`; the spread of `base` and `rewrite1` is 3.7 and 7.4 for `today`. The ticket's "98–100 % today" does not reproduce on this run: `today` reads 96.3 % (92.6–100.0). One case, `c25` ("Lisette follows him into the corridor; no Room change"), gives 3 of 3 off-map answers ("Service Corridor") in `rewrite1`, 2 of 3 wrong answers in `today` (other Rooms) and 1 of 3 in `base`. The label is a stay by the issue 73 reading. A corridor that is not in the Room list is the kind of place the new sentence asks for, so this is the price of the option and the sort of case a later Room list or a second reading could settle. `c07` (an off-map case) is still read as a stay 2 of 3 times, as in `today`.
- **Return cases find the existing Room:** 12 cases (10 returns to an added Room, 4 of them spelled another way in the Narration, 2 stays), 5 repeats, 180 answers, $0.02: 100 % right in all three versions. This does not separate the versions, because the Room list now holds the added Rooms for all of them. It shows that the model picks the listed id when the place is there, and the engine's tests cover the name lookup (`added_rooms_tests.rs`).
- Invalid answers: 4 in `rewrite1`, 3 in `today`, 2 in `base` of 240 each (cut off at 2048 reasoning tokens).

### Real off-map answers of `rewrite1`

Ten read by hand (random draw of the 25): `Parsonage Kitchen`, `Wine Cellar Strongroom`, `Harbour Alley`, `East Strongroom`, `Registry Steps`, `Wick Street Almshouse Day Room`, `Salt Lane Chandlery` (twice), `King Street`, plus one miss. All names read as a place on a map. Three descriptions:

- `Salt Lane Chandlery`: "A narrow chandlery under a weathered sign, smelling of rope and tar, with coils of line and dark barrels crowded behind a counter worn pale by decades of hands."
- `Registry Steps`: "Broad worn stone steps descending from a soot-darkened doorway to a cobbled street, where harbour fog drifts past the early-lit lamps and the wind smells of coal smoke and salt."
- `Wick Street Almshouse Day Room`: "A low-ceilinged room that smells of coal smoke and boiled cabbage, its flagstones scuffed and a squat iron stove ticking in the corner. A tin cup and a few worn chairs are the only comforts in it."

Across all 50 descriptions that `rewrite1` wrote (median 30 words, longest 49): none names a Character and none runs past two sentences. A few carry ambient motion ("a gull cries somewhere overhead"); none carries an event.

### Notes on the measurement

- The smoke run before the final case set ($0.017) used a first version of `r12` that ended "He turned back toward the house", which two versions read as a move. That is a defect of the case, not of a preset, so the case was rewritten before any measured run and its folder kept as `smoke-returns-v1-before-r12-fix/`.
- Total model spend: about $0.23 of the $1.00 allowed.
