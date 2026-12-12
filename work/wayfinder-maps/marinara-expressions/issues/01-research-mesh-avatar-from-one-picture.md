# Research: how a mesh avatar is built from one picture

Type: research (AFK)
Status: open

## Question

How does a `.mavatar` mesh avatar get made from one picture, and what does Chronicler need to make and show one? Cover the `.mavatar` format, the two ways to rig (Marinara's vision chat model, and Mesh Avatar Studio with a coding agent), the `mesh-avatar` browser package (size, API, how a page sets an Expression, what Marinara's patch changes), and the input rules for the picture.

## Context

- [The survey](../assets/marinara-survey/findings.md), section "Mesh avatar", lists the Marinara files and the package.
- Sources: `https://github.com/shinshin86/mesh-avatar-studio`, the `mesh-avatar` package on npm, the Marinara clone (map Notes).
- Say for each step whether it needs a GPU, a vision model or a paid service. The sandbox has no Nvidia GPU (known, sibling map).
- Say whether the painted headshots in `data/images/` fit the input rules (tilted close crops, hair over the face), or whether a bust crop must be made from the profile picture.
- Write the findings to `assets/mesh-avatar/findings.md` with known, inferred and guessed labels.
