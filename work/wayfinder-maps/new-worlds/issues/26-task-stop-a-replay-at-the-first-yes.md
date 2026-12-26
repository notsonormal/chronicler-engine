# Task: stop a replay's questions about an Objective at its first "yes"

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

A replay of an `objective` case set asks about each Objective on every Narration of a window. The window starts where the Objective became current and ends 5 Narrations past the readers' mark. The table of ends (`loop.py ends`) then reads only the first "yes" of each Objective, because the game stops asking once an Objective ends. So the questions after the first "yes" cost money and time and change nothing in that table.

For example, take the replay of [ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md). It asked about the chase of the ticket 19 Socialiser run at Messages 15 to 31, nine times for each form. The first "yes" came at Message 19 or 21. A rough count over the 873 calls of that replay says that about half of them came after a first "yes".

`loop.py run` gets an option that stops asking about an Objective, in one version and one repeat, after its first "yes". The owner accepted it on 2026-12-19 (proposal 45). It has low priority.

## Context

- `scripts/eval/replay.py` writes every job to `jobs.jsonl` before the first call. It shuffles the jobs with a fixed seed. A replay on an existing folder continues it, and refuses when its jobs differ from the frozen ones. The option has to fit this. One way is to freeze every job and record a skipped job as skipped, not as an answer.
- An `objective` case names its run in `pack` and its Message in `owner_entry`. Its Objectives are in `quantifier.objectives`. The cases of one Objective in one run, in one version and one repeat, form one chain, ordered by `owner_entry`. The ticket 24 set `objective-pk-girl-and` has 19 such chains for each version.
- `scripts/eval/objective_ends.py` builds the table of ends from the first "yes". Decision 32 of [ticket 21](21-grilling-how-a-story-moves-on.md) drops the `parts` form, so the option need not support it.
- The fake providers of `scripts/tests/test_eval_loop.py`, such as `AnsweringProvider`, answer without a paid call.
- `MAX_IN_FLIGHT` in `scripts/eval/trial_context.py` stays at 4. With 19 chains for each version, enough chains are open at once to keep 4 calls busy.

## Done when

- The option exists for the `objective` kind only. `loop.py run` refuses it for another kind and for the `parts` form.
- A chain asks its next case only after the answer before it is not "yes". A refused or unreadable answer counts as not "yes", as the engine reads it. A call that failed at the provider holds its chain until a later replay sends it again.
- A test with a fake provider and a small case set shows that a chain stops after its first "yes", and that the other chains go on.
- **The outside check, with no paid call.** Once, the builder replays the stored answers of `~/.local/share/chronicler-evidence/new-worlds/done-check/replays/and-forms/outputs.jsonl` for the `base` and `list` versions through a fake provider, with and without the option. The answer reports that both runs give the same table of ends, and how many calls each made.
- The `loop.py` docstring names the option and says that the scores for each call then cover only the calls up to each first "yes".

## Not in scope

- Any change to `MAX_IN_FLIGHT`, the engine, or the case sets.
- The scores for each call. With the option they cover fewer calls, and the docstring says so.

## Answer

Built on branch `new-worlds/26-50-trial-tools`.

- Added `--stop-at-first-yes` to `scripts/eval/loop.py run`. It works only for `objective` cases, refuses other kinds and the `parts` form, and skips a job after the first "yes" of its Objective chain. A skipped job has a row in `outputs.jsonl` with `skipped: true`, no answer and cost 0; scoring and token use leave skipped rows out. A failed provider call holds its chain until the next replay. `ChainPlan.is_yes` (`scripts/eval/first_yes.py`) reads the answer with `scoring.invalid_reason` and `ObjectiveAnswer.yes`, so the chain rule matches the table of ends. The `loop.py` docstring names the option, says the scores cover only calls up to each first "yes", and explains the `CASSIE_FREE` id `2` chain of the early set.
- Tests in `scripts/tests/test_eval_loop.py` cover stopping a chain and continuing others, provider failure holding a chain, version isolation, Message order, option refusal for another kind and for `parts`, a finished chained trial continuing with no call, changes to `stop_at_first_yes` being refused, and skipped rows in `score_trial`, `kind_use` and `trial_columns`.
- **Outside check, no paid call:** replayed the stored `and-forms` answers through a fake provider for `base` and `list`. Without the option: 582 calls. With the option: 369 calls, 213 skipped. Both runs give the same table of ends for every Objective in `base` and `list`, matching the stored `and-forms` columns.
- **Gate:** `python build.py` passed; log `logs/build_20261221_133409_483837.log`.
