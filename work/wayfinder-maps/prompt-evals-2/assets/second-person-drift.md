# Second-person drift of the Narration in a whole Game

Findings of [Find why novel second person still drifts in a whole Game](../issues/01-novel-second-person-drift-in-a-whole-game.md) (prompt-evals-2 ticket 01, played and read on 2026-12-15 and 2026-12-16).

Labels: **known** = measured here or read in a file; **inferred** = a conclusion from known facts; **guessed** = no test.

## Short answer

- **Known.** With the shipped presets, a 100-Cycle Novel second-person Game on `redmist_estate` (Persona `julian`, `deepseek-v4.1-flash`, reasoning `low`) has **36.4 % and 42.0 %** of its Narrations with a real slip out of second person (two Games, 95 % interval 27.6–46.2 and 32.8–51.8). The checker's `wrong_person` reports 48.5 % and 53.0 %. The third-person Novel sits at 0.5–1.7 % ([whole-game-check.md](../../../_closed/prompt-evals/assets/whole-game-check.md)).
- **Known.** About 3 of 4 flags are real. The checker is wrong on 11–12 % of all Narrations (false positives: a "he" for a male Character) and missed none of 26 unflagged control Narrations. Its flags are not all slips, and the old script count of `'Julian'` outside quotes (22 and 19) is not the whole of the real slips: 14 and 23 more are "him"/"his" for Julian.
- **Known.** One sentence at the end of the Narrator's `<output_format>` (the `you-rule-end` below) brought a whole Game to **0 real slips in 100 Narrations** (95 % interval 0–3.7 %) and 0 `'Julian'` outside quotes. On two replay sets of stored histories it cut the checker's rate by 15.0 and 16.7 points, each inside its repeat spread.
- **Known.** The sentence cannot be a plain preset edit: the Narrator preset is shared by all persons, and the sentence is only right for second person. A build ticket on this map covers it ([05](../issues/05-build-the-person-rule-in-the-narrator-preset.md)).

## Method

