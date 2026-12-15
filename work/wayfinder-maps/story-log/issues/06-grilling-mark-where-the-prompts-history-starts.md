# Decide whether the story log marks where the prompt's history starts

Type: grilling
Status: open
Blocked by: 02

## Question

Does the story log show the player which Messages the next call still holds in its history space, and where the story memory takes over? If yes, how: a marker line, the memory entries shown at that point, a dimmed look for the older Messages, or something else?

## Context

- **The owner's idea (2026-12-15).** Show the Messages that are in the window, and compact the older ones with the story memory.
- **A standing rule (owner, 2026-11-03).** What the dashboard can scroll back to is not what the prompt holds. The glossary entry **Story memory** says "The story that the player reads keeps every Message". So older Messages stay readable under this map's destination. This ticket decides only whether, and how, the log shows the boundary.
- **The glossary (known).** The **History space** is the tokens of story history that one call may hold. The **Story memory** is the first Message and the memory entries of the Messages that left the history space. Each **Memory entry** belongs to one Swipe.
- **Today (known, 2026-12-15).** The story log shows a `.story-memory-line` at its end only while a Job writes the story memory, and removes it at Ready (`docs/specs/browser_story_log.md` scenario 30.27). Nothing in the log marks the history space.
- **Marinara Engine** says "{{count}} older messages not sent" in the chat. [Find how SillyTavern and Marinara Engine show a long chat](02-research-how-reference-apps-show-a-long-chat.md) has the details.
- The history space depends on each call's Connection, so the boundary can differ between the Narrator and other Roles.

Done when the owner has decided. If the answer is yes, it lists the spec scenarios and the build ticket.
