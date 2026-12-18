# Build: blind playtests with play styles

Type: build (AFK)
Status: open
Blocked by:
Plan review: done at `6fd980d8`. The decisions at the end wait for the owner.

## Question

Build a playtest that a model plays blind. The player sees only what a person sees on the Game tab, and types an Action as a person would. Each run follows one play style. Several runs go at the same time, and their records are kept for judges to read.

## Context

- **Origin (owner, 2026-12-18).** Autoplay is not a fair player. Its Impersonate call runs inside the engine and reads the same prompt material as the narrator. It reads the loaded entries and the Character Secrets (known, `docs/specs/actions.md`, Scenario 10). A blind player reads the story, reacts to it, and types what it thinks is a reasonable move. The owner wants several play styles, on a cheap model such as DeepSeek, several runs at once, with the results stored and judged.
- **Play styles, not Personas.** The Persona is the man in the story. A play style belongs to the player, so it is a brief for the blind player and never a card. The owner named three:
  - **Active:** follows the hooks, wants the story to move, and is happy to try things.
  - **Passive:** reacts to what happens and follows when pulled, but does not go looking.
  - **Chaotic:** does the opposite of what the story wants and tests how far it bends.
- **The pull is the World's choice (owner, 2026-12-18).** A story-led World such as The PK Girl should pull the player back to its story. A free World only sets up a place and its Characters. So a playtest measures a World against its own aim.
- **What the blind player must not see.** The World files, the cards, the lore, the Objectives, the Quantifier and the debug view. It sees the Messages, the Options, the Room and the portraits, as the screen shows them.
- **Order with ticket 15.** Ticket 15 waits for this ticket. Ticket 15 also owns the record of each Objective and of the longest stretch with no progress, in `scripts/trial.py`. Objectives do not exist before ticket 14. So this build records none of them. Its pack keeps the stored Swipe states in `story.json`, and ticket 15 reads them.

## What already exists (known, `6fd980d8`)

**The screen.**
- `GET /screen?parts=<names>` answers one `<template data-part="name">` of HTML for each part, in the order asked. It needs `parts` (`screen/handlers/screen.rs:84-146`).
- A person reads four parts: `story-log`, `visual-sidebar`, `options-dock` and `status-display`. The first holds the Messages. The second holds the Room image and the portraits with names. The third holds the Options or the Options failure. The fourth holds the step or the failure line (`screen/handlers/parts.rs:30-47`).
- The story log shows the newest 50 Messages and no more (`src/application/games/view_query.rs:25,198`). It shows an "About this World" block above the opening Message (`src/adapters/driving/http/templates.rs:20`). That block is the World description, which every person sees.
- The markup holds more than a person sees. Examples are `data-raw-text`, `hx-vals`, Message ids and swipe controls (`templates.rs:20`). A reader must take text nodes only.
- No read path returns the screen as text or JSON. `GET /debug/state` returns the debug view and the player must never call it. A new text route would copy the screen and could drift from it. So the reader parses the HTML of the four parts.
- `GET /screen` reads the active Game of the engine and ignores `X-Chronicler-Game` (`screen.rs:114`, `docs/specs/screen.md`, I.5). Settings and Connection slots are engine-wide too (`tests/STRATEGY.md`). So each run needs its own probe server and database.

**The Action.**
- The page sends `POST /action/check`, not `POST /action` (`assets/index.html:303-305`). Both start a Job. `/action/check` first runs Text Check, which answers a `200` preview and starts nothing when it finds an issue (`src/application/action_check.rs:43-53`). Text Check is `Disabled` by default (`src/domain/model/settings.rs:15-18`).
- A start answers `200` with an empty body (`docs/specs/actions.md`, Scenario 1). A running Job refuses with `409` (`docs/specs/screen.md`, I.2). An Action that starts with `/` is a command when it is `/guide`, `/impersonate` or `/options` (`src/domain/model/action.rs:21-35`). `/impersonate` would make the narrator write the player's move, so the player must never send it. An empty Action is a Continue, not an error (`docs/specs/actions.md`, Scenario 4).
- A person picks an Option with a click. The page puts the button's `data-raw-text` in the Action input and submits the form (`assets/dashboard-action-area.js:495-501`). So an Option is an Action with the raw text. Options appear only when the Game generates them. The World default of The PK Girl is off (`data/worlds/the_pk_girl/world.json:69`), and the trial field `options_always_on` overrides it (`scripts/trial.py:606-613`).

