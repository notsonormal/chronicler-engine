# Dashboard structure: an inventory of the screens

This is a record of what the dashboard shows today. It holds facts only.

- Taken from: the worktree `game-management`, a dev server on port 3060 (`--world redmist_estate`).
- Viewport: 1280x800, dark theme.
- Data: the server's database held 5 Games before the probe. The probe added 3 with `POST /games` (Probe Alpha, Probe Beta, Probe Gamma). The last one created, Probe Gamma, is the active Game in every shot. The saved Games list has 7 rows. No Action was sent, so Probe Gamma has only its opening Narration.
- A Game that `POST /games` creates becomes the active Game.

## (a) Shots

| File | What it shows |
|---|---|
| `01-game.png` | Game tab: World note, story log with the opening Narration, visual sidebar, action area |
| `02-settings.png` | Settings tab, Connections sub-tab: the Roles and the list of Connections |
| `03-prompt-presets.png` | Prompt Presets tab, top: the System and Quantifier sections |
| `04-worlds.png` | Worlds tab: Create New World and the 3 Worlds |
| `05-games.png` | Games tab: the active Game, New Game, and the 7 saved Games |
| `06-llm-messages.png` | LLM Messages tab: empty ("No LLM messages yet.") |
| `07-game-menu-open.png` | Game tab with the Game menu open from the header |
| `08-new-game-dialog.png` | The New Game dialog over the Game tab |
| `09-game-settings-dialog.png` | The Game settings dialog (of Probe Gamma) over the Game tab |

## (b) Controls that manage a Game

