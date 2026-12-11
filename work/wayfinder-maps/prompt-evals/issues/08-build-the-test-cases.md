# Build the fixed test cases

Type: task (AFK)
Status: open
Blocked by: 03

## Question

Build the case sets that the trial tickets of this map need, in the form that [Decide what the eval loop must do](03-eval-loop-design.md) decides.

## Context

- **Starting material (known).** The 80 labelled Quantifier cases and the 20 Narration fixed points of issue 73 (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/`, `~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/`). The Quantifier cases come from 15 packs of older trials (`lt01` to `ltm21`). Today's code may send different text for them (survey). The issue 73 trial agent wrote the labels, and they were frozen before the first variant call.
- **Needed besides (inferred from the tickets).** Impersonate points; second-person points ([Try a description of user turns and assistant turns](10-turn-description.md)); points labelled by scene kind (conversation, action, transition) for [Decide the length rule and check that the model follows it](14-length-rule.md); more off-map cases if [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) changes the Quantifier.
- **Outside check.** The owner checks a sample of the labels before any trial uses them.

## Done when

The case sets exist where ticket 03 says, each pinned to the code and data version that made it, and the owner has checked the label sample.
