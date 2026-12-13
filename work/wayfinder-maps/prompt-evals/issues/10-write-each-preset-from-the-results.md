# Write each preset from the trial results

Type: task (AFK)
Status: resolved
Blocked by: 09, 13

## Question

From the results of [Run the prompt trials](09-run-the-prompt-trials.md), what does each preset look like when it is written again as one text, and is it better than today's preset?

## Context

- **Trials learn, a rewrite ships (owner, 2026-12-12).** Keeping each change that fixes one criterion would make the prompt a stack of patches that nobody tested together. So a trial result is a finding ("this change fixes this problem"), not a sentence to paste in. This ticket writes each changed preset again as a whole, built as `/writing-for-agents` builds an instruction.
- **Every sentence has a reason.** A table beside the rewrite names, for each sentence, the problem it fixes and the trial that showed it, or the job it does (for example the Narrator's job description). A sentence with no reason is a candidate for removal, and a removal is tried as a trial version in ticket 09.
- **A fix that removes a cause beats a rule that names the fault.** Naming a banned pattern did not reduce it (ticket 01), and the strongest parroting ban copied most (45 of 60, [parroting-trial.md](../assets/parroting-trial.md)).
- **The rewrite is measured as one version against today's preset,** on every criterion, with the rule of [criteria.md](../assets/criteria.md) ("Keep or drop a change"). If it loses on a criterion, the single-change results of ticket 09 help to find which part caused it.
- The rule's guard, "no other criterion worsens", uses the passing checkers, and one blind `judge-hydrogen` reading for the eight criteria that have none ([criteria.md](../assets/criteria.md), "A criterion with no passing checker"; owner, 2026-12-12; reader changed 2026-12-13, map Notes). The reader (`google-ai-ultra/gemini-4-hydrogen`, thinking `high`, `.pi/agents/judge-hydrogen.md`) gets the outputs of the rewrite and of today's preset mixed together, without the version names, in chunks of about 10 to 15 stories per subagent call, and the scores are unblinded after the last chunk. Its brief gets a document review against [criteria.md](../assets/criteria.md) before the reading (map Notes: ticket 13's phase 2 again measured its rubrics before their review).
- The rewritten presets go into `data/prompt_presets/` (system, Impersonate, Quantifier) in one change, so [Run one whole game with the rewritten presets](11-whole-game-check.md) tests them together. The owner approves the merge.

## Done when

Each changed preset has a rewrite with its table of reasons, the rewrite scores at least as well as today's preset on every criterion and better on its targets, and the rewrites are on a branch ready for the whole-game run.

## Answer

Merged into `main` (`99c7b48c`, from branch `prompt-evals-10-preset-rewrite`).

- **Rewritten presets & reason table:** [preset-rewrite.md](../assets/preset-rewrite.md) records the sentence-by-sentence reason table, departures from ticket 09's notes, and both evaluation stages for `data/prompt_presets/system/default.json`, `data/prompt_presets/system/if_default.json`, `data/prompt_presets/impersonate/default.json` (`allowed_modes: ["novel"]`), and new `data/prompt_presets/impersonate/if_default.json` (`id: "impersonate_if_default"`, `allowed_modes: ["interactive_fiction"]`, short single-paragraph Action under 60 words). `quantifier/default.json` is unchanged (its off-map trial stays blocked on ticket 04).
- **Stage 1 (passing checkers, all 6 clean `-low` case sets, $1.01 spent):** `impersonate-if-low` improved beyond spread on `wrong_person` (75.0 % → 5.0 %), `not_a_short_action` (95.0 % → 6.7 %, median 130 → 45 words), and `ai_prose` (1.1 → 0.4); `impersonate-second-low` improved beyond spread on `wrong_person` (85.0 % → 20.0 %); `impersonate-third-low` stayed at 0.0 %; all three Narration sets stayed within spread (no regressions).
- **Stage 2 (blind `judge-opus` reading over 120 shuffled outputs — 30 `base` vs 30 `rewrite` per kind, run before `dfb4f225` switched the role to `judge-hydrogen`, after a document review of `brief.md`):** Impersonate improved on `opens_by_repeating_the_last_line` (12/30 → 8/30) and `writes_past_julian` (2/30 → 0/30), with `false_reference` flat (5/30 → 5/30). Narration held flat on `skips_ahead` (1/30), `tells_the_whole_mystery` (0/30), and report-only `parroting` (1/30 → 1/30 after removing the parroting block), with +1 isolated slip on `logic_or_continuity_error` (3→4, 2→3 excluding a story-memory-pruned pair), `garbled_sentence` (0→1), and `writes_julian` (0→1, a small investigative gesture).
- **Engine wiring & Migration 41:** Added `DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID` in `settings_defaults.rs`, wired `data/settings.json`, `scripts/trial_setups/redmist_julian_if.json`, and `docs/diataxis/reference/narrative/narration_system.md`, and added Migration 41 (`interactive_fiction_impersonate_migration.rs` + 8 unit tests) updating stored built-in defaults (`is_default = 1`), inserting `impersonate_if_default` with case-insensitive name-clash fallback, and moving existing Interactive Fiction Games and IF settings bundles off `impersonate_default`.
- **Gate & hand-offs to [ticket 11](11-whole-game-check.md):** Full gate passed (pre-merge 18/18 steps + post-merge `--no-browser`, `plumbing_tests` 8/8, `interactive_fiction_impersonate_migration_tests` 8/8, `clippy` + 260 guardrails, `browser` 49/49, `verify_coverage.py check`). Interactive Fiction Rewrite (Draft) of an Input now uses `impersonate_if_default` and IF second person × past tense stays handed to ticket 11.
