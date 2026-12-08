# The World tooltip in the New Game dialog holds the whole description

Type: bug
Source: the owner, 2026-12-08 (chat). Found in the UI check of the World `death_flag` on 2026-12-06.

## The defect

In the New Game dialog, each World option carries the World's whole description as its `title` attribute (`src/adapters/driving/http/games/templates/games.rs`, the World `<option>`). A browser shows that attribute as a tooltip on hover. A description of several paragraphs, as `death_flag` had, becomes a tooltip of many lines that covers the dialog.

A tooltip is the wrong place for a description of any length. Since issue 63 the player reads the description in the "About this World" block at the top of the story log, and the Worlds tab shows it in full.

## Done when

- A World option in the New Game dialog shows no tooltip of the description. If the dialog needs a hint of the World, it is a short text that fits a tooltip, decided in the plan.
- A tier-1 test (`tests/STRATEGY.md`) checks that the rendered option holds no description.
