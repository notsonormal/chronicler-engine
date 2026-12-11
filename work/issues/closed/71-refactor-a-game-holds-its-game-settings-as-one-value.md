# A Game holds its Game settings as one value

Type: refactor
Source: the end-to-end review of the Game management branch, 2026-12-07, deferred in the map's notes (`work/wayfinder-maps/game-management/map.md`, "Follow-ups from the branch review").

## The problem

`Game` (`src/domain/model/game.rs`) keeps its Game settings as loose fields: `narrator_mode`, `narrative_perspective`, `narrative_tense`, the four preset ids and `options_always_on`. The `GameSettings` value beside it holds the same data. So the two shapes are kept in step by hand, through `GameSettings::of_game`, `PresetSelection::of_game` and `Game::set_active_preset_id`. A Game setting added later must be added in both places, and a missed place compiles.

## Plan

- `Game` gets one field `settings: GameSettings`, and the loose fields go. About 57 call sites change.
- The storage writes the Game settings columns from one list, for the `INSERT` and the `UPDATE` in `src/adapters/driven/storage/transaction.rs`, so a new setting cannot miss one of them.
- No behaviour changes, so no spec changes. The existing tests are the proof.

## Done when

- `Game` has no loose Game setting field, and `GameSettings::of_game` and `PresetSelection::of_game` are gone or are plain field reads.
- One list of the Game settings columns serves the INSERT and the UPDATE.
- The full gate passes.
