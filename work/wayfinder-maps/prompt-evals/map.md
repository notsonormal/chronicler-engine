# Map: Prompt evals

Labels: wayfinder:map
Status: open

## Destination

A kept eval loop sends stored LLM calls again with a prompt version, from fixed test cases, and scores the answers against agreed criteria: by a script where a right answer exists, otherwise by a judge that has passed a check. Each prompt question charted on 2026-12-10 has been tried with it, and each preset is written again as one text from the results. The rewritten presets have passed one whole-game run. What the engine does when the story leaves the map is decided.

## Notes

- **How the tickets connect.** Three tracks meet at the trials. HITL tickets are where the owner is needed; every other ticket an agent takes alone.

```mermaid
flowchart LR
  subgraph good["What good story text is"]
    t01["Find the failure modes · AFK"] --> t06["Agree the criteria · HITL"]
    t02["Find out what Jev can judge · AFK"] --> t07
    t06 --> t07["Build and check the judges · AFK"]
  end
  subgraph loop["The eval loop"]
    t03["Decide what the eval loop must do · HITL"] --> t08["Build the eval loop and the test cases · AFK"]
  end
  subgraph quant["The Quantifier"]
    t12["Measure a Quantifier that asks Jev first · AFK"] --> t04["Decide what happens off the map · HITL"]
    t05["Remove the Quantifier lines · AFK"]
  end
  t03 --> t07
  t06 --> t08
  t07 --> t09["Run the prompt trials · AFK"]
  t08 --> t09
  t04 --> t09
  t07 --> t13["Make the failing judges agree · AFK"]
  t08 --> t13
  t13 --> t10
  t09 --> t10["Write each preset from the results · AFK"]
  t10 --> t11["Run one whole game · AFK"]
  t05 --> t11
  classDef hitl fill:#fde68a,stroke:#b45309,color:#000
  class t03,t04,t06 hitl
```

