# Decide when the story log follows new content, and when it keeps the reading position

Type: grilling
Status: open
Blocked by: 04

## Question

When does the story log scroll to show new content, and when does it keep the entry the player reads in place? This covers a new entry, a longer Retry or Swipe, a retriggered Event, a late picture, the Options dock or the Rewrite panel making the log smaller, a delete, and older Messages loading above.

## Context

- **From the UI review (known, 2026-12-14).** After Retry the log stopped following its end, and the Event Narration that came next landed 299 px below the fold ([after Retry](../../../_closed/ui-review-fixes/assets/review-2026-12-14/05-after-retry.png), [the Event Narration](../../../_closed/ui-review-fixes/assets/review-2026-12-14/06-event-narration.png)). Retrigger Event left it 380 px below ([below the fold](../../../_closed/ui-review-fixes/assets/review-2026-12-14/13-retrigger-below-fold.png)). Opening the Options dock hid 197 px of the Narration that the Options belong to ([the dock](../../../_closed/ui-review-fixes/assets/review-2026-12-14/15-options-dock.png)). After a delete, the focus on the Edit control of the new last entry scrolled the log to that entry's top. The [review report](../../../_closed/ui-review-fixes/assets/review-2026-12-14/report.md) has the measurements.
- **Cause (known, code verified 2026-12-15).** `assets/dashboard-story-log.js` follows the end only when a load adds an entry and the log was at its end at that moment. A change that makes an entry longer adds none, so the log does not follow, and the log is then marked "not at the end". A change in the size of the log's box triggers no follow at all. `focusAfterLogDelete` focuses without `preventScroll`.
- **Proposals already made (2026-12-15, on hold).** In the grilling of the UI review ticket, before this map existed, the agent proposed: one rule "follow the end until the player scrolls away from it"; a watcher on the log's box size (`ResizeObserver`) for the dock, the Rewrite panel and a window resize; keep following the end of an entry taller than the log; and focus after a delete with `preventScroll`. The owner paused them to rethink the story log. Start from them, and add the rule for older Messages loading above.
- **Specs (known).** `docs/specs/browser_story_log.md` scenarios 30.20 to 30.35. Scenario 30.33 (a load that makes the last entry longer leaves a later picture alone) is the reverse of the "follow until the player scrolls away" rule.
- The answer of [Decide how the story log loads older Messages and stays up to date](04-grilling-how-older-messages-load.md) decides where the follow code lives.

Done when the owner has picked the rule. The answer lists the spec scenarios to add or change and the build tickets.
