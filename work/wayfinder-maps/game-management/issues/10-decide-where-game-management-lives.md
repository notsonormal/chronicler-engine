# Decide where Game management lives in the dashboard

Type: grilling
Status: claimed
Blocked by: none

## Question

Where do the Game management controls (New Game, Switch Game, Rename, Game settings, Reset) live in the dashboard, and what is the header for? Answer it as part of the dashboard's structure, not as the look of one menu.

## Context

- **Why this ticket (owner, 2026-12-07).** After ticket 09, the owner doubted the result: the header menu holds Rename, Game settings, New Game, a list of saved Games and Reset. That does not look consistent with the rest of the dashboard, and no design step decided the dashboard's structure first. Ticket 04 asked only how a Game menu looks; all three versions assumed a menu in the header.
- **What is duplicated today (branch at `bd9fab10`).** The Games tab and the header menu both offer New Game, Switch, Rename, Game settings and Reset. No other tab has a header menu.
- **The border with [Dashboard design](../../dashboard-design/map.md).** Its [navigation ticket](../../dashboard-design/issues/09-navigation.md) owns the tab grouping and what a released player sees; it is open and waits on its tickets 02 and 03. This ticket takes only the part that Game management needs: where the Game controls live and what the header holds. It may propose a grouping (for example a Play area of Game and Games) but records it as input to that ticket, not as its answer.
- **The map's Destination says "From the Game tab, the player creates … switches … resets".** That line came from review group B at charting. The answer of this ticket may change it; the owner approves a change to the Destination.
- **Input:** an inventory of today's screens on the branch: a shot of each tab at 1280x800, and a table of every control that manages a Game, with its place. It goes in `assets/dashboard-structure/`.
- What stays, whatever the answer: the one Game settings dialog (ticket 08), Reset keeps the name and the settings (02), the sorted World list (06).
- Use `/grilling`, `/impeccable` for the layout reasoning, and `/domain-modeling` for a name that reaches product copy.

Done when the answer records where each Game management control lives, what the header holds, the change to the Destination if any, and what happens to ticket 09's menu (keep, trim or replace), with a build ticket for the change.
