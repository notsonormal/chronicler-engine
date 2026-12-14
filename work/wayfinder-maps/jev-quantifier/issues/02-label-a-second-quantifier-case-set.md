# Label a second set of Quantifier cases

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Build and label a second Quantifier case set, so the Jev designs are not judged only on the 80 cases their threshold and off-map option were fitted on.

## Context

- **Source (known).** Each ticket 11 Autoplay pack under `~/.local/share/chronicler-evidence/prompt-evals/ticket-11/` holds about 200 real Quantifier calls in `calls.jsonl` (agent name `quantifier`), in Novel third person, Novel second person and Interactive Fiction.
- **The first set.** `scripts/eval/cases/quantifier-issue73` (80 cases, labels in `labels.jsonl`), scored by `scripts/eval/loop.py`.
- **What to cover.** About 80 cases: stays, moves to a map Room, moves off the map, returns to an added Room, and Characters entering and leaving. Whole-Game packs rarely leave the map, so off-map cases may need a pack played with an Author's Note that sends the story off the estate.

## Done when

A frozen case set with labels sits in `scripts/eval/cases/`, and `../assets/` records how each label was decided and how many cases of each kind it holds.
