# Write what good output looks like for each call and voice

Type: grilling (HITL)
Status: open
Blocked by: 01, 02

## Question

For each call that writes or suggests story text (Narration, Impersonate, Options) and each combination of Narrator Mode, perspective and tense: what should the output look like? Which known faults can a prompt change fix, and which are model faults that no wording fixes?

## Context

- **Moved here (2026-12-10)** from [issue 65](../../../issues/closed/65-question-what-each-prompt-should-say-for-each-voice.md), which holds the known faults and their evidence: Impersonate writes other Characters' lines (8 of 10 Inputs, GLM 5.3 Flash, `death_flag`); Options read oddly in a third-person Game; the narrator presets push against an Author's Note that changes the World (inferred). Its third question, a repeatable check, is [Decide what the eval loop must do](03-eval-loop-design.md).
- The owner's failure names from [Choose the Narrator style block and reasoning](01-style-block-and-reasoning.md) and the rule of [Decide when the narrator may write the Persona](02-when-the-narrator-writes-the-persona.md) are inputs.
- One short example of good output per cell is enough to judge against (issue 65). Mark which criteria a script can check (person, tense, length, label lines, who speaks) and which need a judge or the owner.

## Done when

The criteria and examples are an asset of this map, and each fault of issue 65 is marked "prompt" or "model", with its reason.
