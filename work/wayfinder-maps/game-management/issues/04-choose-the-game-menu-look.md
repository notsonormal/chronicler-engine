# Choose the look of the Game menu and the settings dialog

Type: prototype
Status: resolved
Blocked by: 03

## Question

Where do Rename, Game settings, New Game, Switch Game and Reset live on the Game tab, and how does the settings dialog look?

## Context

- The owner picks from 2 or 3 screenshot versions (map Notes). Candidates from the review: the name in the header opens a menu; a settings button next to the name; a side panel ([the Game tab review](../assets/game-tab-review/report.md), P1-3).
- A prototype is throwaway: CSS or markup injected into a probe page, or a worktree build. Use the current look.
- The answer also says how renaming works: inside the settings dialog, in place on the name, or both.

## Answer

Owner, 2026-12-06, from the screenshots in [the prototype](../assets/game-menu-prototype/README.md):

- **Version A, the name menu.** The Display name in the header of the Game tab is a button with a chevron. Its menu shows the World, the Persona and the posture at the top, then Rename, Game settings…, New Game…, the saved Games to switch to (with "All saved Games…"), and Reset Game… in red with the line "Start the story again. Keeps the name and the settings." Screenshots: `A-name-menu-open.png`, `A-settings-dialog-edit.png`, `A-settings-dialog-create.png`.
- **Rename in the dialog only.** Rename opens the Game settings dialog with the Display name selected. There is no edit in place in the header: in the prototype the screen reload rewrote the header and lost the half-typed name. `A-rename-in-place.png` shows the rejected form.
- The prototype code is throwaway (the `game-menu-proto` worktree); tickets 08 and 09 build from the screenshots.

- **Superseded (owner, 2026-12-08).** The Game menu of this answer is removed by [ticket 11](11-remove-the-game-menu.md); see [ticket 10](10-decide-where-game-management-lives.md). The Game settings dialog stays.
