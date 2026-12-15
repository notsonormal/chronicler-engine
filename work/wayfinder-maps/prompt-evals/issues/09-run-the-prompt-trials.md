# Run the prompt trials

Type: task (AFK)
Status: resolved
Blocked by: 07, 08 (and 04 for the off-map Quantifier line only)

## Question

Score each prompt version against the base prompt on every criterion, with the loop and the judges.

## Context

Each version changes one thing against the base. Run a version that builds on another after it. A new idea for a prompt change becomes a line in this list, not a new ticket.

- **Narrator style block.** The current block (inventory rows N48 to N53), a plain rewrite with no booster words and no phrase list, and Marinara v13's Output Format adapted (texts: `narrator-style-*.txt` in [issue 73's trial folder](../../../issues/assets/73-prompt-rule-inventory/trial/)). First score the 160 Narrations that issue 73 already has; add samples only where the spread is too large to decide.
- **Reasoning above "low".** The shipped default became `low` on 2026-12-11 (`7e3de527`), so the base runs at `low`. Try `reasoning_effort: medium` for the Narrations, through a new Connection in the narration slot (settings have separate narration, Quantifier, Impersonate and Options slots). Issue 73 measured a median of 122 reasoning tokens and at most 607, with no Narration cut off at 2048.
- **A description of user turns and assistant turns** (owner, 2026-12-10). Each call sends the system message, then each Narration as an `assistant` message and each Input as a `user` message. The presets never say what a user turn holds or which person it uses. In a second-person Game, both kinds of turn say "you". What the model's own turn may contain follows the Persona rule of ticket 06.
- **Impersonate: the answer becomes the player's next turn** (owner, 2026-12-10). Today: "You are writing the next message as the player character, {{user}}. You are not the narrator." Try, for example, "write as {{user}}, to be given to the player as the user turn". Naming the person in the closing `output_format` line fixed perspective drift in 10 of 10 samples (commit `0e484b5f`), so try the new sentence in that place too.
- **One word for each thing, with or without a short glossary** (owner, 2026-12-10). Today the presets say "the user", "the player", "the protagonist", "the player character" and `{{user}}` for the same people. Run after the turn description.
- **Without the "free will" line.** Both system presets open "You are an interactive fiction author with your own free will, intellect, and emotional intelligence." Keep the job description that follows.
- **Length options** (owner, 2026-12-11). Marinara's five length options (texts in [criteria.md](../assets/criteria.md), "Length") on the same cases, scored by "stays in the range it asked for". If the options give clearly different lengths, a length choice for each Game becomes an engine issue.
- **Person and tense combinations** (owner, 2026-12-11). First an opening greeting for each person, then all 8 combinations, scored by Wrong person and Wrong tense; a combination with more than 1 wrong answer in 10 goes to the owner as a removal proposal ([criteria.md](../assets/criteria.md)).
- **The Persona rule of ticket 06** for each Mode (sentences in [criteria.md](../assets/criteria.md)), scored by "Writes Julian". Writes Julian is report only ([judges.md](../assets/judges.md), after ticket 13): the trial reports its count, and the blind `judge-opus` reading of [ticket 10](10-write-each-preset-from-the-results.md) checks it.
- **Parroting named as a positive target** (owner, 2026-12-11). Every style block bans the copy by name ("CRITICAL … Do not repeat, paraphrase, echo, or parrot ANY parts of it"), and the strongest ban copies most (45 of 60). A ban makes the banned behaviour more available (`/writing-for-agents`, "Negation"). Try two positive targets built on a leading word: "in their own words" and "yes, and" (ticket 06, Q9), scored by "Parroting"; watch for Characters who agree with everything under "yes, and". The owner asked for this trial now, before the eval loop exists (2026-12-11). **Result ([parroting-trial.md](../assets/parroting-trial.md), 2026-12-11): drop both.** Opus found parroting in 6.7 % of base Narrations, 11.7 % with "in their own words" and 10.0 % with "yes, and", all inside the spread between repeats; AI prose and length did not change. The script's copy count (45 % in every version) is mostly shared names, so ticket 01's 172 of 283 overstated the fault. Still to try: the base without the parroting paragraph, since it may do nothing either (as the Quantifier lines of ticket 05 did).
- **A Quantifier line for places off the map**, if [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) asks for one. [Measure a Quantifier that asks Jev first](12-measure-a-quantifier-that-asks-jev-first.md) gives a first measure on the 80 cases. Watch the stay score (98 to 100 % today): a line that invites new places may turn stays into false moves.