**The end of a turn.**
- `GET /debug/is_busy` answers `true` or `false` for the Game (`debug/handlers/debug.rs:31-36`). A Job takes the busy state when it is accepted, before the `200` (`src/application/pipeline/job.rs:221-240`). `trial.py` calls a run done after `IDLE_POLLS = 2` idle polls, 2 s apart (`trial.py:80-81,934-958`). Send frees before the tail work ends (`busy.rs:66`), but `busy()` still reports the tail (`src/application/generation/gate/holder.rs:237-251`), so `is_busy` stays `true` until it ends. The blind player waits for `false`, so the Options are ready and the write ahead is done.
- A Job that fails saves no Input. `trial.py` reads the failure line from the DB and clears it with `POST /status/reset-busy` (`trial.py:279,934-958`). It restarts only on `content_filter` and stops on any other failure (`trial.py:965-983`).

**The trial script.** All of these take explicit arguments and have fakes in `scripts/tests/test_trial.py`.
- `ProbeClient`, `http_request` (`trial.py:200-248`): Game header, refusals, `is_busy`, `reset_busy`. `http_request` returns no headers.
- `load_setup` (`:621`): refuses unknown fields and Budgets over 100. A blind run needs the style and the player's Connection, so they are flags, not setup fields.
- `apply_setup` (`:816`): Connections, the Game, the Scenario Swipe. `TrialState.copy_new_calls` (`:888`): copies each new call of the Game and counts tokens. `cycles_played` (`:530`): counts the typed Inputs.
- `run_record`, `Stop`, `stop_decision` (`:126,972,993`), `export_pack` (`:2128`), `compare_packs` (`:2141`), `rebuild` (`:2281`), `load_pack` (`:1707`).
- `play_game` (`:1033`) starts Autoplay and polls, so it is the one part a blind run replaces.
- `wait_summary` measures the gap before each story call (`:1560-1640`). In a blind pack that gap holds the player's own call time. The pack must say so.

**The model call.**
- `scripts/eval/provider.py` sends to OpenCode Go only. The key comes from `~/.pi/agent/auth.json`, provider `opencode-go`, and is never printed (`provider.py:56-66`). The engine reads its own keys from `.env`. Both exist on `wsl`.
- `chat_payload`, `read_chat` and `OpenCodeGo.chat` (`provider.py:89,103,120`) give text, finish reason and list cost. They retry a `429` in one lane. A shared `x-opencode-session` value shares the prompt cache, so one session for each run keeps the growing prompt cheap.
- `TrialContext` (`trial_context.py:84`) adds the list cost, stops at a dollar budget, stops after 3 failures in a row, and raises `CutOff` on a cut-off answer.
- `load_connection` (`scripts/eval/loop.py:104`) reads a Connection from `data/settings.json`. `opencode-go-deepseek-v4.1-flash` has model `deepseek-v4.1-flash` and effort `low`.

**The judges.** `loop.py score-pack` (`loop.py:226`) scores a pack that `trial.py` wrote, with the checkers of `scripts/eval/checkers/`. These judge one Narration against its Input and the earlier Messages. None judges whether a Narration ignores the Input (`rubrics/`). A judge that has not passed its agreement check shows as "not passed" in the table. `pack_cases` (`case_builders.py:254`) needs `setup.json`, `run.json`, `story.json` and `calls.jsonl`.

