# Perspective rule in the Narrator System Prompt Presets

Findings of [Build the Perspective rule in the Narrator presets](../issues/05-build-the-perspective-rule-in-the-narrator-presets.md), replayed, played, and read on 2026-12-16.

## Terms

- **known**: checked against the primary source in this work (a file, a count, a read text, or a test result).
- **inferred**: a conclusion, or a figure copied from [second-person-drift.md](second-person-drift.md) or another earlier record.
- **guessed**: no test.
- **Narration n**: the n-th Narration of the whole Game as numbered in `calls.jsonl` (`narration-<id>`), or the n-th scored Narration (`1..99`). The opening Narration and the event Narration are not scored.
- **real slip**: the Narration outside double quotes refers to the Persona (Julian) in the wrong Perspective (anything other than `"you"`/`"your"`/`"yourself"` in second Perspective, or `"you"`/`"I"` outside a Character's physical document in third Perspective). **False positive**: every `"he"`, `"him"`, or `"his"` outside quotes belongs to another Character, or a pronoun belongs inside a Character's physical document.
- **Flag**: a Narration that the `wrong_person` checker reports (the script finds `'Julian'` outside quotes, or Jev scores `"names him"` at `0.25` or more).

## Short answer

- **Known.** Both Narrator System Prompt Presets (`data/prompt_presets/system/default.json` and `data/prompt_presets/system/if_default.json`) now end `<output_format>` with one placeholder sentence using `{{narrative_perspective}}`, paired with Migration 47.
- **Known (out-of-sample replays).** Against `base` over 3 repeats, the candidate (`cand1`) cut `wrong_person` flags on `narration-new-second-low` from `55.0 %` to `41.7 %` (`-13.3` points, beyond the `10.0`-point spread) and `'Julian'` outside quotes from `14/60` to `9/60`. On `narration-second-low`, flags dropped from `28.3 %` to `20.0 %` (`-8.3` points, inside the `20.0`-point spread) and `'Julian'` dropped from `2/60` to `0/60`.
- **Known (third-Perspective guard).** On `narration-third-low`, `judge-hydrogen` read `30` of `120` outputs (`16` of `60` for `cand1`, `14` of `60` for `base`) and found **0 / 60 real slips (`0.0 %`)** in both versions. Both `cand1` flags (two repeats of `narration-410`) were transcribed physical letters written in italics (`*Dear Mr. Redmist...*`).
- **Inferred (n = 1 whole Game).** In one Novel second-Perspective Game with the shipped presets (`99` scored Narrations), `judge-hydrogen` found **3 / 99 real slips (`3.0 %`, 95 % Wilson interval `1.0–8.5 %`)**, down from `36.4 %` (Game A) and `43.0 %` (Game B) in [second-person-drift.md](second-person-drift.md). Zero singular `"he"`, `"him"`, or `"his"` slips for Julian occurred. Two slips used `"Julian"` (`narration-63`, `narration-267`) and `1` unflagged slip used plural `"them"` (`narration-175`).

## Shipped change

- **Preset sentence (known).** Appended as the final paragraph of `output_format` (after `Response Length:\n{{response_length}}`) in both `data/prompt_presets/system/default.json` (`system_default`) and `data/prompt_presets/system/if_default.json` (`system_if_default`), kept as standalone data-only copies with no `src/` code injecting wording:

  `Perspective: keep every reference to the protagonist outside quoted speech strictly in {{narrative_perspective}} person ("you" and "your" for second person, never the protagonist's name or third-person pronouns; the protagonist's name or third-person pronouns for third person, never "you"), while other characters remain in third person.`

- **Rendered forms (known).** Substituting `{{narrative_perspective}}` produces natural prose in both Perspectives:
  - **Second Perspective (`second`):** `...strictly in second person ("you" and "your" for second person, never the protagonist's name or third-person pronouns; the protagonist's name or third-person pronouns for third person, never "you"), while other characters remain in third person.`
  - **Third Perspective (`third`):** `...strictly in third person ("you" and "your" for second person, never the protagonist's name or third-person pronouns; the protagonist's name or third-person pronouns for third person, never "you"), while other characters remain in third person.`
- **Migration 47 (known).** `refresh_system_default_perspective` in `src/adapters/driven/storage/utils/plumbing.rs` calls `update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, MIGRATION_47_REFRESH)`, updating `system_default` and `system_if_default` only where `is_default = 1` while leaving player-edited copies untouched and keeping existing `parameters` and `response_length`. Unit tests `test_migration_47_refreshes_untouched_system_defaults_with_perspective_rule` and `test_migration_47_leaves_player_edited_system_copies_untouched` in `plumbing_tests.rs` prove both behaviors.

## Method

- **Replays (known).** `scripts/eval/loop.py run` extended for `"preset"` variants on `"narration"` (`system_default` and `system_if_default`), tested against `base` (`3` repeats × `20` cases = `60` answers per version, `deepseek-v4.1-flash`, reasoning `low`). `narration-new-second-low` holds `20` cases drawn from `runs/second/trial-1` of ticket 11. All `4` sets are out of sample for `cand1`.
- **Whole Game (known).** Fresh SQLite database (`db/p2_ticket05_second.db`) after Migration 47, played via `python scripts/trial.py run` (`bodyguard_intro_second`, `deepseek-v4.1-flash`, reasoning `low`, `16,000` history tokens, `100`-Cycle budget) and scored with `loop.py score-pack --passing-only`. The run hit its `3,600` s wall-time cap (`3601` s) at `99` Cycles (`99` scored `narration`, `1` `event`, `100` `impersonate`, `200` `quantifier`, `14` `story_memory`). It had `0` failed calls and `0` cut-off calls.
- **Blind readings (known).** Both readings used `judge-hydrogen` (the calibrated reference reader used in Antigravity, where `judge-sonnet` is not configured) with shuffled chunks, external blind keys, briefs reviewed by `reviewer`, and `100 %` verbatim quote verification by script:
  - **Third Perspective:** `30` of `120` `narration-third-low` outputs (`3` chunks of `10`), covering all `wrong_person` flags (`2` in `cand1`, `0` in `base`), all first- or second-person pronouns outside quotes (`0` extra items), plus `14` clean controls each for `cand1` and `base`. The remaining `44` `cand1` and `46` `base` outputs held zero first- or second-person pronouns outside quotes.
  - **Whole Game:** `53` of `99` scored Narrations (`4` chunks of `14/13/13/13`), covering all `26` checker flags, all `17` additional unflagged Narrations matching `\b(?:he|him|his|himself|he's|he'd|he'll|julian|julian's)\b` outside double quotes (closing ticket 01's contraction blind spot), plus `10` clean controls. The remaining `46` Narrations held none of those words outside quotes.

## Result 1: out-of-sample replays and guards (known)

| Set | Version | Checker `wrong_person` (repeats) | Spread | `'Julian'` | `ai_prose` | `wrong_tense` | Invalid |
|---|---|---|---:|---:|---|---|---:|
| `narration-second-low` | `base` | 28.3 % (30.0 / 35.0 / 20.0) | 15.0 | 2 / 60 | 1.1 | 0.0 % | 0 |
| `narration-second-low` | `cand1` | 20.0 % (20.0 / 10.0 / 30.0) | 20.0 | 0 / 60 | 1.0 | 0.0 % | 0 |
| `narration-new-second-low` | `base` | 55.0 % (50.0 / 55.0 / 60.0) | 10.0 | 14 / 60 | 0.8 | 0.0 % | 0 |
| `narration-new-second-low` | `cand1` | 41.7 % (40.0 / 45.0 / 40.0) | 5.0 | 9 / 60 | 0.9 | 0.0 % | 0 |
| `narration-third-low` | `base` | 0.0 % (0.0 / 0.0 / 0.0) | 0.0 | 14 / 60 | 0.9 | 0.0 % | 0 |
| `narration-third-low` | `cand1` | 3.3 % (5.0 / 0.0 / 5.0) | 5.0 | 12 / 60 | 0.8 | 3.3 % | 0 |
| `narration-if-low` | `base` | 6.7 % (0.0 / 5.0 / 15.0) | 15.0 | 0 / 60 | 0.8 | 1.7 % | 0 |
| `narration-if-low` | `cand1` | 11.9 % (15.8 / 15.0 / 5.0) | 10.8 | 0 / 59 | 0.8 | 6.8 % | 1 |

- **Known.** On `narration-third-low`, the blind reader judged all `30` sampled outputs `no_slip`, giving **`0 / 60` (`0.0 %`) real slips** for both `cand1` (`16/16` read `no_slip`, with both flags—two repeats of `narration-410`—confirmed as italicized physical letters `*Dear Mr. Redmist...*`) and `base` (`14/14` read `no_slip`). That clears the `<= 1.7 %` third-Perspective bar.
- **Known.** In the `narration-third-low` rows, `'Julian'` (`14 / 60` and `12 / 60`) counts literal `Julian` outside double quotes, which is expected in third Perspective. The `wrong_person` checker recorded `0 / 60` `'Julian'` faults there.
- **Known.** On `narration-if-low`, `1` `cand1` answer (`narration-411`, repeat 1) failed as `cut_off` (`finish_reason: "length"` after `2,048` reasoning tokens). Checker `wrong_person` (`6.7 % -> 11.9 %`, `4/60 -> 7/59`) and `wrong_tense` (`1.7 % -> 6.8 %`, `1/60 -> 4/59`) stayed inside the repeat spreads (`15.0` and `10.5` points).
- **Known.** Stored `base` requests in `narration-{second,third,if}-low` (`9eac382e`) and `narration-new-second-low` (`deb826fd`) predate Migration 42 (`"the protagonist"`) and Issue 88 (`Response Length`). Result 1 measures the combined preset delta over those stored baselines, while Result 2 isolates the Perspective rule against Ticket 01's post-Migration-42 Games.

## Result 2: whole second-Perspective Game (inferred against Ticket 01 baseline, n = 1)

| Game | Scored | Flags | `'Julian'` | Real `"him"`/`"his"` | Unflagged `"them"` | False positives | Open | Real slips | Real rate (95 % interval) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| Ticket 01 A (copied) | 99 | 48 | 22 | 14 | 0 | 12 | 0 | 36 | 36.4 % (27.6–46.2) |
| Ticket 01 B (copied) | 100 | 53 | 19 | 24 | 0 | 10 | 1 | 43 | 43.0 % (33.7–52.8) |
| Ticket 05 (shipped) | 99 | 26 | 2 | 0 | 1 | 24 | 0 | 3 | **3.0 % (1.0–8.5)** |

- **Known.** In the shipped Game, `24` of `26` checker flags (`26.3 %`, early/mid/late `6.1 / 30.3 / 42.4`) were false positives on male Characters. All `10` clean controls read `no_slip`.
- **Known.** Zero singular `"he"`, `"him"`, or `"his"` slips for Julian occurred (`2/99 = 2.0 %` on `"Julian"`/`"he"`/`"him"`/`"his"`, or `3/99 = 3.0 %` including plural `"them"`). The three slips were:
  1. `narration-63` (Narration `16`, `flagged+regex`): `"Julian Redmist, coming home"` — unquoted report of Carla's speech.
  2. `narration-175` (Narration `43`, `regex` only): `"shut behind them"` — plural `"them"` for Carla and Julian together before returning to `"you"` (detected because the same Narration also held `"he"` for another Character).
  3. `narration-267` (Narration `65`, `flagged+regex`): `"Pollock answered Julian's question"` (and `"When Julian asked"`).
- **Known.** On the `99` Narrations of the shipped Game: `ai_prose` `0.71` (`0.65 / 0.73 / 0.75`, and `0.8` across all `199` scored answers), `wrong_tense` `1.0 %` (`3.0 / 0.0 / 0.0`), median Narration length `146` words, max `340` (`150` / `340` across all `199` scored answers). No failed calls and no cut-off calls occurred.
- **Inferred.** Against Ticket 01's shipped Games A (`36.4 %`) and B (`43.0 %`), real second-Perspective slips dropped by more than `33` percentage points (`36.4–43.0 % -> 3.0 %`).

## Cost

- **Known.** Exact `usage.opencode.list_cost`:
  - Phase 1 replays: `$0.5443` (unrounded sum of `second-cand1` `$0.1138` + `new-second-cand1` `$0.1608` + `third-cand1` `$0.1454` + `if-cand1` `$0.1244`).
  - Whole Game: `$0.2085` (`414` calls).
  - Whole-Game scoring: `$0.0394` (`697` checker verdicts).
  - **Total: `$0.7922`** of the `$1.50` cap (`$0.7078` unused).
- **Not known.** What the `judge-hydrogen` and `reviewer` subagents cost.

## Not verified

- `judge-hydrogen` ran the blind readings in Antigravity (calibrated reference reader). Antigravity does not configure `judge-sonnet`.
- The whole Game reached `99` of `100` Cycles before its `3,600` s wall-time cap (`3601` s) and has `n = 1` (no repeat).
- The `46` unread Narrations of the whole Game held no `"he"`, `"him"`, `"his"`, `"himself"`, `"he's"`, `"he'd"`, `"he'll"`, `"Julian"`, or `"Julian's"` outside double quotes, so plural `"them"` or role-noun slips outside the read pool are not covered.
- On `narration-if-low`, `cand1` had `1` `cut_off` answer (`2,048` reasoning tokens, `finish_reason: "length"`) and `wrong_tense` moved from `1.7 %` (`1/60`) to `6.8 %` (`4/59`), inside the `10.5`-point spread.
- Impersonate flags (`10/100`) and the `1` event Narration of the whole Game were not read.

## Evidence

`~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-05/`: `presets/`, `trials/`, `third-reader/`, `third-reader-key/`, `third-reader-unblinded.json`, `whole-game/`, `second-reader/`, `second-reader-key/`, `second-reader-unblinded.json`.
