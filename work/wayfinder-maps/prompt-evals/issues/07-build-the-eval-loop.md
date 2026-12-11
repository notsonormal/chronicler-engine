# Build the eval loop

Type: task (AFK)
Status: open
Blocked by: 03

## Question

Build what [Decide what the eval loop must do](03-eval-loop-design.md) decides, test first.

## Context

- The answer of ticket 03 is the spec.
- **Outside check.** The issue 73 Quantifier cases, sent as stored with the base prompt, give results inside the spread of the issue 73 base run ([quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md): movement right on clear cases 78.0 to 82.9 %). If the loop renders prompts with today's engine, the rendered text can differ from the stored one; then compare the two texts first, and explain any gap in the scores by that difference.

## Done when

The loop is built with its tests, the outside check holds, and the change merges with the owner's approval.
