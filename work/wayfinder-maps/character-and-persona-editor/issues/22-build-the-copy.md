# Build the copy of a Character and a Persona

Type: build (AFK)
Status: claimed
Blocked by: 16, 18, 19

## Question

Build the Copy… control of the preview pane. A Character copies to another World. A Persona copies from a World to free, from free to a World, or to another World.

## Context

- **Decided** ([what a copy carries](14-grilling-what-a-copy-carries.md)):
  - A copy carries the whole author's card word for word, and never the card changes of a Game.
  - It keeps relationships with Characters the target lacks, flagged. A Character copy carries no Triggers ([where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 3).
  - It is refused when the target already has a card with that name.
  - It keeps its key if the key is free in the target, else it takes the first free suffix (`_2`, `_3`). A Persona copy always takes a suffix, because Persona keys are unique across all Personas. A deleted Character key counts as taken ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 4).
  - It shares the image files of its source.
  - After a copy, the dashboard selects the copy and opens its editor.
  - The targets are as in the Question. A copy never goes into its own place.
  - It changes nothing for a running Game.
- **The dialog** (shared by all layouts of [the prototype](05-prototype-place-and-layout-of-the-editor.md)): it asks only for the target, and lists only the allowed ones.

## Wiring

One copy route for each kind (for example `POST /characters/copy` and `POST /personas/copy`, named with the source and the target), on the handlers and services of [18](18-build-the-character-editor.md) and [19](19-build-the-persona-editor.md). The copy reads the source card and writes it through the create of the same service, so the create's checks hold for a copy too.

## Tests (`tests/STRATEGY.md`)

- Tier 1: each allowed target, the key rule, the name clash, and a running Game unchanged.
- Tier 3: one copy that opens the copy's editor, with the convergence check.

## Failure modes

- **A source or a target that another tab deleted** answers 404 and writes nothing.
- **A target that is not allowed** (its own place, from a stale page) answers 400.
- **A name clash** answers 400 with the target's name.

## Not in scope

- A copy of a Trigger, of a World, or of the card changes of a Game.
- A move: the source always stays.

## Done when

- A copy runs the same check as a create ([what the editor refuses](16-grilling-what-the-editor-refuses.md), rule 7), so a copy refuses what a create refuses.
- A Character and a Persona copy to each allowed target, and the copy's editor opens.
- A name clash is refused with a message that names the target, and the key suffix rule holds.
- Spec scenarios in `docs/specs/characters.md` and `personas.md`, with tests.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
