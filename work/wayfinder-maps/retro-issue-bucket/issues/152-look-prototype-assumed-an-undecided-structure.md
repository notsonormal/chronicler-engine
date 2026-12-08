# A look prototype assumed a structure that no ticket had decided, and a whole build was undone

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A wayfinder map's prototype ticket let the owner pick between looks that all assumed one structure: a Game menu in the header. No ticket had decided that structure, and it belonged to another map. After the build, the owner saw that the result did not fit the dashboard, and the menu was removed. How does a map stop a look prototype from deciding a structure by accident?

## Context

Source: coordinator session `01a24b6a`, 2026-12-08, Game management map (branch `game-management`).

- **known** At charting, the map's Destination said "From the Game tab, the player creates …, switches … and resets" (from review group B). The map's Notes gave the tab grouping and "what a released player sees" to Dashboard design, whose navigation ticket was open and blocked.
- **known** Ticket 04 asked "Where do Rename, Game settings, New Game, Switch Game and Reset live on the Game tab, and how does the settings dialog look?" Its three versions were a header menu, a settings button plus a menu, and a side panel. All put every Game control on the Game tab. The owner picked the header menu.
- **known** Ticket 09 built the menu with the full after-build pass: a strong-implementer build, a comment pass, a document review with 19 accepted findings, a code review with 15, and four gates. About 1,300 lines were added.
- **known** The owner then said the menu jammed too much into the header, that actions in a menu are not common on modern sites, and that there had been no whole-dashboard design thinking. Ticket 10 handed the place of the controls back to the navigation ticket. Ticket 11 removed the menu (1,416 lines out) and kept only "the Game tab shows after a create, a switch or a reset".
- **inferred** The structure decision came in through the Destination's words "From the Game tab", copied from a review proposal, and then through the prototype's frame. No step asked whether the owner wanted these controls on the Game tab at all, or whether that question belonged to the other map's open navigation ticket.
- **inferred** The coordinator's two inbox questions offered pictures of looks; the owner chose between the offered looks. A picture choice does not invite "none of these".

## Options to decide

- **A. A prototype ticket names the structure it assumes.** Its Question says which structural choice the versions share, and the ticket is blocked until a ticket or the owner decided that choice. If another map owns it, the ticket waits or asks that map.
- **B. One version questions the frame.** Each look prototype includes a "no new control, keep today's place" version, so the owner can refuse the frame.
- **C. A Destination checks its borrowed words.** At charting, words copied from a review proposal into a Destination ("From the Game tab") are marked as a proposal until the owner confirms them as a goal.
- **D. Nothing.** One case; the owner caught it before the merge, and the cost was one build ticket.
