# Build the Perspective rule in the Narrator presets

Type: task (AFK)
Status: claimed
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
