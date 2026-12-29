# PROTOTYPE: a World editor

Throwaway. The question: how does a person who never sees JSON set up a whole World, from its first
Room to its last Objective, and see how the parts connect?

Four variants on the Worlds tab, switched with `?variant=`. Without that parameter the dashboard is unchanged.

- `A` Story board: a column per Objective, a row per kind of thing. A click draws the connections.
- `B` Map: every Region on one page. A strip of Objectives turns the map to one moment of the story.
- `C` Walkthrough: the person writes a way through, turn by turn, and sees what the World does on each turn.
- `D` Story and map: the whole story in reading order beside the map. Made after the owner's first look: A did not
  earn its place, C did not show the whole story and did not suit a World without one, and the map should stay.

The bar at the bottom also switches the World: The PK Girl (a story), Redmist Estate (no Objectives) or an empty one.

Run `prototypes/world-editor/serve.sh start`, then open `http://localhost:19440/?variant=D`.
Edits stay in the memory of the page. Nothing is saved.

`make.py` writes `assets/prototype-world-data.js` from the files of the two Worlds, `pos.json` (the Room
map's own layout) and `ways.json` (the ways through, written by hand).
The run in `PW.run` copies the order of `internal/domain/rules`. The person ticks what the AI would judge.
