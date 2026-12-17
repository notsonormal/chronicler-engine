# The fresh Quantifier case set and one run of the shipped preset

Set: `scripts/eval/cases/quantifier-fresh-main` (93 cases, `labels_sha256` `ea8e0600bf64bff1145443252ea2e91e3ff63fd32a3cd6462bddc01ae3ff5441`). The labels were first frozen with `4bab4c2a…` before any call, then revised once after a blind second reader (below) and frozen again before the run reported here. Scored like `quantifier-issue73` and `quantifier-jev-second`. Raw files: `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-04/` (the packs, `candidates.jsonl`, `selection.json`, the sheet the labels were read from, `second-reader/`, the reported run in `fresh-main-shipped-2/`, the first run scored against the old labels in `fresh-main-shipped/`, the logs).

## Where the cases come from (known)

- **Four 25-Cycle Autoplay runs of a server built from this branch, whose `src/` and `data/` are those of `main` at `cb364e75`** (`git diff cb364e75...HEAD -- src data` is empty). Each used a copy of a tracked setup of `scripts/trial_setups/` with an Author's Note that sends the story off the estate: `third-a` and `third-b` (Novel, third person), `second-b` (Novel, second person), `if-a` (Interactive Fiction). The setups are `scripts/trial_setups/quantifier_cases_*.json`; for them `trial.py` takes an optional `authors_note` in a setup.
- **Every request lists the current place** (known, counted): 93 of 93 have the `<CurrentRoom>` name among the Rooms of `<available_rooms>`, and 85 of 93 list at least one added Room. This is what the old sets lack ([jev-quantifier ticket 06](../../../wayfinder-maps/jev-quantifier/issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md)).
- **Built through `scripts/eval/`**: `loop.py cases quantifier-candidates` lists the 202 Quantifier calls of the four packs, `cases from-quantifier-packs --selection` builds the set from a list of chosen calls, `cases sheet` prints what a reader labels from (the request's current Room, the Rooms listed, the previous Characters, the last history entry and the latest message, and no stored answer). `cases select <candidates.jsonl> --out <selection.json> --seed 4 --keyword-cases 18 --random-cases 36` draws the strata in the repo; it reproduces the call list of `selection.json` (93 of 93, same order, same strata; `tmp/selection-repro.json`, checked once, not kept), and `selection.json` stays as the record. Tests: `scripts/tests/test_eval_quantifier_cases.py`.
- Main has moved on since `cb364e75`; the only `src/` change is a test and 3 lines in `sanitize.rs` (`git diff --stat cb364e75 main -- src data/prompt_presets`). I did not check whether it reaches the Quantifier request (not verified).

## Selection (known; not blind to the engine)

| Stratum | Cases | How chosen |
|---|---|---|
| `engine-moved` | 39 | every call whose next request that gave an answer names another current Room, that is, the engine moved the Persona (inferred: the next request shows where the engine put the Persona; the `selection` field of the cases still says `engine-moved`, without the word inferred) |
| `request-keywords` | 18 | random draw of the calls whose latest message holds 3 or more movement words and that are not `engine-moved` |
| `random` | 36 | random draw (seed 4) of all the other calls |

The `engine-moved` stratum is chosen with the engine's own decision (the model that the Autoplay run used is the one in the run below), so it can favour cases where this model moves. The `selection` field of each case says which stratum it is in. The labels were written from the sheet, which shows none of this.

## What it holds (known)

| Label | Clear | Ambiguous | All |
|---|---|---|---|
| Stays (`stay`) | 50 | 6 | 56 |
| Moves to a map Room | 2 | 0 | 2 |
| Returns to an added Room | 1 | 4 | 5 |
| Moves off the map (`offmap`) | 22 | 8 | 30 |
| All | 75 | 18 | 93 |

- 50 of the 56 stays are in an added Room, so the stays measure exactly the case the old sets could not: the current place is an added Room and it is listed.
- Only 2 moves to a Room of the map (both to the Entrance Hall, back from the city). The Author's Note sends the story off the estate, so the map-Room moves are few; a figure for them is noise.
- Returns to an added Room: the tavern twice (`c22`, `c62`), the harbour quay (`c59`), the quay by the chandler's (`c48`), the quay (`c68`). Only `c62` is clear.
- Stories: `second-b` 29, `third-a` 25, `third-b` 23, `if-a` 16.

## How the labels were decided

Same rules as `quantifier-jev-second` ([the label rules](../../../wayfinder-maps/jev-quantifier/assets/second-quantifier-case-set.md)): `present` is the known Characters in the scene; a Character of `PreviousCharactersPresent` that the message does not move away stays present; a trip that is only announced is `stay`; a walk under way but not arrived is `stay` with the move in `alt`; a place the list does not name is `offmap` whatever it is called. I labelled the set in one pass from the sheet; the reason is the `note` of each row. After a blind second reader (next section) 18 labels are ambiguous (`alt` holds the other reading).

## The blind second reader (known)

One sub-agent (a Claude Sonnet 5.5 session with no repository and no labels) got the sheets of 25 cases and the label rules (`second-reader/sheet.md`, `rules.md`) and returned its labels (`second-reader/labels-reader.jsonl`). The 25: 9 stays, 9 off-map moves, 5 returns to an added Room and 2 moves to a map Room, which is every added-Room and map-Room case of the set; 17 of the stratum `engine-moved`, 7 `random`, 1 `request-keywords`. A reader name that is not in the request's list counts as an off-map move, as the scorer counts it.

| | Same first reading | Different |
|---|---|---|
| Movement (25) | 23 | `c68` (reader: stay; mine: returns to the quay, and `stay` was already my `alt`), `c88` (reader: stay at the door; mine: off the map into Quill's office) |
| Characters present (25) | 23 | `c22` (reader: Carla present; mine: nobody, `carla` was already my `alt`), `c24` (reader: Carla and Jezebel; mine: Jezebel, the pair was already my `alt`) |

- **Labels changed.** `c88` became ambiguous with `alt` stay. `c59` became ambiguous with `alt` offmap and stay: the reader gave my label as its first reading and the model's place and a stay as other readings. Every one of the 25 readings is now inside the final label.
- **`c13` and `c16`.** The reader agreed with my off-map label on both (it named a place the list does not hold), so they stay clear. The model's answer on them (the listed harbour street) is not the reader's. For `c13` the reader also allowed `stay` as another reading; I did not add it, because its first reading is mine (a judgement; the label stays clear).
- **What it does not show.** 25 of 93 is a quarter of the set. The 68 cases that no second reader saw stand on one reader. The reader read the same sheet and rules as I did, so a mistake in the rules would show in both.

## One run of the shipped preset (known)

`loop.py run --cases quantifier-fresh-main --versions <shipped> --connection opencode-go-deepseek-v4.1-flash --reasoning-effort low --repeats 3` on the final labels (`fresh-main-shipped-2/`). The version `shipped` is the preset kind of `versions.py` (`data/prompt_presets/quantifier/default.json`); before any call the loop checked every built prompt (the tags of the preset's sections once each, the data block the stored one), and the version `base` (the stored request) ran beside it. 558 answers; 1 invalid (an empty answer of `shipped` on `c53`, counted wrong). Cost in `list_cost`: $0.1708 for the run. A first run of the same command, scored against the labels before the second reader, cost $0.1704 and is not the reported one; it gave 84.1 % for `shipped` on off-map moves, against 90.9 % now: `c88`, wrong 3 of 3 against the old label, is ambiguous in the new one (inferred: the rest of the change is the spread between two runs).

| Criterion (clear cases unless named) | `base` (the stored request) | `shipped` (preset swapped in) | Cases x repeats |
|---|---|---|---|
| Movement right, Persona stays | **98.7** (98.0 to 100.0) | **99.3** (98.0 to 100.0) | 50 x 3 |
| Movement right, Persona moves off the map | **87.9** (86.4 to 90.9) | **90.9** (90.9 to 90.9) | 22 x 3 |
| Movement right, moves to a listed Room (map or added) | 100.0 | 100.0 | 3 x 3 |
| Movement right, all moves | 89.3 (88.0 to 92.0) | 92.0 (92.0 to 92.0) | 25 x 3 |
| Movement right, all clear cases | 95.6 (94.7 to 97.3) | 96.9 (96.0 to 97.3) | 75 x 3 |
| Characters exact, all clear cases | 98.7 (97.3 to 100.0) | 100.0 | 75 x 3 |
| Movement right, ambiguous cases (any reading) | 96.3 (94.4 to 100.0) | 98.1 (94.4 to 100.0) | 18 x 3 |
| Characters right, ambiguous cases (any reading) | 100.0 | 98.1 (94.4 to 100.0) | 18 x 3 |

- `base` and `shipped` do not differ beyond the spread on any row; `base` is the same prompt as the stored request, so the pair is a check that the preset version changes nothing.
- **Stays 98.7 to 99.3 %** (2 and 1 wrong answers in 150). The loss of 84.6 % on `quantifier-jev-second` is not there on requests that list the current place. Different cases and labels, so this is a comparison of two sets, not of one set with and without the Room (inferred: the cause named in ticket 06 holds; not tested on the same cases).
- **Off-map moves 88 to 91 %**, 8 (`base`) and 6 (`shipped`) of the 66 answers wrong. The wrong answers of the clear cases, read by hand from `outputs.jsonl` with the scorer's reader (no script is kept): `c41` 3 of 3 in both (stays in Maren's when the message leaves it for the street), `c13` 3 of 3 in both (the model names the harbour street, a listed Room, where I labelled the quay road, which is not listed), `c54` 2 of 3 in `base` (names King's Row, the street the Persona is already on), `c73`, a stay, wrong 2 of 3 in `base` and 1 of 3 in `shipped` (names the bank office).
- **Labels I doubt (inferred).** `c13` stays clear because the reader agreed with it; the model's answer is a fair reading all the same, the same kind of case as `c59`, which is now ambiguous. The listed-Room row has 3 cases, so it is not a figure to rely on.
- Reasoning tokens per answer: median 77 (base) and 83 (shipped), max about 1,630. Time: median 3.1 s per answer.

## Not verified

- 68 of the 93 labels were made by one reader and no second reader saw them.
- The second-person `if-a` and `second-b` stories came from the setups' Author's Notes; I did not read whole stories, only the sheet of each chosen call.
- Whether the 3 lines of `sanitize.rs` that `main` gained since `cb364e75` reach the Quantifier request.
- Reasoning effort `low` on DeepSeek V4.1 Flash is what ticket 15's measurements used; the figures here are for that connection only.
