# Task: which parts of the System preset do anything

Type: task
Status: resolved
Blocked by: —

## Question

Which rules of the Interactive Fiction System preset change what the narrator writes, and which can go?

## Context

- **The owner (2026-12-24).** The style presets of [ticket 74](74-task-control-the-style-and-structure-from-a-clean-page.md) dropped many rules that have nothing to do with style, and nobody knows the effect. It is also not sure that today's preset does anything at all. DeepSeek V4.1 Flash is the weakest model that people might use, so the test uses only that model.
- **Most rules were never tested (known).** The [rewrite of the presets](../../../_closed/prompt-evals/assets/preset-rewrite.md) kept the rules for input, state, world, dialogue and "General" word for word, because no trial had touched them.
- **The bitter lesson.** A rule that teaches the model how to think or write is a bet against the model, and the bet gets worse with each better model. A rule that tells it something it cannot know, such as what a command means in this game, is not. So a rule stays only when it shows an effect.
- Nothing merges before there is a final result (the owner, 2026-12-24).

## Plan

1. Write about 30 short scenes in invented Worlds. Each scene tempts the narrator to break one rule, and has one concrete yes or no question about the result.
2. Ask with four prompts: one plain sentence, the short rules of ticket 74, today's rules, and today's whole preset. Eight answers each.
3. Where today's rules do better than the plain sentence, take the block of rules apart. Where they do not, no rule in the block has shown an effect.
4. Check the surprising results in real calls of The PK Girl, which are longer.
5. Read answers by hand to check the judge.

The cap is $1.50.

## Done when

A table says for each block of the preset: it works, it does nothing that we can see, or it harms.

## Answer

Resolved 2026-12-25. "Input validation rules" works strongly in real, long calls: 39 of 40 with it alone, and 18 of 40 with all the other rules and without it. The line "Resist steering toward comfort" works in a story about a betrayal. No other block showed an effect. The report is [preset-parts-trial.md](../assets/preset-parts-trial.md), and the preset that follows from it is [by-scene-few-rules.json](../assets/prose-style-presets/by-scene-few-rules.json).
