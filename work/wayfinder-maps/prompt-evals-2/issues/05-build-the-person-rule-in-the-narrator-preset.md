# Build the person rule in the Narrator preset

Type: build (AFK)
Status: open
Blocked by: —

## Question

How does the Narrator preset carry a rule that the Narration calls the protagonist "you" in a second-person Game, and not in a third-person Game, and does it keep the slips of the Narration at the third-person level in a whole Game without harming the other persons?

## Context

- **Known.** A one-line rule at the end of the Narrator's `<output_format>` brought a whole second-person Novel Game from 36.4 % and 42.0 % real slips to 0 of 100 Narrations (one Game). The text and the figures are in [second-person-drift.md](../assets/second-person-drift.md).
- **Known.** The text names "you", so a plain edit of `system/default.json` is wrong for third person. The only person-aware part of the preset is `{{narrative_perspective}}-person limited perspective` in `<writing_style>`.
- **Guessed.** A value that the prompt assembler fills by person (`src/application/prompting/assembler.rs` holds `narrative_perspective`), or one preset per person, solves it. A wording that holds for all persons is not tested.

## Done when

- The rule reaches the Narration only in a second-person Game, by a design that the owner approves before the build (a placeholder, a preset per person, or another way).
- Replays of `narration-third-low`, `narration-if-low` and `narration-second-low` show no criterion worse than its repeat spread, and one whole Game per person (Novel third, Novel second, Interactive Fiction second) shows the same.
- A second whole Novel second-person Game with the change gives the spread of the real rate, read as in the findings file.
- A migration refreshes a stored default preset, as migration 42 did. The change merges to `main` with the owner's approval.
