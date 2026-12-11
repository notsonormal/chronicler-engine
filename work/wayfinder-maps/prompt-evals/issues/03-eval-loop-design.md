# Decide what the eval loop must do

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

What must the kept eval loop do, and what stays with `scripts/trial.py`?

## Context

- **Moved here (2026-12-10)** from retro ticket 157, "No script replays a stored LLM call with a prompt change, so each prompt trial writes its own" (deleted from the retro bucket; full text in git history at `dceb486c`). Its options: **A.** a `replay` subcommand in `scripts/trial.py` that reads stored calls by id from a DB or a trial pack, applies a named edit, sends each version N times, and writes a pack that `compare` reads. **B.** a blind-judge step: a rubric file and judge models, shuffled answers, a table for each version, a token limit that leaves room for reasoning. **C.** both. **D.** no script, only a note on how to replay by hand.
- **Three throwaway replay tools (known).** Issue 59 wrote `tmp/an_trial/trial.py` and `judge.py` (worktree `authors-note`): straight to OpenRouter, request rewritten with regular expressions. Issue 73 wrote `src/trial_replay.rs` on the branch `prompt-trials`: the stored request sent through the engine's own provider code, answers read with the engine's Quantifier parser. Keep that worktree until this ticket is resolved.
- **The survey ([issue 74](../../../issues/closed/74-task-find-what-a-prompt-eval-loop-needs.md), [survey.md](../../../issues/assets/74-prompt-eval-loop/survey.md)).** A replay alone does not close the gap: most of the work of each trial was the test cases, the right answers and the scoring rule. Its list of missing pieces: fixed test cases with labels; cases pinned to a code and data version; replay of a prompt that the engine renders; scoring and a rule for judges; criteria for prose; a default for repeats (trials used 1 to 10; a gap under about 10 points was noise); cost limits; reasoning token limits; and call identity: an LLM message stores the agent name, the backend and the model, but no Game, Message, preset or Connection id; Narration, Impersonate and event calls all have the agent name `narrator`; and the table keeps 50 rows (`LLM_MESSAGE_RETENTION_LIMIT`, `src/adapters/driven/storage/llm_messages.rs`).
- **Two ways to make a version (inferred).** Editing the stored request text is simple and works for any call. It does not show what the engine would send when a preset field moves or a code-fixed line changes. Having the engine render the call again from a stored Game with a changed preset tests the real request, but the engine's Retry renders only the last Message, costs a whole Job and cannot replay a Quantifier or Options call (survey).
- **Only a whole game answers (survey).** The cache over a long history, where the history cuts fall, drift of repetition and voice, a wrong state feeding the next Narration, Triggers, early stops, and whether the prompt fits the budget end to end.

## Done when

The owner has decided the options above and the open design choices: text edit or engine render, through the engine's provider code or straight to the provider, where a Rust entry point lives if one is needed (the throwaway one was an environment switch in `src/main.rs`; the repo has no `src/bin/`), where cases live and how they are pinned, repeats, cost limit, and where results go. The answer also says how the loop handles the failure modes in the map Notes. It also decides who keeps or drops a change after a trial: the owner from a results table, or a rule set now (for example: keep a change that improves its target criterion by more than the spread between repeats and makes no other criterion worse), so that [Keep or drop each change](10-keep-or-drop-each-change.md) only approves the merge. The answer lists what [Build the eval loop and the test cases](08-build-the-eval-loop-and-cases.md) builds and where the judges of [Build and check the judges](07-build-and-check-the-judges.md) plug in. The worktree `prompt-trials` is then removed.
