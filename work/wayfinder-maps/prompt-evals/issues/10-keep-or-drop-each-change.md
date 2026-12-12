# Keep or drop each change

Type: grilling (HITL)
Status: open
Blocked by: 09, 13

## Question

From the results of [Run the prompt trials](09-run-the-prompt-trials.md), which prompt changes go into the presets?

## Context

- The owner decides from the results table. If [Agree the criteria for good story text](06-agree-the-criteria.md) sets a rule for keep or drop, the rule decides and the owner only approves the merge.
- The rule's guard, "no other criterion worsens", needs a checker that passes for each criterion. On 2026-12-12, 7 criteria had none ([judges.md](../assets/judges.md)), so this ticket waits for [Make the failing judges agree with the reference](13-make-the-failing-judges-agree.md).
- The kept changes go into `data/prompt_presets/` (system, Impersonate, Quantifier) in one change, so [Run one whole game with the kept changes](11-whole-game-check.md) tests them together.

## Done when

Each version is kept or dropped, and the kept changes are on a branch ready for the whole-game run.
