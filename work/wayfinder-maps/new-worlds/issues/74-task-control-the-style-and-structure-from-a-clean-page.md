# Task: control the style and the structure of a Narration, from a clean page

Type: task
Status: resolved
Blocked by: —

## Question

How do we make a cheap model write in the style and the structure that we choose, and which part of today's prompt breaks that control?

## Context

- **The owner (2026-12-24).** "We need to be able to control the styles and structure of what is written. Which should be possible if you did it a bit more smartly and tried doing it without the existing system prompt or the existing text to distort things." The exact words of a style matter less. The speed of the story is out of scope.
- **Why the trial of [ticket 68](68-task-try-prose-styles-on-the-pk-girl.md) could not answer this (known).** It added each style to today's full prompt and to stored Narrations in the old style. A judge named the right style in 41 % of the answers.
- **What the roleplay community says (read 2026-12-24).** The first message and the earlier replies set the vocabulary, the length of the sentences and the shape of the paragraphs. Examples show a style better than rules. The place after the chat history weighs most, and a long list of rules there makes each reply sound the same. Sources: [airoleplaydocs](https://airoleplaydocs.miraheze.org/wiki/Character_Card_Creation/Writing_First_Messages_and_Example_Dialogue), [composite.lucidity.sh](https://composite.lucidity.sh/blog/ai-roleplay-slop.html), [unsavedai.com](https://www.unsavedai.com/learn/sillytavern-prompt-manager). These are guides, not measurements.

## Plan

1. Start from a small scene that is not from The PK Girl, written as notes and not as prose. No System preset and no earlier Narrations.
2. Take five styles that differ in structure, so that code can check each one. One of them is the owner's structure: scene, talk, what follows.
3. Compare three ways to ask: a description, an example, and both.
4. With the best way, add the parts of a real Game one at a time: earlier Narrations, the facts of The PK Girl, today's System preset. Find the part that breaks the control.
5. Read the answers. A structure that passes the check and reads badly is a failure.

The cap is $1.00.

## Done when

The report says how to ask for a style, what must leave the prompt, and how often the model then keeps the structure in a real Game.

## Answer

Resolved 2026-12-24. Take today's style rules out, put one style last in the prompt, and write it as a form with named parts and numbers. Then DeepSeek V4.1 Flash holds the style through a real Game of 23 commands, events included. The report is [style-control-trial.md](../assets/style-control-trial.md), and the two played styles are in [assets/prose-style-presets](../assets/prose-style-presets/). Whether and how they ship is a question of [ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md).
