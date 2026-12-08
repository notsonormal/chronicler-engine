# Fix the settings dialog findings of the visual review

Type: task
Status: open
Blocked by: —

## Question

Fix findings 1–3 of [the visual review](../assets/visual-review/README.md), which are in the Game settings dialog that tickets 07 and 08 built.

## Context

1. **A disabled Save must look disabled.** Today `.btn-primary:disabled` has no style: opacity 1 and a pointer cursor (`12-settings-during-autoplay.png`). One rule for a disabled button, in today's look; `DESIGN.md` restyles it later.
2. **An open dialog must notice that the Autoplay run ended.** Today the reason "An Autoplay run is playing this Game. Stop it to save." and the disabled Save stay until the dialog is closed (`13-after-autoplay-dialog-open.png`; recorded as a known gap in ticket 09). The status display already carries `data-status` (`idle`, `thinking`, `autoplay`, `failed`). When it leaves `autoplay`, the dialog enables Save and hides the reason. The server stays the authority: a Save that it refuses keeps the values and shows the reason, as today (browser scenario 44.17).
3. **Start New Game and Cancel stay in view** when "Advanced: prompt presets" is open at 1280×800 (`04-new-game-advanced.png`), for example with an action row that sticks to the bottom of the dialog.

Each fix gets a browser scenario in `docs/specs/browser_games.md` that fails against today's code. Ends with `/simple-after-plan` and the full `python build.py` with the browser tier.
