# Write each preset from the trial results

Type: task (AFK)
Status: claimed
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
