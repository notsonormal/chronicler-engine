# The second Quantifier case set

The set is `scripts/eval/cases/quantifier-jev-second` (84 cases, labels frozen 2026-12-14, `labels_sha256` in its `set.json`). It is scored the same way as `quantifier-issue73`: `python scripts/eval/loop.py run --cases quantifier-jev-second ...`. The stories are not in `quantifier-issue73`, so a design that was fitted on that set can be checked here.

## Where the cases come from (known)

| Source | Quantifier calls | In the set |
|---|---|---|
| Ticket 11 packs `new-third`, `new-second`, `new-if` (100 Cycles each, `redmist_estate`, `julian`) and `if-full`, `if`, `if-second-past` of the same folder | about 740 | 60 |
| Three new 25-Cycle Autoplay packs with an Author's Note that sends the story off the estate (`cap-third`, `cap-second`, `cap-if`, one per story kind, `scripts/trial_setups/redmist_julian_*.json`) | 151 | 24 |

- Whole-Game packs almost never leave the map. The three new packs ran on this branch with an Author's Note asking for the Anchor and Fiddle / a Fennel Street coffee house, a chandler's shop or net-mender's house, the Harbour Merchant's Bank, one return to the estate, and the quay. They produced the off-map cases and the returns to a place visited earlier. The packs and their `compare.md` are in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/cap-*`.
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
- Stale `CurrentRoom` is common off the map: the engine's `CurrentRoom` often still names an estate Room while the story is in town, so many `offmap` and `stay` labels depend on the Narration and not on `CurrentRoom`.

## How each label was decided

- The label rows follow the rules of `quantifier-issue73` ([the label rules](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)): `present` is the known Characters in the same place as the player at the end of the Narration, `move` is `stay`, a map Room id or `offmap`, and a case is ambiguous (`amb`, with `alt`) only when two readings are defensible after a close read.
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

## The engine's own answers on this set (known)

The stored answers that the packs recorded (the DeepSeek `deepseek-v4.1-flash` Quantifier, `reasoning low`, one answer per case), scored by `scripts/eval/quantifier.py`'s criteria:

| Criterion | Right |
|---|---|
| Movement right, clear cases | 42 / 55 |
| Characters exact, clear cases | 54 / 55 |
| Movement right, clear cases where the Persona moves | 17 / 29 |
| Movement right, clear cases where the Persona stays | 25 / 26 |
| Movement right, ambiguous cases (any accepted reading) | 25 / 29 |
| Characters right, ambiguous cases (any accepted reading) | 27 / 29 |

Do not compare these numbers with `quantifier-issue73` directly: that set has other stories and was labelled and fitted differently. The gap is in the moves, so the set is able to tell a better Quantifier from today's one.

## Spend (known for the packs, unknown for the reader)

- The three `cap-*` packs cost **$0.1138** in total at list price: `cap-third` $0.0442, `cap-second` $0.0412, `cap-if` $0.0284. That is the sum of `usage.opencode.list_cost` over all 302 calls of the three packs (Narration, Impersonate, Quantifier and the rest; no call lacked the field). The billing source was OpenCode Go (`billing_source: go`), so the allowance is charged, not this list price.
- Discarded probe runs made while the Author's Notes were tried are not in that figure.
- The blind-check reader (`judge-haiku`, two runs, the first discarded) is an Anthropic sub-agent; the session does not report its cost. I don't know it, so it is not in the total.
- The ticket 11 packs were already paid for and cost nothing here.

## Files

- `scripts/eval/cases/quantifier-jev-second/`: `set.json`, `cases.jsonl`, `texts.jsonl`, `labels.jsonl`.
- Evidence and the one-off scripts that built the set: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-02/` (`build_set.py`, `labels_*.py`, `blind/`, `baseline.py`). `loop.py cases` has no builder for the Quantifier cases of a pack, so `build_set.py` calls `case_sets.write_case_set`.