| Control | Where it is | What it opens or does |
|---|---|---|
| Game menu button (shows the active Game's Display name and a chevron) | Header, next to the title; on every tab | Opens the Game menu (see the next 7 rows) |
| Rename | Game menu, first item | Opens the Game settings dialog with the Display name text selected |
| Game settings… | Game menu, second item | Opens the Game settings dialog (`GET /fragment/games/:id/settings`) |
| New Game… | Game menu, after a separator | Opens the New Game dialog (`GET /fragment/games/new`) |
| Switch Game: rows with a "Switch" label | Game menu, section "Switch Game". Shows the 3 newest saved Games, each with its World name | Click makes that Game active (`POST /games/:id/switch`) and opens the Game tab |
| All saved Games… | Game menu, under the Switch Game rows | Opens the Games tab |
| Reset Game… | Game menu, last item, red, with the line "Start the story again. Keeps the name and the settings." | Asks for confirmation, then `POST /reset` on the active Game. The story starts again from the opening. The Display name and the Game settings are kept. Opens the Game tab |
| Menu head (two lines, not a control) | Game menu, top | Shows "World · Persona" and "Narrator Mode · Perspective · Tense" of the active Game |
| Rename (active Game row) | Games tab, region "Active Game" | Opens the Game settings dialog with the Display name text selected |
| Settings (active Game row) | Games tab, region "Active Game" | Opens the Game settings dialog |
| Reset (icon button, rotate arrow; tooltip "Reset game") | Games tab, region "Active Game", right end of the row | Asks for confirmation, then `POST /reset`. Opens the Game tab |
| New Game | Games tab, own region between "Active Game" and "Saved Games" | Opens the New Game dialog |
| Rename (saved Game row) | Games tab, region "Saved Games", on each row | Opens the Game settings dialog for that Game, Display name text selected |
| Settings (saved Game row) | Games tab, region "Saved Games", on each row | Opens the Game settings dialog for that Game |
| Switch (saved Game row) | Games tab, region "Saved Games", on each row | `POST /games/:id/switch`: makes that Game active and opens the Game tab |
| Delete (saved Game row) | Games tab, region "Saved Games", on each row, red | Asks "Delete this game? This cannot be undone.", then `POST /games/:id/delete`. The active Game's row has no Delete |
| Start New Game | New Game dialog, primary button | `POST /games`. The new Game becomes active. Opens the Game tab |
| Cancel | New Game dialog and Game settings dialog | Closes the dialog |
| Save | Game settings dialog, primary button | `POST /games/:id/settings`. Saves the Display name and the settings |
| Display name field | New Game dialog and Game settings dialog | Text, up to 120 characters. Empty in New Game gives a name made of the World and today's date |
| World, Persona selects | New Game dialog only | Choose the World and the Persona. The dialog shows the description of the chosen option. In the Game settings dialog they are plain text with the line "The World and the Persona are fixed once the Game exists." |
| Narrator Mode, Perspective, Tense selects; "Generate options after each narration" checkbox; "Advanced: prompt presets" (System, Quantifier, Impersonate, Options selects) | New Game dialog and Game settings dialog | The Game's settings. In New Game, a change of World or Narrator Mode sets the defaults of these fields |
| Pagination: Previous / Next | Games tab, under "Saved Games" | Not on screen with 7 saved Games. `dashboard.md` says the saved Games come in pages of 50 |

Also seen, related but not a Game control:

| Control | Where it is | What it does |
|---|---|---|
| "(N games)" count | Worlds tab, on each World row | Shows how many Games use that World. The row's Delete button deletes the World, not its Games. I did not check what the engine does to the Games of a deleted World. I don't know. |
| Retry (circular arrow), swipe arrows, "1 / 1", edit pencil | Game tab, on a Message of the story log | Act on the Messages of the active Game, not on the Game itself |

## (c) Tabs: main regions and main controls

**Game**
- "About this World": a collapsible block with the World's description.
- Story log (left, large): the Messages. Each Message has a header (Room name and time), its text, an edit pencil, and a row with the previous-Swipe arrow, "1 / 1" and Retry.
- Visual sidebar (right): a World image on top, and below it the Characters present, each with a portrait and a name.
- Options dock: above the action area. Empty here.
- Action area (bottom bar): the Action input ("Enter an action..."), the Send button, the cycle budget field (value 10), the Autoplay button, and the status text ("Ready") at the right end.

**Settings** (has its own two sub-tabs: Connections, Text Check)
- Connections sub-tab: "Roles" (Narrator and Quantifier, each with a Connection select and a health text, here "No calls yet"). Then "Connections": one row per Connection (8 rows) with its provider and model, tags for the Roles it serves, and Edit, Test and Delete buttons. At the end, an Add Connection button.
- Text Check sub-tab: one card "Spell & Grammar Check" with a Check Mode select (Disabled, Spell, Grammar, Spell + Grammar) and a checkbox "Check before sending to LLM" (disabled while the mode is Disabled). Changes save by themselves.

**Prompt Presets**
- Four sections, each with a one-line note: System Prompts, Quantifier Prompts, Impersonate Prompts, Options Prompts.
- Each section lists preset cards (name, tags such as "Default" and "Active · Novel", a text preview) with View and Duplicate buttons. Options cards also have Set Active, Edit and Delete where the preset is not the default one.
- Each section ends with an "Add … Prompt Preset" button.

**Worlds**
- A Create New World button at the top.
- One row for each World: its name, its game count, a description preview, and Edit and Delete buttons.

**Games**
- "Active Game": one row with the Display name, the World badge, the Persona badge, and Rename, Settings and Reset.
- A New Game button.
- "Saved Games": one row for each other Game, newest change first, with the same badges and Rename, Settings, Switch and Delete.

**LLM Messages**
- A list of the stored records of model calls. Empty in this probe ("No LLM messages yet."). I did not open a record, since no model call was made.

## (d) Header and tab bar

**Header** (a dark bar at the top, on every tab)
- Left: the text "Chronicler Engine" (the title, not a link).
- Next to it: the Game menu button. It shows the Display name of the active Game and a chevron. It opens the Game menu described in (b).
- Nothing else sits in the header.
- Under the header, outside it, are a failure banner and a notice strip. Both are hidden while nothing is wrong.

**Tab bar** (under the header, 6 tabs, in this order)
1. Game
2. Settings
3. Prompt Presets
4. Worlds
5. Games
6. LLM Messages

The Game tab is the default. The active tab has a blue label and an underline.

**Dialog** (all Game forms, and the forms of Worlds, presets and Connections, use one modal `#edit-dialog`). Shots 08 and 09 show it.
