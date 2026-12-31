# PROTOTYPE: a World editor

Throwaway. The question: how does a person who never sees JSON set up a whole World, from its first
Room to its last Objective, and see how the parts connect?

Three variants on the Worlds tab, switched with `?variant=`. Without that parameter the dashboard is unchanged.

- `E` One wide page (the default choice): a list of the World on the left and one page beside it. The page shows one
  thing at a time: Edit, Map, Story lines or Try it. It is for a person who plays the game and wants to make a World
  of his own, so a new World starts with a short form, "First steps". An Event says where it happens; a Room only shows
  what happens in it. "Try it" plays the rules of the World without the AI, and says why something has not come.
- `D` Story and map: a list of the World on the left, the map or the story lines in the middle, and a panel for the
  chosen part on the right.
- `C` Walkthrough: the person writes a way through, turn by turn, and sees what the World does on each turn. It may
  become a way to test a story.

A story board (`A`) and a map with a strip of Objectives (`B`) came first. `A` did not earn its place, and `B` became
the map of `D`. `C` did not show the whole story and did not suit a World without one.

The bar at the bottom also switches the World: the shipped ones, an empty one, and any private World in
`data/worlds/_<name>.json`. Private Worlds stay out of git.

## How the list is grouped

The World files stay flat lists. Nobody types a group: each one follows from a link that the files already have.

- Story: `needs` gives the order. Objectives that open together stand side by side, and Objectives that no `needs` ties
  to the others make a story line of their own.
- Places: the Region of an Event's Room, and the `place` of an Objective.
- Characters: who an Event brings in, and whose name stands in the text. An Objective has no field for a Character.
- Lore: what brings each entry in.

"Only what connects to" shows the neighbours of the chosen part, and "Find" looks through everything.

Run `prototypes/world-editor/serve.sh start`, then open `http://localhost:19440/?variant=E`.
`WORLDS_FROM=<checkout>` takes the World files from another checkout. `E` keeps its edits in the browser's own storage;
the other variants forget them.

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

The third round (4 testers, 20 tasks, all done) used three larger Worlds: one that branches and joins, one with two story
lines side by side, and one with no map. It changed how an Objective is added after another one (from the picture, the
panel and the list), and made the list, the panel and "Find" agree on where a Character appears.

The fourth round (4 testers, variant `E`) had three testers make a small World from nothing and try it, and one change
The PK Girl. The first tester's ending came at once, because an Event tied only to an Objective comes on its first
turn. The page now says so, an Event that is already there can be tied to an Objective, a new place condition asks for
its place, "rosa" finds "R.O.S.A.", and "Try it" says when the story is over. The next tester's story played to its end.

The owner's review of `E` changed two things. Every label now uses the word of `CONTEXT.md` or of the dashboard
("Starting scenarios", "Opening text", "Loading mode", "Perspective") and no longer a question or a paraphrase. And a
World opens on a page for reading, with "Edit World" as a button. That page hides what comes later in the story until the
person presses "Show spoilers": Keyed Characters that no early starting scenario has, starting scenarios in the middle of
the story, secrets, Objectives, Events, Rooms and Lore entries. No blind tester has seen these changes.
