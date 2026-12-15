# The second Quantifier case set

The set is `scripts/eval/cases/quantifier-jev-second` (84 cases, labels frozen 2026-12-14, `labels_sha256` in its `set.json`). It is scored the same way as `quantifier-issue73`: `python scripts/eval/loop.py run --cases quantifier-jev-second ...`. The stories are not in `quantifier-issue73`, so a design that was fitted on that set can be checked here.

## Where the cases come from (known)

| Pack (`redmist_estate`, `julian`) | Story kind | Cycles | Quantifier calls | In the set |
|---|---|---|---|---|
| `third` | Novel, third person, past | 100 | 201 | 20 |
| `second` | Novel, second person, past | 100 | 201 | 19 |
| `if-full` | Interactive Fiction, second person, present | 100 | 200 | 13 |
| `if` | Interactive Fiction, second person, present | 55 | 111 | 6 |
| `if-second-past` | Interactive Fiction, second person, past | 15 | 31 | 2 |
| `cap-third` (new) | Novel, third person, past | 25 | 51 | 8 |
| `cap-second` (new) | Novel, second person, past | 25 | 50 | 8 |
| `cap-if` (new) | Interactive Fiction, second person, present | 25 | 50 | 8 |

The first five packs are in `~/.local/share/chronicler-evidence/prompt-evals/ticket-11/runs/` (the `story` field of each case names its pack); the three `cap-*` packs are in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/`. The Cycle counts are `cycles` in each pack's `summary.json`. The first five packs hold 744 Quantifier calls and 60 cases; the three new packs hold 151 calls and 24 cases.

- **The three new packs** are 25-Cycle Autoplay runs with an Author's Note that sends the story off the estate. They used copies of the tracked setups `redmist_julian.json` (`cap-third`), `redmist_julian_second.json` (`cap-second`) and `redmist_julian_if.json` (`cap-if`) of `scripts/trial_setups/`, with `cycles` set to 25 and `out` changed. The copies are untracked (`tmp/ticket02_*.json` in the worktree); the tracked setups hold no Author's Note, because `trial.py` has no such field. The Author's Note was set by `ticket-02/run_note.py`, a one-off wrapper that sets `authors_note` on the create-Game request from an environment variable.

- Whole-Game packs almost never leave the map. The Author's Note of the three new packs asked for the Anchor and Fiddle / a Fennel Street coffee house, a chandler's shop or net-mender's house, the Harbour Merchant's Bank, one return to the estate, and the quay. They produced the off-map cases and the returns to a place visited earlier. The packs and their `compare.md` are in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/cap-*`.
- The Quantifier's system text is byte-identical in every one of these calls and equals `data/prompt_presets/quantifier/default.json` (unchanged since `10b094a3`). `source_commit` in `set.json` names that commit for the prompt.
- No call or story of `quantifier-issue73` is in this set.

## What it holds

| Label | Clear | Ambiguous | All |
|---|---|---|---|
| Stays (`stay`) | 26 | 7 | 33 |
| Moves to a map Room | 8 | 11 | 19 |
| Moves off the map (`offmap`) | 21 | 11 | 32 |
| All | 55 | 29 | 84 |

