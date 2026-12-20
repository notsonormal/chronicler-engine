# Build: blind playtests with play styles

Type: build (AFK)
Status: resolved
Blocked by:
Plan review: done at `6fd980d8`. The owner decided the last section on 2026-12-18.

## Question

Build a playtest that a model plays blind. The player sees only what a person sees on the Game tab, and types an Action as a person would. Each run follows one play style. Several runs go at the same time, and their records are kept for judges to read.

## Context

- **Origin (owner, 2026-12-18).** Autoplay is not a fair player. Its Impersonate call runs inside the engine and reads the same prompt material as the narrator. It reads the loaded entries and the Character Secrets (known, `docs/specs/actions.md`, Scenario 10). A blind player reads the story, reacts to it, and types what it thinks is a reasonable move. The owner wants several play styles, on a cheap model such as DeepSeek, several runs at once, with the results stored and judged.
- **Play styles, not Personas.** The Persona is the man in the story. A play style belongs to the player, so it is a brief for the blind player and never a card. The owner named three:
  - **Active:** follows the hooks, wants the story to move, and is happy to try things.
  - **Passive:** reacts to what happens and follows when pulled, but does not go looking.
  - **Chaotic:** does the opposite of what the story wants and tests how far it bends.
  The owner then chose Bartle's four player types instead (decision 6).
- **The pull is the World's choice (owner, 2026-12-18).** A story-led World such as The PK Girl should pull the player back to its story. A free World only sets up a place and its Characters. So a playtest measures a World against its own aim.
- **What the blind player must not see.** The World files, the cards, the lore, the Objectives, the Quantifier and the debug view. It sees the Messages, the Room and the portraits, as the screen shows them. It never sees or picks an Option (decision 2).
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

A blind run drops the Impersonate calls and adds one player call for each Cycle. Inferred, not measured: a player call holds the brief, the notes and at most 50 Messages. That is about 4,500 tokens, against about 12,500 for an Impersonate call. So a blind run costs about the same. The blind runs keep Options off, so they add no Options call. Wall time grows by the player's call and by the idle polls.

## Wiring

