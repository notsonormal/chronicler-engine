# Decide where Game management lives in the dashboard

Type: grilling
Status: resolved
Blocked by: none

## Question

Where do the Game management controls (New Game, Switch Game, Rename, Game settings, Reset) live in the dashboard, and what is the header for? Answer it as part of the dashboard's structure, not as the look of one menu.

## Context

- **Why this ticket (owner, 2026-12-07).** After ticket 09, the owner doubted the result: the header menu holds Rename, Game settings, New Game, a list of saved Games and Reset. That does not look consistent with the rest of the dashboard, and no design step decided the dashboard's structure first. Ticket 04 asked only how a Game menu looks; all three versions assumed a menu in the header.
- **What is duplicated today (branch at `bd9fab10`).** The Games tab and the header menu both offer New Game, Switch, Rename, Game settings and Reset. No other tab has a header menu.
- **The border with [Dashboard design](../../../wayfinder-maps/dashboard-design/map.md).** Its [navigation ticket](../../../wayfinder-maps/dashboard-design/issues/09-navigation.md) owns the tab grouping and what a released player sees; it is open and waits on its tickets 02 and 03. This ticket takes only the part that Game management needs: where the Game controls live and what the header holds. It may propose a grouping (for example a Play area of Game and Games) but records it as input to that ticket, not as its answer.
- **The map's Destination says "From the Game tab, the player creates … switches … resets".** That line came from review group B at charting. The answer of this ticket may change it; the owner approves a change to the Destination.
- **Input:** an inventory of today's screens on the branch: a shot of each tab at 1280x800, and a table of every control that manages a Game, with its place. It goes in `assets/dashboard-structure/`.
- What stays, whatever the answer: the one Game settings dialog (ticket 08), Reset keeps the name and the settings (02), the sorted World list (06).
- Use `/grilling`, `/impeccable` for the layout reasoning, and `/domain-modeling` for a name that reaches product copy.

Done when the answer records where each Game management control lives, what the header holds, the change to the Destination if any, and what happens to ticket 09's menu (keep, trim or replace), with a build ticket for the change.

## Comments

- **Inventory (2026-12-07, at `b809ecc3`).** [The inventory of the screens](../assets/dashboard-structure/README.md): a shot of each tab and of the Game menu, the New Game dialog and the Game settings dialog, at 1280x800, and a table of every control that manages a Game.
- **Proposal sent to the owner (coordinator, 2026-12-07), not yet answered.** Today the dashboard has one play screen (the Game tab) and five management tabs; four of them are a list with Edit and Delete per row, and an edit opens a dialog. The Game menu is a second Games tab, and the Games tab rows have both Rename and Settings. Proposed principle: each kind of thing is managed in one place, its list tab; the Game tab gets only a shortcut for the Game being played. Open questions:
  1. Does the owner agree with that principle? (Recommended: yes.)
  2. What does the Game tab offer for the Game being played: (a) nothing, the Display name opens the Games tab; (b) a small menu with Game settings… (the name included), Reset Game… and "All Games…"; (c) today's menu. (Recommended: b.)
  3. Do the Games tab rows get one Edit button in place of Rename and Settings, like Worlds and Connections? (Recommended: yes.)
  4. May the Destination change to: from the Game tab, the player changes the Game settings and resets the Game; the Games tab is the one place to create, switch and delete Games, and it opens from the header? Showing the Game tab after a create, a switch or a reset stays.
- **Branch review (2026-12-07, `3fc8ceb4`).** The review fixes on the branch changed no control's place, so the inventory still holds, apart from the Games tab code no longer loading every World.

## Answer

Owner, 2026-12-08. **The Game tab gets no Game management shortcut for now.** Where Game management lives is part of the dashboard's navigation, so [Dashboard design's navigation ticket](../../../wayfinder-maps/dashboard-design/issues/09-navigation.md) decides it, with this ticket's findings as input.

- **The Game menu goes.** The header shows the Display name of the active Game as plain text, as before ticket 09. [Ticket 11](11-remove-the-game-menu.md) removes the menu.
- **The Games tab is the one place** to create, switch, rename, edit the Game settings of, reset and delete a Game, as before the map. The owner: switching Games on the Games tab is fine, because each Game is a different story.
- **What stays from ticket 09:** a create, a switch or a reset shows the Game tab, and a refused one keeps the open tab.
- **The Games tab rows stay as built** (Rename, Settings, Switch, Delete, and Reset on the active Game). One Edit button per row is an open question for the navigation ticket.
- **The owner's reasons.** The important part of this map was managing a Game in one window: the one Game settings dialog for create and edit, and a Reset that keeps the name and the Game settings. A quicker way to reach the Game settings from the Game tab was extra. A menu that holds actions is not common on modern sites, and the header menu did not fit the rest of the dashboard. No design step had decided the dashboard's structure first: ticket 04 chose between looks that all assumed a menu in the header.

### Findings, kept for the navigation ticket

- **The structure today** ([the inventory](../assets/dashboard-structure/README.md)). One play screen (the Game tab) and five management tabs. Four of them (Settings → Connections, Prompt Presets, Worlds, Games) are a list with a few buttons per row, and an edit opens a dialog. With the Game menu, everything on the Games tab existed twice; the Switch list in the menu was a short second Games tab.
- **A principle proposed by the coordinator, not decided:** each kind of thing is managed in one place, its list tab.
- **Marinara Engine** (known, from its [screenshots](https://github.com/Pasta-Devs/Marinara-Engine/tree/main/docs/screenshots), 2026-12-07):
  - `Desktop_Chat_Settings_Window.png`: an icon at the top right of the chat opens a "Chat Settings" side panel over the right side, with folding sections (Chat Name, Connection, Prompt Preset, Advanced Parameters, Persona, Characters, Lorebooks, and more). The story stays in view.
  - `Desktop_Tracker_Panel.png`: the same right side shows the story's state: World, present Characters, a quest board, the Persona.
  - `Desktop_Main_Menu.png`: a Home screen with "Recent chats" as cards; the chat screen has no list of other chats.
  - The top bar holds only icons for the big areas (Characters, Personas, Lorebooks, Connections, Settings), and no menu for the current chat.
- **SillyTavern** (from memory, not checked): each top-bar icon opens a drawer; chat actions such as "Start new chat" and "Manage chat files" are in a small menu at the bottom left. The owner sees SillyTavern's navigation as dated, not a model.
- **Open questions handed to the navigation ticket:**
  1. Does the Game tab offer anything for the Game being played, and in what form: nothing, a Game settings side panel over the visual sidebar (Marinara's pattern; a full-screen sheet on a phone), or a button that opens today's dialog?
  2. What does the header hold?
  3. Where does Reset live? It acts on the story being played, but it is a red icon with no label on the Games tab (review P2-1).
  4. Do the Games tab rows get one Edit button in place of Rename and Settings, like Worlds and Connections?
  5. Could the Games tab become a home of recent Games as cards, like Marinara's Home?
- **Rejected earlier:** ticket 04's version C, a 340 px side panel, was dropped for blocking a phone layout. A panel that becomes a full-screen sheet on a phone avoids that (inferred).
