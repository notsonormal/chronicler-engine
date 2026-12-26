---
diataxis: reference
title: Trials and Blind Playtests
---

## Overview

A **trial** plays one Game on a probe server and writes a **reading pack**. A reading pack is a folder of files that a person or a judge reads afterwards. A trial tests the engine and its prompts on a real model, so the engine tests cannot replace it. It makes paid model calls.

Two scripts start a trial:

- `scripts/trial.py` plays Autoplay. The engine writes each Input itself, with its Impersonate call.
- `scripts/blind_playtest.py` plays a **blind playtest**. A separate player model writes each Input.

Both scripts write the same pack, and the same commands read it.

## The Engine Under Test

Two versions of the engine exist: this repo's, and the Go version in its own checkout. The variable `CHRONICLER_ENGINE` names the checkout of the one that a trial or a replay tests:

```bash
export CHRONICLER_ENGINE=/workspace/chronicler-engine-go    # or /workspace/chronicler-engine
```

The scripts read the engine's files from its `data/` folder, and each `git:` preset source from its history. The Connections of a trial come from the database of the probe server. Those of a replay and of a blind player come from `data/settings.json`.

There is no default. A missing or wrong path stops the run, and so does a database or a saved export of the other engine. A reading pack does not name its engine, so set the variable to the engine that played it. A `git:` source with a commit of the other engine is refused: name that checkout to read it.

A replay warns when the engine changed the code of a request after the case set was recorded. When the set was recorded on the other engine, it cannot know, and the warning says so. `trial.json` records the engine and its commit.

## The Setup File

A setup file in `scripts/trial_setups/` fixes one trial. It names the World, the Persona, the Narrator Mode, the posture, the prompt presets, the two Connections and the Budget. The field list is in the docstring of `scripts/trial.py`. The script applies the setup through the HTTP routes of the probe server. A trial never changes a file under `data/`.

The `out` field of a setup file names the folder for the packs. Evidence folders are outside the checkout (see the last section).

## The Probe Server

A trial needs its own server on its own database. It reads that database directly, and a second trial on the same server would change its Game. Do not use the dashboard database of a person.

1. Pick a free port outside the band of the integration tests (3010 to 3050), and a new database path. The default database of a port is `db/chronicler_<port>.db`:

   ```bash
   python build.py run -- --port 3003 --db db/chronicler_3003.db
   ```

2. Start the trial with the same port and database:

   ```bash
   python scripts/trial.py run scripts/trial_setups/pk_girl.json \
       --base http://127.0.0.1:3003 --db db/chronicler_3003.db
   ```

3. Stop the server when the trial ends.

For the Go version, build the program first. The trial reads the Game through its `export` command, so it needs the path of the program:

```bash
export PATH=$HOME/.local/go/bin:$PATH
(cd "$CHRONICLER_ENGINE" && go build -o /tmp/chronicler ./cmd/chronicler)
/tmp/chronicler -addr 127.0.0.1:3003 -db /tmp/trial-3003.sqlite -data "$CHRONICLER_ENGINE/data" \
    -world the_pk_girl -persona jake_calloway > tmp/trial-3003.out 2>&1 &
curl -s --retry 20 --retry-connrefused -o /dev/null http://127.0.0.1:3003/
python scripts/trial.py run scripts/trial_setups/pk_girl.json \
    --base http://127.0.0.1:3003 --db /tmp/trial-3003.sqlite --binary /tmp/chronicler
pkill -A -f "/tmp/chronicle[r] -addr 127.0.0.1:3003"
```

Start it in this repo's root: the server reads the API keys from the first `.env` of its working directory and the folders above it.

The skill `chronicler-ui-investigator` says how to start a probe server in the background. Two trials that run together need two ports and two databases.

## What a Reading Pack Holds

A pack is the folder `trial-<repeat>/`. A blind playtest writes it as `<out>/<style>/trial-1/`.

| File | Content |
|---|---|
| `setup.json` | The setup that the run applied, and the id of its Game. |
| `calls.jsonl` | Each LLM message of the Game, copied while the trial plays. |
| `calls/` | One Markdown file for each LLM message, with its full request and answer. |
| `story.json` | The Messages of the Game, with the Swipe state of each one. |
| `run.json` | The Game, the Cycles played, the tokens, the restarts, and the reason the run stopped. |
| `summary.json` | The numbers that `compare` reads. |
| `objectives.json` | For each Objective of the World: its status, the Message where it became `current`, the Message where it ended, and its Narrations. A done Objective also has its `quote`, `quote_at` and `quote_age`. Only for a World with Objectives. |
| pack.md | The report to read first: the setup, the summary, the Objectives, the failures and cuts, the waits, and the story. |