- **Origin (owner, 2026-12-10).** The post "Unhobbling agent harnesses" led to an inventory of the rules in the engine prompts and two trials ([issue 73](../../issues/closed/73-task-inventory-the-rules-in-the-engine-prompts.md)). A survey of every prompt trial so far ([issue 74](../../issues/closed/74-task-find-what-a-prompt-eval-loop-needs.md), [survey](../../issues/assets/74-prompt-eval-loop/survey.md)) found that each trial built its own throwaway tools, and that most questions needed only one call, not a whole game. The owner wants to test the narrator, the Quantifier and the other calls without playing a whole game. Issue 65 and retro ticket 157 moved into this map. Background: [Harness calibration, 2026-12](../../wiki/harness-calibration-2026-12.md).
- **This map carries execution (owner, charting).** Wayfinder's plan-only default is overridden. The map builds the eval loop, tries each prompt question with it, and makes the changes that the owner keeps.
- **Two checks (owner, charting; the second changed 2026-12-10).** The rewritten presets pass one whole-game run ([Run one whole game with the rewritten presets](issues/11-whole-game-check.md)), because a gain on single calls may not hold over a long story. A judge counts only after a check shows that it is right. The owner said on 2026-12-10 that the check is not his reading of blocks of text: AI readers find the failures, and [Agree the criteria for good story text](issues/06-agree-the-criteria.md) chooses the check.
- **Trials learn, a rewrite ships (owner, 2026-12-12).** A trial shows whether one change fixes one problem. What ships is each preset written again as one text, with a reason for every sentence, and measured as a whole ([ticket 10](issues/10-write-each-preset-from-the-results.md)). Keeping each change alone would stack patches that were never tested together.
- **Review a judge prompt before you measure it (retro, 2026-12-12).** A document review of ticket 07's rubrics, against [criteria.md](assets/criteria.md) and the glossary, found sentences that widen or narrow the criteria, after the judges had been measured with them. A new or changed rubric, or a `judge-opus` brief, gets that review first, so a measurement is not spent on text that a reading can fix. Ticket 13's phase 2 broke this once more: its review found 14 faults after the measurement.
- **Read before you score.** Name the failures from real outputs before writing a checker for them ([Find the failure modes of the story text](issues/01-find-the-failure-modes.md)).
- **Model (owner, charting).** OpenCode Go `deepseek-v4.1-flash` for the story calls, with the Connection settings in use (`reasoning_effort: none` at charting, `low` since 2026-12-11; see the next note). The eval loop takes a Connection as an input, so a later run on another model needs no new code.
- **Reasoning in the Game is set apart from the judges (owner, 2026-12-11).** In the Game, which is what a trial setup plays, the DeepSeek Connections use reasoning effort "low" instead of "none" (branch `reasoning-low`). The Narrator and the Quantifier share one Connection, so both get "low". For the Quantifier, "low" gains 13.8 points on the Characters present and doubles the time ([jev-quantifier.md](assets/jev-quantifier.md)). Long term, the owner wants Jev for the Quantifier, with an LLM call at "low" only to name a new place. The stories of tickets 01 and 02 and of issue 73 were written at "none", so a trial base must be run again. A database keeps the Connections it already holds, so check the `reasoning=` line that `scripts/trial.py` prints, or start on a fresh database (`--db db/<name>.db`). The judges that score the trial outputs have their own setting: the judge roles in `.pi/agents/` (`judge-hy4-flash` thinks at max), and a script that calls a judge model directly says its effort in its report.
- **Providers (owner, 2026-12-10).** No model goes through OpenRouter, except Jev: OpenCode Go first, and OpenRouter only if OpenCode Go does not work, because Jev is very cheap there. The story calls and the cheap judges use OpenCode Go.
- **Judge roles.** `.pi/agents/` has `judge-haiku` (Claude Haiku 5.5) and `judge-hy4-flash` (Hy4 Flash, OpenCode Go) beside the older judge roles, for agent-run judging.
- **What exists (known).** `scripts/trial.py` plays a whole Autoplay run (`run`, `export`, `compare`). The issue 73 trials replayed stored calls with temporary code on the branch `prompt-trials` (worktree `prompt-trials`, removed: `src/trial_replay.rs`, a switch in `src/main.rs`, a wrapper in the Quantifier parser). That code did not merge; the worktree was removed on 2026-12-11 and the code saved in the evidence folder (`issue-73/replay-code/`). Issue 73's scripts are in its evidence folder (below): `variants.py`, `make_jobs.py` and `score.py` for the Quantifier, `make_points.py` and `measure.py` for the Narrations. The trial reports are in [issue 73's trial folder](../../issues/assets/73-prompt-rule-inventory/trial/), and the inventory of the 145 prompt rules in [inventory.md](../../issues/assets/73-prompt-rule-inventory/inventory.md). The engine already makes a new Room for a destination that is not on the map ([Decide what the engine does when the story leaves the map](issues/04-moves-off-the-map.md)).
- **One eval loop, in the repo (owner, 2026-12-11).** The idea of the map is one shared eval loop, not a script per trial. Until ticket 08, every trial wrote its own model caller, replay script and scorer outside the repo: 88 untested Python files in the evidence folder by 2026-12-11. After [Build the eval loop and the test cases](issues/08-build-the-eval-loop-and-cases.md) merges, every trial runs through `scripts/eval/`. A trial that needs something the loop cannot do adds it to `scripts/eval/` with a test, in the trial's own branch. It does not write a new script in the evidence folder. The evidence folder keeps only data: jobs, answers, labels and reports. A brief for a trial says this.
- **Evidence.** `~/.local/share/chronicler-evidence/prompt-evals/`. Issue 73's raw data moved to `issue-73/` in it on 2026-12-10, so it does not expire with the issue: the 80 labelled Quantifier cases (`quantifier/`), the 20 Narration fixed points and the Autoplay stories (`narrator/`).
- **How to start a probe server (2026-12-10).** Follow `/chronicler-ui-investigator`: from the checkout root, start `python build.py run -- --world redmist_estate --port <port> --db db/<name>.db` in the background. It builds the binary first, and the server finds `.env`, `data/` and `assets/` in the checkout root (known). Integration tests use ports 3010 to 3050. The issue 73 trials started the binary from a `tmp/` scratch folder instead (Layout trials, map Notes). Ticket 01 followed that note, and needed a build from the root plus symlinks to `data/` and `assets/`; on `main` the scratch folder gains nothing (inferred). A fresh DB is seeded from `data/settings.json`, and in it the Impersonate and Options Connection slots are empty, so those calls use the narration Connection (known). `sqlite3` is not installed; read a DB with Python's `sqlite3` and a read-only URI. Stored trial packs label Impersonate calls `narrator` too.
- **Calling OpenCode Go from a script (known, tickets 02 and 12).** The key is in `~/.pi/agent/auth.json` under `opencode-go`. Chat completions (`https://opencode.ai/zen/go/v1/chat/completions`) answers 400 `MissingSessionID` without an `x-opencode-session` header. The engine sends `<game uuid>:<agent>`. The header also decides which calls share the prompt cache, so it changes the cost of repeats. `opencode.ai` answers 403 to Python's default `User-Agent`, so send another one.
- **Reasoning models.** A call with reasoning on spends part of `max_tokens` on reasoning. Issue 59 lost 360 judge calls to `max_tokens: 400`. Set limits that leave room, and check for cut-off answers.
- **Failure modes of a replay (known from issues 59 and 73, plan review).**
  - A score made from an output file that is not complete. Issue 73's `scored.json` was written at 834 of 960 rows. A scorer checks the row count against the jobs.
  - A provider failure that repeats. Issue 59 retried each failed answer 5 times. Stop on a pattern of failures and report.
  - An answer cut off at `max_tokens`. Count it as invalid and report it.
  - Labels written after the answers were seen. Freeze the labels, with a hash, before the first variant call (as issue 73 did).
  - Cases from older code. A stored request may differ from what today's engine sends; each case set names the commit that made it.
  - The engine sends no temperature, so the provider default applies and answers vary. Repeat each version, and report the spread.
