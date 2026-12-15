# Results of the prompt trials (ticket 09)

Every prompt trial of [Run the prompt trials](../issues/09-run-the-prompt-trials.md), both batches, on the model and criteria that [criteria.md](criteria.md) fixes. Per the 2026-12-12 amendment ("trials learn, a rewrite ships"), each single-change trial below produces a finding for [Write each preset from the trial results](../issues/10-write-each-preset-from-the-results.md) rather than a patch pasted into a preset. "Beyond the spread" in a table compares a version's mean against `base` using the larger of the two repeat spreads, computed by `loop.py score` ("Change against `base`"); a `–` leaves the row out because the judge has not passed its check ("not passed" rows are report only, and the blind `judge-hydrogen` reading in ticket 10 checks them on the full rewrite, in chunks of about 10 to 15 stories per subagent call: map Notes).

- **Model and effort.** OpenCode Go `deepseek-v4.1-flash`. Batch 1 and every Batch 2 trial but B ran reasoning effort `low`, `max_tokens` 2048; Trial B reran one version at `medium`.
- **What a mean is.** A percentage of answers with the fault (`wrong_person`, `wrong_tense`, `parroting`, `writes_julian`, `not_a_short_action`, `opens_by_repeating_the_last_line`, `false_reference`, `writes_past_julian`, `length_in_range`, the seven BF criteria) or a mean score (`ai_prose` 0–4, `too_often_a_question` 0–1). The spread is the highest repeat value minus the lowest.
- **Evidence.** Batch 1: `~/.local/share/chronicler-evidence/prompt-evals/ticket-09/{style,length,person,impersonate-second,impersonate-if,base-*}` and the parroting trial in `~/.local/share/chronicler-evidence/prompt-evals/parroting-trial/`. Batch 2: `~/.local/share/chronicler-evidence/prompt-evals/ticket-09/batch-2/`. The version files are in `ticket-09/versions/` and `ticket-09/batch-2/versions/`; every edit was checked against 100 % of the cases of its set before the first call.
- **Validity.** Every trial in this file: 0 invalid answers, 0 cut-off answers, 0 failed calls. The only holes are checker calls that failed at the provider and were not retried inside the pass — one `writes_past_julian` and one `false_reference` verdict in Batch 1's `impersonate-if`, one `writes_julian` verdict in Batch 2's `narration-removals-and-persona` (`no-parroting-rule`) and one in `narration-reasoning-medium`; they show as "Missing verdicts: 1" and leave that criterion's denominator at 59.

## Batch 1 (already scored, restated here for the rewrite)

| Trial | Case set | Versions | Criteria scored | Answers |
|---|---|---|---|---|
| `style` | `narration-issue73` (20 cases) | `base`, `style-plain`, `style-marinara` | 9 Narration criteria | 60 per version |
| `length` | `narration-issue73` | `base` + 5 length options | 9 + `length_in_range` | 60 per version |
| `person` | `narration-second` (20) | `base`, `person-closing-line`, `turn-description` | 9 | 60 per version |
| `impersonate-second` | `impersonate-second` (20) | `base` + 4 | 7 Impersonate criteria | 60 per version |
| `impersonate-if` | `impersonate-if` (20) | `base` + 4 | 7 | 60 per version |
| parroting trial | issue 73's 20 points | `base`, `own-words`, `yes-and` | `parroting`, AI prose, question rate, copy-run script | 60 per version |

### Style (`style`) — cost $0.506

| Version | ai_prose | wrong_person | wrong_tense | parroting (np) | skips_ahead (np) | $ |
|---|---|---|---|---|---|---|
| `base` | 1.0 (0.9–1.0) | 1.7 (0–5) | 1.7 (0–5) | 1.7 | 5.0 | 0.161 |
| `style-plain` | 0.9 (–0.1, spread 0.2, no) | 0.0 (–1.7, 5, no) | 0.0 (–1.7, 5, no) | 1.7 | 1.7 | 0.155 |
| `style-marinara` | 1.0 (+0.0, 0.1, no) | 0.0 (–1.7, 5, no) | 1.7 (+0.0, 5, no) | 3.3 | 1.7 | 0.190 |

