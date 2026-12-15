# Find how SillyTavern and Marinara Engine show a long chat

Type: research
Status: open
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
