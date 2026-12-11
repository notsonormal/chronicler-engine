# Narrator style block: key

Read this after the reading pack.

| Pack label | Version | Style text | Narrator Connection |
|---|---|---|---|
| 1 | Version 4 of the brief: the current text, with reasoning | `narrator-style-current.txt` | `reasoning_effort: medium` |
| 2 | Version 3 of the brief: a plain rewrite of the current block's goals | `narrator-style-plain.txt` | `reasoning_effort: none` |
| 3 | Version 1 of the brief: the current text | `narrator-style-current.txt` | `reasoning_effort: none` |
| 4 | Version 2 of the brief: Marinara's Universal Preset v13 "Output Format", adapted | `narrator-style-marinara.txt` | `reasoning_effort: none` |

The labels are a random order in which no version keeps its own number (seed 20261105, `label-map.json` in the evidence folder).

## What changes between versions

Only the style part of `output_format` in the system preset changes: the three paragraphs that start "No GPTisms", "Describe what DOES happen" and "CRITICAL! DO NOT repeat" (inventory rows N48 to N53). The two paragraphs before them ("The player's next action …", "Do not re-narrate …") and the "Response Length:" paragraph are word for word the same in every version. `role`, `instructions` and `writing_style` do not change. Impersonate and the Quantifier use the same Connection (`reasoning_effort: none`) in every version.

## Adaptations of the Marinara text (version 2 of the brief)

Source: Marinara Engine `packages/server/src/db/default-preset.json` at `df849ad2`, section "Output Format" (copy in `~/.local/share/chronicler-evidence/prompt-evals/issue-73/source/marinara-default-preset-df849ad2.json`).

1. Deleted "Reason first. Then, respond in the following output format:". The Narrator Connection runs with no reasoning, so the model would write its reasoning into the Narration.
2. Deleted "Write in {{language}}, {{tense}} tense, {{narration}} {{pov}}." from the first bullet. The engine already renders perspective and tense in `writing_style`, and it has no language setting.
3. Deleted the bullet "Remember the meta-boundary of what NPCs know versus the narrator's knowledge …". The engine's `instructions` already hold the same rule at more length ("State tracking rules": earned knowledge, latecomers, private conversations).
4. Deleted the bullet "Mature content is allowed. No plot armor. Abandon moral biases." It is a content rule, not a style rule, and `role` already says "No plot armor. Abandon positive bias."
5. In the last bullet, deleted "Keep your response length {{length}}." The engine's own "Response Length:" paragraph stays as it is. The rest of that bullet stays: "Never end on handover cues; finish naturally when it's {{user}}'s turn to speak or act." `{{user}}` is an engine macro and renders as "Julian".
6. "user's input" became "player's input" twice (the engine's word).
7. Everything else is word for word, including the curly quotes, CRITICAL, ANY and NO SLOP WRITING.

## Version 3 of the brief: what the plain rewrite keeps

It keeps the four goals of the current block: no clichés, no generic sentence shapes, say what happens, and do not echo the player's Input. It keeps "specific and understated" and "dry humor". It has no booster words (CRITICAL, NEVER, BAN, capitals) and no phrase list, and it drops the worked "gooner" example.
