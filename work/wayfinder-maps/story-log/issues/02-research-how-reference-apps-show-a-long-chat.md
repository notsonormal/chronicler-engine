# Find how SillyTavern and Marinara Engine show a long chat

Type: research
Status: resolved
Blocked by: —

## Question

How do SillyTavern and Marinara Engine load older messages, keep the reading position when they add them, decide when to follow new content, and show where the prompt's history stops?

## Context

- The map's Notes hold a first look (2026-12-15): SillyTavern's "Show more messages" and its `chat_truncation` setting, and Marinara Engine's paged load with a `before` cursor and its "older messages not sent" note. Clones: `/tmp/research/SillyTavern/` and `/tmp/research/Marinara-Engine/`.
- Questions to answer for each app, with file and function names:
  - How many messages show at first, and whether the player can change it.
  - What loads older messages (a control, a scroll to the top, or both), and how the scroll position stays.
  - Whether loaded older messages stay when new ones arrive or the chat refreshes.
  - The auto-scroll rule: when the chat follows new content, when it stops, and what a longer message (a swipe, a streamed reply) does.
  - Whether a player can edit or swipe an older message.
  - How the chat marks the messages that the prompt no longer holds, if it does.

Done when `assets/reference-apps.md` in this map answers each question for both apps, with the source path of each fact. Use `/research`.

## Answer

Resolved 2026-12-15 by another session's research: [the research](../assets/reference-apps.md) (SillyTavern `release` at `82b64a4`, Marinara Engine `main` at `743be3a`). This session checked two of its facts against the clones: Marinara's `DEFAULT_LOG_PAGE_SIZE = 20` Session Log and SillyTavern's `.lastInContext` line. The gist, all **known** from the source:

- **First load and older messages.** SillyTavern shows the newest 100 (a setting, 0 means all) and a "Show more messages" button. Marinara shows the newest 20 (a setting) and a "Load More" button, and mounts at most 80 rows. Both keep the reading position when they add older messages. Neither loads on a scroll to the top in its chat. Marinara's Session Log does.
- **Actions on older messages.** SillyTavern allows edit, delete, branch and hide on any message, but swipe and regenerate only on the last. Marinara allows all of them on any message, swipes included.
- **Following new content.** SillyTavern follows within 5 px of the bottom, but a new message always pulls the reader down. Marinara follows within 150 px, and a wheel or touch during streaming stops the follow until the reader returns. A change in a panel's size does not scroll in either app.
- **Prompt and view.** SillyTavern draws a dotted line on the first message still in the prompt. Marinara writes "N older messages not sent" under the newest reply, and draws a "New Start" line. Both keep summaries in a side panel, never in the log.
- **A separate view.** Marinara's Game mode shows one story segment and a separate Session Log. Its chat view does not.

The research ends with ten patterns for a server-rendered log. They feed [Decide what the player can do on an older entry](03-grilling-what-the-player-can-do-on-an-older-entry.md), [Decide how the story log loads older Messages and stays up to date](04-grilling-how-older-messages-load.md), [Decide when the story log follows new content, and when it keeps the reading position](05-grilling-when-the-story-log-follows-new-content.md) and [Decide whether the story log marks where the prompt's history starts](06-grilling-mark-where-the-prompts-history-starts.md).
