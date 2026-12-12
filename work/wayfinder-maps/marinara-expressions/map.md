# Map: Marinara Engine's ways to show Expressions

Labels: wayfinder:map
Status: open

## Destination

A decision for each of Marinara Engine's ways to show a Character's Expressions: does Chronicler adopt it, and when? "When" is now, or once an image or video model is integrated. The adopted ways go as input to [Choose the Portrait approach](../character-art-from-code/issues/09-grill-choose-the-approach.md) on the map [Character art from code](../character-art-from-code/map.md).

## Notes

- **Origin (owner, 2026-12-11).** The owner read the "Visual & Immersive" part of the Marinara Engine README and asked how Marinara makes its sprites, and how practical its ways are for Chronicler. The ways that need an image or video model stay on this map: that integration is later work, not ruled out (owner, 2026-12-11).
- **Destination confirmed (owner, 2026-12-11).** The map ends with a decision, not a spec.
- **The survey.** [How Marinara Engine shows Characters and their Expressions](assets/marinara-survey/findings.md), from `Pasta-Devs/Marinara-Engine@743be3a`. Short version: Marinara draws nothing in code. Every sprite is an image file, uploaded or made by an image or video model. The mesh avatar moves one existing picture with data and is the closest fit (inferred).
- **The sibling map.** [Character art from code](../character-art-from-code/map.md) holds the goals, the target style and the shared test of the approaches. Read its Notes first. Its research on how an Expression is chosen covers Marinara's Expression Engine already: [findings](../character-art-from-code/assets/expression-selection/findings.md). Do not research that again.
- **The Marinara clone.** `/tmp/research/marinara/`, a partial clone. Read a file with `git show HEAD:<path>`. Run `git fetch` first and record the commit you read.
- **Licence (inferred).** Marinara is AGPL-3.0. Read its code for ideas, do not copy it. MIT libraries such as `mesh-avatar` can be used.
- **Probe server.** `/chronicler-ui-investigator`. A prototype session never sends an Action.
- **Plan only.** The map ends with the decision. Building is a later effort.
- **Skills.** `/research`, `/prototype`, `/grilling`, `/domain-modeling`, `/chronicler-ui-investigator`, `/codebase-design`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

## Not yet specified

- **Where the Portrait sits and how big it is.** A blink or a brow move may not read at the 80 px of the portrait strip (guessed). Match with [Decide what the visual sidebar shows](../dashboard-design/issues/08-the-visual-sidebar.md) once the mesh avatar prototype shows what size it needs.
- **The image and video model integration.** What Chronicler must add to call an image or video model (a provider, settings, storage of the files, the cost). Sharpens after [Research: what Marinara's image and video pipelines need](issues/04-research-image-and-video-pipelines.md).
- **The Persona.** Marinara gives the Persona the same sprites and avatars. Whether Chronicler shows a Persona Portrait at all is fog on the sibling map too.
- **How the outcome joins the sibling map.** The mesh avatar may replace or sit beside [Prototype a layer split and a rig](../character-art-from-code/issues/13-prototype-layer-split-and-rig.md). Decide when both have a verdict.

## Out of scope

- **Weather effects, the Visual Novel display, the Illustrator, Storyboards, scene videos and text-to-speech (owner confirmed, 2026-12-11).** They are in the same README section but do not show a Character's Expression. The survey records what they are. Each can be its own effort.
- **Copying Marinara code.** Its AGPL-3.0 licence would bind Chronicler (inferred).
- **Building the feature.** This map ends with the decision.
