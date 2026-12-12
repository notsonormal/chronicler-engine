# Decide the navigation and what a released player sees

Type: grilling
Status: open
Blocked by: 02, 03

## Question

How is the dashboard navigation grouped, and which surfaces does a released player see?

## Context

- Today there are six equal tabs: Game, Settings, Prompt Presets, Worlds, Games and LLM Messages. The owner plays and tunes equally now. A released player plays first and tunes less (`PRODUCT.md`).
- `PRODUCT.md` lists this as an open decision: "how much of the tuning surface a released player sees". Resolving this ticket updates `PRODUCT.md`.
- A possible grouping: a Play area (Game, Games) and an Author area (Worlds, Prompt Presets, Settings, LLM Messages). "Play area" and "Author area" are working names (map Notes, "Names").
- Inputs: the scores of [Score the five other tabs](02-score-the-other-tabs.md), and the direction from [Choose the direction of the Game tab](03-choose-the-direction.md).
- The critique found that the Game tab needs the Games tab for Narrator Mode and the presets, and that the tab bar overflows at phone width.
- **Where Game management lives (back here since 2026-12-08).** On 2026-12-06 the controls that manage one Game from the Game tab moved to [Game management](../../../_closed/game-management/map.md). That map built a header Game menu, and the owner then removed it: the place of these controls is part of the navigation. Game management keeps the Game settings dialog (create and edit), Reset keeping the name and the Game settings, and the Game tab shown after a create, a switch or a reset. Its [ticket 10](../../../_closed/game-management/issues/10-decide-where-game-management-lives.md) holds the findings: an inventory of every tab with shots, notes on Marinara Engine's chat settings side panel and Home screen, and five open questions (anything on the Game tab for the Game being played, the header, the place of Reset, one Edit button per Games tab row, the Games tab as a home of recent Games). The visual review of 2026-12-08 ([shots](../../../_closed/game-management/assets/visual-review/README.md)) adds two facts for question 4: the Games tab row buttons come in three sizes, and at 390 px the active row has no room left for the Display name.
- **The final critique of Game management (2026-12-08, 24/40, `.impeccable/critique/2026-12-08T21-11-39Z__assets-index-html.md`) adds findings for this ticket.** Its two P1 findings: Reset is an unlabelled red circular arrow beside Settings, which reads as Retry or "refresh" and has only the browser's confirm box; and the Game settings are far from the story, because the player leaves the Game tab to change the Tense. Its P2: the Games tab is a generic list (a name, two grey chips, four buttons, nothing of the story), and Rename and Settings open the same dialog. The Games row findings left to this ticket, because it decides which buttons a row keeps: Rename, Settings, Switch and Delete do not name their Game, so a screen reader reads each row alike; a row's "Settings" button has the name of the Settings tab; the New Game button is small and sits between the active Game and the saved Games.
- Use `/grilling` and `/domain-modeling`: a name that reaches product copy is a `CONTEXT.md` decision.

Done when the answer records the grouping, what a released player sees, and the update to `PRODUCT.md`, and the fog "The layouts of the five other tabs" can graduate into tickets.
