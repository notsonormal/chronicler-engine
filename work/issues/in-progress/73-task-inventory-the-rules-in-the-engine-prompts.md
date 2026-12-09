# Inventory the rules in the engine's prompts

Source: the owner, 2026-12-10. He has had concerns that the prompts were written for older, weaker models. The Anthropic post "Unhobbling agent harnesses" (https://claude.dev/blog/unhobbling-agent-harnesses/) lists structure that newer models no longer need: boosters (IMPORTANT, CRITICAL, NEVER), fixed steps on how to solve the task, scripted reasoning, and output limits that are too small.

## Why

- No audit has read the engine's own prompts as a harness. The agent-text audit read only agent-facing text.
- The post measured Claude Opus 5.5. The engine's Connections run DeepSeek V4.1 Flash, GLM 5.3 Flash and local Gemma 4 models, so its findings may not carry over. Only a trial on those models can tell.

## Steps

1. A read-only inventory writes `../assets/73-prompt-rule-inventory/inventory.md`: each rule in each prompt, its kind, the commit that added it, and the recorded failure that explains it, or "no recorded reason".
2. The owner picks which groups of rules a trial removes. The trial runs through the [Layout trials map](../../wayfinder-maps/layout-trials/map.md), on the models in use.

## Related

- [Issue 65](../pending/65-question-what-each-prompt-should-say-for-each-voice.md): what each prompt should produce for each voice.

## Comments

- 2026-12-10: step 1 done at `a4b4dc5c`: [inventory.md](../assets/73-prompt-rule-inventory/inventory.md). 145 rules. 7 boosters, 8 fixed-process rules, 7 output limits, no reasoning scaffold and no verification ritual. 19 of the 20 tagged rows have no recorded reason. The inventory proposes eight trial groups, G1 to G8. The owner picks.
- 2026-12-10, where the Narrator style block came from (checked against `Pasta-Devs/Marinara-Engine` on GitHub). The `output_format` of `system/default.json` is the Output Format of Marinara's Universal Preset as shipped in Marinara Engine v1.5.6 / v1.5.7 (`87940edd`, 2026-04-28; `08b6a8b3`, 2026-05-03), copied in `2d4fdeab` (2026-05-04). The copy dropped "Think about it first…" and "Terry Pratchett's techniques:". The length rule was shortened in the same commit, and that changed its meaning: Marinara says one dialogue line and stop in a conversation, and up to 150 words in action when the player's agency is high; the copy says under 150 words in a conversation. Marinara changed the block in v12 (`74ff21a3`, 2026-06-22, still on `main` at `0751ef76`, 2026-10-21) and in v13 (PR #10202, merged into `staging` on 2026-12-03 as `df849ad2`). Neither later version keeps the bad-phrase list that the copy has. v13 asks for 10 to 50 words by default in a conversation.
- 2026-12-10, owner: run step 2 on the branch `prompt-trials` (worktree `/workspace/worktrees/chronicler-engine/prompt-trials`). Two parts. A measured Quantifier trial of G2 and G3 against Narrations with known right answers. A reading pack that compares whole versions of the Narrator style block: the current copy, Marinara v13 adapted, a plain rewrite that says what to do, and optionally the current copy with reasoning on. The length paragraph stays the same in every version; the owner decides it separately. G1 and G6 are not trialled one rule at a time.
