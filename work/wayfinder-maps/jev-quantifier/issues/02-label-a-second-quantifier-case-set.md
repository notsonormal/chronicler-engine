# Label a second set of Quantifier cases

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Build and label a second Quantifier case set, so the Jev designs are not judged only on the 80 cases their threshold and off-map option were fitted on.

## Context

- **Source (known).** Each ticket 11 Autoplay pack under `~/.local/share/chronicler-evidence/prompt-evals/ticket-11/` holds about 200 real Quantifier calls in `calls.jsonl` (agent name `quantifier`), in Novel third person, Novel second person and Interactive Fiction.
- **The first set.** `scripts/eval/cases/quantifier-issue73` (80 cases, labels in `labels.jsonl`), scored by `scripts/eval/loop.py`.
- **What to cover.** About 80 cases: stays, moves to a map Room, moves off the map, returns to an added Room, and Characters entering and leaving. Whole-Game packs rarely leave the map, so off-map cases may need a pack played with an Author's Note that sends the story off the estate.

## Done when

A frozen case set with labels sits in `scripts/eval/cases/`, and `../assets/` records how each label was decided and how many cases of each kind it holds.

## Answer

Resolved 2026-12-14. The set is `scripts/eval/cases/quantifier-jev-second`: 84 cases (55 clear, 29 ambiguous), 33 stays, 19 moves to a map Room, 32 moves off the map, 28 Novel third / 27 Novel second / 29 Interactive Fiction, from the ticket 11 packs and three new Author's Note packs that leave the estate. How each label was decided, the counts, the blind second reading (movement 20 of 20, Characters 17 of 20, the three differences made ambiguous) and the engine's own score on it are in [second-quantifier-case-set.md](../assets/second-quantifier-case-set.md). Only 3 cases return to a place seen earlier off the map; returns to an added Room belong to prompt-evals ticket 15. Spend: $0.1138 at list price for the three new Author's Note packs (OpenCode Go); the blind reader's cost is unknown.