**First batch (coordinator, 2026-12-12).** The owner asked where the fixes are: none of the lines above had run except the parroting trial. The first batch takes the common faults that already have a checker that passes ([judges.md](../assets/judges.md)): the AI prose habits (the style block), length (the length options), the second person (the person line and the turn description), and Impersonate (the next-turn sentence, ending on a question, opening by repeating the last line). Ticket 01's second-person and Interactive Fiction Autoplay packs become case sets for it, so it does not wait for issue 78.

**A result is a finding, not a patch (owner, 2026-12-12).** Each version states the problem it fixes and why it should work. [Write each preset from the trial results](10-write-each-preset-from-the-results.md) uses the findings to write each preset again as one text. A version that removes text is as welcome as one that adds it. Single-change trials report the criteria whose checker passes; the full check applies to the rewrite.

For a version that targets a fault, first count how often the base prompt makes that fault on DeepSeek V4.1 Flash. If it is rare, report that and do not run the version.

## Done when

`../assets/trial-results.md` has, for each version, every criterion's score against the base, the spread between repeats, the cost, and the cut-off or failed calls.

## Answer (2026-12-13, merged `50ac0b2f`)

All Narration, Impersonate, length, reasoning-effort and 8-combination voice trials ran through `scripts/eval/loop.py` on OpenCode Go `deepseek-v4.1-flash` (`~$2.91` batch 1 + `~$1.46` batch 2, zero failed or cut-off answers) and are recorded in [trial-results.md](../assets/trial-results.md). Only the off-map Quantifier line remains blocked on HITL [ticket 04](04-moves-off-the-map.md).

- **Impersonate second person (largest win):** dropping "as the story does", naming the pronouns (`you`/`your`, not `I`/`my`/`Julian`/`he`) and adding the next-turn role line cuts `wrong_person` from **75.0 % → 8.3 %** in Novel second person and **73.3 % → 6.7 %** in Interactive Fiction.
- **Interactive Fiction Impersonate Action:** framing the output as a short Action halves median length (128 → 47 words), drops `too_often_a_question` (0.3 → 0.1) and is the only trial that improves AI prose beyond spread (1.0 → 0.7). Owner decided (2026-12-13) to raise `SHORT_ACTION_MAX_WORDS` from 30 to 60 in `scripts/eval/checkers/not_a_short_action.py` (at 60 words, `base` still flags 96.7 % while `if-short-action-and-you` drops to 25.0 %).
- **8 Mode × Person × Tense combinations:** 6 of 8 pass at 0.0–6.7 %; only `second person × past tense` fails (26.7 % Novel, 30.0 % Interactive Fiction, verified as third-person slips). Owner decided (2026-12-13) to keep it for now and let the player choose, re-checking after ticket 10's rewrite.
- **Length options:** Short (`<150`, median 116) and Moderate (`150–300`, median 192) hit 60/60 in range; One Sentence and Long miss ~52 %. Owner approved filing standalone [issue 88](../../../issues/in-progress/88-feature-per-game-response-length-option.md) for a per-Game response length setting.
- **What stays unchanged:** keep `reasoning_effort: low` (`medium` doubles reasoning tokens for zero gain), keep the Narrator opening identity sentence (removing it worsened IF `wrong_person` from 5.0 % → 13.3 %), keep the shipped Agency Rule and style shape, drop the negated parroting BAD/GOOD example block, and adopt consistent `the player` / `Julian` naming (`one-word-glossary`, 0 cost).
