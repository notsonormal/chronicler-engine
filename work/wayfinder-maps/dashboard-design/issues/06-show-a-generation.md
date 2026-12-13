# Decide how a generation shows on the Game tab

Type: prototype
Status: open
Blocked by: 03, 05

## Question

What does the player see on the Game tab from Send to the landed Narration, and can the player stop a single Job?

## Context

- The critique's P1 issue, and its fix: a pending row at the end of `#story-log` in player words ("The narrator is writing…", "Updating the scene…"), the status next to the input or inside that row, the exact step names kept for the LLM Messages tab, and Stop for a single Job if the engine supports it ([the Game tab critique](../assets/game-tab-critique/report.md)).
- [Find what the engine offers for a visible generation](05-find-the-generation-facts.md) gives the facts and the cost of each option. The engine already stops a single Job (map, "What already exists"), so Stop is a screen decision.
- The probe cannot run a Job for free, and an Action changes the fixture Game. Show the busy states as static versions injected into the page. The build ticket tests the real states with `ScriptedModel`.
- The same display serves an Autoplay run: the critique found that its progress ("Autoplay: cycle 3/10 Quantifying...") is a footnote in the corner, while watching is the whole experience of Autoplay.
- Show 2–3 versions in the chosen direction ([Choose the direction of the Game tab](03-choose-the-direction.md)). Motion, if any, respects `prefers-reduced-motion`. The live regions (`#narration-announcer`, `#status-announcer`) keep working.

Done when the owner has picked a version, the answer records it with the words of each step, the decision on Stop for a single Job, and the build tickets it needs.

## Comments

- 2026-12-12 (coordinator, charting [the turn-flow map](../../turn-flow/map.md)): the behaviour of the pending row, single-Job Stop and empty Send is decided in [Decide the turn lifecycle: atomic save, Stop and early Send](../../turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md), with the facts of [Research the generation facts and the cost of an early Send](../../turn-flow/issues/01-research-generation-facts-and-early-send-cost.md). This ticket keeps the look: the versions, the words of each step on screen, and the motion. Owner rule of that map: the pending row stays in memory and is replaced whole when the committed Message lands, so streaming can plug in later.
- 2026-12-13 (coordinator, [turn-flow ticket 02](../../turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md) resolved): the behaviour is decided. Any running Job shows a pending row at the bottom of `#story-log`, from an in-memory `PendingTurn { step, kind, text }` inside `Busy`, replaced whole when the committed Message lands. A single Job gets a Stop button beside Send, and `#command-input` stays usable; a Stop drops the row, gives the Action back and shows `"Ready"`. An empty Action box labels Send `"Continue"`. [Build the atomic turn save, the pending row and single-Job Stop](../../turn-flow/issues/06-task-atomic-turn-save-pending-row-and-single-job-stop.md) builds these with placeholder words; this ticket keeps the look and the words of each step. Status unchanged.
