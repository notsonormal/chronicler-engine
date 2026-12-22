# First working version with an AI chat sidebar

Type: prototype
Status: claimed
Blocked by: 01

## Question

How does the two-section layout look and feel when it works: the visualization, and an AI chat sidebar like the one in Visual Studio Code?

## Context

- Read the map's [Notes](../map.md#notes) first.
- This is the version the owner described, so build it first and make it usable. The visualization is the request tree in its simplest form: pick a route, open its calls one level at a time, see the source of the selected function.
- The sidebar runs its own Pi session with `pi --mode rpc` (Pi's `docs/rpc.md` and `docs/rpc-commands.md`). It has a model picker with the three Anthropic models, an effort picker, streamed answers, a stop button and a new-session button.
- Clicking an element and choosing "Ask about this" puts its identity, file and lines into the message.
- The agent controls the page through commands: focus an element, highlight elements, show a path between two elements, attach a note, clear. A terminal session can call the same commands. A command that names an unknown element fails with a message that the agent can read.
- The page listens on `0.0.0.0`, so the chat session gets read-only tools and these commands only: no shell, no edit and no write.
- The person can always see what the agent highlighted or noted, and clear it.
- The commands and the chat are a small library that a later prototype may use or ignore.

## Done when

A browser run opens a route down to a SQLite function, asks about it in the sidebar, and shows the highlight and the note that the agent made. The Answer holds the start command, the URL and the screenshots.