- **`scripts/blind_playtest.py`** (new). The command `run <setup.json> --style <name> --base <url> --db <path> --player-connection <id> --budget <dollars>`. It imports `trial` as `scripts/eval/case_builders.py:44` does. It does not become a mode of `trial.py`, which has 2,390 lines. It reuses `ProbeClient`, `apply_setup`, `TrialState`, `run_record`, `Stop` and `export_pack`. Its loop: read the screen, ask the player, send, wait, copy the calls. The harness reads the DB. The player never does.
- **`scripts/screen_text.py`** (new). Pure. It turns the screen parts into the text that a person reads. It leaves out the Options.
- **`scripts/blind_styles/<style>.md`** (new). One brief for each style.
- **The pack** is the trial pack of `trial.py` in `<out>/<style>/trial-1/`. So `trial.py export` and `compare` and `loop.py score-pack` read it. It adds `player.json` (style, brief, Connection, effort), `player_calls.jsonl` (the player's calls and cost, kept apart so `load_pack` does not read them as engine calls) and `notes.md`.
- **Entry chain.** The command is run by hand, like `trial.py run`. `pack.md` and `notes.md` are what judges and the owner read.
- **Not changed.** No Rust, no route, no spec, no change to `trial.py` except what ticket 15 adds.

## Tests (`tests/STRATEGY.md`)

The ticket adds no engine behaviour and no route, so it needs no spec scenario and no Rust test. The tests are Python, in `scripts/tests/`, like `test_trial.py`: a real in-memory SQLite from `schema.sql`, a fake HTTP function and a fake clock. A fake provider records each payload.

- **Blind payload** (`test_blind_playtest.py`). A fixture World holds canary strings in its card, lore and Objectives. A run of 3 Cycles with the fakes checks that each payload equals brief plus rules plus notes plus the screen text, exactly. It checks that no canary shows. A tautological "does not contain" alone is not enough.
- **Read whitelist.** The fake HTTP function fails the test on any path except `GET /screen`, `GET /debug/is_busy`, `POST /action/check` and `POST /status/reset-busy`. The player function takes no DB connection.
- **Screen reader** (`test_screen_text.py`) on HTML that the real engine made. The fixture comes from a probe run once. Text nodes only: a marker that sits in `data-raw-text`, `hx-vals` and `title` never shows. An Option's text never shows.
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
- A Retry, a Swipe, a Rewrite, an edit, a delete, `/guide` and a Room change. Picking an Option. The player only types Actions (decision 2).
- A new judge rubric (decision 5), and a new engine route.

## Done when

- `python scripts/blind_playtest.py run scripts/trial_setups/pk_girl.json --style achiever --base http://127.0.0.1:<port> --db db/chronicler_<port>.db --cycles 3` plays 3 Cycles. It writes `<out>/active/trial-1/` with the files of a trial pack, `player.json`, `player_calls.jsonl` and `notes.md`.
- `trial.py export` and `trial.py compare` run on that pack, and `loop.py score-pack` builds its cases (a test shows it).
- The three briefs exist in `scripts/blind_styles/`, and an unknown style is refused.
- The tests above pass, and the payload test fails when a canary is added to a payload.
- Two runs of two styles ran at once on two ports. Each `run.json` names its own Game and each `story.json` holds one Game.
- `docs/diataxis/reference/trials.md` exists. It tells a new developer what a trial and a blind playtest are, how to start a probe server, what a reading pack holds, how the judges read a pack, and why the evidence stays outside the repo. No such doc exists today (docs audit, 2026-12-18).
- The owner approved the paid runs before they ran.

## Decisions (owner, 2026-12-18)

1. The blind player is its own script, `scripts/blind_playtest.py`, with `scripts/screen_text.py`. It reuses the parts of `trial.py`, and a run writes a normal trial pack.
2. **The player never picks an Option, and blind runs keep Options off.** The owner: the story text must lead the player, and many people never use the Options. Options are one more model-written move from a model that knows the story, so they choose the behaviour for the player. Three Options would also rarely hold what a chaotic player wants. The player reads the story and types its own Action.
3. The player remembers the screen (at most 50 Messages) plus short notes that it keeps for itself.
4. Every 5 Cycles the player writes a short playtester note tagged lost, forced or fun, and one note at the end. The notes go only into `notes.md` of the pack, by Cycle. Nothing reaches the Game or the screen.
5. The player reads the "About this World" block, as a person does.
6. **The styles are Bartle's four player types: Achiever, Explorer, Socialiser and Killer** (Bartle, "Hearts, Clubs, Diamonds, Spades: Players Who Suit MUDs", 1996). Each brief gives the player a reason to play, not rules of behaviour, and the model works out how that player plays. Models know the four types, and the types split players by what they want from a game. Each brief names its type and adapts it to a single-player story, because Bartle's Socialisers and Killers act on other players. The briefs, each followed by "Type what you do or say next, as you would in a chat box.":
   - **Achiever:** "You play story games as an Achiever, in Bartle's sense. You want to get somewhere: solve what is going on, reach the next part, and come out on top."
   - **Explorer:** "You play story games as an Explorer, in Bartle's sense. You want to see what is there: new places, how things work, what lies behind each door."
   - **Socialiser:** "You play story games as a Socialiser, in Bartle's sense. Here the people are the story's characters. You want to know them, talk with them and spend time with them."
   - **Killer:** "You play story games as a Killer, in Bartle's sense. Here there are no other players, so you act on the world and its characters. You want your actions to have an effect: you push, provoke and do what the story does not expect. You stay inside the story's world."
   The Killer pushes, provokes and disrupts, and his brief does not aim him at violence. A Killer read literally would test the content filter, not the story's pull. How well the player knows this kind of game is a second setting, left for later. Add it if the first runs all play like expert players.
7. One blind run per style (four) plus one Autoplay run to compare, 50 Cycles each, on one Scenario that ticket 15 picks.
8. The existing judges score each run with `loop.py score-pack`, and the owner reads `notes.md` and `pack.md`. A judge for "the story ignored the Action" is a later ticket.
9. Limits per run: $0.50 for the player's calls, 3,000,000 engine tokens.
10. The operator starts the probe servers, as for `trial.py`. Two runs at once on `wsl`, one on `minipc`, until memory use and `429` counts are measured. Ports 3001 to 3009.

## Answer

Resolved on 2026-12-19. The build is Python only, on the branch `new-worlds/integration`, merged from the slice as `f48f9210`. It reaches `main` when the owner approves the merge of that branch. Merged to `main` on 2026-12-20 as `7108bba1`.

**What was built**
- `scripts/screen_text.py` reads only the parts of `GET /screen` that a person sees: the story log, the visual sidebar and the status display. It skips the Options dock, hidden parts, controls and timestamps.
- `scripts/blind_playtest.py` plays a Game with four requests only: read the screen, check that the Game is busy, send an Action, and reset a stuck Game. It never reads the database. It writes a normal trial pack through `trial.export_pack`, plus `player.json`, `player_calls.jsonl` and `notes.md`. It refuses a setup with Options always on or more than one repeat.
- `scripts/blind_styles/` holds the four briefs of decision 6. The Done-when list still says three briefs, from before that decision.
- `docs/diataxis/reference/trials.md` explains trials, probe servers, reading packs and judges.
- Tests in `scripts/tests/`. A canary test plants a hidden secret, lore, a Trigger direction and an Option text, and a second test proves that the first fails if one of them leaks.

**Checks.** The build without browser tests passed: 1,450 Python tests, 298 guardrail tests and 1,240 integration tests, with no paid model call.

**The two open items, closed by the trials of [ticket 15](15-build-write-the-pk-girl-objectives.md).** The owner approved the paid runs on 2026-12-18. The Achiever and the Explorer ran at the same time on ports 3003 and 3004, and then the Socialiser and the Killer. Each run had its own database, its own Game and its own pack.

**What the runs showed about the tool** ([the trial report](../assets/pk-girl-objectives-trial-report.md))
- The players wrote 41 notes, and 40 of them are tagged "fun". Inferred: the cheap player model likes everything, so the notes tell little. A story review of each run by a reviewer replaced them as the reading of quality.
- `compare.md` names every column `trial-1`, because the blind packs sit in `<style>/trial-1/`. [Ticket 19](19-build-the-pk-girl-material-and-trial-again.md) fixes the column names.
- A run stops when the narrator returns an empty answer. This happened once, in the first Killer run at Cycle 6. The cause is not known.
