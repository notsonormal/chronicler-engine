# A stub scenario started from a state the engine cannot produce, so it did not test the bug

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A browser scenario on the stub server can show any story log, including one that the engine never renders. Should a stub scenario's Given be checked against what the engine can produce, and if so, by whom: the plan, the builder or the document review?

## Context

Source: `/retro` 2026-12-09 of the follow-ups branch, issue 69 (the story log stops short of its end while images load).

- **known** Issue 69's Done when said "a browser scenario opens a Game whose newest Message holds images that load after the swap". The coordinator's build brief repeated it.
- **known** The builder made the stub append a Message with `Maker::WorldOpening` as id 5, at the end of the log, on a later load. Only the World description block and the opening Narration show images (`docs/diataxis/reference/frontend/dashboard.md`, Images in the Story Text), and a later load never appends an opening. So scenarios 30.29 to 30.31 tested a state the engine cannot reach, not the first view of a Game that the bug is about.
- **known** The document review found it (finding 1). The fix pass rewrote the stub so the slow picture is in the opening on the first load, and reworded the three scenarios like 30.23.
- **inferred** The wrong state came from the ticket's words, not from the builder. "Newest Message" fit the stub's mechanics, while "the first view of a new Game" was the bug.

## Options to decide

- **A.** `tests/STRATEGY.md` gains a rule: a stub scenario's Given is a state the engine can produce, and its stub setup names the engine path that produces it.
- **B.** The plan or Done when of a bug states the reproduction in the player's words ("open a new Game whose opening holds pictures"), and the brief quotes it, not a mechanism.
- **C.** No change: the document review found it.
