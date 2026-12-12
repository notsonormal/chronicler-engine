# Research: what Marinara's image and video pipelines need

Type: research (AFK)
Status: open

## Question

For each way that needs an image or video model ("Generate Sprite", animated expressions, PNGTuber blink and talk variants, the vision check of a face), what does Marinara send, to which kinds of provider, and at what cost and wait for one Character with five Expressions? Which parts would Chronicler need to build to do the same?

## Context

- [The survey](../assets/marinara-survey/findings.md) lists the ways and the docs: `docs/characters/sprites.md`, `docs/media/animated-expressions.md`, `docs/media/image-providers.md`, `docs/media/scene-video.md`, `docs/agents/avatars.md`. Code: `packages/server/src/services/avatars/generation/pngtuber-variants.ts` and the generation routes.
- Focus on what keeps a Character's face the same across pictures (reference images, the "resting face" sprite) and on background removal.
- Say which steps can run once when the World is written, and which must run during play. The sibling map rules art made during play out of scope.
- Write the findings to `assets/image-and-video-pipelines/findings.md` with known, inferred and guessed labels.