**Cost today (known).** The packs in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-trials-2/` are Autoplay runs of 50 Cycles on DeepSeek v4.1 flash.

| Run | Seconds | Tokens in | Tokens out | List cost | Impersonate part |
|---|---|---|---|---|---|
| scenario-1 | 918 | 1,596,853 | 40,353 | $0.060 | 631k in, $0.013 |
| scenario-2 | 802 | 1,533,887 | 32,964 | $0.052 | 614k in, $0.012 |
| scenario-3 | 942 | 1,784,498 | 41,934 | $0.064 | 724k in, $0.014 |

A blind run drops the Impersonate calls and adds one player call for each Cycle. Inferred, not measured: a player call holds the brief, the notes and at most 50 Messages. That is about 4,500 tokens, against about 12,500 for an Impersonate call. So a blind run costs about the same. Options add one call for each Cycle. Wall time grows by the player's call and by the idle polls.

## Wiring

- **`scripts/blind_playtest.py`** (new). The command `run <setup.json> --style <name> --base <url> --db <path> --player-connection <id> --budget <dollars>`. It imports `trial` as `scripts/eval/case_builders.py:44` does. It does not become a mode of `trial.py`, which has 2,390 lines. It reuses `ProbeClient`, `apply_setup`, `TrialState`, `run_record`, `Stop` and `export_pack`. Its loop: read the screen, ask the player, send, wait, copy the calls. The harness reads the DB. The player never does.
- **`scripts/screen_text.py`** (new). Pure. It turns the four parts into the text of the screen and the list of Options with their raw text.
- **`scripts/blind_styles/<style>.md`** (new). One brief for each style.
- **The pack** is the trial pack of `trial.py` in `<out>/<style>/trial-1/`. So `trial.py export` and `compare` and `loop.py score-pack` read it. It adds `player.json` (style, brief, Connection, effort), `player_calls.jsonl` (the player's calls and cost, kept apart so `load_pack` does not read them as engine calls) and `notes.md`.
- **Entry chain.** The command is run by hand, like `trial.py run`. `pack.md` and `notes.md` are what judges and the owner read.
- **Not changed.** No Rust, no route, no spec, no change to `trial.py` except what ticket 15 adds.

## Tests (`tests/STRATEGY.md`)

The ticket adds no engine behaviour and no route, so it needs no spec scenario and no Rust test. The tests are Python, in `scripts/tests/`, like `test_trial.py`: a real in-memory SQLite from `schema.sql`, a fake HTTP function and a fake clock. A fake provider records each payload.

- **Blind payload** (`test_blind_playtest.py`). A fixture World holds canary strings in its card, lore and Objectives. A run of 3 Cycles with the fakes checks that each payload equals brief plus rules plus notes plus the screen text, exactly. It checks that no canary shows. A tautological "does not contain" alone is not enough.
- **Read whitelist.** The fake HTTP function fails the test on any path except `GET /screen`, `GET /debug/is_busy`, `POST /action/check` and `POST /status/reset-busy`. The player function takes no DB connection.
- **Screen reader** (`test_screen_text.py`) on HTML that the real engine made. The fixture comes from a probe run once. Text nodes only: a marker that sits in `data-raw-text`, `hx-vals` and `title` never shows. The Options list keeps the raw text.
- **A leading `/`.** `/impersonate`, `/guide` and `/options` are never sent. The player is asked once more, then the run stops.
- **Failure paths.** A failed Job, a `409`, a `content_filter` restart, a cut-off or empty player answer, a spent budget.
- **Pack.** A fixture blind pack passes `load_pack`, `export_pack` and `pack_cases`.
- **Check:** `python build.py py-tests scripts.tests.test_blind_playtest scripts.tests.test_screen_text`.

## Failure modes

- **Markup changes and the reader finds no Messages.** At the start of each Cycle the harness compares the parsed Message count with the stored count, up to 50. A mismatch stops the run with `Stop.FAILED` and a detail. The player never plays on a blank screen.
- **The player sends `/impersonate`.** See Tests. The harness refuses it.
- **Text Check is on in the probe DB.** `/action/check` answers a preview. The run stops and names the setting.
- **A Job fails.** The Input is not saved. The harness records the failure, clears it, and sends the same Action again after a `content_filter` only. Any other failure stops the run.
- **A `409`.** The Game changed. The run stops with `Stop.GAME_CHANGED`.
- **The player's call fails, is cut off, or answers with no Action.** One retry, then the run stops. An empty Action is never sent by accident.
- **The dollar budget or the token limit is spent.** The run stops with the reasons of `trial.py` and still writes its pack.
- **The client dies.** `trial.py rebuild` rebuilds `story.json` and `run.json`. The player's files stay as they are.
- **A shared server.** Two runs on one server would read the same screen. Before each Cycle the harness reads the newest Game id from the DB. A Game that it did not make stops the run with `Stop.GAME_CHANGED`.
- **Waits include the player's time.** `pack.md` says so. Use the cost table, not the waits, to compare with Autoplay.

## Not in scope

- A browser playtest. An agent in a browser costs much more and adds only a check of the screen itself. Run one by hand now and then with `/chronicler-ui-investigator`.
- The record of each Objective and the stretch with no progress. Ticket 15 owns them.
- A Retry, a Swipe, a Rewrite, an edit, a delete, `/guide` and a Room change. The player only types Actions and may pick Options (decision 2).
- A new judge rubric (decision 5), and a new engine route.

## Done when

- `python scripts/blind_playtest.py run scripts/trial_setups/pk_girl.json --style active --base http://127.0.0.1:<port> --db db/chronicler_<port>.db --cycles 3` plays 3 Cycles. It writes `<out>/active/trial-1/` with the files of a trial pack, `player.json`, `player_calls.jsonl` and `notes.md`.
- `trial.py export` and `trial.py compare` run on that pack, and `loop.py score-pack` builds its cases (a test shows it).
- The three briefs exist in `scripts/blind_styles/`, and an unknown style is refused.
- The tests above pass, and the payload test fails when a canary is added to a payload.
- Two runs of two styles ran at once on two ports. Each `run.json` names its own Game and each `story.json` holds one Game.
- `docs/diataxis/reference/trials.md` exists. It tells a new developer what a trial and a blind playtest are, how to start a probe server, what a reading pack holds, how the judges read a pack, and why the evidence stays outside the repo. No such doc exists today (docs audit, 2026-12-18).
- The owner approved the paid runs before they ran.

