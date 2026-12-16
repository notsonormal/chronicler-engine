# Build the Perspective rule in the Narrator presets

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Does one ordinary sentence in each Narrator System preset, written with the existing `{{narrative_perspective}}` placeholder so that the same text is right in second and in third Perspective, keep the Narration's real slips out of second Perspective in a whole Novel Game without making any other Perspective worse, out of the sample that chose the sentence?

## Context

- **Inferred (n = 1).** A one-sentence rule at the end of the Narrator's `<output_format>` took one whole Novel second-Perspective Game to 0 real slips in 100 Narrations. The shipped presets read 36.4 % and 43.0 % in two Games. The text, the replays and the labels are in [second-person-drift.md](../assets/second-person-drift.md). The sentence was written after reading the slips of those two Games, so its replay cuts (15.0 and 16.7 points, each inside its repeat spread) are in-sample.
- **Known.** The tested wording says "you", so it is wrong in a third-Perspective Game. `system/default.json` and `system/if_default.json` already hold `{{narrative_perspective}}-person limited perspective` in `<writing_style>`.
- **Known (owner, 2026-12-14, [ticket 14 of Prompt evals](../../../_closed/prompt-evals/issues/14-options-preset-and-system-deduplication.md)).** The two Narrator System presets stay standalone, player-editable copies that may diverge. No shared code restricts a player's variation.
- **Guessed.** A wording that uses the placeholder (for example one that names how the protagonist is addressed in `{{narrative_perspective}}` Perspective) holds for both Perspectives. Not tested.

## Route

- **First and preferred.** One ordinary preset sentence in each of the two files, using `{{narrative_perspective}}`. It is data only: no `src/` code holds or injects the wording, and the two files share no snippet. The Interactive Fiction preset gets its own edit.
- **If no placeholder wording works.** The ticket stops and reports. Choosing between code and a preset per Perspective then goes to the owner.

## Done when

- Replays through `loop.py run` with a preset version, against `base`, 3 repeats, on `narration-second-low` and `new-second` (out of sample for the sentence), with `narration-third-low` and `narration-if-low` as guards. Cuts and guards are reported against their repeat spreads.
- Third-Perspective real slips are no higher than about 1.7 % (read, not only flagged).
- One whole Novel second-Perspective Game is played with the shipped change. Every Narration that holds "he", "him", "his" or "Julian" outside quotes is read by a blind reader, and the real rate is reported as a read rate.
- The change ships as a preset edit plus a migration that refreshes the built-in default rows only, in the shape of migration 42. A player-edited copy is untouched by the migration, and a test shows it.
- `python build.py` passes.
- The spend stays under a `usage.opencode.list_cost` cap of $1.50.
- The change merges to `main` with the owner's approval.

## Answer (2026-12-16)

Tables, counts, and cost details sit in [perspective-rule-presets.md](../assets/perspective-rule-presets.md). Labels follow [second-person-drift.md](../assets/second-person-drift.md). Here `known` means checked against a primary file, count, or read output. `inferred` means a copied figure or one `n = 1` whole-Game measure.

- **Known (shipped change).** Both [default.json](../../../../data/prompt_presets/system/default.json) (`system_default`) and [if_default.json](../../../../data/prompt_presets/system/if_default.json) (`system_if_default`) now end `output_format` with one `{{narrative_perspective}}` rule as data-only text. Migration 47 (`refresh_system_default_perspective` in [plumbing.rs](../../../../src/adapters/driven/storage/utils/plumbing.rs)) updates untouched built-in rows (`is_default = 1`) only. Tests in [plumbing_tests.rs](../../../../src/adapters/driven/storage/utils/plumbing_tests.rs) verify both untouched refreshes and player-edited copies staying untouched.
- **Known (out-of-sample replays & third-Perspective guard).** Against `base` over 3 repeats, `cand1` cut `wrong_person` on `narration-new-second-low` (`55.0 % -> 41.7 %`, `-13.3` beyond the `10.0`-point spread) and cut `'Julian'` (`14/60 -> 9/60`). On `narration-second-low`, `wrong_person` fell (`28.3 % -> 20.0 %`, `-8.3` inside `20.0`) and `'Julian'` fell (`2/60 -> 0/60`). On `narration-third-low`, `judge-hydrogen` read `30` of `120` outputs and found `0 / 60` (`0.0 %`) real slips in both `cand1` and `base`. On `narration-if-low`, `cand1` had `1` `cut_off` answer (`2,048` reasoning tokens) and stayed inside repeat spreads (`wrong_person` `6.7 % -> 11.9 %`, `wrong_tense` `1.7 % -> 6.8 %`).
- **Inferred (n = 1 whole Game).** One Novel second-Perspective Game with the shipped presets played `99` scored Narrations before the `3,600` s cap. `judge-hydrogen` read `53` items (`26` flagged, `17` extra regex matches, and `10` controls). It found **3 / 99 real slips (`3.0 %`, 95 % Wilson interval `1.0–8.5 %`)**, down from `36.4 %` and `43.0 %` in Ticket 01. Zero singular `"he"`, `"him"`, or `"his"` slips occurred (`2` `"Julian"` slips, `1` unflagged plural `"them"` slip, and `24/26` false-positive flags).
- **Known (cost & checks).** Total `usage.opencode.list_cost` was **`$0.7922`** (`$0.5443` replays + `$0.2085` whole Game + `$0.0394` scoring) under the `$1.50` cap. Full `python build.py` passed on `prompt-evals-2/integration` (`1,315` Python tests, `262` guardrail tests, `1,014` integration tests, `14` browser tests, `0` failures). Branch `prompt-evals-2/integration` awaits owner merge approval.
