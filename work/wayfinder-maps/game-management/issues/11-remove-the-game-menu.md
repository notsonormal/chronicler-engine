# Remove the Game menu

Type: task
Status: claimed
Blocked by: 10

## Question

Remove the Game menu from the header, and keep what ticket 09 built that does not depend on it.

## Context

- The answer of [ticket 10](10-decide-where-game-management-lives.md): the header shows the Display name of the active Game as plain text; the Games tab is the one place for Game management.
- **Goes:** the Game menu button and the menu (`games/templates/game_menu.rs`, `assets/dashboard-game-menu.js`, its styles in `assets/games.css`, its icons and cache entries in `assets/index.html`), `GameCatalogue::newest_saved_games`, `GAME_MENU_SAVED_GAMES`, the `data-return-focus` and `data-opens-tab` markers (only the menu uses them), and code left with no caller. Browser scenarios 27.19–27.22 and 27.27 and screen scenarios 45.26–45.27 go, with their tests, following the repo's rule for a removed scenario number.
- **Stays:** `data-shows-game-tab` on the Games tab Switch, Reset and the New Game form, so a create, a switch or a reset shows the Game tab and a refused one keeps the open tab. Scenarios 27.23–27.26 keep their Games tab parts; 27.26 covers a refused switch and an invalid New Game from the Games tab. The one Reset confirmation constant, the stub server split, the shared test helpers and the slot sweep's id check stay where they still apply.
- Ends with `/simple-after-plan` and the full `python build.py` with the browser tier.
