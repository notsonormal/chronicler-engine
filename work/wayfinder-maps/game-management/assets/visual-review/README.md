# Visual review of the Game management branch, 2026-12-08

The coordinator drove a probe (port 3001, branch `game-management` at `18f7a355`, real Connections) through create, switch, a Save of the Game settings, Reset and a 2-turn Autoplay run, at 1280×800 and at 390 px wide.

**Works as the Destination says (known, from the shots and the DOM):** the header names the active Game as plain text; a create shows the new Game on the Game tab (`06-after-create.png`); a switch shows the Game tab; a Save renames the Game in the header and returns focus to Settings; Reset asks "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept.", shows the Game tab, and keeps the name, the Mode, the Perspective and the presets; during an Autoplay run the settings dialog disables Save and says why (`12-settings-during-autoplay.png`).

| # | Finding | Shot | Where it goes |
|---|---|---|---|
| 1 | A disabled Save looks the same as an active one: no style exists for `.btn-primary:disabled` (opacity 1, pointer cursor). | `12-settings-during-autoplay.png` | This map |
| 2 | After the Autoplay run ends, an open settings dialog still says "An Autoplay run is playing this Game. Stop it to save." and Save stays disabled; the gap recorded in ticket 09, now seen. With finding 1, the Save looks active but does nothing. | `13-after-autoplay-dialog-open.png` | This map |
| 3 | With "Advanced: prompt presets" open, the New Game dialog (720 px high, 829 px of content) scrolls, and Start New Game and Cancel go below its fold at 1280×800. | `04-new-game-advanced.png` | This map |
| 4 | The Games tab row buttons come in three sizes: Rename and Settings small, Switch and Delete large, Reset an icon with no label. | `07-games-tab-two.png` | Dashboard design, navigation question 4 and `DESIGN.md` |
| 5 | At 390 px the active Game row has no room left for its Display name, the saved row cuts its name to "Ember …", Delete sticks out of the row, and the Games tab is off-screen in the tab bar. | `09-games-390.png` | The later phone effort (out of scope by the owner's rule) |
| 6 | A new Game whose opening holds images opens 1,344 px above the end of its story log. | `06-after-create.png` | Issue 69 on `main` |

Side note (known, not a UI finding): the Game was set to Interactive Fiction, Second person. Both prompts said second person (the Impersonate closing line and the writing style), but `deepseek-v4.1-flash` wrote both turns in third person, as the opening does.
