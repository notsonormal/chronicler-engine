# How Marinara Engine shows Characters and their Expressions: survey

Map: [Marinara Engine's ways to show Expressions](../../map.md).
Written 2026-12-11 from a clone of `Pasta-Devs/Marinara-Engine@743be3a` (2026-11-29, version 2.5.3), at `/tmp/research/marinara/`. The clone is partial: read files with `git show HEAD:<path>`.

Labels: **known** = read in a Marinara doc or file in this session. **inferred** = a reasoned step. **guessed** = no evidence. I read the docs and a few file lists, not the code, unless a line says so.

## Short answer

Marinara never draws a Character in code. Every sprite is an image file. The user uploads it, or an image or video model makes it (known). Its "Expression Engine" draws nothing: it is an LLM agent that picks which existing sprite file to show (known). One feature moves a single existing picture with data and needs no image model at run time: the **mesh avatar** (known). It is the closest match to Chronicler's painted pictures (inferred).

## The ways, one by one

| Way | Where the pixels come from | Needs an image, video or voice model? | Practical for Chronicler without one (2026-12-11) |
|---|---|---|---|
| Choosing an Expression (Expression Engine, Game Master tags, word list) | No pixels: it picks a sprite by name | No | The choice is cheap, but each Character has only one headshot and one profile picture, so there is nothing to choose between (inferred) |
| Uploaded sprites, one file for each mood | An artist or any outside tool | No, at run time | Practical only if someone makes the pictures |
| "Generate Sprite" | Image model, with an existing sprite as a reference image | Yes | Later, after an image model is integrated |
| Animated expressions | Video model clip (1–8 s, 9:16), turned into a 512 px looping GIF by ffmpeg | Yes, video | Later |
| PNGTuber sprites (blink and talk swap) | Variant pictures `happy_blink`, `happy_talk`. Marinara's demo made them with an image model and pasted only the face area onto one base | Only to make the variants | Show is easy (a CSS frame swap, inferred). The variants need an image model or hand edits |
| Mesh avatar (`.mavatar`) | One existing picture, rigged | No image model. Rigging needs a vision chat model in Marinara, or a coding agent in Mesh Avatar Studio | **The best fit** (inferred). See below |
| VRM 3D avatar | A 3D model made by hand, for example in VRoid Studio | No | Changes the look from painted to 3D toon. Heavy browser stack. Overlaps [Prototype a baked VRM toon model](../../../character-art-from-code/issues/14-prototype-baked-vrm.md) |

Other visual features in the README, not about Expressions:

- **Illustrator, Storyboard, scene video**: an LLM writes a prompt for an image or video model (known).
- **Weather**: the Illustrator can repaint the background in the story's weather or time of day with an image model (known). Moving weather is a canvas particle renderer (`packages/client/src/lib/weather-renderer.ts`: rain, snow, fog, embers and more), which needs no model (known from the file).
- **Visual Novel display**: a layout (inferred).
- **Text-to-speech**: needs a voice service (known).

## Sprite files and names (known, `docs/characters/sprites.md`)

- Two kinds: Facial Expressions (portraits) and Full-body (poses). A Persona has the same section.
- The file name is the label: `happy.png`, `happy_pajamas.png` (mood, then outfit), `happy_01.png` (another version). A missing `happy_pajamas_wounded` falls back to `happy_pajamas`, then to any happy sprite.
- Game Mode shows a full-body sprite for whoever speaks or fights, with no Expression Engine.
- Generation: appearance text (required), up to four reference images, a transparent background or a chroma key that Marinara removes, an optional vision check that flags a face that does not show its mood.

## Mesh avatar (known, `docs/agents/avatars.md`, unless marked)

- Made from one sprite: "The chat model finds the face, and Marinara builds the avatar from your sprite as it is." A front-facing full-body or bust sprite works best.
- It moves the head, eyes, brows and mouth, blinks, talks, and breathes and looks around when idle. Hair moves with the head. Hands, single strands and hanging accessories are not rigged.
- Six feelings are built in (Neutral, Happy, Angry, Sad, Relaxed, Surprised), plus Smile, Shy, Half-closed eyes and Wink.
- Optional drawn mouths (`mouth_a`, `mouth_i`, `mouth_o`, `mouth_a_half`) and closed eyes are used when the file has them.
- The other way to make one: [Mesh Avatar Studio](https://github.com/shinshin86/mesh-avatar-studio). It runs on Node.js, and "a coding agent such as Claude Code or Codex rigs the picture".
- Run time: WebGL2. Without it, Marinara falls back to the PNGTuber setup or the sprites.
- Browser package: `mesh-avatar@0.2.1`, "A browser WebGL runtime for 2D mesh avatars", MIT, one dependency (`fflate`) (known, `npm view`). Marinara patches it (`patches/mesh-avatar@0.2.1.patch`).
- Marinara files: `packages/client/src/features/avatars/renderers/mesh-avatar/`, `packages/server/src/services/avatars/formats/mavatar.ts`, `packages/client/src/features/avatars/generation/MeshAvatarSection.tsx`.

## Licences

- Marinara Engine: AGPL-3.0 (known). Copying its code into Chronicler would bind Chronicler to that licence (inferred). Reading it for ideas does not.
- `mesh-avatar`: MIT (known). `@pixiv/three-vrm` is in Marinara's client dependencies (known). Its licence is not checked here.
- Chronicler: I found no LICENSE file (known, 2026-12-11).

## Open questions this survey leaves

- Does a mesh avatar look good on the painted headshots in `data/images/`, which are tilted close crops with hair over the face? Not known.
- Does a blink or a brow move read at the 80 px of the portrait strip? Guessed: no. The avatar may need a bigger place.
- Is a small vendored script allowed in the dashboard? `PRODUCT.md` rules out a JavaScript framework. A library is not a framework (inferred), but the owner decides.
- Can Chronicler's LLM connections send a picture to a vision model? I don't know.
