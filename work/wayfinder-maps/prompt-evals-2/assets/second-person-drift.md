# Second-person drift of the Narration in a whole Game

Findings of [Find why novel second person still drifts in a whole Game](../issues/01-novel-second-person-drift-in-a-whole-game.md), played and read on 2026-12-15 and 2026-12-16.

## Terms

- **known**: checked against the primary source in this work (a file, a count, a read text).
- **inferred**: a conclusion, a figure copied from another document, or a figure measured on the sample that chose the change.
- **guessed**: no test.
- **Narration n**: the n-th Narration of a Game that the checker scored. It is not a Cycle number. The opening Narration and the event Narration are not scored.
- **real slip**: the Narration outside quotes calls the Persona (Julian) anything but "you" in a second-Perspective Game. **False positive**: every "he", "him" or "his" outside quotes is another Character.
- **Flag**: a Narration that the `wrong_person` checker reports (the script finds `'Julian'` outside quotes, or Jev scores "names him" at 0.25 or more).

## Short answer

- **Known.** With the shipped presets, a real slip is in 36.4 % (Game A) and 43.0 % (Game B) of the scored Narrations of a 100-Cycle Novel second-Perspective Game. The checker flags 48.5 % and 53.0 %. The third-Perspective comparator is 1.0 % in one whole Game of ticket 11 and 1.7 % on `narration-third-low` (copied, so inferred).
- **Known.** The false positives are 12.1 % (A) and 10.0 % (B) of all Narrations. The script count of `'Julian'` (22 and 19) is 61 % (A) and 44 % (B) of the real slips.
- **Inferred (n = 1).** One added sentence gave 0 real slips in 100 Narrations of Game C.
- **Known, in-sample.** On replays of the stored histories of A and B the sentence cut the checker rate by 15–17 points, each inside its repeat spread. The sentence was written after reading A and B's slips.
- **Not shown.** That the cut holds out of sample. Ticket [05](../issues/05-build-the-perspective-rule-in-the-narrator-presets.md) measures it.

## Method

- **Games (known).** `python scripts/trial.py run`, probe server of this worktree (`12b31482`, shipped presets with migration 42), scenario `bodyguard_intro_second`, `deepseek-v4.1-flash`, reasoning `low`, history 16,000 tokens, 100 Cycles each. Scored with `loop.py score-pack --passing-only`.
- **Scored Narrations (known).** A has 99 Narration calls: its event Narration took the place of the Narration of one Cycle, as `CONTEXT.md` says. B and C have 100 scored Narrations and one extra event Narration after a Narration. I do not know why B and C differ from A. The event Narrations were not scored and not read.
- **Reading (known).** A script listed every `'Julian'` outside quotes: every one of the 41 Narrations with a hit in A and B is a real slip. The other 73 flags, 39 random unflagged controls and then the 29 remaining unflagged Narrations that hold "he", "him", "his" or "Julian" outside quotes went blind to `judge-sonnet` (141 reads in 12 chunks of 9–13, key outside its folder, mixed). A `reviewer` reviewed the brief before the reading and I applied its nine points. A script verified every quote of every reader answer verbatim.
- **Read pool (known).** Every Narration of the three Games that holds such a word outside quotes is now read. The ones not read hold none, so they cannot hold a slip of this kind. A slip as a role noun or "I" is not covered.
- **Checker blind spot (known).** B's Narration 33 has a real slip ("before he'd reached the bottom step") that the script missed: its word split keeps "he'd" as one token, so the script saw no pronoun and Jev never ran. It is the only one in the three Games.

## Result 1: how much is real (shipped presets)

| Game | Scored | Flags | `'Julian'` | Real "him"/"his" | False positives | Open | Real slips | Real rate (95 % interval) |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| A | 99 | 48 | 22 | 14 | 12 | 0 | 36 | 36.4 % (27.6–46.2) |
| B | 100 | 53 | 19 | 24 (23 flagged, 1 not) | 10 | 1 | 43 | 43.0 % (33.7–52.8) |

- **Known.** The two Games differ by 6.6 points. Two Games give no repeat spread of their own.
- **Known.** The first real slip is at Narration 4 in both Games, with a history of three Narrations in second Perspective ("Carla regarded him for a beat"). Names appear from Narration 16–18. In the last third nearly all slips are names (A 14 of 14, B 12 of 15).
- **Known.** The kind is constant: a Character looks at, follows or hands something to "him", and the Narration leaves "you" for the Character's side of the exchange.
- **Known.** Impersonate Inputs have one `'Julian'` outside quotes in the three Games (B, `impersonate-744`). Impersonate flags (A 8, B 9, C 16) were not read.
- **Guessed.** The cause. The request of Narration 41 in A names Julian 20 times outside the history (counted) and the preset says only "second-person limited perspective". Nothing was removed to test it.