- **Builds.** A build ticket works in a linked worktree under `/workspace/worktrees/chronicler-engine/<name>/` and merges to `main` with the owner's approval.
- **Names (charting, as in Layout trials).** "Eval loop", "test case", "failure mode", "criterion" and "judge" are working names. No `CONTEXT.md` changes.
- **Skills.** `/grilling` and `/domain-modeling` for a grilling ticket. `/chronicler-ui-investigator` for a probe server. `/simple-after-plan` for a build ticket.
- **Numbering.** Restructured on 2026-12-10 into 11 tickets (the first chart had 16; see git history). Ticket 12 added 2026-12-10, ticket 13 on 2026-12-12, and ticket 14 on 2026-12-12. The next ticket is 15. A new prompt idea becomes a line in [Run the prompt trials](issues/09-run-the-prompt-trials.md), not a new ticket.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [01 Find the failure modes of the story text](issues/01-find-the-failure-modes.md) (2026-12-10): five prose habits make the Narrations feel AI, and naming a pattern as banned does not reduce it; second person fails (3 of 41 Narrations call Julian "you", and the opening greeting is in third person); Impersonate ends 41 of 120 Inputs on a question. The second reader agreed on the person and stock phrases and missed the other habits.
- [02 Find out what Jev can judge](issues/02-try-jev-as-a-judge.md) (Part 1 2026-12-10, Part 2 2026-12-11): Jev is for small closed decisions (the Quantifier's Room and Characters), the person of a Narration (it alone catches a slip written as "he") and a scale with a comparison wording. A script settles anything a regex can. An LLM judge is for the tense and for a judgement with a step of indirection. On real text, no judge agrees with the reader about the prose habits until the criteria define them. An extra "off the map" option, not the model, made almost all of Jev's gain on the Quantifier cases.
- [03 Decide what the eval loop must do](issues/03-eval-loop-design.md) (2026-12-11): a kept Python script replays stored calls with named text edits, straight to OpenCode Go, 3 repeats, a $2 stop per trial, cases in the repo (issue 73's sets plus three fresh runs at reasoning "low"), checkers plugged in per criterion. The keep-or-drop rule moved to ticket 06. The `prompt-trials` worktree is removed.
- [06 Agree the criteria for good story text](issues/06-agree-the-criteria.md) (2026-12-11): [criteria.md](assets/criteria.md) lists 9 Narration and 7 Impersonate criteria, with the five prose habits as one Jev "AI prose" score; parroting replaces "copies the Input"; a judge counts after it catches planted faults and `judge-opus` agrees with what it flags (amended 2026-12-11: cheap judges read everything, Opus reads only flags, disagreements and a clean sample); a pre-set rule keeps or drops a change. New trials in ticket 09: length options, person and tense combinations, the Persona rule, positive wordings against parroting.
- [05 Remove the Quantifier lines that the trial showed do nothing](issues/05-remove-quantifier-lines.md) (2026-12-10, merged `36683cfe`): the shipped Quantifier prompt is the trialled G2+G3 text; migration 37 rewrites a stored default preset that still holds the old passage.
- [12 Measure a Quantifier that asks Jev first](issues/12-measure-a-quantifier-that-asks-jev-first.md) (2026-12-10): Jev first, then one DeepSeek call only after an "off the map" answer, is the most accurate design (96.7 % on clear movement, against 78.5 % shipped and 93.5 % with one "off the map" line). A Cycle takes 0.24 s on the map and 1.73 s when the second call runs. Today the engine never offers an added Room as a choice again.
- [07 Build and check the judges](issues/07-build-and-check-the-judges.md) (2026-12-12, merged `dbd186d0`): one checker per criterion in `scripts/eval/checkers/`, run by the eval loop; 9 of the 16 criteria have a checker that passes ([judges.md](assets/judges.md)): person (Jev), tense (Hy4 Flash), Opens by repeating the last line (GLM 5.3 Flash), the short Action and the question rate (scripts), AI prose (Jev's scale). The other 7, and Parroting, merge marked as not passed, and the keep-or-drop rule leaves them out until [ticket 13](issues/13-make-the-failing-judges-agree.md).
- [08 Build the eval loop and the test cases](issues/08-build-the-eval-loop-and-cases.md) (Part 1 merged 2026-12-12, Part 2 merged `ca463bcb`): kept eval loop in `scripts/eval/` with tests, outside check holding on `quantifier-issue73` (82.1 % at `none`, 80.5 % at `low`), plus three 100-Cycle Autoplay runs at reasoning `"low"` (`0` failed calls, `31/31` story memory calls OK) frozen into six 20-point case sets (`{narration,impersonate}-{third,second,if}-low`).
- [13 Make the failing judges agree with the reference](issues/13-make-the-failing-judges-agree.md) (2026-12-12, merged `9c44aec3`): adds `loop.py agreement` (mean of 3 repeats over frozen `judge-reference-ticket07`), shared `definitions.json`, quote-verified verdicts and the narrowed "only clear faults" rubrics. Under the owner's option 2, cheap judges stop being tuned: 7 of 16 criteria pass (Opens by repeating the last line moved to report only on 3 repeats; Wrong tense keeps its pass), and one blind `judge-opus` reading scores the 8 report-only criteria in tickets 10 and 11.
- [09 Run the prompt trials](issues/09-run-the-prompt-trials.md) (2026-12-13, merged `50ac0b2f`): [trial-results.md](assets/trial-results.md) records both batches (~$4.37 total, 0 failed calls; off-map Quantifier line stays blocked on ticket 04). Plain pronoun rules + next-turn role cut Impersonate `wrong_person` from 75.0 % → 8.3 % (Novel) and 73.3 % → 6.7 % (IF); IF short-Action framing halves length (128 → 47 words) and improves AI prose (1.0 → 0.7), with `SHORT_ACTION_MAX_WORDS` raised to 60 (owner); Short and Moderate length options hit 60/60 (filed [issue 88](../../issues/pending/88-feature-per-game-response-length-option.md)); 6 of 8 voice combos pass and `second × past` (26.7–30.0 %) is kept for the player to choose (owner); `reasoning_effort: low`, the Narrator identity opening and the Agency Rule stay, while `one-word-glossary` is adopted cleanly.

## Not yet specified

- **The other calls.** The Options presets read oddly in a third-person Game (issue 65), and the event Narration, Regenerate, the Story memory writer and the interactive-fiction preset have had no trial of their own. Their criteria come after [Agree the criteria for good story text](issues/06-agree-the-criteria.md) has settled the Narration and Impersonate ones.
- **Jev as the Quantifier.** Jev with one Choice over the Rooms plus an "off the map" option beat the DeepSeek Quantifier on the 80 cases ([jev.md](assets/jev.md)). The owner wants it to replace parts of the Quantifier if it is quick enough, with an LLM call only to name a new Room (2026-12-10). [Measure a Quantifier that asks Jev first](issues/12-measure-a-quantifier-that-asks-jev-first.md) measures that design. The engine needs a new kind of Connection for it, because every Connection today speaks the chat completions API.
- **A regular run of the eval loop.** Whether the loop runs before a prompt change merges, or on a schedule, once it exists.

## Out of scope

- **Other models for the story calls (owner, charting).** A later run can pass another Connection.
- **Data from real players (owner, charting).** There are none yet. If they come, that is a new effort.
- **A large change to how the engine stores the map (owner, charting).** If moves off the map need one, it goes out as its own issue.