The script reads the `objectives` map (`waiting`, `current`, `done`, `skipped`) from each Swipe state and reads the World's Objectives from `data/worlds/<world>/objectives.json` of the engine checkout. An Objective ends at the first Message whose state marks it `done` or `skipped`. The script counts each Objective's Narrations while `current` and flags any count the state does not confirm. An event Narration is counted separately, because the engine does not count it.

For a done Objective, `quote` is the completion quote of its Swipe state, and `quote_at` is the Message that best matches it. `quote_age` is how many Messages before the finish the quote came from, so a high value shows an Objective check that quoted old text. The pack report flags a stale one.

An Objective that no Message reached shows "not reached", and the Objective that the Game started on shows "start". `summary.json` and `compare` also hold the longest stretch of Messages with no Objective done. `trial.py run`, `trial.py export`, `trial.py rebuild` and `blind_playtest.py` all write this record.

The engine keeps only the newest 1,000 LLM messages over all Games. The script copies each new row into `calls.jsonl` while the trial plays, so a long trial does not lose its early calls. The script reads only the rows of its own Game.

A run stops for one reason. The reasons are the Budget, the token limit, the restart limit, a timeout, a failed Job, and a Game that the run did not make. A filtered answer (`content_filter`) clears the failure. The run then sends the same Action again, up to the restart limit.

The commands that read a pack are:

- `trial.py export <pack>` writes pack.md again from the files.
- `trial.py compare <pack>...` writes a table of packs side by side. It names each pack by its path under the folder that the packs' parent folders share, for example `achiever/trial-1`.
- `trial.py rebuild <pack> --db <db>` writes `story.json` and `run.json` from the database when the client died.
- `trial.py resume <pack> --db <db>` plays the rest of a stopped Game into the same pack.

## The Blind Playtest

An Autoplay run is not a fair player. Its Impersonate call runs inside the engine, and it reads the prompt material of the narrator. A blind player is a separate model call. It sees only the text that a person reads on the Game tab, and it types an Action as a person does.

The player sees:

- the "About this World" block,
- at most the last 50 Messages, with the room and the characters present,
- the numbered Options or an Options failure line, when Options are on,
- the status line, and
- its own short notes.

The player never sees a Character secret, a Lorebook entry, a Trigger, or the prompt. `scripts/screen_text.py` turns the answer of `GET /screen` into that text. A blind run keeps Options off unless the setup sets `options_always_on` to true. When Options are on, the player sees the numbered Options on the screen and can pick one by number instead of typing an Action.

After the setup, the script calls only `GET /screen`, `GET /debug/is_busy`, `POST /action/check` and `POST /status/reset-busy`. It never reads the database for the player. It reads the database for three reasons. It copies the calls. It checks that the screen shows the stored Messages. It stops when a Game appears that it did not make.

An Action that starts with `/` is never sent, because a slash command starts an engine call that the player must not have.

### Play Styles

A play style is a short brief that gives the player a reason to play, not rules of behaviour. The four styles are Bartle's player types in `scripts/blind_styles/`: `achiever`, `explorer`, `socialiser` and `killer`. Each brief adapts its type to a story with one player. The `killer` brief aims the player at effect on the world, not at violence.

```bash
python scripts/blind_playtest.py run scripts/trial_setups/pk_girl.json --style achiever \
    --base http://127.0.0.1:3003 --db db/chronicler_3003.db --cycles 50 \
    --player-connection <connection id> --budget 0.50
```

Choose `--cycles` from the question that the run must answer, not a fixed number. One Cycle adds about 2 Messages. In the ticket 19 runs of The PK Girl, the kidnapping ended the first Objective by Message 15 (Cycle 7) in every blind run. The longest stretch with no Objective done started between Messages 22 and 72. It reached the flag of 30 Messages between Messages 52 and 102, which is Cycles 26 to 51. The first history cut came near Messages 75 to 95.

So about 10 Cycles show whether an opening works, and a stall or a history cut needs about 50.

