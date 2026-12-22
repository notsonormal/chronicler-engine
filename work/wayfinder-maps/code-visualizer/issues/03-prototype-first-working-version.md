# First working version with an AI chat sidebar

Type: prototype
Status: resolved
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

## Answer

Resolved 2026-12-22 at `/workspace/code-map` commit `32f2406`. The two-section layout works. The coordinator looked at the screenshots, and an automated browser run with a real model passed all of its 37 checks.

```bash
cd /workspace/code-map && node prototypes/first-version/start.mjs   # http://localhost:19441/
```

Screenshots: [a question and what the agent marked](../assets/first-version/03-asked-highlight-and-note.png), [every path to SQLite](../assets/first-version/05-path-to-sqlite.png), [dark mode](../assets/first-version/06-dark.png).

**What the run did.** It opened `POST /games/{id}/switch` down to the SQLite function that stores the active Game. It clicked "Ask about this" and asked how the request gets there. The model answered in 4 to 6 seconds, highlighted the four functions of the chain and attached a note. A terminal command drew a path on the same page.

**What worked**

- The request list, the tree, the source and the chat stand side by side and stay readable.
- Marks of the agent are purple everywhere, and one bar lists them with a button that clears them.
- The model answers with element names that the person can click. An unknown name gives the model the nearest real names.
- The chat library is separate (`lib/chat/`). A later prototype uses it with about 20 lines.

**The locks were tested** [K]. The chat could not read `/etc/passwd`, an `.env` file or anything outside the indexed commit. The page cannot send a raw `bash` command of Pi's RPC protocol. A request from a foreign page is refused.

**What did not work yet**

- There is no login. Anyone who can reach the port can read the code and use the chat on the owner's Anthropic account.
- The tree uses the wide call list, so a large request shows storage functions that it never reaches. The precise graph of [ticket 02](02-task-compare-two-indexes.md) fixes this.
- The tree starts at the handler, so the checks that run before it are missing.
- Long names are cut in deep rows.
- Only Haiku answered real questions in the test. Sonnet and Opus were selected but not asked.

**Worth taking into other prototypes:** the source panel with links on each name, the marks of the agent, the address that holds the state of the view, and the legend of call kinds.
