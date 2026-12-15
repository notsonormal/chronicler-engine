# Decide how the story log loads older Messages and stays up to date

Type: grilling
Status: open
Blocked by: 01, 02, 03

## Question

How many Messages does the story log show at first, what loads older ones (scrolling to the top, a "Show earlier" control, or both), and how does the log take in new content: by rendering its whole range again, or by changing only the entries that changed?

## Context

- The candidates are in [Plan: How the player reads earlier Messages of a long story](../../../issues/pending/23-story-log-earlier-messages-investigation-plan.md): show earlier above the window (A), paging (B), a separate page (C, ruled out by the map's destination), a changes-only update (D), and a larger window or all Messages (E). They can combine.
- **A cursor read exists (known, 2026-10-20).** `StoryReads::entries(game, before, limit)` (`src/adapters/driven/storage/stories.rs`) reads the `limit` newest Messages before the id `before`. Check that it still has no caller.
- The numbers from [Measure what a long story log costs the server and the browser](01-task-measure-the-cost-of-a-long-story-log.md) decide whether the whole loaded range can render again on each change.
- The answer of [Decide what the player can do on an older entry](03-grilling-what-the-player-can-do-on-an-older-entry.md) decides whether older entries need their controls and fresh text.
- Scenarios 8.11 to 8.13 of `docs/specs/story_log.md` describe today's 50-Message window. The morph rules of `docs/specs/browser_story_log.md` (focus, selection and edit kept across a load) must hold for any choice.

Done when the owner has picked the load design. The answer lists the spec scenarios to add or change, and the build tickets it graduates.