## Decisions for the owner

Each decision has options and a recommendation. The recommendation is mine.

**Round 1**

1. **Does the player read "About this World"?** (a) Yes. A person sees it, open by default. (b) No. The player starts cold, and sees less than a person. Recommend (a).
2. **May the player pick an Option?** (a) Never. (b) Yes. The Game generates Options each Cycle, and each brief says how often to pick. (c) Only some styles. Recommend (b). Options carry the World's pull (ticket 14 gives the Options agent the current direction), so a passive player is pulled as a person is. The cost is one Options call for each Cycle.
3. **What the player remembers.** (a) Only the screen, which is at most 50 Messages. (b) The screen plus its own notes. (c) The screen plus the whole story. Recommend (b). The notes are asked for anyway, and (c) breaks blindness over a long run.
4. **What a run records.** (a) A short note every 5 Cycles with a tag (lost, forced, fun) and one final note. (b) Only the final note. (c) None. Recommend (a).
5. **How judges read the runs.** (a) `score-pack` with the checkers that exist. (b) (a) plus a new rubric "ignores the Input", which needs its own agreement check. (c) (a) plus a reading of `notes.md` and `pack.md` by the owner. Recommend (a) and (c) now. A count of overrides is a ticket of its own.
6. **The three briefs.** (a) The owner writes them. (b) I draft each in under 120 words from the owner's sentences above, with no World name, and the owner edits. Recommend (b).
7. **Runs and length.** (a) One run for each style and one Autoplay run, 50 Cycles, one Scenario. (b) The same for each of 3 Scenarios. (c) 100 Cycles, the cap of `load_setup`. Recommend (a). Ticket 15 says 50 Cycles do not reach Objectives 9 to 13, so a later Scenario is for ticket 15 to choose.
8. **Cost limits for each run.** (a) Player budget $0.50, engine tokens 3,000,000 as the setups. (b) The $2 default of `loop.py`. (c) Lower. Recommend (a). One run costs about $0.06 at list price.

**Round 2** (decided after 7)

9. **Who starts the probe servers.** (a) The operator, as for `trial.py`, one `python build.py run -- --port <p> --db db/<name>.db` each, in the background and alone in its own bash call. (b) The command starts and stops them. Recommend (a) for this build. (b) adds port, build-lock and cleanup rules.
10. **How many at once.** One run is mostly waiting for the model, and `build.py run` builds once and then starts quickly. A server starts only after the build slot and the checkout lock (`ENVIRONMENT.md`: 2 slots on `wsl`, 1 on `minipc`). I do not know the memory of a probe server, and I do not know the rate limit of OpenCode Go. Use ports 3001 to 3009, outside the test band 3010 to 3050. (a) 2 at once, then measure memory and `429` counts. (b) 3 at once, one for each style. (c) 1 at a time. Recommend (a) on `wsl` and (c) on `minipc` until measured.
