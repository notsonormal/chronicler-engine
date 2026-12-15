# Decide when the story log, the Options dock and the Rewrite panel follow new content

Type: grilling
Status: open
Blocked by: —

## Question

When must the story log, the Options dock and the Rewrite panel scroll to show new content? And when must they leave the scroll position alone?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), findings "The story log stops following its bottom...", "Opening the Options dock hides the end of the last Narration" and "The Rewrite panel does not show the Draft when it arrives", and the small finding about the focus after a delete.

- **Grow-only change (known).** After Retry on the last Narration, the Quantifier fired an Event and appended a new Narration. The log stayed 299 px above its bottom, so the new Narration was out of view ([after Retry](../assets/review-2026-12-14/05-after-retry.png), [the Event Narration](../assets/review-2026-12-14/06-event-narration.png)). Retrigger Event did the same, 380 px above ([below the fold](../assets/review-2026-12-14/13-retrigger-below-fold.png)).
- **Cause (known, code verified 2026-12-14).** `assets/dashboard-story-log.js:283` follows the bottom only when a load adds an entry: `start.atBottom && (addsSavedEntry || addsMemoryLine || addsPendingEntry)`. A Swipe, an edit or a Retrigger grows an entry that the log already holds, so no follow runs. Line 290 then stores `storyLogPinnedToBottom = storyLogIsAtBottom(log)`, which is "not pinned" after the growth.
- **Constraint from the specs (known).** `docs/specs/browser_story_log.md`: scenario 30.20 (a load that appends an entry follows the bottom), 30.21 (it leaves a scrolled-up log alone) and 30.33 (a load that grows the last entry without adding one leaves a picture that arrives later alone). Scenario 30.33 is the reverse of the finding: a new rule must keep it true, or change it with the owner's consent. Scenarios 30.29 to 30.35 hold the rules for late pictures, edits and the pending row.
- **Options dock (known).** Opening it shrinks `#story-log`, but the log keeps its old scroll offset. 197 px of the Narration that the Options belong to went behind the dock ([the dock](../assets/review-2026-12-14/15-options-dock.png)). The comment at `assets/dashboard-story-log.js:205` already says that the box settles late because of the dock.
- **Rewrite panel (known).** After the Draft arrives, `.rewrite-part` (`assets/styles.css:2081`, `overflow-y: auto`) stays at scrollTop 0 with 281 px below. The Draft, "Show changes", the counter and "Use this" are below the fold ([the Draft](../assets/review-2026-12-14/08-rewrite-draft.png), [scrolled](../assets/review-2026-12-14/09-rewrite-draft-scrolled.png)). Opening the panel also narrows the story log, so the Message under rewrite is partly out of view.
- **Delete (known).** `focusAfterLogDelete` (`assets/dashboard-story-log.js:162`) focuses the Edit control of the entry that is now last (scenario 30.22). That focus scrolls the browser to the top of the previous entry, and the log leaves its bottom.
- **Open (inferred).** Whether one rule in `assets/dashboard-story-log.js` is enough, since the dock and the Rewrite panel are separate scroll containers. The map lists this under "Not yet specified".

Questions for the grilling, one at a time: when a player who is at the bottom sees a grow-only change, does the log follow? What does a player who scrolled up see? Does opening the dock or the panel keep the end of the last Narration in view? Does the Rewrite panel scroll to the Draft when it arrives? Where does focus go after a delete?

Done when the owner has picked the rule, and the answer lists the spec scenarios to add or change (`docs/specs/browser_story_log.md`, and `docs/specs/browser_rewrite.md` for the panel) and the build tickets.
