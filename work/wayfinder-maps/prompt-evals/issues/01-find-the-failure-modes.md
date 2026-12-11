# Find the failure modes of the story text

Type: research (AFK)
Status: open
Blocked by: —

## Question

Which failures do the Narrations and the Impersonate Inputs show, how often, and how can each one be checked?

## Context

- **Why this comes first.** The usual way to build evals: read real outputs, name the failures, count them, and only then write a checker for each one. The owner does not do this reading (owner, 2026-12-10). AI readers do it, and the owner agrees the result in [Agree the criteria for good story text](06-agree-the-criteria.md).
- **Outputs that exist (known).** Issue 73 wrote 160 Narrations: 4 versions of the style block × 20 fixed points × 2 samples (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/out-points.jsonl`, readable form in [narrator-reading-pack.md](../../../issues/assets/73-prompt-rule-inventory/trial/narrator-reading-pack.md), version key in [narrator-key.md](../../../issues/assets/73-prompt-rule-inventory/trial/narrator-key.md)). It also wrote 4 Autoplay stories of 20 Cycles, with Narrations and Impersonate Inputs (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/story-1.md` to `story-4.md`). All are `redmist_julian`, Novel Mode, third person, past tense, DeepSeek V4.1 Flash.
- **Voices with no outputs (known).** No stored output is in second person or in the interactive-fiction Mode. `scripts/trial_setups/` has only `redmist_julian.json`. Add a setup for each, and play one 20-Cycle Autoplay story for each with `python scripts/trial.py run` (about 0.6 M tokens each).
- **Known faults and views to test against the outputs.**
  - [Issue 65](../../../issues/closed/65-question-what-each-prompt-should-say-for-each-voice.md): Impersonate wrote other Characters' lines in 8 of 10 Inputs (GLM 5.3 Flash, not DeepSeek). Options read oddly in a third-person Game.
  - The owner (2026-12-09 and 2026-12-10): the output still "feels AI". He doubts that the negative wording helps. He thinks 150 words is too small. He sees odd person changes in second person. He sometimes wants the narrator to write the player's actions, and sometimes not.
  - Layout trials ruling (owner, 2026-11-02): a Narration that speaks for Julian can be right for the story. So "writes the Persona" is not a fault by itself.
  - Issue 73's script counts: 26 to 31 of 40 Narrations per version copy 3 or more words from the player Input.
  - Marinara v13 names three sentence patterns to avoid ([issue 73](../../../issues/closed/73-task-inventory-the-rules-in-the-engine-prompts.md), comments of 2026-12-10).
- **Method.** One strong reader (`judge-opus`) writes open notes on each output, then groups them into failure modes and counts them. A second reader of another model family (`judge-haiku`) reads a sample of 40 outputs on its own. A failure mode that only one reader finds is marked. Both judge roles run on their default providers; the setups' story calls use OpenCode Go.

## Done when

`../assets/failure-modes.md` lists, for each call (Narration, Impersonate), each failure mode with: a name, a one-sentence definition, a quoted fail example and pass example with their source, the count for each style block version, the checker that could test it (script, LLM judge, or Jev), and a guess with a reason: can a prompt change fix it, or is it a model fault? It does not decide which modes count; [Agree the criteria for good story text](06-agree-the-criteria.md) does.
