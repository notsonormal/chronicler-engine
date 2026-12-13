# Game menu prototype (ticket 04)

Throwaway prototype. All shots are 1280x800, the current look, on the Game tab of Redmist Estate, with a Game named "The will of Bernard Redmist" and two saved Games. Nothing was sent to a Connection. The menu items are mock-ups: Switch and Reset do nothing, and Save closes the dialog. The code is in the worktree `/workspace/worktrees/chronicler-engine/game-menu-proto` (`assets/proto.js`, `assets/proto.css`; this worktree is not committed).

## The Game settings dialog (the same in all versions)

Fields, in the order of the answer of ticket 03: Display name; World and Persona (selects with their description under each, at create; plain text with "fixed once the Game exists", in edit); Narrator Mode; Perspective and Tense side by side; "Generate options after each narration"; a closed "Advanced: prompt presets" section. Buttons: Save and Cancel in edit, "Start New Game" and Cancel at create. At create the empty Display name shows the hint "Empty gives a generated name". The World description is cut at 3 lines in the shot (full text is in the data). The prototype does not show: Save disabled with a reason during an Autoplay run, the error line, the Mode-limited preset lists.

## Version A: the name in the header is the Game menu

The Display name becomes a bordered button with a chevron. It opens one menu: a head with World, Persona and the posture, then Rename, Game settings…, New Game…, the saved Games to switch to (with "All saved Games…"), and Reset Game… in red with one line that says what it keeps.

- `A-name-menu-open.png`: the menu open.
- `A-settings-dialog-edit.png`: the dialog in edit mode (Advanced closed).
- `A-settings-dialog-create.png`: the dialog in create mode.
- `A-rename-in-place.png`: Rename as an edit on the name itself (Enter saves, Escape cancels).

Renaming: the dialog always has the Display name as its first field (ticket 03). The prototype's Rename item edits in place, which is the "both" case. See "Renaming" below: I recommend that Rename opens the dialog instead.

Pros:
- Only one control in the header. The story keeps the screen (Principle 1).
- One place for every Game command, and the menu head answers "which Game am I in" (review P2-6).
- Works at a narrow width, so it does not block a phone layout.

Cons:
- The player must know that the name is clickable. The border and chevron help, but nothing says "menu".
- Safe actions and Reset sit in one menu. The red colour and the "keeps the name and the settings" line are the only guard (the confirm still asks).
- A very long Display name is cut in the button (the generated names are about 35 characters, so it holds).

## Version B: a "Game settings" button next to the name, and a "Game" menu at the right

The name stays plain text. A "Game settings" button sits next to it and opens the dialog. A "Game" menu at the right edge holds New Game…, the saved Games to switch to and Reset Game….

- `B-game-menu-open.png`: the Game menu open.
- `B-settings-dialog-edit.png`: the dialog in edit mode (Advanced closed).

Renaming: inside the dialog only (the Display name field is first and has the caret).

Pros:
- The most visible: a stranger sees a button with a word, no hidden click.
- The split is clear: "this Game" (settings button) and "which Game" (menu).

Cons:
- Two controls in the header, far apart. More chrome over the story.
- The name looks like text, so a player may not look for Rename in "Game settings".
- The header is full at a narrow width, so a phone layout needs work.

## Version C: a side panel

A "Game" button at the right of the header opens a panel of 340 px on the right. It shows the name (with a pencil), World and Persona, the four posture values, a "Game settings…" button, the saved Games with Switch, and New Game… and Reset Game… at the bottom.

- `C-side-panel-open.png`: the panel open.
- `C-settings-dialog-edit.png`: the dialog in edit mode (Advanced closed).

Renaming: the pencil in the panel opens the dialog (dialog only).

Pros:
- Shows the Game settings at a glance, and the saved Games without a menu step.
- Room to grow (for example the Persona later).

Cons:
- Takes 340 px from the story and the pictures while open (see the shot: the story log is about 600 px wide). That works against Principle 1.
- A panel is view state that must persist across loads and tabs. It is the most to build.
- It blocks a phone layout (Principle 4).
- It repeats what the dialog shows.

## Renaming

I recommend dialog only: the menu item "Rename" opens the dialog with the Display name selected. Reasons:
- The owner decided in ticket 03 that the dialog replaces the Rename dialog and that Rename opens it.
- `docs/diataxis/reference/frontend/dashboard.md` puts a form that waits for a Save in the dialog, and says a screen load never writes into a draft. An in-place edit would be a draft in the header, which is a part. I saw this in the prototype: the header is morphed on a screen load, and an input inside it vanished while I took a shot. I had to float the input over the header to keep it. The real build would need a new exception to the rule.
- Cost: renaming takes one more step than in place. Version A's menu item keeps it to two clicks.

## Recommendation: A

Version A, with Rename opening the dialog. It puts every Game command on the Game tab at the cost of one header control, keeps the story wide, and does not block a phone layout. The one risk is discoverability of a clickable name. If the owner worries about that, B is the fallback: the same dialog, and the header cost is one more button. C costs the story too much width.
