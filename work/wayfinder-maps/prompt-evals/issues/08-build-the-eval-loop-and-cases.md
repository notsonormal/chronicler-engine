# Build the eval loop and the test cases

Type: task (AFK)
Status: open
Blocked by: 03, 06

## Question

Build what [Decide what the eval loop must do](03-eval-loop-design.md) decides, test first, with the case sets that the trials need.

## Context

- **Case sets.** Carry over the 80 labelled Quantifier cases and the 20 Narration fixed points of issue 73 (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/`, `~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/`); they come from older trial packs, so today's code may send different text (survey). Add the kinds that [Agree the criteria for good story text](06-agree-the-criteria.md) and [Run the prompt trials](09-run-the-prompt-trials.md) need: Impersonate points, second-person and interactive-fiction points, points labelled by scene kind (conversation, action, transition), and more off-map cases if [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) changes the Quantifier. Freeze labels with a hash before the first variant call. Check labels the way ticket 03 decides.
- **Outside check.** The issue 73 Quantifier cases, sent as stored with the base prompt, give results inside the spread of the issue 73 base run ([quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md): movement right on clear cases 78.0 to 82.9 %). If the loop renders prompts with today's engine, compare the two prompt texts first and explain any score gap by their difference.
- The failure modes of a replay are in the map Notes. Each one needs a test.

- **Design (2026-12-11).** The Answer of [Decide what the eval loop must do](03-eval-loop-design.md) lists what to build: a Python replay script straight to OpenCode Go, text-edit versions, 3 repeats, a $2 stop, cases in the repo, and three fresh 100-Cycle Autoplay runs at reasoning "low" (Novel third person, Novel second person, Interactive Fiction).

## Done when

The loop and the case sets are built with their tests, the outside check holds, and the change merges with the owner's approval.
