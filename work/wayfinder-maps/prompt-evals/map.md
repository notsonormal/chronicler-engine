# Map: Prompt evals

Labels: wayfinder:map
Status: open

## Destination

A kept eval loop sends stored LLM calls again with a prompt version, from fixed test cases, and scores the answers: by a script where a right answer exists, otherwise by a judge that agrees with the owner's blind reading, or by the owner's own reading. Each prompt question charted on 2026-12-10 has been tried with it, and the owner has kept or dropped each change. The kept changes have passed one whole-game run. What the engine does when the story leaves the map is decided.

## Notes

- **Origin (owner, 2026-12-10).** The post "Unhobbling agent harnesses" led to an inventory of the rules in the engine prompts and two trials ([issue 73](../../issues/closed/73-task-inventory-the-rules-in-the-engine-prompts.md)). A survey of every prompt trial so far ([issue 74](../../issues/closed/74-task-find-what-a-prompt-eval-loop-needs.md), [survey](../../issues/assets/74-prompt-eval-loop/survey.md)) found that each trial built its own throwaway tools, and that most questions needed only one call, not a whole game. The owner wants to test the narrator, the Quantifier and the other calls without playing a whole game. Issue 65 and retro ticket 157 moved into this map. Background: [Harness calibration, 2026-12](../../wiki/harness-calibration-2026-12.md).
- **This map carries execution (owner, charting).** Wayfinder's plan-only default is overridden. The map builds the eval loop, tries each prompt question with it, and makes the changes that the owner keeps.
- **Two checks (owner, charting).** A kept change passes one whole-game run ([Run one whole game with the kept changes](issues/15-whole-game-check.md)), because a gain on single calls may not hold over a long story. An LLM judge counts only after it agrees with the owner's blind reading on a sample ([Decide how a judge is used, and check it against the owner](issues/09-judge-check.md)).
- **Read before you score.** Read real outputs and name the failures before writing a scorer for them. The reading pack of issue 73 is the first such reading.
- **Model (owner, charting).** OpenCode Go `deepseek-v4.1-flash` for the story calls, with the Connection settings in use (`reasoning_effort: none`, unless [Choose the Narrator style block and reasoning](issues/01-style-block-and-reasoning.md) changes it). The eval loop takes a Connection as an input, so a later run on another model needs no new code.
- **What exists (known).** `scripts/trial.py` plays a whole Autoplay run (`run`, `export`, `compare`). The issue 73 trials replayed stored calls with temporary code on the branch `prompt-trials` (worktree `/workspace/worktrees/chronicler-engine/prompt-trials`: `src/trial_replay.rs`, a switch in `src/main.rs`, a wrapper in the Quantifier parser). That code must not merge; keep the worktree until [Decide what the eval loop must do](issues/03-eval-loop-design.md) is resolved. Issue 73's scripts are in its evidence folder (below): `variants.py`, `make_jobs.py` and `score.py` for the Quantifier, `make_points.py` and `measure.py` for the Narrations. The trial reports are in [issue 73's trial folder](../../issues/assets/73-prompt-rule-inventory/trial/), and the inventory of the 145 prompt rules in [inventory.md](../../issues/assets/73-prompt-rule-inventory/inventory.md). The engine already makes a new Room for a destination that is not on the map ([Decide what the engine does when the story leaves the map](issues/04-moves-off-the-map.md)).
- **Evidence.** `~/.local/share/chronicler-evidence/prompt-evals/`. Issue 73's raw data moved to `issue-73/` in it on 2026-12-10, so it does not expire with the issue: the 80 labelled Quantifier cases (`quantifier/`), the 20 Narration fixed points and the Autoplay stories (`narrator/`).
- **How the trials of issue 73 ran (known).** The probe server reads `.env` from its working folder, and an agent may not read `.env` files: start the built binary from a scratch folder under `tmp/` of the main checkout (Layout trials, map Notes). No probe DB existed on 2026-12-10, so a probe starts with a fresh DB seeded from `data/settings.json`. `sqlite3` is not installed; read a DB with Python's `sqlite3` and a read-only URI. Stored trial packs label Impersonate calls `narrator` too.
- **Reasoning models.** A call with reasoning on spends part of `max_tokens` on reasoning. Issue 59 lost 360 judge calls to `max_tokens: 400`. Set limits that leave room, and check for cut-off answers.
- **Failure modes of a replay (known from issues 59 and 73, plan review).**
  - A score made from an output file that is not complete. Issue 73's `scored.json` was written at 834 of 960 rows. A scorer checks the row count against the jobs.
  - A provider failure that repeats. Issue 59 retried each failed answer 5 times. Stop on a pattern of failures and report.
  - An answer cut off at `max_tokens`. Count it as invalid and report it.
  - Labels written after the answers were seen. Freeze the labels, with a hash, before the first variant call (as issue 73 did).
  - Cases from older code. A stored request may differ from what today's engine sends; each case set names the commit that made it.
  - The engine sends no temperature, so the provider default applies and answers vary. Repeat each version, and report the spread.
- **Builds.** A build ticket works in a linked worktree under `/workspace/worktrees/chronicler-engine/<name>/` and merges to `main` with the owner's approval.
- **Names (charting, as in Layout trials).** "Eval loop", "test case", "reading pack" and "judge" are working names. No `CONTEXT.md` changes.
- **Skills.** `/grilling` and `/domain-modeling` for a grilling ticket. `/chronicler-ui-investigator` for a probe server. `/simple-after-plan` for a build ticket.
- **Numbering.** The next ticket is 17. A new trial ticket adds itself to the Blocked by line of [Run one whole game with the kept changes](issues/15-whole-game-check.md).

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

## Not yet specified

- **The other calls.** The Options presets read oddly in a third-person Game (issue 65), and the event Narration, Regenerate, the Story memory writer and the interactive-fiction preset have had no trial of their own. Their tickets come once [Write what good output looks like for each call and voice](issues/06-good-output-per-call-and-voice.md) names their faults.
- **Echo of the player's words.** In every version of the issue 73 reading pack, 26 to 31 of 40 Narrations copy 3 or more words from the player Input, including the versions with a CRITICAL rule against it. Whether that is a fault, and what to try, waits for the owner's reading.
- **A regular run of the eval loop.** Whether the loop runs before a prompt change merges, or on a schedule, once it exists.

## Out of scope

- **Other models for the story calls (owner, charting).** A later run can pass another Connection.
- **Data from real players (owner, charting).** There are none yet. If they come, that is a new effort.
- **A large change to how the engine stores the map (owner, charting).** If moves off the map need one, it goes out as its own issue.
