# Build the Game menu on the Game tab

Type: task
Status: resolved
Blocked by: 04, 08

## Question

Build the Game menu on the Game tab (Rename, Game settings, New Game, Switch Game, Reset), and show the Game tab after a create, a switch and a reset.

## Context

- Ticket 08 (2026-12-06) added a Settings button to each Games tab row next to Rename, because the strip was the only way to edit a Game. Both open the same dialog; Rename selects the name. With the header menu in place, decide whether the row keeps both buttons. The menu opens the dialog with `hx-get="/fragment/games/{id}/settings"` into `#edit-dialog-body`, plus `data-select-text` for Rename.
- Known gaps left by ticket 08's review: Save stays disabled if an Autoplay run ends while the dialog is open (the player reopens it); options hidden by Mode use `<option hidden>`, which Safari may ignore (guessed, untested).

- Look and place: the answer of [Choose the look of the Game menu and the settings dialog](04-choose-the-game-menu-look.md).
- Today the dashboard stays on the Games tab after a create ([the Game tab review](../assets/game-tab-review/report.md), shot `15-after-create-stays-on-games-tab.png`). Find how a tab change fits the screen loop in `docs/diataxis/reference/frontend/dashboard.md`.
- Ends with `/simple-after-plan`, with the browser tier.

- **Superseded (owner, 2026-12-08).** The Game menu this ticket built is removed by [ticket 11](11-remove-the-game-menu.md); see [ticket 10](10-decide-where-game-management-lives.md). The Game settings dialog stays.
