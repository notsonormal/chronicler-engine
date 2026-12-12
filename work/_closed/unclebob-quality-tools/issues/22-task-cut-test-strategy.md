# Task: cut the test strategy to the obvious rules, and give each pure prompting module its own tests

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Carry out the answer of [ticket 21](./21-grilling-unit-test-rule.md): rewrite `tests/STRATEGY.md` to the obvious rules, remove the machinery of the old one rule, and move the tests of the pure prompting modules out of `src/application/prompting/assembler_tests.rs` into files beside those modules.

## Context

On 2026-11-29 (HEAD `805bf8ca`), `assembler_tests.rs` holds 1,739 non-blank lines (1,999 in ticket 14's worktree). Many of its tests check the token arithmetic (`token_budget.rs`), the prompt cleaner (`builders/sections.rs`) and the story memory layer (`builders/story_memory.rs`) through `PromptAssembler::assemble`, because the old rule allowed no test file beside those modules.

## Decided

- **`tests/STRATEGY.md`**: the tier table (the unit row changed), the three rules of ticket 21's Answer, the tier-1 rule cut to one sentence (an HTTP test reads the answer or a read the application offers, never storage directly), the spec scenarios, the three UI placement questions with "if two tiers fit, use the lower one" and the stub-tier shape, and the `SCENARIO` tags without the `CASE` sentence. The "Overlap" section and "Why only a box writes cases" go. The stub tier's upkeep, the readiness gates and the convergence check move to `docs/diataxis/reference/coding_standards/integration_test_standards.md`.
- **Removed**: `scripts/validate_seam_cases.py` and its tests, the `seam-cases` step of `build.py` (and its tests in `scripts/tests/test_build_cli.py`), the guardrail `tests/infrastructure/guardrails/unit_test_allowlist.rs` with its tests and registration, and every `// CASE` tag line in `src/` and `tests/storage/`. Where a tag carried the only statement of what a test checks, the test name says it.
- **Docs** that state the old rule or the box files are made true: `CODING_STANDARDS.md`, `AGENTS.md`, `docs/diataxis/reference/coding_standards/guardrails.md`, `tests/AGENTS.md`, and the comments in `src/test_support/fixtures.rs` and `tests/infrastructure/guardrails/walker_rows.rs`.
- **Moved tests**: each test of `assembler_tests.rs` that checks a decision of `token_budget.rs`, `builders/sections.rs` or `builders/story_memory.rs` (or another pure module of `prompting/`) moves to `<module>_tests.rs` beside it and calls that module's public interface. A test that checks what the assembler decides stays. No test is lost: every moved check exists after the move.

## Out of scope

Ticket 14's new tests (they move after this lands). New tests. The 2,000-line limit. Reviewing the 802 former legacy tests (ticket 20 does that with evidence).

## Done when

- `python build.py --no-browser` passes in the worktree.
- `rg "CASE |seam contract|legacy list|one rule|validate_seam_cases|unit_test_allowlist"` over the tree outside `work/` and `old-docs/` finds only lines with another meaning.
- A table lists each moved test with its old and new place, and the count of tests before and after is equal for the moved group.

## Answer

Built in the worktree `/workspace/worktrees/chronicler-engine/cut-test-strategy` (branch `cut-test-strategy`, from `805bf8ca`), by a delegate, then a comment pass, a doc review and a two-axis code review.

**`tests/STRATEGY.md`** has 149 lines instead of 282. Its sections: the tiers, "Where a test goes" (the three rules of [ticket 21](./21-grilling-unit-test-rule.md)), "What tier 1 reads", spec scenarios, the UI placement rule with the stub-tier shape, and `SCENARIO` tags. The tier-1 rule has a second sentence for the two reads the HTTP tests make besides the answer: what a model call carried (`ScriptedModel::calls()`), and seeding or waiting through `Storage`. Without it, the rule forbids what six test files do. The worked examples, the layout-only checks, the stub tier's upkeep, the readiness gates and the convergence check moved word for word to a "Browser tests" section of `integration_test_standards.md`.

**Removed:** `scripts/validate_seam_cases.py`, `scripts/tests/test_validate_seam_cases.py`, `tests/infrastructure/guardrails/unit_test_allowlist.rs`, `tests/infrastructure/guardrails/unit_test_allowlist_tests.rs`, the `seam-cases` step of `build.py`, and all `// CASE` lines in `src/` and `tests/storage/`. `test_the_measured_writer_answers_read` became `test_every_recorded_writer_answer_reads_to_the_same_scenes`, because its tag held the only statement of what it checks. Two files outside the list changed because the removal needed it: `.agents/skills/chronicler-comment-fixer/SKILL.md` (it listed the `CASE` tags as a comment class) and `scripts/tests/test_build_cli_gate.py` (the step counts went from 21/20/20 to 20/19/19).

**Moved tests.** 13 tests left `src/application/prompting/assembler_tests.rs`. Each calls an interface that was already `pub(crate)` or `pub`, so no visibility changed.

| Old name (`assembler_tests.rs`) | New place | New name |
|---|---|---|
| `test_a_character_with_a_summary_renders_that_summary` | `builders/sections_tests.rs` | same |
| `test_a_character_without_a_summary_renders_three_description_lines` | `builders/sections_tests.rs` | same |
| `test_the_global_rules_render_into_the_system_prompt` | `builders/sections_tests.rs` | same |
| `test_a_char_injection_in_the_players_text_is_filtered` | `builders/sections_tests.rs` | same |
| `test_plain_player_text_passes_through` | `builders/sections_tests.rs` | same |
| `test_single_braces_in_the_players_text_pass_through` | `builders/sections_tests.rs` | same |
| `test_every_injection_in_the_players_text_is_filtered` | `builders/sections_tests.rs` | same |
| `test_empty_braces_in_the_players_text_pass_through` | `builders/sections_tests.rs` | same |
| `test_unclosed_braces_in_the_players_text_pass_through` | `builders/sections_tests.rs` | same |
| `test_nested_braces_in_the_players_text_filter_the_outer_pattern` | `builders/sections_tests.rs` | same |
| `test_a_list_over_its_space_drops_the_oldest_entries` | `builders/story_memory_tests.rs` | same |
| `test_an_opening_larger_than_the_space_of_the_block_stays_whole` | `builders/story_memory_tests.rs` | same |
| `test_the_prompt_asks_for_the_budgets_response_length` | `token_budget_tests.rs` | `test_a_prompt_that_fits_gets_the_budgets_response_length` |

Count: 64 tests before in `assembler_tests.rs`; after, 51 there plus 10, 2 and 1 in the new files, 64 in all, and `test-pattern "prompting::"` passes 64. `assembler_tests.rs` went from 1,739 to 1,498 non-blank lines. For each moved check, the assembler keeps a test of its wiring: the response length (`test_a_cut_history_keeps_the_requested_response_length`), the global rules, the known entry, the input filter (`test_a_system_injection_in_the_players_text_is_filtered`) and the memory space.

**Search.** The `rg` of "Done when" outside `work/` and `old-docs/` finds only other meanings: SQL `CASE WHEN` in `plumbing.rs`, `re.IGNORECASE`, and "one rule" in the prose of `validate_data.py`, `validate_docs.py`, `architecture.md`, `dashboard_design.md` and `narrator_mode.md`.

**Reviews (2026-11-30).**
- Doc review: no rule lost, each old rule moved or removed as decided. Fixed: a stale "case" in `integration_test_standards.md`, the tier-1 exceptions, the heading "Unit tests" renamed "Where a test goes", "how-to" changed to "rules" in a reference doc, and "read storage directly" changed to "seed storage directly".
- Spec review: nothing missing, no scope creep. Fixed: a comment above the measured-answers file that says it holds only answers that ended normally, and a stale pointer in `narrator_tests.rs`.
- Standards review: no hard violation. Fixed: the negative sentence "No rule names the kinds of module that get unit tests" is deleted, the pointer to the browser rules no longer lists their sections, and the reason above `commit_alone` in `tests/storage/changes.rs` is back. Rejected: a shared `character_card` test fixture (it also touches three test files outside this ticket, and the duplicate gate covers production code only by decision), and restoring the three deleted row comments in `narrator_tests.rs` (the loop binding names the columns, and the kept Retry comment says what the row cannot show).
- Found on the way, sent to [ticket 14](./14-task-missing-tests-prompt-fitting.md): `test_a_prompt_that_cannot_fit_the_window_fails` uses a window where any prompt fails.
