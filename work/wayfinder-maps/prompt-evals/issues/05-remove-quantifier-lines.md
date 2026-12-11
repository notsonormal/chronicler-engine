# Remove the Quantifier lines that the trial showed do nothing

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Remove trial groups G2 and G3 from the Quantifier prompt, as issue 73 defined them.

## Context

- **The change ([quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md) has the diff of one rendered prompt per variant; rows in [inventory.md](../../../issues/assets/73-prompt-rule-inventory/inventory.md)).** G2: delete Q16 ("Based on the context above, determine: …") and Q18 ("Respond ONLY with the JSON format …") in `src/application/agents/quantifier/prompt.rs`; keep Q17's rule in plain words, without IMPORTANT and ONLY. G3: delete the numbered steps (Q3) and the arrows (Q4) in `data/prompt_presets/quantifier/default.json`; keep the tie-break as a rule: "If it is unclear, the player has not moved."
- **The result (known).** 80 labelled cases, 5 repeats, 1,600 answers, all parsed. Every gap between variants is smaller than the spread between repeats of one variant. One watch point: G2 had the lowest "Characters exact" score on ambiguous cases (76.9 % against 83.6 % for base), with overlapping spreads. [Run one whole game with the kept changes](11-whole-game-check.md) checks it.
- **Blast radius (known, plan review).** `src/application/agents/quantifier/prompt_tests.rs` asserts `system.contains("How to determine movement")` (line 48) and holds a copy of the preset text (from line 20); both change with G3. No doc quotes the G2 lines.

## Done when

The lines are gone, the cheapest `python build.py` step that covers the change passes, and the change merges with the owner's approval.

## Answer

Resolved 2026-12-10, merged to `main` as `36683cfe` (change `10b094a3`). The G2 and G3 lines are gone from `src/application/agents/quantifier/prompt.rs` and `data/prompt_presets/quantifier/default.json`. The shipped prompt now has the same text, byte for byte, as the G2+G3 version that issue 73 trialled. The full gate passed in the worktree.

- **A database migration was needed (known).** The engine adds a built-in preset only when the database does not hold it, so migration step 37 in `src/adapters/driven/storage/utils/plumbing.rs` rewrites a stored Quantifier preset that still holds the whole old passage. A preset that someone edited keeps its text. The test starts from a literal copy of the old text of `main`.
- **Limit (known).** A database that holds the text from before the "NPCs" to "Characters" rename keeps the old steps, because its text does not match the old passage.

