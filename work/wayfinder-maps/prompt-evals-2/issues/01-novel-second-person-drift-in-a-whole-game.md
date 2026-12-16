# Find why novel second person still drifts in a whole Game

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

In a whole Novel Game in second person, how much of the Narration's `wrong_person` is a real slip of the model, how much is a false positive of the checker, and does any change bring it down to where the third person is?

## Context

- **Known.** With the shipped Narrator presets (`"the protagonist"`, migration 42), Narration `wrong_person` on the replay sets is 1.7 % (`narration-third-low`), 10.0 % (`narration-if-low`), 23.3 % (`narration-second-low`) and 45.0 % (the 20 stored histories of `new-second`), 60 answers each. The two second-person sets are the 23–45 %. See [the `diag-protagonist` table](../../../_closed/prompt-evals/assets/whole-game-check.md#causal-diagnosis-of-novel-second-person-narration-t11-diag-second).
- **Known.** The owner's `"the protagonist"` fix matched the pre-rewrite level on 3 of 4 sets. It did not on `new-second`: 45.0 % against 33.3 % (pooled over the four sets 20.0 % against 17.1 %). No single set cleared its own repeat spread, so each difference is inside the noise of 3 repeats.
- **Known.** The whole-Game run `new-second` read 55.0 % on the Narration (27 `'Julian'` outside quotes, 28 Jev-only flags), against 27.3 % for `ref-second` (4 and 23). Its slips began at Cycle 3, and the Trigger Narration of Cycle 8 wrote "Julian" in the third person ([whole-game-check.md](../../../_closed/prompt-evals/assets/whole-game-check.md)).
- **Known.** That run was played on `deb826fd`, before migration 42. The fix was measured only by replaying stored histories. Inferred: nobody has played a whole second-person Game with the shipped presets.
- **Known.** The Jev check carries a steady false-positive rate of about 10–18 % on clean second-person scenes with male Characters: all 27 inspected flags of the Interactive Fiction packs were false positives. Inferred: part of the 23–45 % is the checker, and how much is not known. Only the script count (`'Julian'` outside quotes) is certain.
- **Inferred.** An early slip stays in the history and feeds the next Narrations: `pre-rewrite` itself reads 33–42 % on the histories of `new-second`, and ticket 09's trials C and G found a baseline of about 27 % for Novel `second × past`.
- **Known (owner, 2026-12-13).** The `second × past` combination stays an option for the player to choose, because its rate is 26.7–30.0 % ([trial-results.md](../../../_closed/prompt-evals/assets/trial-results.md)). So this ticket is not a blocker for any shipped preset.
- **Guessed.** A history that holds no early slip would help more than another sentence in the preset.
- **Evidence (copies, 2026-12-15).** `~/.local/share/chronicler-evidence/prompt-evals-2/ticket-11/runs/second/trial-1` (`new-second`), `.../ticket-08/autoplay-p2/second/trial-1` (`ref-second`), `.../ticket-11/scores/new-second/`, `.../ticket-11/diag-protagonist/on-new-second/`.

## Done when

- At least two fresh 100-Cycle Novel second-person Games with the shipped presets, at reasoning `low`, are played and scored with `scripts/eval/loop.py score-pack`.
- Every Narration flag is sorted by reading it (a script count of `'Julian'` outside quotes, and `judge-sonnet` in chunks for the rest) into a real slip, a false positive of the checker, or a case the criteria leave open. The real rate is stated with its spread, with the Cycle where the first slip comes.
- Either a change is proposed and measured against the shipped version on the replay sets and one whole Game, or the answer says that none was found, with the reason. A change that needs code in `src/` becomes a build ticket on this map.
- The findings are in `../assets/` and linked here.

## Answer (2026-12-16)

Findings, tables and the cost are in [second-person-drift.md](../assets/second-person-drift.md).

- **Real rate.** Two fresh 100-Cycle Games with the shipped presets have a real slip in 36.4 % and 42.0 % of the Narrations (the checker says 48.5 % and 53.0 %). About three of four flags are real; the other flags (11–12 % of all Narrations) are false positives on a "he" for a male Character, and none of 26 unflagged controls was a slip.
- **The script count undercounts.** `'Julian'` outside quotes is 22 and 19 of the real 36 and 42. The rest are "him"/"his" for Julian. The first real slip is at Cycle 4 in both Games, with a clean history; names come from Cycle 16 and dominate the last third.
- **Cause.** Guessed: the request names Julian about 20 times in the third person (known for one request) and the preset only says "second-person limited perspective", with no rule on how to call him.
- **Change.** One `Person:` sentence at the end of the Narrator's `<output_format>` cut the checker's rate by 15.0 and 16.7 points on two replay sets (each inside its spread) and gave 0 real slips in 100 Narrations in one whole Game, with `ai_prose`, `wrong_tense` and length unchanged.
- **Build.** The sentence is only right for second person, so it needs code or a preset per person: [05](05-build-the-person-rule-in-the-narrator-preset.md). Not verified: the spread of the changed Game (n = 1), the third-person and Interactive Fiction sets, and the cost of the readers.
