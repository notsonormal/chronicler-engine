# PROTOTYPE: a World editor

Throwaway. The question: how does a person who never sees JSON set up a whole World, from its first
Room to its last Objective, and see how the parts connect?

Two variants on the Worlds tab, switched with `?variant=`. Without that parameter the dashboard is unchanged.

- `D` Story and map: the whole story in reading order, beside the map and a panel for the chosen part.
- `C` Walkthrough: the person writes a way through, turn by turn, and sees what the World does on each turn. It may
  become a way to test a story.

A story board (`A`) and a map with a strip of Objectives (`B`) came first. `A` did not earn its place, and `B` became
the map of `D`. `C` did not show the whole story and did not suit a World without one.

The bar at the bottom also switches the World: The PK Girl (a story), Redmist Estate (no Objectives) or an empty one.

Run `prototypes/world-editor/serve.sh start`, then open `http://localhost:19440/?variant=D`.
Edits stay in the memory of the page. Nothing is saved.

`make.py` writes `assets/prototype-world-data.js` from the files of the two Worlds, `pos.json` (the Room
map's own layout) and `ways.json` (the ways through, written by hand).
The run in `PW.run` copies the order of `internal/domain/rules`. The person ticks what the AI would judge.

## The blind test

`blind/` lets a tester use the screen only through pictures, clicks and keys, so that he cannot read the code.
`server.mjs` holds one page per tester, `ui` is the tester's command, and `brief.md` with one of the task files is all
that he gets. Give each task file to a fresh sub-agent, then compare what it says with the World that it made
(`{"session": "x", "do": "state"}`).

    PW_FROM=<checkout>/tests/browser/package.json OUT=/tmp/uitest/shots node prototypes/world-editor/blind/server.mjs

What the first round (6 testers, 27 tasks) and a design review changed: the chosen part alone decides what the map
shows; every change can be undone; Rooms can be added up and down; the check names what is unfinished; a new
Event belongs to the list that its button stands in.

The second round (3 testers, 15 tasks, all done) changed small things: a new Nudge waits 3 turns and repeats, a new
Character is not known "all the time", and a way that goes only one direction has an arrow. What both rounds still
missed: a button that plays the World from here, and a sign that the work is saved. Both need the real screen.
