# Decide what the eval loop must do

Type: grilling (HITL)
Status: resolved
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

The owner has decided the options above and the open design choices: text edit or engine render, through the engine's provider code or straight to the provider, where a Rust entry point lives if one is needed (the throwaway one was an environment switch in `src/main.rs`; the repo has no `src/bin/`), where cases live and how they are pinned, repeats, cost limit, and where results go. The answer also says how the loop handles the failure modes in the map Notes. It also decides who keeps or drops a change after a trial: the owner from a results table, or a rule set now (for example: keep a change that improves its target criterion by more than the spread between repeats and makes no other criterion worse), so that [Keep or drop each change](10-write-each-preset-from-the-results.md) only approves the merge. The answer lists what [Build the eval loop and the test cases](08-build-the-eval-loop-and-cases.md) builds and where the judges of [Build and check the judges](07-build-and-check-the-judges.md) plug in. The worktree `prompt-trials` is then removed.

## Answer (2026-12-11)

Option C of retro ticket 157: a replay and a scoring step, in one kept tool. The owner chose Q2 to Q5. The coordinator settled the design choices that give the owner the same result, and the owner did not object.

**Owner decisions:**

- **Repeats and cost.** 3 repeats for each case and version. A trial stops at $2 and reports how far it got. (Ticket 12 showed a session-to-session spread of about 5 points at 3 repeats.)
- **Cases live in the repo**, for example `scripts/eval_cases/`, with their labels, the label checksum and the commit that made them. Raw outputs of each trial stay in the evidence folder.
- **Call kinds.** The loop can replay any stored chat call. Cases are built now only for the Narration, the Impersonate Input and the Quantifier. The other kinds wait for their criteria (map, "Not yet specified").
- **Case sets.** Keep issue 73's 80 Quantifier cases and 20 Narration story points. Add story points from one fresh 100-Cycle Autoplay run at reasoning "low" in each of the three voices: Novel third person past, Novel second person past, and Interactive Fiction (the trial setups in `scripts/trial_setups/`).
- **Keep or drop: not decided here.** The owner cannot choose a rule before the criteria exist (2026-12-11). The question moved to [Agree the criteria for good story text](06-agree-the-criteria.md), point 6. The loop reports each criterion with its spread between repeats, so that any rule can read the table.

**Coordinator decisions (same result for the owner):**

- **Text edit, not engine render.** A version is a named text edit of the stored request; each edit asserts that its base text appears exactly once (as issue 73's `variants.py` did). Every trial in [Run the prompt trials](09-run-the-prompt-trials.md) is a text change. The whole-game run of ticket 11 catches a difference between the edited text and what the engine sends once the change is in a preset.
- **Python, straight to the provider.** No Rust entry point. The loop sends to OpenCode Go (Jev through System One, OpenRouter only as Jev's fallback, map Notes "Providers"). It takes a Connection as an input, so the reasoning effort and model come from it. Tickets 02 and 12 worked this way; ticket 12's Python copy of the Quantifier answer reader matched the engine's reading on all 400 issue-73 answers, and a test keeps that copy matched to the engine's parser on stored answers.
- **Relation to `scripts/trial.py`.** `trial.py` keeps whole Autoplay runs (`run`, `export`, `compare`) and the pack reading. The eval loop is a separate script that reads packs through `trial.py`'s pack code instead of copying it.
- **Failure modes of a replay (map Notes).** The scorer refuses an output file whose row count differs from the job count. A run stops on repeated provider failures and reports them; a rate limit is retried one call at a time. An answer cut off at `max_tokens` is invalid and counted. Labels are frozen with a checksum before the first variant call. Each case set names its commit. Each version runs 3 times and the table shows the spread. Cost is read from `usage.opencode.list_cost`.
- **Where the judges plug in.** A criterion names its checker: a script function, a Jev question with its fitted threshold, or an LLM judge with a rubric file. The loop calls the checker on every answer and writes one table per version: each criterion's score and spread, the invalid answers, the cost and the time. [Build and check the judges](07-build-and-check-the-judges.md) builds the checkers to that shape.
- **The `prompt-trials` worktree is removed (2026-12-11).** Its uncommitted replay code (`src/trial_replay.rs` and the parser and `main.rs` diff) is saved in `~/.local/share/chronicler-evidence/prompt-evals/issue-73/replay-code/`.

**What [Build the eval loop and the test cases](08-build-the-eval-loop-and-cases.md) builds:** the replay script with its tests, the checker interface, the results table, the case sets above in the repo, and the three fresh Autoplay runs at reasoning "low".