- **Games (known).** `python scripts/trial.py run` on a probe server built from this worktree (`12b31482`, the shipped presets of `main` with migration 42), scenario `bodyguard_intro_second`, `history_tokens` 16,000, 100 Cycles, ports `18601`. Setup files: `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-01/setup-{a,b,c}.json`. Each Game is one Autoplay run; the Game is new in a database that holds the earlier ones.
- **Scoring (known).** `python scripts/eval/loop.py score-pack <pack> --out <scores> --kinds narration,impersonate --passing-only`.
- **A "Cycle" in this file** is the n-th Narration call of the Game (Cycle 1 is the first Narration after the scenario opening). The older packs numbered the same Narration one or two higher.
- **Sorting every flag (known).** Each Narration the checker flagged was sorted into three classes:
  - **real slip:** the Narration outside quotes treats Julian as other than "you";
  - **false positive:** every "he", "him" or "his" outside quotes is another Character;
  - **open:** the criteria do not decide.
  - A script listed every `'Julian'` outside quotes with its sentence. I read the 52 sentences of the 41 Narrations with a hit in Games A and B (none in Game C): every one of the 41 has a real slip. One hit in Game A, Cycle 55, is the signature `*Julian Redmist*` of a letter and alone would be open; the same Narration also has "Julian laid the sealed letter", which is real.
  - The other flags (Jev only) and a random control of unflagged Narrations went to a blind reader in chunks of 11–13, mixed, with the key held outside its folder. The reader is `judge-sonnet`. Brief: `reader/brief.md`, document-reviewed by a `reviewer` before the reading; I took its 9 points (the main ones: a role noun alone is `open`; "Julian" in the narration's own report of speech is a `slip`; an unclosed quote runs on). 112 items read in 9 chunks (Jev flags 60 + 13 and controls 39). A script checked that every quote the reader gave appears verbatim in its answer: 112 of 112. I also read five items in context (A 4, B 44, B 59, B 98, C 94): all agree with the reader.
- **Replays (known).** `loop.py run` with `--repeats 3` on two 20-case sets made from Games A and B (`loop.py cases from-pack`, source commit `12b31482`; copies in the evidence folder, not added to the repo). The shipped version is `base`.
- **Two versions of one added sentence (known).**
  - `you-rule`: after `second-person limited perspective, focused on the protagonist.` in `<writing_style>`: `In the narration the protagonist is always "you" or "your": never write the protagonist's name, "he", "him" or "his" outside quoted speech. Characters may say the name in their spoken lines.`
  - `you-rule-end`: after the `Response Length` paragraph in `<output_format>`: `Person: the narration calls the protagonist "you" or "your" and never uses the protagonist's name, "he", "him" or "his" outside quoted speech.`

## Result 1: how much is real (Games A and B, shipped presets)

| Game | Narrations | Flagged by the checker | `'Julian'` outside quotes (script) | Real, "him"/"his" only | False positives | Open | **Real slips** | Real rate (95 % interval) |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| A | 99 | 48 (48.5 %) | 22 | 14 | 12 | 0 | **36** | **36.4 %** (27.6–46.2) |
| B | 100 | 53 (53.0 %) | 19 | 23 | 10 | 1 | **42** | **42.0 %** (32.8–51.8) |
| A + B | 199 | 101 | 41 | 37 | 22 | 1 | **78** | **39.2 %** |

- **Known.** Spread between the two Games: 5.6 points of real rate, 4.5 points of flagged rate. Intervals are Wilson intervals of one Game; two Games do not give a repeat spread of their own.
- **Known.** The controls: 13 unflagged Narrations of each Game, 26 of 26 `no_slip`. The upper bound of the miss rate of the checker, among unflagged Narrations, is about 11 % (rule of three, 3/26).
- **Known.** The one open case (B, Cycle 44): "She looked at the sheet rather than at him", with Julian and a male Character both present.
- **Known.** The earlier whole-Game reading of `new-second` (before migration 42): 55 flagged, 27 `'Julian'`. The shipped presets now read 48 and 53 flagged and 22 and 19 `'Julian'`. The pre-rewrite Game (`ref-second`) read 27 flagged, 4 `'Julian'`. Inferred: migration 42 did not close the gap to the pre-rewrite Game in a whole Game (one Game each; the pre-rewrite Game was not read and not replayed here).

### Where in the Game the slips come

| Game | Real slips, thirds early / mid / late (33, 33, 33–34 Narrations) | of these `'Julian'` by name | First real slip | First `'Julian'` |
|---|---|---|---|---|
| A | 13 / 9 / 14 | 4 / 4 / 14 | Cycle 4 | Cycle 18 |
| B | 12 / 15 / 15 | 3 / 4 / 12 | Cycle 4 | Cycle 16 |

- **Known.** No real slip comes before Cycle 4 in either Game (the checker flagged B's Cycle 3, a false positive). The first slip is at Cycle 4, with a history of three Narrations and the scenario opening in second person, and it is "him"/"his" (A: "Carla regarded him for a beat"; B: "She stepped inside after him"). Names come from Cycle 16–18, and in the last third nearly all slips are names (A: 14 of 14, B: 12 of 15).
- **Known.** The slips are the same kind early and late: a Character looks at, follows or hands something to "him", and the Narration drops out of "you" for the Character's side of the exchange.
- **Inferred.** The first slip does not need a slip in the history. An early slip is not the only cause.
- **Known, weak.** After a slip in the last 3 Narrations, the next Narration slips in 43 % (A) and 43 % (B); after none, in 23 % (A, n = 31) and 39 % (B, n = 18). The two Games do not agree, and the groups are small. Inferred: the history may feed the drift, and the data do not show how much.
- **Known (one request).** The request of the Narration at Cycle 40 of Game A holds "Julian" 20 times outside the history: 3 in `<global_rules>` ("Julian Redmist", "Julian's personal bodyguard"), 10 in the first data message (every Character's summary, `<Persona>`), and 7 in the last message (`<CharactersPresent>`: "bodyguard of Julian", "Carla will never speak for Julian"). The preset line about the person is `second-person limited perspective, focused on the protagonist.` and says nothing on how to call him. **Guessed** as the cause of the slips: the prompt names him in the third person 20 times and tells the model "second person" once.

## Result 2: a change, replayed and played

### Replay (stored histories of A and B, which contain their slips; 20 cases × 3 repeats = 60 answers per version)

| Set | Version | Checker `wrong_person` (repeats) | Spread | `'Julian'` outside quotes | `ai_prose` | `wrong_tense` |
|---|---|---|---:|---:|---|---|
| A | `base` (shipped) | 46.7 % (55 / 50 / 35) | 20.0 | 12 / 60 | 0.8 | 0.0 % |
| A | `you-rule` | 26.7 % (20 / 30 / 30) | 10.0 | 8 / 60 | 0.8 | 3.3 % (spread 5.0) |
| A | `you-rule-end` | 30.0 % (25 / 35 / 30) | 10.0 | 6 / 60 | 0.8 | 0.0 % |
| B | `base` (shipped) | 56.7 % (65 / 50 / 55) | 15.0 | 14 / 60 | 0.7 | 0.0 % |
| B | `you-rule-end` | 41.7 % (40 / 45 / 40) | 5.0 | 11 / 60 | 0.7 | 1.7 % (spread 5.0) |

- **Known.** The change in `wrong_person` is −20.0 (`you-rule`) and −16.7 (`you-rule-end`) on A, −15.0 on B, each against a spread of 20.0 and 15.0: **not beyond the repeat spread on either set**, as in ticket 11. Pooled over A and B for `you-rule-end`: 51.7 % → 35.8 % (62 → 43 flags of 120), in the same direction on 2 of 2 sets.
- **Known.** `ai_prose` and `wrong_tense` do not move beyond their spreads.
- **Known.** The replay answers were not read. The checker's rate counts false positives, so the real change is not known; the script count of `'Julian'` falls 12 → 8 / 6 (A) and 14 → 11 (B).
- **Inferred.** The replay understates the change: the stored histories carry their own slips, which the new sentence cannot undo. Game C starts with the sentence and keeps a clean history.
- **Not run.** `narration-second-low` (histories of the pre-rewrite Game) and the third-person and Interactive Fiction sets: the cap of the ticket was nearly spent (see Cost).

### One whole Game with `you-rule-end` (Game C, fresh Game, shipped presets except the added sentence)

| Game | Narrations | Flagged | `'Julian'` outside quotes | Real slips (read) | False positives | Real rate (95 % interval) |
|---|---:|---:|---:|---:|---:|---|
| A (shipped) | 99 | 48 | 22 | 36 | 12 | 36.4 % (27.6–46.2) |
| B (shipped) | 100 | 53 | 19 | 42 | 10 | 42.0 % (32.8–51.8) |
| **C (`you-rule-end`)** | 100 | 13 | **0** | **0** | 13 | **0.0 %** (0.0–3.7) |

- **Known.** Game C was played with the sentence in a copy of `system_default` that I added to the probe database as `system_p2_you` (`data/` was not edited). A script confirmed the sentence is in the last message of the request.
- **Known.** The 13 flags of C: every one is a "he"/"him"/"his" for another Character (Pell, Mabb, Dory, Fenn). 26 of 26 read Narrations (13 flagged, 13 control) are `no_slip`. 0 failed calls; 3,357 s.
- **Known.** Other passing checkers on C against A and B: Narration `ai_prose` 0.81 (A 0.86, B 0.65), `wrong_tense` 1.0 % (A 2.0 %, B 0.0 %), median Narration length 131 words (A 135, B 127), tokens in/out 3.57 M / 126 k (A 3.53 M / 137 k, B 3.34 M / 113 k).
- **Known, unread.** The Impersonate checker flagged 16 of 100 Inputs in C against 8 and 9 in A and B, with 0 `'Julian'` outside quotes in all three. The Impersonate preset was not changed. These flags were not read; in ticket 11 every inspected Impersonate flag was a false positive. **Guessed** noise; not verified.
- **Inferred.** The change brings a whole Game down to the third-person level (0.5–1.7 %) in the one Game played. One Game does not give a repeat spread. The size of the gap (0 against 36 and 42 real slips of 100) is far beyond the 5.6-point spread of the two shipped Games; the exact rate of the changed Game is only bounded: at most 3.7 % at 95 %.

## Verdict on the ticket's question

- **Known.** A real slip of the model is the main part of the checker's `wrong_person` in a second-person Game: 36–42 % of Narrations, three-quarters of the flags. The checker over-reports by 11–12 points and misses nothing in the 26 controls; its false positives are "he" for a male Character.
- **Known.** The script count of `'Julian'` underestimates the real rate by half.
- **Inferred.** The slips come from the model dropping out of "you" for the Character's side of an exchange; the prompt names Julian in the third person about 20 times and gives no rule on how to call him.
- **Known (one Game).** A one-line person rule at the end of the Narrator's `<output_format>` removes the slips in a whole Game and costs nothing on `ai_prose`, `wrong_tense` or length.
- **Inferred.** A history with no early slip helps, and the sentence keeps the history clean. The two cannot be separated in this data. The ticket's guess that a clean history would help more than another sentence is **not supported**: the sentence alone, from Cycle 1, gave 0 real slips; and on histories that already carry slips it still lowered the checker's rate.

## Proposal for the change (not made; a build ticket)

- **Wording.** The `you-rule-end` text above.
- **Why not a plain preset edit.** The sentence names "you", so it is wrong in a third-person Game. The preset is one text for every person; the only person-aware line is the `{{narrative_perspective}}-person limited perspective` line of `<writing_style>`. A person-specific line needs code in `src/` (a value that the prompt assembler fills by person, or one preset per person) or a wording that holds for all persons (not tested). This is [ticket 05](../issues/05-build-the-person-rule-in-the-narrator-preset.md).
- **To measure there.** Third-person Novel and Interactive Fiction Narrations must not get worse; `narration-third-low`, `narration-if-low` and `narration-second-low` replays, one whole Game per person; whether Interactive Fiction second person present needs the line (its flags were all false positives in ticket 11); and a second whole second-person Game with the change, to give a spread.

## Cost

- **Known.** `usage.opencode.list_cost`: Game A $0.2164, Game B $0.3444, Game C $0.4008; scoring of the three packs $0.0410, $0.0380, $0.0389; replay A $0.1973 (180 answers plus 540 scoring verdicts); replay B $0.1287 (120 answers plus 360 verdicts). **Total $1.4055** of the $1.50 cap.
- **Not counted.** The nine reading chunks and the one brief review ran on Anthropic models through sub-agents. They have no `list_cost`. I do not know what they cost.

## Claims I could not verify

- **Reader cost** (above).
- **Game B had an interruption.** Autoplay stopped at Cycle 30 on a 429 (3 failed calls, the last at call 539). I resumed it on the same Game with 70 more Cycles (`scripts/resume.py`) and rebuilt the pack with `trial.py rebuild`, so its `run.json` says `client_died` and has no wall time. Its story is one Game; the pause is not visible in the text.
- **Game C is one Game.** The zero rate has no repeat spread. Whether a second Game with the sentence also reads near zero is not known.
- **Replays were not read** (checker flags only), and `narration-second-low` was not run.
- **The cause is not proven.** The 20 mentions of "Julian" in the request are known; that they drive the slips is a guess. A test would remove the name from the data blocks (not done).
- **The Impersonate rise** in C (16 against 8–9) is unread.
- **Pre-rewrite was not replayed** for the comparison of migration 42 with the pre-rewrite presets.

## Evidence on disk

`~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-01/`:

- `setup-{a,b,c}.json`, `versions-mine.json`, `versions-end.json`, `runs/game-{a,b,c-you}/trial-1/`, `scores/game-{a,b,c}/`, `replay-{a,b}/`, `cases/p2t01-narration-{a,b}/`.
- `items-{a,b,c}.json` (every Narration with its Cycle, verdict and checker detail), `reader/` (brief, chunks, labels), `reader-key/`, `reader-unblinded.json`.
- `scripts/`: `extract.py`, `julian_ctx.py`, `make_chunks.py`, `unblind.py`, `analyze.py`, `rep_summary.py`, `resume.py`. The scripts only read and tabulate the packs; they do not call a model.
