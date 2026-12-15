# Run one whole game with the rewritten presets

Type: task (AFK)
Status: resolved
Blocked by: 05, 10

## Question

Does a whole Autoplay run with the rewritten presets hold up against a reference run on the commit before them?

## Context

- **Why (owner, charting).** A gain on single calls may not hold over a long story. Only a whole game shows: the cache over a long history, history cuts, drift of repetition and voice, a wrong state feeding the next Narration, Triggers, early stops, and the budget end to end ([survey](../../../issues/assets/74-prompt-eval-loop/survey.md)).
- **How (known).** `python scripts/trial.py run` on `redmist_julian`, about 3 M tokens and 20 minutes for 100 Cycles, and `trial.py compare` for the two packs. Score both runs with the judges of [Build and check the judges](07-build-and-check-the-judges.md), and the eight criteria with no passing checker by one blind `judge-hydrogen` reading of both runs ([criteria.md](../assets/criteria.md)), in chunks of about 10 to 15 stories per subagent call (map Notes).
- If the run shows harm, use the single-change results of ticket 09 to find which part of the rewrite caused it.
- An engine change from [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) that is built on this map adds its ticket to the Blocked by line.

## Done when

The run holds up against the reference, or the change that caused harm is found and dropped. The owner approves the merge.

## Answer

Merged into `main` (`f0607021`, from branch `prompt-evals-11-whole-game-check`).

- **Whole-game Autoplay packs (`redmist_estate`, `julian`, `deepseek-v4.1-flash`, reasoning `low`):** Full report in [whole-game-check.md](../assets/whole-game-check.md), comparing 100-Cycle rewritten runs (`new-third`, `new-second`, `new-if`) against pre-rewrite ticket-08 part-2 reference runs (`ref-third`, `ref-second`, `ref-if`), plus a 15-Cycle Interactive Fiction `second × past` check (`if-second-past`).
  - **Interactive Fiction (clear win):** `not_a_short_action` dropped `100.0% → 0.0%` (median Input `139 → 37` words), Impersonate first-person `"I"` leakage dropped `70/100 → 0/100` (`0/15` on `if-second-past`), total tokens fell `21.7%` (`3.43M → 2.69M`), cost fell `32.9%` (`$0.1693 → $0.1136`), wall time fell `16.3%` (`1,697 s → 1,420 s`), Story memory calls fell `12 → 4`, and `if-second-past` scored `0.0%` on every passing fault checker.
  - **Novel third person (steady):** Passing checkers (`wrong_person` `0.0% → 0.5%`, `wrong_tense` `1.0% → 1.0%`, `ai_prose` `1.0 → 0.9`), Quantifier tracking (`0` bad JSON across all 6 packs), Trigger Narration, and stock-habit repetition held flat.
  - **Novel second person (mixed):** Impersonate first-person leakage dropped `45/100 → 0/100` (`wrong_person` `87.0% → 18.0%`), while Narration `wrong_person` jumped `27.3% → 55.0%` (`'Julian'` outside quotes `4/99 → 27/100`), amplified after early Cycle 3 / Cycle 8 third-person slips.
- **Blind `judge-hydrogen` reading (120 shuffled items in 12 chunks of 10, 30 ref vs 30 rewrite per kind, 44/44 quotes verified):** Impersonate `opens_by_repeating_the_last_line` improved (`12/30 → 7/30`), `writes_past_julian` stayed `0/30`, `false_reference` was higher (`3/30 → 9/30`, concentrated in Novel); Narration `garbled_sentence` and `tells_the_whole_mystery` stayed `0/30`, while `logic_or_continuity_error` (`2/30 → 6/30`), `skips_ahead` (`0 → 1`), `writes_julian` (`1 → 2`), and `parroting` (`0 → 1`) were slightly higher on the single-Game rewrite sample (`n = 30`).
- **Narrator `{{user}}` cleanup & Migration 42:** Following owner review of injecting `{{user}}` into Narrator rules (`9` mentions in `system_default` and `9` in `system_if_default`, plus the glossary sentence), a four-set controlled sweep (`diag-protagonist`, 240 answers/version, `$0.71`) showed replacing `{{user}}` with `"the protagonist"` lowered `wrong_person` against ticket 10's `rewrite` on all 4 Narrator sets (`25.0% → 20.0%` pooled, matching `pre-rewrite` on 3 of 4, each individual set inside repeat spread). Both `data/prompt_presets/system/default.json` and `system/if_default.json` now use `"the player"` / `"the protagonist"` with zero `{{user}}` mentions (updated in [preset-rewrite.md](../assets/preset-rewrite.md) and applied to existing version-41 databases by Migration 42 `refresh_system_default_presets`); Impersonate presets keep `{{user}}`.
- **Eval tooling:** Added `scripts/eval/loop.py score-pack` with per-kind early/mid/late thirds and `usage.opencode.list_cost` fallback in `scripts/trial.py`. Autoplay does not exercise the Rewrite panel, so a `Draft` rewrite of an Interactive Fiction Input stays unexercised.
