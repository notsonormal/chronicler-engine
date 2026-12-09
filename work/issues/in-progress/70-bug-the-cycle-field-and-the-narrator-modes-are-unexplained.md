# The cycle field of Autoplay and the two Narrator Modes are not explained

Type: bug
Source: the final `/impeccable critique` of the Game management map, 2026-12-08 (branch `game-management` at `70806e6c`; snapshot `.impeccable/critique/2026-12-08T21-11-39Z__assets-index-html.md` on that branch).

## What the player sees

- **The "10" next to Autoplay.** The Game tab shows a number field with the value 10 beside the Autoplay control. Its label "Autoplay cycles" is visually hidden (`assets/index.html`, `#autoplay-cycles`), so a sighted player sees a bare number and must guess that it is the number of Cycles of the run.
- **Novel and Interactive Fiction.** The New Game dialog and the Game settings dialog offer the Narrator Mode as "Novel" or "Interactive Fiction", with nothing that says how the two differ. `CONTEXT.md` says only that the Narrator Mode is "which of two stances the narrator takes".

## Why it matters

PRODUCT.md principle 3, "Ready for a stranger": a new player must understand each screen without the author present. The critique scored heuristic 6 (recognition rather than recall) and heuristic 10 (help) partly on these two points, and its first-time player red flags name both.

## Questions for triage

- The cycle field: a visible label ("Cycles"), a unit after the number ("10 Cycles"), or a hint on focus? It sits in the action area, where width is tight (`--autoplay-button-width`).
- The Narrator Mode: one sentence per Mode under the select (as the World and Persona descriptions do), or a description in the option text? The words should come from the prompt presets of each Mode, so they say what the narrator does differently, not a guess.
- Does the explanation of the Modes belong in `CONTEXT.md` too, so the glossary and the dialog say the same thing?

## Done when

- A sighted player can tell what the number next to Autoplay counts without opening the source.
- The settings dialog says in one line what each Narrator Mode does.
- Each has a browser scenario.

## Plan (coordinator, owner asked for the work on 2026-12-09)

- **The cycle field.** Its label "Cycles" becomes visible, as short muted text before the field, in place of the visually hidden "Autoplay cycles". It must fit the action area at 1280 px without pushing Send or Autoplay.
- **The Narrator Mode.** One sentence per Mode under the select, in the way the World and Persona descriptions show, and it follows the select on a change. The words come from the system presets of each Mode (`data/prompt_presets/system/default.json` and `if_default.json`):
  - Novel: "You write what your Persona does and says. The narrator plays the World and every Character."
  - Interactive Fiction: "You type short Actions. The narrator turns them into what your Persona does and says."
  - Changed in the document review: a Persona is never a Character, and "command" is an avoided word for Action (`CONTEXT.md`).
- The sentences live next to `NarratorMode::display_label` in `src/domain/model/settings.rs`, and `CONTEXT.md`'s Narrator Mode entry gives the meaning of each Mode. The glossary defines the term, and the dialog speaks to the player, so their words differ but their meanings agree.