**Finding:** neither rewording of the style block moves AI prose beyond the spread (0.1 of 4 levels), and Marinara's long slop list (`style-marinara`) leaves every other criterion where it was. The style block is not the lever for AI prose; ticket 10 should keep the shipped block's shape (plain, specific prose, one contrast-frame sentence) and not spend length on a slop catalogue.

### Length (`length`) — cost $0.937

| Version | `length_in_range` | Median words | ai_prose | $ |
|---|---|---|---|---|
| `base` (today's Flexible paragraph) | – (not applicable: no option line) | 132 | 0.9 | 0.156 |
| `length-flexible` | – (Flexible needs a scene judge) | 122 | 1.0 (+0.0, 0.2, no) | 0.156 |
| `length-one-sentence` | **51.7** (45–60) | 53 | 0.8 (–0.2, 0.1, **yes**) | 0.129 |
| `length-short` | **0.0** (0–0) | 116 | 0.9 (–0.1, 0.1, **yes**) | 0.147 |
| `length-moderate` | **0.0** (0–0) | 192 | 1.1 (+0.1, 0.1, **yes**) | 0.160 |
| `length-long` | **51.7** (50–55) | 296 | 1.2 (+0.3, 0.3, no) | 0.190 |

**Finding:** the length request works when it names a plain word range. Short (<150) and Moderate (150–300) hit their range in 60 of 60 answers; One Sentence and Long miss in about half (Long's median is 296 words, just under its own 301-word floor, and it doubles the time per answer and the reasoning tokens). AI prose rises with length (0.9 at base, 1.2 at Long). For ticket 10: ship a length sentence with a real range, keep **Short** and **Moderate** as the options offered to the owner, drop One Sentence and Long, and do not try to make Flexible measurable without a scene judge. Ticket 10 also needs the owner's choice between per-Game lengths, which is an engine issue, not a wording one.

### Person (`person`) — cost $0.307

| Version | `wrong_person` | `wrong_tense` | ai_prose | $ |
|---|---|---|---|---|
| `base` | 46.7 (45–50) | 1.7 (0–5) | 1.1 | 0.104 |
| `person-closing-line` | 43.3 (–3.3, spread 20, no) | 0.0 (–1.7, 5, no) | 1.0 | 0.101 |
| `turn-description` | 31.7 (–15.0, spread 20, no) | 0.0 (–1.7, 5, no) | 1.0 | 0.102 |

**Finding:** on this set the third-person voice block calls Julian "you" in 46.7 % of Narration answers. Naming the turn structure (a description of user/assistant turns as Player Input and Narrator Narration) is the best of the three, but its 15-point gain sits under a 20-point spread, so the rule drops it. Batch 2 Trial C repeats the test on the clean `narration-second-low` set (26.7 % base) and gets the same answer. The fault is not a missing explanation of who "you" is; it belongs to the second-person × past-tense combination (see the voice matrix).

### Impersonate, Novel second person (`impersonate-second`) — cost $0.290

| Version | `wrong_person` | `not_a_short_action` | `too_often_a_question` | `opens_by_repeating…` (np) | $ |
|---|---|---|---|---|---|
| `base` | 93.3 (90–95) | 0.0 | 0.3 | 20.0 | 0.054 |
| `next-turn-role` | 78.3 (–15.0, 25, no) | 0.0 | 0.2 | 15.0 (–5.0, 10, no) | 0.063 |
| `next-turn-closing` | 88.3 (–5.0, 10, no) | 0.0 | 0.3 | 20.0 | 0.056 |
| `ends-on-action` | 83.3 (–10.0, **5, yes**) | 0.0 | 0.3 | 28.3 (+8.3, 10, no) | 0.059 |
| `opens-with-his-answer` | 91.7 (–1.7, 20, no) | 0.0 | 0.3 | 15.0 (–5.0, 10, no) | 0.058 |

**Finding:** the Impersonate preset writes the Input in the wrong person in 93 % of answers, and none of the four single sentences fixes it — the best is still 78 %. `ends-on-action` clears the spread only because the base's own spread is small, and it still leaves 83 % faulty, so it is not a fix. Batch 2 Trial E tests the wording that works (name the pronouns) instead of one more nudge.

### Impersonate, Interactive Fiction (`impersonate-if`) — cost $0.304

| Version | `wrong_person` | `not_a_short_action` | `writes_past_julian` (np) | ai_prose | $ |
|---|---|---|---|---|---|
| `base` | 63.3 (60–65) | **100.0** | 32.4 | 0.9 | 0.059 |
| `next-turn-role` | 46.7 (–16.7, **5, yes**) | 98.3 | 23.3 | 1.0 | 0.064 |
| `next-turn-closing` | 70.0 (+6.7, 10, no) | 100.0 | 35.0 | 1.0 | 0.059 |
| `ends-on-action` | 56.7 (–6.7, 25, no) | 100.0 | 21.7 | 0.9 | 0.060 |
| `opens-with-his-answer` | 63.3 (+0.0, 5, no) | 100.0 | 40.0 | 1.0 | 0.062 |

**Finding:** two faults, not one. Every answer is prose where an Interactive Fiction player types a short Action (100 % of 60), and 63 % are in the wrong person. Telling the model that its answer becomes the player's next user turn is the only single sentence that clears the spread, and it cuts the wrong person by 16.7 points. Neither sentence touches `not_a_short_action`. Batch 2 Trial F restates the output as an Action and adds the pronoun rule.

### Parroting (`parroting-trial.md`) — cost $0.0876 plus a $1.67 reference reading

| Version | Parroting (Opus reader) | copy run (script) | ai_prose | median words |
|---|---|---|---|---|
| `base` (shipped ban) | 6.7 % (4/60) | 45.0 % | 1.14 | 130.5 |
| `own-words` | 11.7 % (7/60) | 46.7 % | 1.13 | 130 |
| `yes-and` | 10.0 % (6/60) | 45.0 % | 1.13 | 130.5 |

**Finding:** replacing the ban with a positive wording does not lower parroting; both wordings score above the ban and every difference is inside a 25-point per-repeat spread. The literal copy run appears in 45 % of answers under all three texts, so the ban by name is not what suppresses copying. The shipped BAD example ("Gooner?") asks for exactly the kind-3 repeat that `criteria.md` calls *not* a fault. For ticket 10: keep one ban sentence, delete the EXAMPLE/BAD/GOOD lines, and do not try to fix parroting with wording.

## Batch 2

Reasoning effort `low` unless stated. `--repeats 3`, `--workers 4`, `--budget 2.0` per trial, `--max-tokens` left at the stored 2048.

### Trial A — `narration-removals-and-persona` on `narration-third-low` (Novel, third, past) — cost $0.414, 300 answers

| Version | wrong_person | wrong_tense | ai_prose | writes_julian (np) | parroting (np) | $ |
|---|---|---|---|---|---|---|
| `base` | 0.0 (0–0) | 0.0 (0–0) | 1.0 (1.0–1.0) | 0.0 | 0.0 | 0.077 |
| `no-free-will` | 1.7 (+1.7, spread 5, no) | 1.7 (+1.7, 5, no) | 1.0 (–0.0, 0.2, no) | 0.0 | 3.3 (+3.3, 5, no) | 0.084 |
| `no-parroting-rule` | 0.0 (+0.0, 0, no) | 0.0 (+0.0, 0, no) | 0.9 (–0.1, 0.1, no) | 1.7 (+1.7, 5, no) | 0.0 (+0.0, 0, no) | 0.075 |
| `persona-rule-novel` | 1.7 (+1.7, 5, no) | 0.0 (+0.0, 0, no) | 1.0 (+0.0, 0.1, no) | 0.0 (+0.0, 0, no) | 1.7 (+1.7, 5, no) | 0.090 |
| `one-word-glossary` | 0.0 (+0.0, 0, no) | 0.0 (+0.0, 0, no) | 0.9 (–0.0, 0.2, no) | 0.0 (+0.0, 0, no) | 1.7 (+1.7, 5, no) | 0.089 |

**Finding:** this set is already clean — the shipped preset holds person, tense, parroting and writes-Julian at zero — so no change has anything to improve and none is kept. Removing the "free will, intellect, and emotional intelligence" opening costs +1.7 points on both person and tense (inside the spread, but it never helps), and the batch-1 style trial agrees that the ban and the slop list are not levers. `one-word-glossary` removes every mixed term from the request (1 × "the user", 1 × "the protagonist", 1 × "the player character" → 0, with a two-line glossary) at no measurable cost, so it is the one change ticket 10 can carry on cleanliness grounds, not as a scored winner. `persona-rule-novel` cannot show a gain because the shipped Agency Rule already writes Julian 0 % of the time.

### Trial B — `narration-reasoning-medium` on `narration-third-low` — cost $0.077, 60 answers

| Effort | wrong_person | wrong_tense | ai_prose | parroting (np) | Reasoning tokens (median/max) | Median latency | Answers $ |
|---|---|---|---|---|---|---|---|
| `low` (Trial A `base`) | 0.0 | 0.0 | 1.0 | 0.0 | 59 / 467 | 3.40 s | 0.0391 |
| `medium` | 1.7 | 0.0 | 0.9 | 1.7 | **109 / 763** | 3.71 s | 0.0351 |

**Finding:** medium effort buys nothing measurable. It roughly doubles the reasoning tokens, adds about 0.3 s to the median answer and moves AI prose by 0.1 of 4 levels in the wrong direction and the wrong person by 1.7 points (one answer). The answer cost is flat, so there is no budget argument for it either. Ticket 10's presets stay tested at `low`, and the engine's default effort need not change.

### Trial C — `narration-second-clean` on `narration-second-low` (Novel, second, past) — cost $0.183, 180 answers

| Version | wrong_person | wrong_tense | ai_prose | $ |
|---|---|---|---|---|
| `base` | **26.7** (20–35) | 3.3 (0–5) | 0.9 | 0.056 |
| `turn-description` | 21.7 (–5.0, spread 15, no) | 0.0 (–3.3, 5, no) | 0.9 | 0.058 |
| `turn-description-plus-glossary` | 23.3 (–3.3, spread 15, no) | 0.0 (–3.3, 5, no) | 0.9 | 0.068 |

**Finding:** the turn description does not fix second person in the past tense (26.7 → 21.7, inside a 15-point spread), and adding the glossary and consistent naming does not help either (23.3). Both versions do bring tense to zero, which is all they can claim. The change is dropped. With Batch 1's `person` trial this is the second time the same idea fails on two different sets of second-person-past points, so the cause is not a missing explanation of the turn shape.

### Trial D — `narration-if-persona` on `narration-if-low` (Interactive Fiction, second, present) — cost $0.249, 180 answers

| Version | wrong_person | wrong_tense | ai_prose | writes_julian (np) | $ |
|---|---|---|---|---|---|
| `base` | 5.0 (5–5) | 1.7 (0–5) | 0.8 | 1.7 | 0.081 |
| `persona-rule-if` | 10.0 (+5.0, spread 10, no) | 3.3 (+1.7, 5, no) | 0.8 (+0.0, 0.1, no) | 0.0 (–1.7, 5, no) | 0.082 |
| `no-free-will` | **13.3 (+8.3, spread 5, yes)** | 1.7 (+0.0, 5, no) | 0.8 (+0.0, 0.2, no) | 3.3 (+1.7, 5, no) | 0.086 |

**Finding:** the Interactive Fiction set is the cleanest cell in the matrix; the shipped Agency Rule beats `criteria.md`'s IF sentence (which doubles the wrong person to 10 %), and removing the "free will, intellect, and emotional intelligence" opening costs 8.3 points of wrong person beyond the spread. Trial D therefore answers two questions for ticket 10: keep the shipped Interactive Fiction Agency Rule as it is, and keep the narrator's opening identity sentence in both modes.

### Trial E — `impersonate-second-clean` on `impersonate-second-low` (Novel, second, past) — cost $0.142, 300 answers

| Version | wrong_person | not_a_short_action | too_often_a_question | ai_prose | Median words | $ |
|---|---|---|---|---|---|---|
| `base` | **75.0** (70–85) | 0.0 | 0.4 (0.2–0.5) | 1.0 | 134 | 0.029 |
| `next-turn-role` | 85.0 (+10.0, spread 30, no) | 0.0 | 0.3 | 1.0 | 128 | 0.033 |
| `plain-second-person` | 18.3 (–56.7, spread 15, **yes**) | 0.0 | 0.3 | 1.1 | 128 | 0.024 |
| `next-turn-and-plain-second` | **8.3 (–66.7, spread 15, yes)** | 0.0 | 0.4 | 1.1 | 138 | 0.026 |
| `ends-on-action-positive` | **95.0 (+20.0, spread 15, yes — worse)** | 0.0 | **0.2 (–0.2, 0.2, no)** | 1.1 | 146 | 0.030 |

**Finding:** the base writes the Input in the first person (`"I"`, `"my"`) in three answers out of four on this set — worse than the ~45 % first seen on the same story, and the direction is the same. The pronoun sentence is the fix and it is the largest single-change gain in the whole of ticket 09: 75 → 18.3, and with the next-turn sentence 75 → 8.3. The "your answer is the player's next user turn" sentence neither helps nor hurts the person, and the "end on an action" sentence improves the question rate (0.4 → 0.2) but pushes the wrong person to 95 %, so it must never ship without the pronoun rule. AI prose is unmoved (1.0 → 1.1). For ticket 10: the Impersonate preset states `you`/`your`, bans `I`/`my`/`Julian`/`he` outside dialogue, drops "as the story does", and may keep the next-turn sentence for message-shape reasons only. The question rate needs its own lever that does not touch person.

### Trial F — `impersonate-if-clean` on `impersonate-if-low` (Interactive Fiction, second, present) — cost $0.107, 180 answers

| Version | wrong_person | not_a_short_action | too_often_a_question | ai_prose | Median words | $ |
|---|---|---|---|---|---|---|
| `base` | **73.3** (70–75) | **98.3** (95–100) | 0.3 | 1.0 | 128 | 0.034 |
| `if-short-action` | 56.7 (–16.7, spread 10, **yes**) | 93.3 (–5.0, 5, no) | 0.2 (–0.0, 0.2, no) | **0.7 (–0.3, 0.3, yes — better)** | 48 | 0.028 |
| `if-short-action-and-you` | **6.7 (–66.7, spread 5, yes)** | 86.7 (–11.7, 20, no) | 0.1 (–0.1, 0.0, yes — better) | **0.7 (–0.3, 0.3, yes — better)** | 47 | 0.045 |

**Finding:** the Interactive Fiction Impersonate fails on both faults at once (98 % too long, 73 % wrong person) and the two versions fix them unevenly. Restating the output as an Action cuts the words in half (128 → 48 median) and lowers AI prose from 1.0 to 0.7, but leaves the person at 56.7 %; adding the pronoun rule takes person to 6.7 % and the question rate to 0.1, and it is the only version in ticket 09 that improves AI prose beyond its spread. Under the old 30-word guess `not_a_short_action` barely moved (98.3 → 86.7) because "one or two brief sentences" lands at a 47-word median (p75 54). Per owner decision (2026-12-13), `SHORT_ACTION_MAX_WORDS` was raised from 30 to 60 in `scripts/eval/checkers/not_a_short_action.py`: at 60 words, `base` still flags **96.7 %** (58/60) while `if-short-action-and-you` drops to **25.0 %** (15/60 — 8 multi-paragraph answers and 7 over 60 words).

### Trial G — the 8 Person × Tense × Mode combinations (`voice-8-combos`)

The five missing combinations were played as 15-Cycle Autoplay games (`cycles: 15`, `token_limit: 1,200,000`, `restart_limit: 5`, `repeats: 1`, `history_tokens: 16000`) on fresh databases `db/voice8_<combo>.db`, three probe servers on ports 3061–3063, all killed as soon as the fifth game finished (the ports were then checked closed with `curl` and a socket connect). Every game reached 15 Cycles and stopped on `budget`, with no restart and no failed call; tokens 183k–213k, 180–218 s each. Each pack was exported to `batch-2/voice-8-combos/packs/<combo>/`, and 10 Narration points of it were replayed 3 times through `loop.py` (30 answers) and scored on `wrong_person` and `wrong_tense`; the temporary case sets `voice8-*` were removed from `scripts/eval/cases/` afterwards.

| Mode | Person | Tense | Source of the answers | Answers | wrong_person | wrong_tense | Flagged (> 10 %) |
|---|---|---|---|---|---|---|---|
| novel | third | past | Trial A `base` (`narration-third-low`) | 60 | 0.0 | 0.0 | no |
| novel | third | present | `voice8-novel-third-present` | 30 | 3.3 | 0.0 | no |
| novel | second | past | Trial C `base` (`narration-second-low`) | 60 | **26.7** | 3.3 | **yes — wrong person** |
| novel | second | present | `voice8-novel-second-present` | 30 | 0.0 | 6.7 | no |
| if | third | past | `voice8-if-third-past` | 30 | 3.3 | 3.3 | no |
| if | third | present | `voice8-if-third-present` | 30 | 0.0 | 0.0 | no |
| if | second | past | `voice8-if-second-past` | 30 | **30.0** | 3.3 | **yes — wrong person** |
| if | second | present | Trial D `base` (`narration-if-low`) | 60 | 5.0 | 1.7 | no |

Costs: $0.015, $0.019, $0.017, $0.018, $0.017 in the order of the five new games (answers plus the two checker criteria each).

**Finding:** the matrix is not uniformly broken; one cell is. Both combinations that put **second person in the past tense** fail, in both modes (26.7 % and 30.0 %, verified in the raw outputs as real third-person slips like *"looked at him"* and *"his waistcoat"*), while second person in the **present** tense is clean (0.0 % and 5.0 %). Third person is clean in every mode and tense (0.0–3.3 %). Wrong tense is at or under 6.7 % everywhere, so it is never the reason to remove a combination. Per `criteria.md` the two failing combinations are proposed to the owner for removal from the Game — or, better, re-checked after the ticket 10 rewrite, because today a second-person past-tense Game slips into `"him"`/`"his"` about one time in four, and no wording tried in Batch 1 or Batch 2 fixed it beyond the spread of the repeats.

## Cost, and the one line that is still blocked

- **Batch 1:** about $2.91 of loop spend (style $0.506, length $0.937, person $0.307, impersonate-second $0.290, impersonate-if $0.304, the five base replays $0.568), plus $0.0876 for the parroting trial and about $1.67 for its one blind Opus reading.
- **Batch 2:** **$1.170** for Trials A–F (A $0.414, B $0.077, C $0.183, D $0.249, E $0.142, F $0.107) and **$0.0865** for Trial G's five scorings — **$1.257 measured by the loop**, inside the $7.00 cap; the five 15-Cycle Autoplay games themselves cost roughly **$0.20** more (inferred from their ~1.0 M input and 52 k output tokens at the loop's own per-call rate; the server does not report a priced total), so Batch 2 stayed under about $1.46.
- **Blocked:** the off-map **Quantifier line** trial (ticket 01's "remove the Quantifier lines" line and [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md)) has no prompt trial here and remains blocked on that human-in-the-loop issue. Nothing in this file measures a Quantifier prompt, and `loop.py`'s Quantifier criteria score the labels of issue 73 only.
- **What these trials cannot show.** Each criterion is scored on 60 (or 30) answers, and a rare fault (2 %) moves by 1 or 2 answers inside the repeat spread. A real but small effect — under about 5 points for a 60-answer trial, under about 15 for the 20-point Batch 1 sets — would not be visible. Every answer is a replay of one stored history per point, so the trial measures the last request against histories written under the older preset. The voice matrix's five new cells rest on 30 answers each, half the size of the three older cells, so their rates carry about twice the uncertainty; the two flags are 26.7 % and 30.0 %, far outside it.

## Owner decisions (2026-12-13)

1. **Keep `second person × past tense` for now.** Because only one of the four person × tense pairs struggles, leave the choice to the player and re-check it after ticket 10's rewrite.
2. **Raise `not_a_short_action`'s word limit to 60 words.** Updated `SHORT_ACTION_MAX_WORDS` from 30 to 60 in `scripts/eval/checkers/not_a_short_action.py` (at 60 words, Trial F `base` still flags 96.7 % while `if-short-action-and-you` drops to 25.0 %).
3. **Add an engine issue for a per-Game response length setting.** Filed as [issue 88](../../../issues/in-progress/88-feature-per-game-response-length-option.md).
