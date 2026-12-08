# Remove the Game menu

Type: task
Status: resolved
Blocked by: 10

## Question

Remove the Game menu from the header, and keep what ticket 09 built that does not depend on it.

## Context

- The answer of [ticket 10](10-decide-where-game-management-lives.md): the header shows the Display name of the active Game as plain text; the Games tab is the one place for Game management.
- **Goes:** the Game menu button and the menu (`games/templates/game_menu.rs`, `assets/dashboard-game-menu.js`, its styles in `assets/games.css`, its icons and cache entries in `assets/index.html`), `GameCatalogue::newest_saved_games`, `GAME_MENU_SAVED_GAMES`, the `data-return-focus` and `data-opens-tab` markers (only the menu uses them), and code left with no caller. Browser scenarios 27.19–27.22 and 27.27 and screen scenarios 45.26–45.27 go, with their tests, following the repo's rule for a removed scenario number.
- **Stays:** `data-shows-game-tab` on the Games tab Switch, Reset and the New Game form, so a create, a switch or a reset shows the Game tab and a refused one keeps the open tab. Scenarios 27.23–27.26 keep their Games tab parts; 27.26 covers a refused switch and an invalid New Game from the Games tab. The one Reset confirmation constant, the stub server split, the shared test helpers and the slot sweep's id check stay where they still apply.
- Ends with `/simple-after-plan` and the full `python build.py` with the browser tier.

## Answer

Built 2026-12-08. The header shows the page title and the Display name of the active Game as plain text, with the same markup as before ticket 09. The menu, its script, styles, icons, `newest_saved_games`, `GAME_MENU_SAVED_GAMES`, `data-return-focus` and `data-opens-tab` are gone (1,416 lines out). Scenarios 27.19–27.22, 27.27, 45.26 and 45.27 are removed, and their numbers stay as gaps. 27.23–27.26 test the Games tab paths. Two mutations proved that the Game tab shows after a switch and that a refused switch keeps the tab; a third proved that the header holds no control. The header's warning logs the storage error again. Full gate: 268 guardrail, 943 integration (3 skipped), 49 browser (`logs/build_20261208_010528_3442216.log`). Retro: ticket 152 in the retro bucket.