- By story kind: Novel third person 28, Novel second person 27, Interactive Fiction 29.
- Map Rooms moved to: Entrance Hall 5, Main Courtyard 4, Financial Office 3, Front Gates 3, Dining Room 2, Library 2.
- Characters, compared with `PreviousCharactersPresent`: 14 cases where a Character enters, 8 where one leaves, 6 where both happen, 56 where the set stays the same (including cases with nobody known).
- **Returns to a place the story visited off the map.** Three cases are labelled `offmap` and name the earlier place in the note: c13 (the Harbour Merchant's Bank), c30 and c75 (Ferrier Street). The Author's Note asked for more returns than the Narrators wrote. Today's engine lists no added Room, so these are plain `offmap` labels; the cases for ticket 15 of prompt-evals (a return to an added Room, about 10 cases) are a separate set that ticket makes.
- **`CurrentRoom` can be wrong (known, counted).** 11 label notes say `CurrentRoom` is stale (the engine still names an estate Room while the Narration puts the player elsewhere): 9 `offmap`, 2 Room moves. That is a lower bound, because a note does not always say it. In 22 of the 84 cases `CurrentRoom` itself names a place that is not a map Room. In these cases the label depends on the Narration and not on `CurrentRoom`.

## How each label was decided

- The label rows follow the rules of `quantifier-issue73` ([the label rules](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)): `present` is the known Characters in the same place as the Persona at the end of the Narration, `move` is `stay`, a map Room id or `offmap`, and a case is ambiguous (`amb`, with `alt`) only when two readings are defensible after a close read.
  - A Character of `PreviousCharactersPresent` that the Narration does not mention stays present, unless the Narration shows them leaving or staying behind.
  - A trip that is only announced or planned is `stay`. A walk that is under way but not arrived is `stay`, with the move in `alt` when the Narration heads clearly for a place.
  - A move to a place the map does not list is `offmap` whatever name the Narration gives it. Going to a different off-map place from an off-map `CurrentRoom` is `offmap`; staying in it is `stay`.
- Each case was labelled by reading the Narration, the last Input and the request. The reasoning is the `note` of the row in `labels.jsonl`, one sentence per case.
- **Selection is not blind to the engine.** While I picked cases I saw the engine's stored answer for each candidate, so I could prefer cases with a move or a change of Characters. The labels themselves were made from the Narration. The stored answers do not decide a label, but a score of the engine's own answers on this set (below) should be read with that in mind.
- 26 cases were labelled and then left out of the set, for two reasons: the same scene as a kept case, or a Narration for which I could not give a label I would defend even as ambiguous. The set holds 84 labelled cases of the 110 I labelled.

### Blind second reading (known)

A second reader (`judge-haiku`, no repository access, no engine answers, only the rules, the map and 20 cases chosen at random with seed 99) labelled 20 of the 84 cases.

- Movement: 20 of 20 the same as my label (or inside my `alt`).
- Characters: 17 of 20 the same set. The three differences were Lisette waiting in a doorway (`if` call 194), Carla standing below the loft stairs (`if-full` call 240) and Louise left in the kitchen (`third` call 148). Each was changed to ambiguous, with the other reader's set in `alt`, before the labels were frozen.
- The first run of this check failed because the case file had lost the Character id list of 20 cases (the splitter matched a mention in the prompt text); the run was discarded and repeated with a fixed file. Its files are in `ticket-02/blind/`.

## The engine's own answers on this set (known: the scores; inferred: what they show)

The stored answers that the packs recorded (the DeepSeek `deepseek-v4.1-flash` Quantifier, `reasoning low`, one answer per case), scored by `scripts/eval/quantifier.py`'s criteria:

| Criterion | Right |
|---|---|
| Movement right, clear cases | 42 / 55 |
| Characters exact, clear cases | 54 / 55 |
| Movement right, clear cases where the Persona moves | 17 / 29 |
| Movement right, clear cases where the Persona stays | 25 / 26 |
| Movement right, ambiguous cases (any accepted reading) | 25 / 29 |
| Characters right, ambiguous cases (any accepted reading) | 27 / 29 |

Do not compare these numbers with `quantifier-issue73` directly: that set has other stories and was labelled and fitted differently. The gap is in the moves, so I infer that the set can tell a better Quantifier from today's one. That is inferred, not measured: I picked the cases while seeing the engine's stored answers (see "Selection is not blind" above), which may have favoured cases where it moves or errs, and no other Quantifier has been scored on the set yet.

## Known weaknesses

- **Few clear moves between map Rooms.** Only 8 cases are clear moves to a map Room. Of the 29 clear cases where the Persona moves, 21 are off the map. The clear movement score therefore tests mostly "leaves the map" and barely tests moves between map Rooms. The 11 ambiguous Room moves count only in the any-accepted-reading criterion.
- **Same World and Persona as `quantifier-issue73`.** Both sets use the Redmist Estate World and the Julian Persona. This set is independent of that one in stories and calls, not in World: a design fitted to that World's Rooms, names and Characters is not tested on another map here.
- **Selection saw the engine's answers** (above), and the labels have one author plus a blind second reading of only 20 cases.
- **Only 3 returns to a place visited off the map**, and none to an added Room.
- **Not rebuildable from the repo alone.** `made_by` in `set.json` names `build_set.py`, a one-off script in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/`, outside the repo, and the stored requests come from packs outside the repo. That is acceptable for a frozen set: `labels_sha256` guards the labels.

## Spend (known for the packs, unknown for the reader)

- The three `cap-*` packs cost **$0.1138** in total at list price: `cap-third` $0.0442, `cap-second` $0.0412, `cap-if` $0.0284. That is the sum of `usage.opencode.list_cost` over all 302 calls of the three packs (Narration, Impersonate, Quantifier and the rest; no call lacked the field). The billing source was OpenCode Go (`billing_source: go`), so the allowance is charged, not this list price.
- Discarded probe runs made while the Author's Notes were tried are not in that figure.
- The blind-check reader (`judge-haiku`, two runs, the first discarded) is an Anthropic sub-agent; the session does not report its cost. I don't know it, so it is not in the total.
- The ticket 11 packs were already paid for and cost nothing here.

## Files

- `scripts/eval/cases/quantifier-jev-second/`: `set.json`, `cases.jsonl`, `texts.jsonl`, `labels.jsonl`.
- Evidence and the one-off scripts that built the set: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/` (`build_set.py`, `labels_*.py`, `blind/`, `baseline.py`). `loop.py cases` has no builder for the Quantifier cases of a pack, so `build_set.py` calls `case_sets.write_case_set`.