The player Connection is read from `data/settings.json` of the engine checkout. `--budget` caps the dollar cost of the player's calls. When it is spent, the run stops as `failed`, and the pack is still written.

A blind run also stops as `failed` when an engine call fails in a Cycle whose Narration was saved. The engine does not try a failed call again. A failed event call loses its event and ends no Objective. A person can use Retrigger on the dashboard, and the blind player cannot. So the run is not a valid trial, and it must run again. `run.json` names the call.

### Extra Files of a Blind Pack

| File | Content |
|---|---|
| `player.json` | The style, its brief, the player Connection, the Options setting, the number of calls and their cost. |
| `player_calls.jsonl` | Each call of the player, with its full payload and any refused answer. |
| `options.json` | The Options shown in each Cycle, any failure line, and the pick number. Only when Options are on. |
| notes.md | The playtester notes. |

Every 5 Cycles, and once at the end, the player writes a short note tagged `lost`, `forced` or `fun`. The notes go only to notes.md, by Cycle. They never reach the Game or the screen. The player reads its own earlier notes in each later call.

The wait before each story call in pack.md holds the time of the player's own call. Compare a blind run with an Autoplay run by tokens and cost, not by waits.

## How the Judges Read a Pack

`python scripts/eval/loop.py score-pack <pack> --out <folder>` scores the answers that a pack holds with the judges of `scripts/eval/`. It sends no call to the model that wrote the answers. Its folder holds `verdicts.jsonl`, results.md and `pack.json`. A pack of a blind run is a normal pack, so the same judges score it. The owner reads notes.md and pack.md as well, because no judge reads for "the story ignored the Action".

## Story Review

The judges score one answer at a time. They cannot see a stalled scene, a villain that the narrator invented, or a Character that vanished. The players' notes say "fun" about almost everything. So a pack gets a **story review**: one `reviewer` sub-agent reads the whole run and writes story-review.md next to the pack.

The reviewer reads pack.md first, then `story.json` for the stored state of each Message, and `calls.jsonl` for what the narrator saw. It cites Message numbers for every claim, and marks each claim known or inferred. The review has these ten headings, plus an eleventh when Options are on:

1. **Story so far.** The plot in 8 to 15 beats with Message ranges. Which beats match the intended story, where invented plot took over, and whether the invention is good or a derailment. Which steps of the source the run reached.
2. **Momentum.** Stalls, loops, a scene played again, a negotiation that never resolves. Whether each Narration ends with something to act on. Whether tension rises and releases.
3. **Boredom and repetition.** Flat stretches, long Narrations, repeated beats, the narrator's recurring phrases.
4. **Player agency.** Actions that the narrator ignored, overrode or rewrote. A narrator that decides for the player, or that grants everything, so there is no friction.
5. **Characters.** Whether they act like their cards, who vanishes, and whether invented Characters crowd out the World's.
6. **World and secrets.** Late facts that leak early, and contradictions with the World files.
7. **The lever.** Whether the Objectives (or an outline) visibly pulled the story onto the source's route.
8. **The player.** How the player behaved, and how that shaped the story.
9. **The best three and worst three moments,** with Message numbers.
10. **Scores from 1 to 5, with one line each:** momentum, agency, coherence, fidelity to the World, fun to read.
11. **Options** (when Options are on). Read each set against the Narration before it. List each Option that takes for granted something the story has not shown, or treats a stranger as known. Also list each Option that the scene does not allow. Give the Message numbers.

In a World with Objectives, look for a long stretch with no Objective done. More than 30 Messages (15 Cycles) is a flag for the review, not a failed run. The pack's Objectives table shows the longest stretch. The reviewer says whether the story stalled in it, or moved on while the Objective stayed current.

One review of one run cannot tell a small change from chance. Compare the scores of reviews only as a hint, and read the claims behind them.

## Why the Evidence Stays Outside the Repo

A pack holds full prompts and answers, and one run is many megabytes. The repo would grow with each trial, and a pack ties to one model, one date and one commit. A pack goes to `~/.local/share/chronicler-evidence/`, in the folder of the map or the issue that ordered the trial. `scripts/evidence.py` lists these folders and removes the expired ones. The work record names the evidence and cites each file by its path from `~`.

## Document References

- [Game Flow](./game_flow.md) — the Job and the Autoplay run that a trial drives.
- [Startup and Bootstrap](./startup.md) — the seeding that gives a fresh probe database its World.
