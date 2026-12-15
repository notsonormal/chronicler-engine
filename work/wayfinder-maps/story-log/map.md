# Map: The story log reaches the whole story

Labels: wayfinder:map
Status: open

## Destination

The story log can reach every Message of a Game, in place. It opens on the newest Messages. Older Messages load above them when the player scrolls up or asks for them, and the entry the player reads stays where it is. There is no separate history page. New content (a new entry, a longer Retry, an Event Narration, the Options dock opening) shows in view unless the player scrolled away from the end (owner, charting, 2026-12-15).

The outside check: a fresh agent runs `/chronicler-ui-investigator` on a seeded Game of at least 1,000 Messages. It scrolls from the newest Message to the opening Narration, plays turns at the end, and finds none of the story log findings of the [UI review of 2026-12-14](../../_closed/ui-review-fixes/assets/review-2026-12-14/report.md) again.

## Notes

- **Origin (owner, 2026-12-15).** In the grilling of [Decide when the story log, the Options dock and the Rewrite panel follow new content](../../_closed/ui-review-fixes/issues/01-grilling-when-the-screen-follows-new-content.md), the owner asked to rethink the story log as a whole. Today it shows only the newest 50 Messages (`STORY_WINDOW_SIZE` in `src/application/games/view_query.rs`), so a player cannot scroll back. The follow findings and the 50-Message limit are one topic: what the log holds, and what is in view.
- **Charting decisions (owner, 2026-12-15).**
  - (a) This is its own map, so the finished UI review fixes do not wait for it.
  - (b) The destination above. The agent's premise "neither reference app has a separate history page" was wrong: Marinara Engine's Game mode shows one story segment at a time and keeps the rest in a separate Session Log. Its chat view, which scrolls like the story log, loads older messages in place ([the research](assets/reference-apps.md)). After the correction, the owner kept the destination (2026-12-15).
  - (c) The story log parts of the UI review ticket move here: the log follows new content, the Options dock covers the end of the Narration, and the focus jump after a delete. The Rewrite panel scroll stays in [Decide when the Rewrite panel shows a new Draft](../../_closed/ui-review-fixes/issues/01-grilling-when-the-screen-follows-new-content.md).
  - (d) The owner's idea to compact older Messages into the story memory on screen is a decision ticket, not a starting point. It would reverse the rule of 2026-11-03 below.
  - (e) The first ticket measures the cost, because the limit was set for a cost that has changed since.
- **Why the limit exists (known).** The owner chose "the newest 50" on 2026-10-20 in [Decide what the story log shows past 50 Messages](../../_closed/rust-rebuild-build/issues/23-story-log-past-50-messages.md). The screen then re-rendered the whole story log every 2 seconds. Today `assets/dashboard-screen.js` asks `GET /changes` every second and loads the screen parts only after a change. A change still renders all 50 entries again (inferred from the code, not measured).
- **A standing rule (owner, 2026-11-03).** What the dashboard can scroll back to is not what the prompt holds ([Idea: Scroll back through the whole story](../../issues/pending/19-story-scroll-back.md)). The glossary says the same under **Story memory**: "The story that the player reads keeps every Message". The prompt's limit is the **History space**, and this map does not change it.
- **Pending issues taken over (2026-12-15).** [Idea: Scroll back through the whole story](../../issues/pending/19-story-scroll-back.md) and [Plan: How the player reads earlier Messages of a long story](../../issues/pending/23-story-log-earlier-messages-investigation-plan.md). Issue 23 holds the candidates (show earlier, paging, a separate page, a changes-only update, a larger window) and five investigation questions. Its Q1 is ticket 01 here.
- **The reference apps.** [Find how SillyTavern and Marinara Engine show a long chat](issues/02-research-how-reference-apps-show-a-long-chat.md) holds the findings, in [the research](assets/reference-apps.md). Clones: `/tmp/research/SillyTavern/` and `/tmp/research/Marinara-Engine/`. Marinara Engine is AGPL-3.0: take ideas and behaviour, never code.
- **Specs that change.** `docs/specs/story_log.md` (scenarios 8.11 to 8.13 describe the 50-Message window) and `docs/specs/browser_story_log.md` (the scroll and focus rules, scenarios 30.20 to 30.35). A behaviour change edits its spec and its test first (`docs/AGENTS.md`, "Direction of edits").
- **Probe rules.** Start the probe's own server from a worktree, on its own port and with its own DB. Never point a probe at the live dashboard.
- **Skills.** `/grilling`, `/domain-modeling`, `/research`, `/chronicler-ui-investigator`, `/implement-batch`, `/simple-after-plan`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Find how SillyTavern and Marinara Engine show a long chat](issues/02-research-how-reference-apps-show-a-long-chat.md) resolved (2026-12-15): both load older messages with a button at the top and keep the reading position. Both follow new content only near the bottom. Both mark the prompt's history in the log (a line, a note or a badge) and keep summaries out of it. Marinara's Game mode uses a separate Session Log.

## Not yet specified

- **The build tickets.** They graduate from the grilling tickets: how the log loads older Messages, the follow rule, and the history space marker if the owner wants one.
- **The glossary.** Whether the story log's loaded range needs a term in `CONTEXT.md`. The rebuild ticket of 2026-10-20 added **Story window**, and the glossary no longer has it.
- **Autoplay in a long story.** Whether an Autoplay run with many Cycles needs its own rule for the loaded range and the follow.
- **Links to an older Message.** The [Dashboard design](../dashboard-design/map.md) ticket [Decide the link from a story entry to its LLM message](../dashboard-design/issues/11-entry-to-llm-message.md) and a future memory view may need to open an older Message in the log. Whether that needs a "load until this Message" step.

## Out of scope

- **The prompt's history.** The size of the history space and the story memory stay as the [history cut](../../_closed/long-term-memory-and-state/issues/08-history-cut.md) set them.
- **The look of the story column and the phone layout.** They belong to [Dashboard design](../dashboard-design/map.md).
- **The Rewrite panel scroll.** It stays in the UI review fixes map: [Decide when the Rewrite panel shows a new Draft](../../_closed/ui-review-fixes/issues/01-grilling-when-the-screen-follows-new-content.md).
