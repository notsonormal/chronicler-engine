# Research: how to make a model keep a prose style

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

What makes a cheap model keep a chosen prose style and a chosen turn structure over a long Game, and how do other apps let a player pick or write a style?

## Context

- **Origin (owner, 2026-12-24).** The writing of The PK Girl drags. The Games use `deepseek-v4.1-flash`, and GLM 5.3 Flash may be a little better. The owner does not want to wait for a smarter model: the base is one of these two. He thinks of writing rules, a structure for the paragraphs, more of the source game's own style, or special styles that a player can pick and create, as with a prompt preset or a perspective.
- **What we already tried (known).** Read these first, so that you do not propose them again as new:
  - [Trial results](../../../_closed/prompt-evals/assets/trial-results.md): two rewordings of the style rules did not lower the score for typical AI prose, and a long list of banned phrases did not either. A plain word range for the length works. Longer answers read more like AI prose.
  - [The preset rewrite](../../../_closed/prompt-evals/assets/preset-rewrite.md): what each sentence of the narrator preset is for, and what was removed.
  - [The failure modes](../../../_closed/prompt-evals/assets/failure-modes.md): the prose habits that were counted.
- **What was not tried in those trials (inferred from their list of versions):** a fixed paragraph structure, a sample passage in the wanted style, an author's name, a rule that changes from turn to turn, and a second pass that rewrites the text.
- **Where the text goes today (known, `main` at `eb2267a7`).** `data/prompt_presets/system/if_default.json` holds the rules. A World's `writing_style` goes into the Writing Style section after the history. The PK Girl's is: "Light and quick. The humor comes from the Characters' banter, not from the narrator's asides. Action scenes are short and physical." The opening text of a Scenario stays in the prompt for the whole Game. Each Character card has example dialogue.
- **The family.** Chronicler is of the same family as SillyTavern and Marinara Engine (`VISION.md`), and players should find the same words here.

## What to find

1. **Styles in the family.** How Marinara Engine, SillyTavern presets, NovelAI, AI Dungeon and similar apps let a player pick or write a style: the name of the setting, the exact text of the choices, whether it belongs to the card or to the chat, and what wins when both say something. Read the source or the shipped preset file where it is public.
2. **Methods that work on a model.** Compare: rules, a named author or genre, a sample passage, an opening text in the style, a fixed structure, a hidden plan before the text, a rule that varies from turn to turn, a second pass, and sampler settings. For each: what evidence there is, on which kind of model, what it costs per turn, and how it fails. A paper or a measured test counts more than advice from a guide.
3. **Drift.** Why a model falls back to one shape and copies its own earlier turns in a long story, and what stops it.
4. **The two models.** What is known about the prose of DeepSeek V4.1 Flash and GLM 5.3 Flash, and which settings their makers advise for fiction.
5. **Measures.** Which measures of style or of repeated structure a script can take, and which need a judge. Name how each was checked against human readers.

## Rules

- Use first-hand sources, with the URL and the date that you read it. Mark each claim known, inferred or guessed. Say plainly when a claim is only a habit of the community.
- Clone a repo only into `/tmp/research/<name>/`.
- Which styles and structures exist is [ticket 65](65-research-prose-styles-and-turn-structures.md).
- No change to code or data, and no paid model calls.

## Output

`assets/research-how-to-make-a-model-keep-a-prose-style.md`: a summary of at most 15 lines in plain words, a table of the family's style settings, a table of the methods with evidence, cost and failure, a short list of the methods worth a trial with the reason, and the open questions. Then the detail with its sources.

## Answer
