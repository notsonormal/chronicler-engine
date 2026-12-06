# Build the Game settings dialog

Type: task
Status: resolved
Blocked by: 04, 07

## Question

Build the one dialog for New Game and for editing a Game, and remove the posture strip and the Rename dialog from the Games tab.

## Context

- Contents and rules: the `## Answer` of [Decide the contents of the Game settings form](03-decide-the-game-settings-form.md). Look: the answer of [Choose the look of the Game menu and the settings dialog](04-choose-the-game-menu-look.md).
- The Save stores exactly what the form sends (ticket 07 build, 2026-12-06): on a Mode change the server does not swap the presets or move the Perspective. So the dialog switches the System, Quantifier and Impersonate presets to the new Mode's defaults on a Mode change (ticket 03). Open: whether it also moves the Perspective when it was the old Mode's default, as the old `/mode` route does.
- When the old mode, posture, presets and rename routes go, fix the Endpoints lists of `docs/specs/games.md`, `autoplay.md` and `screen.md`: they leave out those routes and list `/settings` only in `games.md` and `options.md` (ticket 07 document review, 2026-12-06).
- The gate model still says "config" for the Game settings write (`YouChangeTheConfig`, `RunRefusesConfig`, `config_write_during_a_job`, and the old 41.12 title quoted in a comment at `VerifyGate.tla:774`). Renaming it needs the verify-gate model update path; do it in this ticket or file it, not silently (ticket 07 document review, 2026-12-06).
- Browser scenarios in `docs/specs/browser_games.md` change with it (27.1, 27.2 and 27.4 to 27.7 cover the strip and the old dialogs).
- Ends with `/simple-after-plan`, with the browser tier.