## Result 2: one sentence

The sentence (`you-rule-end`), added after the `Response Length` paragraph of `<output_format>`: `Person: the narration calls the protagonist "you" or "your" and never uses the protagonist's name, "he", "him" or "his" outside quoted speech.`

### Replay (stored histories, 20 cases × 3 repeats per set; known, in-sample)

| Set | Version | Checker `wrong_person` (repeats) | Spread | `'Julian'` | `ai_prose` | `wrong_tense` |
|---|---|---|---:|---:|---|---|
| A | `base` | 46.7 % (55 / 50 / 35) | 20.0 | 12 / 60 | 0.8 | 0.0 % |
| A | `you-rule-end` | 30.0 % (25 / 35 / 30) | 10.0 | 6 / 60 | 0.8 | 0.0 % |
| B | `base` | 56.7 % (65 / 50 / 55) | 15.0 | 14 / 60 | 0.7 | 0.0 % |
| B | `you-rule-end` | 41.7 % (40 / 45 / 40) | 5.0 | 11 / 60 | 0.7 | 1.7 % |

- **Known.** The cuts (−16.7 and −15.0) are each inside their repeat spread. The answers were not read, so false positives stay in the rates.
- **Known.** Another wording in `<writing_style>` (`you-rule`) was replayed on A only (26.7 %); it is left out of the choice.
- **Guessed.** The stored histories hold slips that the sentence cannot undo, so a replay may understate its effect.

### One whole Game (Game C; inferred, n = 1)

| Game | Scored | Flags | `'Julian'` | Real slips (read) | False positives | Real rate (95 % interval) |
|---|---:|---:|---:|---:|---:|---|
| C | 100 | 13 | 0 | 0 | 13 | 0.0 % (0.0–3.7) |

- **Known.** C ran in a copy of `system_default` added to the probe database; `data/` was not edited. All 13 flags are "he"/"him"/"his" for another Character, and all 17 unflagged Narrations with such words read `no_slip`.
- **Known.** `ai_prose` 0.81 (A 0.86, B 0.65), `wrong_tense` 1.0 % (A 2.0 %, B 0.0 %), median length 131 words (A 135, B 127). No failed call.
- **Inferred.** One Game has no spread. The gap (0 against 36 and 43) is larger than the 6.6 points between A and B, and the interval says at most 3.7 %.

## Where this differs from whole-game-check.md

- **Cause.** [whole-game-check.md](../../../_closed/prompt-evals/assets/whole-game-check.md) names early third-Perspective history as the main driver. Here the first slip is at Narration 4 with a clean history, and after a slip in the last three Narrations the next one slips in 43 % (A) and 43 % (B), against 23 % and 44 % after none: the two Games do not agree, and the groups are small (inferred).
- **Slip count.** It counts 27 `'Julian'` in `new-second` as the slips. The real rate is about twice the name count in A and B.
- **False positives.** It reports a steady 10–18 % on clean scenes. Here they are 12.1 % and 10.0 % of all Narrations, and 22 of 101 flags.
- **Inferred.** The guess of ticket 01, that a clean history would help more than one sentence, was not tested. A and B had a clean history and still slipped at Narration 4. Game C had both a clean start and the sentence, so it cannot separate them.

## Verdict

- **Known.** Most of the checker's `wrong_person` is real: about three in four flags. The rest are false positives on "he" for a male Character.
- **Inferred.** A person rule in the preset is the one lever tried. It cannot go in as written: the Narrator preset serves every Perspective, so "you" is wrong in third.
- **Proposal, not made.** [05](../issues/05-build-the-perspective-rule-in-the-narrator-presets.md): one ordinary preset sentence in each Narrator System preset that uses `{{narrative_perspective}}`, measured out of sample.

## Cost

- **Known.** `usage.opencode.list_cost`: games $0.2164 + $0.3444 + $0.4008, scoring $0.1179, replays $0.1973 + $0.1287. **Total $1.4055** of $1.50. The second reading (29 items) made no `list_cost` call.
- **Not known.** What the reader and reviewer sub-agents cost; they run on Anthropic models.

## Not verified

- Game B stopped on a 429 at Narration 30 (3 failed calls), resumed on the same Game for 70 Cycles, and its pack was rebuilt from the database (`client_died` in `run.json`, no wall time).
- Game C has no repeat; the replays were not read; `narration-second-low` and the third-Perspective and Interactive Fiction sets were not run; the pre-rewrite presets were not replayed; Impersonate flags and event Narrations were not read.

## Evidence

`~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-01/`: setups, `runs/`, `scores/`, `replay-{a,b}/`, `items-{a,b,c}.json`, `reader/` and `reader2/` (brief, chunks, labels), `reader-key/`, `reader2-key/`, `reader-unblinded.json`, `reader2-unblinded.json`, `scripts/`.
