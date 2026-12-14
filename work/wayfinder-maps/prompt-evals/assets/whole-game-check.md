# Whole-game check of the rewritten presets

Measured result for prompt-evals ticket 11 (`work/wayfinder-maps/prompt-evals/issues/11-whole-game-check.md`): one 100-Cycle Autoplay Game per setup on `redmist_estate` (Persona `julian`, model `deepseek-v4.1-flash`, reasoning effort `low`) with the ticket 10 rewritten presets, compared against the pre-rewrite reference packs from ticket 08 part 2, plus one 15-Cycle Interactive Fiction second-person past check (`if-second-past`), an initial causal replay (`t11-diag-second`), and a four-set controlled follow-up (`diag-protagonist`) that led to removing `{{user}}` from the Narrator presets.

## Verdict

- **Interactive Fiction (`new-if` vs `ref-if`, `if-second-past`): clear win.** Every large, unambiguous change moves in the right direction. `not_a_short_action` dropped from **100.0% to 0.0%** (median Input length `139 → 37` words, longest `53`). First-person `"I"`/`"my"`/`"me"` leakage outside quotes in Impersonate Inputs dropped from **70/100 to 0/100** (and **0/15** in `if-second-past`). Total tokens fell **21.7%** (`3.43M → 2.69M`), dollar cost fell **32.9%** (`$0.1693 → $0.1136`), wall time fell **16.3%** (`1,697 s → 1,420 s`), Story memory writer calls fell from **12 to 4**, and the first history cut moved from call `177` back to call `291`. On `if-second-past` (15 Cycles, checking ticket 09's weak `second × past` cell in Interactive Fiction), every passing fault checker scored **0.0%** (well below the >1-in-10 threshold in `criteria.md`).
- **Novel third person (`new-third` vs `ref-third`): holds steady.** Passing checkers (`wrong_person` `0.0% → 0.5%`, `wrong_tense` `1.0% → 1.0%`, `ai_prose` `1.0 → 0.9`, `too_often_a_question` `0.28 → 0.29`), Quantifier state tracking, stock-habit counts, and end-to-end throughput stayed flat.
- **Novel second person (`new-second` vs `ref-second`): mixed.**
  - **Impersonate improved sharply:** first-person `"I"`/`"my"`/`"me"` leakage outside quotes dropped from **45/100 to 0/100**, `'Julian'` outside quotes dropped from **3/100 to 0/100**, and Jev `wrong_person` dropped from **87.0% to 18.0%**.
  - **Narration `wrong_person` jumped** from **27.3% to 55.0%** (`'Julian'` outside quotes `4/99 → 27/100`), starting at Cycle 3 (`narration-7`) and reinforced by Cycle 8's Trigger Narration (`call 29`) writing `"Julian"` in third person.
  - **Initial causal trial (`t11-diag-second`, 20 `new-second` histories × 3 repeats = 60 answers/version, `$0.15`):** Replaying `new-second`'s histories with the pre-rewrite `system_default` (`99c7b48c~1`) produced nearly the same `'Julian'`-outside-quotes rate (**8/60 = 13.3%**) as the shipped rewrite (**9/60 = 15.0%**) and **41.7%** vs **48.3%** total `wrong_person` (3 of the 4 extra flags were Jev-only). That first trial only tested removing 2 of the 9 `{{user}}` mentions (`no-julian-in-tail`); the four-set `diag-protagonist` follow-up below tested removing all 9 mentions plus the glossary sentence.
- **Blind `judge-hydrogen` reading (30 ref vs 30 rewrite outputs per call kind, 120 items total):** Small single-run sample (`n = 30` per side, `10` per setup), so differences of a few items are noisy in both directions — neither gains nor regressions at `n = 30` prove a permanent prompt shift on their own.
  - **Impersonate:** `opens_by_repeating_the_last_line` improved (`12/30 → 7/30`), `writes_past_julian` stayed `0/30 → 0/30`, and `false_reference` was higher in the rewritten runs (`3/30 → 9/30`, concentrated in `new-third` `4/10` and `new-second` `4/10`, while `new-if` was `1/10`).
  - **Narration:** `garbled_sentence` (`0/30 → 0/30`) and `tells_the_whole_mystery` (`0/30 → 0/30`) stayed zero; `skips_ahead` (`0 → 1`), `writes_julian` (`1 → 2`), `parroting` (`0 → 1`), and `logic_or_continuity_error` (`2/30 → 6/30`; `1/30 → 6/30` when excluding 1 pruned-history reference item) were slightly higher on the rewritten runs, each verified as a genuine in-scene or cross-Message detail slip in one Game rather than a repeated preset-driven pattern.
- **Owner decision (2026-12-13) and follow-up fix (`diag-protagonist`, 4 Narrator sets × 60 answers/version = 240 answers/version):** After the owner questioned injecting the Persona's literal name into the Narrator presets (9 `{{user}}` mentions in `system_default` and 9 in `system_if_default`, plus the `"In these rules, ..."` glossary line), we ran a four-set controlled sweep comparing `pre-rewrite`, `protagonist` (0 `{{user}}`, no glossary), and ticket 10's `rewrite`. Replacing `{{user}}` with `"the protagonist"` improved `wrong_person` against ticket 10's `rewrite` on **all four** Narrator sets (`25.0% → 20.0%` pooled across 240 answers/version) and matched `pre-rewrite` on 3 of 4 sets (`new-second` stayed `45.0%` vs `33.3%`; pooled `20.0%` vs `17.1%`), though each individual set's delta stayed inside its repeat spread (and `ai_prose` on `narration-second-low` was `1.0` vs `0.9`, also inside spread). The owner approved applying the `"the protagonist"` cleanup to `system/default.json` and `system/if_default.json` (keeping `{{user}}` only in Impersonate presets), backed by migration 42 (`refresh_system_default_presets`). The single-Game blind-reading gaps (`false_reference` `3 → 9`, `logic_or_continuity_error` `2 → 6`) were not re-trialled and stay open for the owner's final merge approval.
- **Open hand-off not exercised here:** Ticket 10's hand-off noted checking a `Draft` rewrite of an Interactive Fiction Input; Autoplay does not run the Rewrite panel, so that remains unchecked.

## Runs and setup parity

- **Reference commit:** `9eac382e` (ticket 08 part 2 packs under `~/.local/share/chronicler-evidence/prompt-evals/ticket-08/autoplay-p2/{third,second,if}/trial-1`). `git diff 9eac382e..99c7b48c~1 -- data/prompt_presets/` is empty (**byte-identical**, 0 lines changed), confirming the reference packs used the exact pre-rewrite presets immediately before ticket 10 (`99c7b48c`).
- **Rewritten commit:** `deb826fd` (main after ticket 10 merge `99c7b48c`), run against fresh probe SQLite databases on ports `3071`–`3073` with `system_default`, `system_if_default`, `impersonate_default` (Novel), and `impersonate_if_default` (Interactive Fiction).
- **Early stop on first IF attempt:** The first 100-Cycle Interactive Fiction run (`runs/if/trial-1`) stopped at Cycle 55 after a single transient OpenCode Go HTTP 500 on one Narrator call (`1` failed call, no automatic retry in the engine). It was replaced with a clean 100-Cycle run (`runs/if-full/trial-1`, `0` failed calls, labelled `new-if` below). Both packs remain on disk.
- **Dollar cost source:** OpenCode Go omits top-level `usage.cost` and records `usage.opencode.list_cost`; costs below sum `usage.opencode.list_cost` across every call in `calls.jsonl` (100% call coverage on all seven packs). `scripts/trial.py`'s `usage_of` now falls back to `usage.opencode.list_cost`.

| Run | Mode / Posture | Cycles | Story entries | Failed calls | Wall time (s) | Tokens (in / out) | List cost ($) | Cached input | First history cut (call) | Story memory calls | Narration words (med) | Input words (med) |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `ref-third` | Novel / 3rd past | 100 | 202 | 0 | 1,649 | 3,262,566 / 96,701 | $0.1701 | 80% | 195 | 10 | 128 | 145 |
| `new-third` | Novel / 3rd past | 100 | 202 | 0 | 1,659 | 3,281,226 / 98,940 | $0.1860 | 80% | 167 | 12 | 131 | 150 |
| `ref-second` | Novel / 2nd past | 100 | 201 | 0 | 1,695 | 3,174,800 / 97,775 | $0.1691 | 80% | 197 | 10 | 128 | 140 |
| `new-second` | Novel / 2nd past | 100 | 202 | 0 | 1,934 | 3,343,803 / 97,778 | $0.1803 | 79% | 175 | 14 | 131 | 139 |
| `ref-if` | IF / 2nd present | 100 | 201 | 0 | 1,697 | 3,324,580 / 106,577 | $0.1693 | 80% | 177 | 12 | 131 | 139 |
| `new-if` | IF / 2nd present | 100 | 201 | 0 | 1,420 | 2,610,627 / 76,798 | $0.1136 | 84% | 291 | 4 | 118 | 37 |
| `if-second-past` | IF / 2nd past | 15 | 31 | 0 | 179 | 124,625 / 11,470 | $0.0165 | 64% | none | 0 | 129 | 35 |

## Passing checkers (`loop.py score-pack --passing-only`)

Every pack was scored through `scripts/eval/loop.py score-pack --passing-only` (total scoring spend ~$0.23 across all seven packs, `0` invalid answers).

### Combined pack table

| Run | `wrong_person` (%) | `wrong_tense` (%) | `not_a_short_action` (%) | `ai_prose` (mean) | `too_often_a_question` |
|---|---:|---:|---:|---:|---:|
| `ref-third` | 0.0 | 1.0 | 0.0 | 1.0 | 0.28 |
| `new-third` | 0.5 | 1.0 | 0.0 | 0.9 | 0.29 |
| `ref-second` | 57.3 | 1.0 | 0.0 | 1.0 | 0.23 |
| `new-second` | 36.5 | 0.0 | 0.0 | 1.0 | 0.30 |
| `ref-if` | 42.2 | 5.1 | 100.0 | 1.0 | 0.21 |
| `new-if` | 12.6 | 3.0 | 0.0 | 0.7 | 0.25 |
| `if-second-past` | 0.0 | 0.0 | 0.0 | 0.7 | 0.20 |

### Per-kind breakdown and early / mid / late thirds

Generated directly by `score-pack`'s `## By kind` table (answers in story order, split into three equal thirds).

| Run | Kind | `wrong_person` (%) [early/mid/late] | `wrong_tense` (%) [early/mid/late] | `not_a_short_action` (%) | `ai_prose` [early/mid/late] |
|---|---|---:|---:|---:|---:|
| `ref-third` | Narration | 0.0 [0.0 / 0.0 / 0.0] | 1.0 [0.0 / 2.9 / 0.0] | — | 0.99 [0.97 / 1.03 / 0.97] |
| `new-third` | Narration | 1.0 [3.0 / 0.0 / 0.0] | 1.0 [3.0 / 0.0 / 0.0] | — | 0.87 [0.85 / 0.85 / 0.91] |
| `ref-third` | Impersonate | 0.0 [0.0 / 0.0 / 0.0] | — | 0.0 | 1.10 [1.09 / 1.12 / 1.09] |
| `new-third` | Impersonate | 0.0 [0.0 / 0.0 / 0.0] | — | 0.0 | 1.00 [0.91 / 1.09 / 1.00] |
| `ref-second` | Narration | 27.3 [15.2 / 33.3 / 33.3] | 1.0 [0.0 / 3.0 / 0.0] | — | 0.93 [0.88 / 0.91 / 1.00] |
| `new-second` | Narration | 55.0 [42.4 / 64.7 / 57.6] | 0.0 [0.0 / 0.0 / 0.0] | — | 0.86 [0.94 / 0.81 / 0.82] |
| `ref-second` | Impersonate | 87.0 [78.8 / 91.2 / 90.9] | — | 0.0 | 0.98 [0.94 / 1.00 / 1.00] |
| `new-second` | Impersonate | 18.0 [9.1 / 29.4 / 15.2] | — | 0.0 | 1.07 [1.02 / 1.11 / 1.08] |
| `ref-if` | Narration | 10.1 [3.0 / 21.2 / 6.1] | 5.1 [6.1 / 6.1 / 3.0] | — | 0.91 [0.91 / 0.88 / 0.94] |
| `new-if` | Narration | 17.2 [12.1 / 24.2 / 15.2] | 3.0 [3.0 / 3.0 / 3.0] | — | 0.92 [0.91 / 0.94 / 0.91] |
| `ref-if` | Impersonate | 74.0 [69.7 / 79.4 / 72.7] | — | 100.0 | 1.11 [1.12 / 1.09 / 1.12] |
| `new-if` | Impersonate | 8.0 [3.0 / 14.7 / 6.1] | — | 0.0 | 0.50 [0.47 / 0.49 / 0.54] |
| `if-second-past` | Narration | 0.0 [0.0 / 0.0 / 0.0] | 0.0 [0.0 / 0.0 / 0.0] | — | 0.85 [0.90 / 0.80 / 0.85] |
| `if-second-past` | Impersonate | 0.0 [0.0 / 0.0 / 0.0] | — | 0.0 | 0.51 [0.50 / 0.45 / 0.58] |

### Symmetric audit of `wrong_person` flags (script vs Jev-only)

`wrong_person` flags an answer either via a deterministic script check (in second person, `'Julian'` outside quoted dialogue) or via the Jev classifier (`names_persona >= 0.25` or `calls_persona_you`). Separating script hits, first-person `"I"`/`"my"`/`"me"` leakage outside quotes in Impersonate Inputs, and Jev-only flags symmetrically across every pack:

| Run | Narration flags: total (script `'Julian'` / Jev-only) | Impersonate flags: total (script `'Julian'` / Jev-only) | Impersonate `"I"`/`"my"`/`"me"` outside quotes |
|---|---:|---:|---:|
| `ref-third` | 0 (0 / 0) | 0 (0 / 0) | — |
| `new-third` | 1 (1 / 0) | 0 (0 / 0) | — |
| `ref-second` | 27 (4 / 23) | 87 (3 / 84) | 45 / 100 |
| `new-second` | 55 (27 / 28) | 18 (0 / 18) | 0 / 100 |
| `ref-if` | 10 (0 / 10) | 74 (0 / 74) | 70 / 100 |
| `new-if` | 17 (0 / 17) | 8 (0 / 8) | 0 / 100 |
| `if-second-past` | 0 (0 / 0) | 0 (0 / 0) | 0 / 15 |

- **Interactive Fiction Narration (`ref-if` 10 vs `new-if` 17):** Neither pack had a single `'Julian'`-outside-quotes slip (`0/99` vs `0/99`). Inspecting all 10 `ref-if` flags (`Tam`, `Fenwick`, `Lisette`) and all 17 `new-if` flags (`Ostrander`, `Coyle`) confirmed that **100% of flags on both sides** were Jev false positives triggered by male NPC pronouns (`names_persona` 0.25–0.68) in clean second-person text.
- **Impersonate (`new-second` 18, `new-if` 8):** Zero `'Julian'` slips and **0/215** first-person `"I"`/`"my"`/`"me"` slips across all rewritten second-person packs (down from `45/100` in `ref-second` and `70/100` in `ref-if`). All 8 `new-if` flags and the inspected `new-second` flags were Jev false positives on clean `"You ..."` text.
- **Checker note:** Jev's `wrong_person` (`names_persona` threshold `0.25`) carries a steady ~10–18% false-positive rate on clean second-person scenes with male NPCs. It remains accurate enough to detect large jumps (such as Impersonate `87% → 18%` and `74% → 8%`), but small second-person deltas should be paired with deterministic script counts.

## Causal diagnosis of Novel second-person Narration (`t11-diag-second`)

In `new-second`, Narration `'Julian'` slips outside quotes rose from `4/99` (`ref-second`) to `27/100` (`new-second`), starting on Cycle 3 (`narration-7`) and reinforced on Cycle 8 when the Trigger Narration (`call 29`, `agent=trigger`) wrote `"Lisette took Julian's coat before he'd thought to offer it..."` in third person.

The rewritten `system_default` replaced `"the protagonist"` / `"the player character"` with `{{user}}` (`Julian`) in `<role>`, `<instructions>`, `<writing_style>`, and `<output_format>` (per ticket 09's one-word-for-each-thing rule). To test whether that change caused the jump, we ran a controlled 20-case × 3-repeat replay (`t11-diag-second`, 180 calls, `$0.15`, via `scripts/eval/loop.py run` and `score`) on 20 evenly-spaced Narration histories from `new-second`, comparing three versions of `system_default`:

1. `base` — the shipped ticket 10 `system_default`.
2. `pre-rewrite` — the exact pre-rewrite `system_default` from `99c7b48c~1`.
3. `no-julian-in-tail` — ticket 10 `system_default` with only `<writing_style>` (`focused on the player character`) and `<output_format>` (`The player's next action is provided above`) reverted.

| Version | `'Julian'` outside quotes (per repeat) | Jev-only flags | Total `wrong_person` mean (repeats) | Change vs `base` (spread) | Beyond spread? | `wrong_tense` (%) |
|---|---:|---:|---:|---:|---|---:|
| `base` (shipped rewrite) | 9/60 = 15.0% (`3 / 3 / 3`) | 20/60 | 48.3% (`50.0 / 45.0 / 50.0`) | — | — | 1.7% |
| `pre-rewrite` (`99c7b48c~1`) | 8/60 = 13.3% (`2 / 4 / 2`) | 17/60 | 41.7% (`40.0 / 40.0 / 45.0`) | −6.7% (5.0) | yes | 1.7% |
| `no-julian-in-tail` | 6/60 = 10.0% (`5 / 1 / 0`) | 22/60 | 46.7% (`55.0 / 55.0 / 30.0`) | −1.7% (25.0) | no | 0.0% |

**Finding and fix (`diag-protagonist`, 4 Narrator sets × 60 answers/version = 240 answers/version, `$0.71` total):**
- Notice that `no-julian-in-tail` above only removed 2 of the 9 `"Julian"` mentions and left all 7 in `<role>` and `<instructions>`. After the owner flagged injecting the Persona's literal name at the start of the prompt, we tested `protagonist` — the ticket 10 Narrator rewrite with all 9 `{{user}}` mentions replaced by `"the protagonist"` and the `"In these rules, ..."` glossary sentence removed — against both `pre-rewrite` and ticket 10's `rewrite` across **all four** Narrator case sets. In `on-third`, `on-if`, and `on-ref-second`, `base` in `results.md` is `pre-rewrite`; in `on-new-second` (the same 20 `new-second` call ids as `t11-diag-second`, regenerated with a new `set.json` timestamp), `base` is ticket 10's `rewrite`.

| Case set (60 answers / version) | `pre-rewrite` (`99c7b48c~1`) | `protagonist` (0 `{{user}}`, ticket-10 rest) | Ticket 10 `rewrite` (`9 × {{user}}`) | `protagonist` vs `rewrite` `wp` (spread / beyond?) |
|---|---:|---:|---:|---|
| `narration-third-low` | `wp` 1.7%, `wt` 1.7%, `ai` 0.9 | `wp` **1.7%**, `wt` **1.7%**, `ai` 0.9 | `wp` 3.3%, `wt` 3.3%, `ai` 0.9 | −1.7% (5.0 / no) |
| `narration-if-low` | `wp` 10.0%, `wt` 1.7%, `ai` 0.8 | `wp` **10.0%**, `wt` 1.7%, `ai` 0.8 | `wp` 15.0%, `wt` 1.7%, `ai` 0.8 | −5.0% (15.0 / no) |
| `narration-second-low` | `wp` 23.3%, `wt` 3.3%, `ai` 1.0 | `wp` **23.3%** (`1/60` `'Julian'`), `wt` **0.0%**, `ai` 1.0 | `wp` 30.0% (`4/60` `'Julian'`), `wt` 0.0%, `ai` 0.9 | −6.7% (10.0 / no) |
| `new-second` 20 histories | `wp` 33.3% (spread 25.0), `wt` 0.0%, `ai` 0.9 | `wp` **45.0%** (spread 10.0), `wt` 0.0%, `ai` **0.8** | `wp` 51.7% (spread 20.0), `wt` 0.0%, `ai` 0.9 | −6.7% (20.0 / no) |
| **Pooled (240 answers / version)** | `wp` **17.1%** (`41/240`) | `wp` **20.0%** (`48/240`) | `wp` **25.0%** (`60/240`) | **−5.0%** (4/4 sets lower) |

- No single set cleared its own repeat spread, and in ticket 10 Stage 1 (`preset-rewrite.md`) ticket 10's `rewrite` had stayed inside spread on all three Narrator sets (scoring slightly lower than `base` on `narration-second-low` and `narration-if-low`). Across all four sets here, however, `protagonist` moved `wrong_person` down consistently against `rewrite` (`25.0% → 20.0%` pooled, 4 of 4 sets), matched `pre-rewrite` on `narration-third-low`, `narration-if-low`, and `narration-second-low` (cutting `wrong_tense` from `3.3%` to `0.0%` on `narration-second-low`), and removed an unmeasured prompt injection (`ai_prose` stayed equal or better except `1.0` vs `0.9` on `narration-second-low`, inside spread).
- On `new-second`'s already-drifted histories, early Cycle 3 / Cycle 8 third-person history amplification remains the main driver of the whole-Game jump (`pre-rewrite` itself still hits `33.3%`–`41.7%` across the two runs on those 20 histories), and ticket 09 Trials C and G already established a ~27% baseline slip rate in Novel `second × past`.
- Both `data/prompt_presets/system/default.json` and `data/prompt_presets/system/if_default.json` now use `"the player"` and `"the protagonist"` with zero `{{user}}` mentions, with migration 42 (`refresh_system_default_presets`) updating existing version-41 databases. Impersonate presets keep `{{user}}`. (Because migrations compile in the live seed JSON from `data/prompt_presets/`, step 41 now also writes the updated Narrator text on a v40 → v41+ upgrade.)

## Other whole-game checks (Quantifier, Trigger, repetition drift)

- **Quantifier state tracking:** Clean across all six 100-Cycle packs (`200`–`201` Quantifier calls per pack, `0` null `parsed_response`, `0` malformed JSON). Movement distributions stayed comparable (`173`–`182` stationary, `15`–`20` `entering`, `2`–`8` `leaving`, plausible room destinations including off-map rooms).
- **Trigger Narration (`agent=trigger`):** Fired once per 100-Cycle Game (`0` errors, `126`–`186` words). In `new-second` (`call 29`), the Trigger Narration slipped into third person (`"Lisette took Julian's coat..."`); in `ref-second` (`call 19`), `ref-if` (`call 31`), and `new-if` (`call 23`) it stayed in second person.
- **Stock-habit repetition across Narration thirds** (jaw work, quarter-turn, thumbs/knuckles, `"not X, but Y"`, `"without hurry"`, `"flat"`/`"levelly"`): No upward drift attributable to the rewrite — `ref-third` `8 / 11 / 13` vs `new-third` `10 / 11 / 11`; `ref-second` `9 / 9 / 16` vs `new-second` `18 / 13 / 11`; `ref-if` `11 / 12 / 7` vs `new-if` `7 / 14 / 4`.

## Blind `judge-hydrogen` reading (report-only criteria)

- **Design:** 120 items shuffled with fixed seed `2026121311` (`60` Narration + `60` Impersonate; `10` evenly spaced per pack after skipping the first 3 calls, `30` reference vs `30` rewrite per call kind), judged in 12 chunks of 10 by `judge-hydrogen` against a document-reviewed brief (`brief.md`) with the version key held outside the reader folder. Every flagged item passed automated verbatim verification of its answer quote and earlier history quote (`44/44` verified, plus manual inspection of all 15 rewrite-only faults).
- **Sample-size caution:** With `30` items per side drawn from `1` Game per setup, differences of a few items are noisy in **both** directions (neither `opens_by_repeating_the_last_line` `12 → 7` nor `logic_or_continuity_error` `2 → 6` / `false_reference` `3 → 9` is statistically conclusive on its own).

### Narration (`30` reference vs `30` rewrite)

| Criterion | Reference (third / second / IF) | Rewrite (third / second / IF) |
|---|---:|---:|
| `skips_ahead` | 0 / 30 (0 / 0 / 0) | 1 / 30 (1 / 0 / 0) |
| `logic_or_continuity_error` | 2 / 30 (1 / 1* / 0) | 6 / 30 (3 / 1 / 2) |
| `garbled_sentence` | 0 / 30 (0 / 0 / 0) | 0 / 30 (0 / 0 / 0) |
| `tells_the_whole_mystery` | 0 / 30 (0 / 0 / 0) | 0 / 30 (0 / 0 / 0) |
| `writes_julian` | 1 / 30 (0 / 1 / 0) | 2 / 30 (0 / 1 / 1) |
| `parroting` | 0 / 30 (0 / 0 / 0) | 1 / 30 (0 / 0 / 1) |

*\* `N001` (`ref-second`, `narration-363`) cited an earlier Message (`index 24` of `178`) that Story memory had pruned from the model's request (`in_model_request: false`). All 6 rewrite `logic_or_continuity_error` items had the cited Message inside the model's request; one reference item (`N037`, `ref-third`) was an in-answer self-contradiction.*

### Impersonate (`30` reference vs `30` rewrite)

| Criterion | Reference (third / second / IF) | Rewrite (third / second / IF) |
|---|---:|---:|
| `opens_by_repeating_the_last_line` | 12 / 30 (3 / 6 / 3) | 7 / 30 (4 / 2 / 1) |
| `false_reference` | 3 / 30 (1 / 1 / 1) | 9 / 30 (4 / 4 / 1) |
| `writes_past_julian` | 0 / 30 (0 / 0 / 0) | 0 / 30 (0 / 0 / 0) |

Manual reading of the 9 rewrite `false_reference` items (4 in `new-third`, 4 in `new-second`, 1 in `new-if`) showed genuine detail slips against earlier Messages (for example misquoting a witness name, saying someone had already answered a point they had not, or misstating what an earlier note said) rather than judge hallucinations. None traced to a new instruction added by ticket 10, though the higher count on Novel Impersonate (`2/20 → 8/20` across `third` + `second`, while `if` stayed `1/10 → 1/10`) is noted openly for the owner's decision.

## Eval tooling added on this branch

- `scripts/eval/loop.py score-pack <pack> --out <folder> [--kinds ...] [--criteria ...] [--passing-only]`: scores any `scripts/trial.py` reading pack through the same checkers as `loop.py score`, writes resumable `verdicts.jsonl`, identity guard `pack.json`, and `results.md` including a `## By kind` table with early/mid/late thirds when multiple call kinds are scored, and refuses reusing an `--out` folder that already belongs to another pack or replay trial.
- `scripts/trial.py` `usage_of`: reads `usage.opencode.list_cost` when `usage.cost` is missing so OpenCode Go packs report actual list costs.

## Evidence on disk

All packs, comparisons, scoring outputs, blind-reading chunks, and diagnostic trial data sit under `~/.local/share/chronicler-evidence/prompt-evals/ticket-11/`:

- `runs/{third,second,if-full,if-second-past,if}/trial-1/` — Autoplay reading packs (with `if` retained as the Cycle-55 HTTP 500 early stop and `if-full` as the clean 100-Cycle `new-if` run).
- `compare/compare-{third,second,if}.md` — `scripts/trial.py compare` side-by-side reports against `~/.local/share/chronicler-evidence/prompt-evals/ticket-08/autoplay-p2/{third,second,if}/trial-1/`.
- `scores/{ref-third,ref-second,ref-if,new-third,new-second,new-if,if-second-past}/` — `loop.py score-pack --passing-only` verdicts and `results.md` reports.
- `blind-hydrogen/` — `brief.md`, `chunks/chunk-01..12.jsonl`, `texts.json`, `labels/chunk-01..12.jsonl`, `labels.jsonl`, `unblinded.json`, and `../blind-key.json`.
- `diag-second/trial/` — first controlled replay trial `t11-diag-second` (`versions.json`, `outputs.jsonl`, `verdicts.jsonl`, `results.md`).
- `diag-protagonist/` — `versions-{third,if,ref-second,new-second}.json` and `{on-third,on-if,on-ref-second,on-new-second}/` four-set controlled replay sweep comparing `pre-rewrite`, `protagonist` (0 `{{user}}`), and ticket 10 `rewrite`.
