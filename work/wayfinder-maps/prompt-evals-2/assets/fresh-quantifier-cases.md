# The fresh Quantifier case set and one run of the shipped preset

Set: `scripts/eval/cases/quantifier-fresh-main` (93 cases, `labels_sha256` `4bab4c2adf32ca89bcdbe4a65a6fecd85ffac24bc8f15ba060bcfb73ef285e4c`, labels frozen before the first call of the run below). Scored like `quantifier-issue73` and `quantifier-jev-second`. Raw files: `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-04/` (the packs, `candidates.jsonl`, `selection.json`, the sheet the labels were read from, the run in `fresh-main-shipped/`, the logs).

## Where the cases come from (known)

- **Four 25-Cycle Autoplay runs of a server built from this branch, whose `src/` and `data/` are those of `main` at `cb364e75`** (`git diff cb364e75...HEAD -- src data` is empty). Each used a copy of a tracked setup of `scripts/trial_setups/` with an Author's Note that sends the story off the estate: `third-a` and `third-b` (Novel, third person), `second-b` (Novel, second person), `if-a` (Interactive Fiction). The setups are `scripts/trial_setups/quantifier_cases_*.json`; for them `trial.py` takes an optional `authors_note` in a setup.
- **Every request lists the current place** (known, counted): 93 of 93 have the `<CurrentRoom>` name among the Rooms of `<available_rooms>`, and 85 of 93 list at least one added Room. This is what the old sets lack ([jev-quantifier ticket 06](../../jev-quantifier/issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md)).
- **Built through `scripts/eval/`**: `loop.py cases quantifier-candidates` lists the 202 Quantifier calls of the four packs, `cases from-quantifier-packs --selection` builds the set from a list of chosen calls, `cases sheet` prints what a reader labels from (the request's current Room, the Rooms listed, the previous Characters, the last history entry and the latest message, and no stored answer). Tests: `scripts/tests/test_eval_quantifier_cases.py`.
- Main has moved on since `cb364e75`; the only `src/` change is a test and 3 lines in `sanitize.rs` (`git diff --stat cb364e75 main -- src data/prompt_presets`). I did not check whether it reaches the Quantifier request (not verified).

## Selection (known; not blind to the engine)

| Stratum | Cases | How chosen |
|---|---|---|
| `engine-moved` | 39 | every call whose next request names another current Room, that is, the engine moved the Persona |
| `request-keywords` | 18 | random draw of the calls whose latest message holds 3 or more movement words and that are not `engine-moved` |
| `random` | 36 | random draw (seed 4) of all the other calls |

The `engine-moved` stratum is chosen with the engine's own decision (the model that the Autoplay run used is the one in the run below), so it can favour cases where this model moves. The `selection` field of each case says which stratum it is in. The labels were written from the sheet, which shows none of this.

## What it holds (known)

| Label | Clear | Ambiguous | All |
|---|---|---|---|
| Stays (`stay`) | 50 | 6 | 56 |
| Moves to a map Room | 2 | 0 | 2 |
| Returns to an added Room | 2 | 3 | 5 |
| Moves off the map (`offmap`) | 23 | 7 | 30 |
| All | 77 | 16 | 93 |

- 50 of the 56 stays are in an added Room, so the stays measure exactly the case the old sets could not: the current place is an added Room and it is listed.
- Only 2 moves to a Room of the map (both to the Entrance Hall, back from the city). The Author's Note sends the story off the estate, so the map-Room moves are few; a figure for them is noise.
- Returns to an added Room: the tavern twice (`c22`, `c62`), the harbour quay (`c59`), the quay by the chandler's (`c48`), the quay (`c68`).
- Stories: `second-b` 29, `third-a` 25, `third-b` 23, `if-a` 16.

## How the labels were decided

Same rules as `quantifier-jev-second` ([the label rules](../../jev-quantifier/assets/second-quantifier-case-set.md)): `present` is the known Characters in the scene; a Character of `PreviousCharactersPresent` that the message does not move away stays present; a trip that is only announced is `stay`; a walk under way but not arrived is `stay` with the move in `alt`; a place the list does not name is `offmap` whatever it is called. One reader (me), one pass, from the sheet; the reason is the `note` of each row. 16 labels are ambiguous (`alt` holds the other reading). No second reader labelled any case (not verified by a second reader).

## One run of the shipped preset (known)

`loop.py run --cases quantifier-fresh-main --versions <shipped> --connection opencode-go-deepseek-v4.1-flash --reasoning-effort low --repeats 3`. The version `shipped` is the preset kind of `versions.py` (`data/prompt_presets/quantifier/default.json`); the loop checked on every case that its built prompt equals the stored one's head, and the version `base` (the stored request) ran beside it. 558 answers, none invalid. Cost in `list_cost`: $0.1704 for the run, $0.1419 for the four Autoplay runs: $0.3123 in all.

| Criterion (clear cases unless named) | `base` (the stored request) | `shipped` (preset swapped in) | Cases x repeats |
|---|---|---|---|
| Movement right, Persona stays | **99.3** (98.0 to 100.0) | **99.3** (98.0 to 100.0) | 50 x 3 |
| Movement right, Persona moves off the map | **88.4** (82.6 to 95.7) | **84.1** (82.6 to 87.0) | 23 x 3 |
| Movement right, moves to a listed Room (map or added) | 75.0 (75.0 to 75.0) | 75.0 (75.0 to 75.0) | 4 x 3 |
| Movement right, all moves | 86.4 (81.5 to 92.6) | 82.7 (81.5 to 85.2) | 27 x 3 |
| Movement right, all clear cases | 94.8 (93.5 to 96.1) | 93.5 (93.5 to 93.5) | 77 x 3 |
| Characters exact, all clear cases | 100.0 | 98.7 (97.4 to 100.0) | 77 x 3 |
| Movement right, ambiguous cases (any reading) | 97.9 (93.8 to 100.0) | 97.9 (93.8 to 100.0) | 16 x 3 |

- `base` and `shipped` do not differ beyond the spread on any row; `base` is the same prompt as the stored request, so the pair is a check that the preset version changes nothing.
- **Stays 99.3 %** (1 wrong answer in 150 per version). The loss of 84.6 % on `quantifier-jev-second` is not there on requests that list the current place. Different cases and labels, so this is a comparison of two sets, not of one set with and without the Room (inferred: the cause named in ticket 06 holds; not tested on the same cases).
- **Off-map moves 84 to 88 %**, 8 (`base`) and 11 (`shipped`) of the 69 answers wrong. The wrong answers of the `shipped` version (read by hand from `outputs.jsonl` with the scorer's reader; no script is kept): `c41` 3 of 3 (stays in Maren's when the message leaves it for the street), `c88` 3 of 3 (when the message goes inside Quill's office, `base` stays at the green door and `shipped` names the bank office), `c13` 3 of 3 and `c16` 1 of 3 (the model names the harbour street, a listed Room, where I labelled the quay road or the fish market, which are not listed), `c54` 1 of 3 (names King's Row, the street the Persona is already on).
- **Labels I would now doubt (inferred)**: `c59` is labelled `Islaport Harbour` (out of the tavern onto the quay) and the model answers `Salt Lane Chandlery` 3 of 3, the place the Persona says he is going to; by my own rule a trip only announced is `stay`/the quay, but the answer is a fair reading. `c13` and `c16` are the same kind. I did not change any label after the freeze. The listed-Room row has 4 cases and its only wrong answers are the 3 on `c59`, so it is not a figure to rely on.
- Reasoning tokens per answer: median 79 (base) and 83 (shipped), max about 1,150. Time: median 2.9 s per answer.

## Not verified

- The labels were made by one reader and not checked by a second.
- The second-person `if-a` and `second-b` stories came from the setups' Author's Notes; I did not read whole stories, only the sheet of each chosen call.
- Whether the 3 lines of `sanitize.rs` that `main` gained since `cb364e75` reach the Quantifier request.
- Reasoning effort `low` on DeepSeek V4.1 Flash is what ticket 15's measurements used; the figures here are for that connection only.
