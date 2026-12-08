# Fix the settings dialog findings of the visual review

Type: task
Status: claimed
Blocked by: —

## Question

Fix findings 1–3 of [the visual review](../assets/visual-review/README.md), which are in the Game settings dialog that tickets 07 and 08 built.

## Context

1. **A disabled Save must look disabled.** Today `.btn-primary:disabled` has no style: opacity 1 and a pointer cursor (`12-settings-during-autoplay.png`). One rule for a disabled button, in today's look; `DESIGN.md` restyles it later.
2. **An open dialog must notice that the Autoplay run ended.** Today the reason "An Autoplay run is playing this Game. Stop it to save." and the disabled Save stay until the dialog is closed (`13-after-autoplay-dialog-open.png`; recorded as a known gap in ticket 09). The status display already carries `data-status` (`idle`, `thinking`, `autoplay`, `failed`). When it leaves `autoplay`, the dialog enables Save and hides the reason. The server stays the authority: a Save that it refuses keeps the values and shows the reason, as today (browser scenario 44.17).
3. **Start New Game and Cancel stay in view** when "Advanced: prompt presets" is open at 1280×800 (`04-new-game-advanced.png`), for example with an action row that sticks to the bottom of the dialog.

## Decided by the coordinator (owner approved the ticket, 2026-12-08)

- **Finding 1:** one rule for `.btn-primary:disabled`, `.btn-cyan:disabled` and `.btn-danger:disabled` in `assets/styles.css`, with the look that `#submit-btn:disabled` already has (opacity 0.5, `cursor: not-allowed`).
- **Finding 2:** the status display is a part of the Game tab, so it is empty while the Games tab is open, and the dialog cannot read it. The Games list already marks a Game that a run holds (`run_held`, the "Autoplay" badge in `#game-row-<id>`), and it reloads when the set of run-held Games changes (`raise_busy_changes`, `EngineKind::Games`). So the dialog follows its Game's row: the row carries a marker for scripts (`data-run-held`), and after each screen load `assets/dashboard-game-settings.js` sets the dialog's Save and reason line to match, in both directions. The server always renders the reason line, hidden when the Game is not held. The server stays the authority: a Save it refuses keeps the values and shows the reason, as today.
- **Finding 3:** the rule goes on the shared dialog, `#edit-dialog .form-actions` sticks to the bottom of the dialog, because every form in `#edit-dialog` scrolls in the same box and the World form is longer still.

Each fix gets a browser scenario in `docs/specs/browser_games.md` that fails against today's code. Ends with `/simple-after-plan` and the full `python build.py` with the browser tier.
