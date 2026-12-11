# What each prompt should say for each voice and call

Type: question
Source: the owner, 2026-12-08 (chat), after the perspective trials on the World `death_flag`.

## The problem

The engine has four kinds of prompt that write story text or suggest it: the narrator in each Narrator Mode (`data/prompt_presets/system/default.json` for novel, `system/if_default.json` for interactive fiction), Impersonate (`impersonate/default.json`) and Options (`options/default.json`, `options/roadway_domains.json`). A Game also picks a perspective (second or third person) and a tense. Nobody has written down what each prompt should produce in each combination, so a fault is found only when someone plays that combination and notices it.

The owner's words: he does not have a sure idea of what the different combinations of prompts should be.

## Known faults

- **Impersonate writes other Characters' lines.** In the trials of 2026-12-07 on `death_flag`, GLM 5.3 Flash wrote Alec's words in 8 of 10 Impersonate Inputs (`"Lenore," he said hoarsely. "Why?"`), although the preset says "do not script their responses". DeepSeek V4.1 Flash was not counted. The owner expects it to do the same, and the Redmist Estate audit found other faults of the same kind in Impersonate Inputs ([content as writing](../../wayfinder-maps/fable-audit/assets/leads/c5-content-as-writing.md)). When Autoplay writes the Persona's turn, the Impersonate Input then decides what the other Characters say, which is the narrator's job.
- **Options read oddly in a third-person Game** (the owner, by play; not measured). Neither Options preset names the perspective: `options/default.json` asks for suggestions "on {{user}} perspective", and `roadway_domains.json` asks for actions that {{user}} could take.
- **The narrator presets push against an Author's Note that changes the World** (inferred from the text; not measured). Both system presets say "People can lie, even by omission, and deceive if they're inclined to do so", "Accuracy over creativity" and "Never contradict established state". A note such as "nobody in this world can lie" contradicts the first rule, and the other two pull the model back to the original World. The trial of the Author's Note (issue 59, 2026-12-09) used the owner's copy of a preset, so it did not test these lines. One possible fix is a preset line that puts the player's note above these rules.

## Fixed so far

- Impersonate drifted out of the Game's perspective. GLM 5.3 Flash wrote the Persona in first person in 10 of 10 samples while the person and tense were a rule in the middle of the prompt, and held second person in 10 of 10 once the closing `output_format` line named them (commit `0e484b5f`). Inferred: a model follows the closing line of the prompt more than a rule in the middle.
- The narrator held second person in 18 of 20 replies over both Narrator Modes and both models. The two system presets render the same perspective lines, so the two misses (DeepSeek, novel) are inferred to be chance.

## Questions

1. For each call (Narration, Impersonate, Options) and each combination of Narrator Mode, perspective and tense: what should the output look like? One short example of good output per cell would be enough to judge against.
2. Which faults above does a prompt change fix, and which are model faults that no wording fixes?
3. Should the check be repeatable: a small script that sends one fixed scene through each cell, so a preset change can be judged by many samples instead of one play?

## Notes

- One Autoplay run is one draw, and a bad first turn steers the whole run. A preset change needs about 10 samples per version, with the scoring fixed before reading the outputs.
- The raw outputs of the 2026-12-07 trials are lost: they were in a scratch folder of a worktree that was removed. The counts above come from the chat.

## Comments

- 2026-12-10, closed: moved to the map [Prompt evals](../../wayfinder-maps/prompt-evals/map.md). Questions 1 and 2 are [Find the failure modes of the story text](../../wayfinder-maps/prompt-evals/issues/01-find-the-failure-modes.md) and [Agree the criteria for good story text](../../wayfinder-maps/prompt-evals/issues/06-agree-the-criteria.md); question 3 is [Decide what the eval loop must do](../../wayfinder-maps/prompt-evals/issues/03-eval-loop-design.md). This file keeps the evidence of the known faults.
