# Build: blind playtests with Options on

Type: build (AFK)
Status: resolved
Blocked by: none

## Question

Let a blind playtest run with Options on, and let the blind player see the Options and pick one, as a person does. Today a blind run refuses Options, so no trial has ever shown the Options of The PK Girl. The owner found the Options faults of 2026-12-20 by hand, and a trial with Options on would have caught them (owner, 2026-12-20). The demo shows Chronicler as an interactive fiction game, and Options are the easiest way to show it (owner, 2026-12-20).

## Context

- **Ticket 17** ([17-build-blind-playtests.md](17-build-blind-playtests.md)) built the blind playtests and kept Options off: "The player never picks an Option, and blind runs keep Options off" (its line 123). Picking an Option was out of scope there (its line 107).
- **The facts below were read on `main` at `30231fd3` (2026-12-20).** Check the line numbers again before the build.
- **The owner's case** is in `~/.local/share/chronicler-evidence/new-worlds/owner-play-2026-12-20/`. [Ticket 31](31-task-the-demo-check.md) uses this harness to check the demo.

## What already exists (known, `main` at `30231fd3`)

- **The refusal.** `load_blind_setup` in `scripts/blind_playtest.py:462-471` refuses `options_always_on: true` and sets it to false. The tests `test_a_setup_that_asks_for_options_is_refused` (`scripts/tests/test_blind_playtest.py:668-670`), `test_a_setup_that_leaves_options_to_its_world_gets_them_off` (`:676-677`) and `test_a_blind_run_keeps_options_off_in_the_new_game` (`:439-445`) pin it. The pack line "The player never picked an Option, and Options were off." is in `blind_pack_section` (`scripts/blind_playtest.py:402`).
- **The screen.** `SCREEN_PATH` asks for three parts (`scripts/blind_playtest.py:74`, `scripts/screen_text.py:22`), and `read_screen` ignores `options-dock` (`scripts/screen_text.py:182-191`). `test_the_screen_asked_for_holds_no_options_part` (`test_blind_playtest.py:374-380`) and `test_the_text_of_an_option_never_shows_even_when_the_options_part_comes` (`scripts/tests/test_screen_text.py:120-129`) pin this.
- **The dock.** `GET /screen` wraps each part in `<template data-part="…">`. The `options-dock` part holds either an Options failure (`.options-notice`) or an `.options-strip` with the label "Options — pick one, or type your own" and one `button.option-btn` per Option, with the shown text as its content and the Action text in `data-raw-text` (`src/adapters/driving/http/templates.rs:73-78`, `src/adapters/driving/http/view_models.rs:399-428`). The shown text is the raw text turned from markdown into inline HTML.
- **A click.** `useOption` puts `data-raw-text` in the Action input and submits the form, which posts `/action/check` (`assets/dashboard-action-area.js:495-501`, `assets/index.html:303-304`). So a picked Option is `POST /action/check` with `{"command": <raw text>}`, the request that `send_action` already sends (`scripts/blind_playtest.py:264-271`).
- **Timing.** A Job with Options on runs the Options step after the Narration (`src/application/pipeline/job.rs:348-368, 968-1001`). `GET /debug/is_busy` stays true through that step (`src/application/generation/gate/holder.rs:231-247`), so the harness's two idle polls (`scripts/trial.py:89, 942-960`) wait for the Options.
- **The canary test.** `test_a_card_secret_a_lore_entry_a_trigger_and_an_option_never_reach_a_payload` (`test_blind_playtest.py:356-364`) forbids `OPTION_TEXT` and `RAW_MARKER` in every player payload, and the fake dock (`:122`) has no `data-raw-text`.
- **The player call.** `player_messages` sends the style brief plus `PLAYER_RULES` as the system message, and the notes plus the screen text as the user message (`scripts/blind_playtest.py:77-83, 128-133`). `accept_action` refuses an empty answer and a leading `/` (`:141-148`).
- **The setups.** No PK Girl setup sets Options on. `scripts/trial_setups/pk_girl_objectives.json:24` sets them off, and the World default is off (`data/worlds/the_pk_girl/world.json:72`).
- **The story review.** `docs/diataxis/reference/trials.md:119-138` holds the rubric of ten headings. It has none for Options. `docs/diataxis/reference/trials.md:83` says that a blind run keeps Options off.

## The build

1. **A setup may set Options on.** `load_blind_setup` accepts `options_always_on: true`. A setup that leaves the field out still gets Options off, so the old setups play as before.
2. **The screen text shows the Options.** With Options on, the harness asks for `options-dock` too. The screen text gets one part after the story: the dock's label, then the Options as a numbered list of their shown text, or the line of an Options failure. Nothing else of the dock is read: no buttons, no forms, no attributes.
3. **The player may pick an Option.** With Options on, `PLAYER_RULES` gains one rule: the player may answer with the number of an Option, in a form that the builder chooses and the rules state (for example `Option 2`), or type an Action of its own. The harness sends a picked Option as `POST /action/check` with the Option's `data-raw-text`, exactly as a click does. A number with no such Option is a refused answer and gets the existing second try.
4. **The pack records the Options.** For each Cycle, the pack holds the Options that the player saw and what it picked: a number, or none. The builder chooses the file. `pack.md` says whether Options were on, and how many of the Actions were picked Options. The line of `blind_pack_section` says the truth for either case.
5. **The story review reads the Options.** `docs/diataxis/reference/trials.md` gains an eleventh heading for runs with Options on: "Options". The reviewer reads each set against the Narration before it and lists each Option that takes for granted something the story has not shown, treats a stranger as known, or offers what the scene does not allow, with the Message number. The same file's line 83 changes to say when a blind run has Options.
6. **The tests.** Replace the tests of the refusal with tests of both cases. The canary test keeps the secret, the lore, the Trigger direction and `RAW_MARKER` as values that never reach a payload. With Options on, the shown Option text reaches the payload, and the Action that a pick sends equals the Option's raw text. With Options off, no Option text reaches a payload. Give the fake dock a `data-raw-text` that differs from the shown text, so a test proves that the player reads the shown text and the harness sends the raw text.

## Checks

- `python build.py py-tests scripts.tests.test_blind_playtest scripts.tests.test_screen_text`, then `python build.py py-tests`.
- **The outside check.** Start a probe server on its own port and a new database, never the dashboard's. Run 5 Cycles of The PK Girl from the mall in the Socialiser style, with a copy of a PK Girl setup that sets `options_always_on` to true and another `out` folder. It costs under $0.05 (inferred from the ticket 19 blind runs at about $0.07 for 50 Cycles of the player, plus the engine). Show:
  1. the screen text of one Cycle, as the player got it, with its numbered Options.
  2. one Cycle where the player picked an Option, with the Action that the server stored, next to the Option's raw text from the engine's Options call in `calls.jsonl`.
  3. the pack's record of the Options of every Cycle.
  If the player never picks an Option in 5 Cycles, say so. It is not a fault of the harness, but ticket 31 needs picks, so the report proposes a rule change for ticket 31 (for example a brief line that the player likes to use the Options).

## Not in scope

- Autoplay with Options. Autoplay keeps its Impersonate player.
- A judge that scores Options one set at a time.
- Any change to how the engine makes Options ([ticket 27](27-build-options-read-the-narrators-story.md)).
- A new play style.

## Failure modes

- **An Options failure.** The dock shows a failure line instead of Options. The screen text shows that line, the player types its own Action, and the pack records the failure for that Cycle.
- **Options that arrive late.** If the two idle polls end before the Options step saves, the player sees an old set or none. The outside check shows that each Cycle's Options belong to its newest Narration: the pack's set equals the parsed answer of the newest Options call in `calls.jsonl`.
- **A raw text that starts with `/`.** `accept_action` refuses a leading `/` from the player. A picked Option sends the raw text without that check, as a click does. Say in the report if an Option ever started with `/`.

## Answer

### Implementation

- **Setup (`scripts/blind_playtest.py`)**: `load_blind_setup` accepts `options_always_on: true` and coerces omitted `options_always_on` (`None`) to `False`, so old setups still keep Options off.
- **Screen reading (`scripts/screen_text.py`)**: `read_screen(body, include_options=False)` reads `story-log`, `visual-sidebar`, and `status-display` when `include_options` is false (ignoring `options-dock`). When `include_options` is true, `blind_playtest.py` requests `SCREEN_PARTS_WITH_OPTIONS` (`story-log,visual-sidebar,options-dock,status-display`) and `read_screen` reads `options-dock` after the sidebar and before `Status:`: either `.options-notice-line` on failure (omitting `<details>`/`<pre>`) or `.options-label` plus a 1-based numbered list of `button.option-btn` shown text. `data-raw-text` stays out of `Screen.text` and returns only in `Screen.options`.
- **Option picking (`scripts/blind_playtest.py`)**: When `options_always_on` is true, `player_rules(True)` appends `OPTIONS_RULE` (*"When numbered Options are shown, you may either pick one by answering with Option and its number only (for example, Option 2), or type an Action of your own."*). `Player.next_action` checks `OPTION_PICK_PATTERN` (`^\s*Option\s+#?(-?\d+)\s*[.!]?\s*$`, case-insensitive); an out-of-range number (or a pick when no Options are shown) raises `Refusal` and triggers the second try. When a pick is accepted, the harness sends `screen.options[choice.picked - 1].raw_text` to `POST /action/check`, bypassing `accept_action`'s leading-`/` check, while typed Actions still pass through `accept_action`.
- **Pack records (`scripts/blind_playtest.py`)**: With Options on, `options.json` records each Cycle's `cycle`, `options` (`number`, `text`, `raw_text`), `failure`, and `picked` (`int` or `null`). `player.json` records `options_always_on`, `rules`, `actions`, and `picked_options`. `blind_pack_section` writes `Options were on, and the player picked an Option for X of Y Actions. Options per Cycle: options.json.` when Options are on, and `The player never picked an Option, and Options were off.` when off.
- **Story review and tests**: `docs/diataxis/reference/trials.md` documents `options.json`, updates the blind-run Options description, and adds the 11th story-review heading (**Options**). `scripts/tests/test_screen_text.py` and `scripts/tests/test_blind_playtest.py` cover both Options-off and Options-on cases, differing `data-raw-text`, leading-`/` raw picks vs typed `/` refusals, invalid Option numbers, Options failures, and pack/report output.

### Outside check (`~/.local/share/chronicler-evidence/new-worlds/ticket-30-check/socialiser/trial-1/`)

Ran 5 Cycles of `the_pk_girl` (`an_evening_at_the_mall`) in the `socialiser` style on probe port `3064` with `db/chronicler_3064.db` (`70,243` engine tokens; player `$0.0013` in 6 calls; stopped at `budget` with 5 of 5 Cycles played).

1. **Screen text with numbered Options (Cycle 2, `player_calls.jsonl`):**

   ```text
   Your notes so far: none.

   About this World

   Rittersburg is a mid-sized American city, a metropolis of a sort, with a mall, a river, a bridge, a plaza and a park. It is summer, and the nights are cool but not cold. You are a young man with a motorcycle who stopped at Majesty Mall for the best ice cream in town. In an evening a kidnapping drags you into a hunt for a hidden organization, R.O.S.A., and for the sisters it wants: Laurie, who can move things with her mind, and Cassie, who is learning to. Along the way there are other women whose paths cross yours, and a choice of whom to trust.

   [Majesty Mall: Front]
   ...
   You: I swing off the bike and head toward the entrance, glancing around at the people lingering out front and giving a friendly nod to anyone who looks my way. Once inside, I’ll follow the smell of waffle cones toward the ice cream parlor and see who’s behind the counter.

   [Majesty Mall: Ice Cream Parlor]
   ... (narration #4 ending as the three women head toward Heavenly 21) ...

   Options — pick one, or type your own
   1. Order your cone first and take a stool near the counter to watch the three arrive.
   2. Step aside from the line and greet the girl with the white bow as she comes in.
   3. Ask the shopkeeper which flavor he would pick for someone who has never been here.

   Status: Ready
   ```

2. **Picks and proposal for [Ticket 31](31-task-the-demo-check.md):** The player never picked an Option (`picked_options: 0` of 5 Actions). In Cycles 2 and 5 it paraphrased shown Options into first-person dialogue instead of answering `Option N`. Because the style briefs end with *"Type what you do or say next, as you would in a chat box."* and `OPTIONS_RULE` presents typing as equally invited, the Socialiser model defaults to writing spoken lines. For ticket 31, update `OPTIONS_RULE` (or the brief/rule when testing Option picks) so the player prefers `Option N` whenever a shown Option fits: *"When numbered Options are shown and one fits what you want to do, answer with Option and its number (for example, Option 2) instead of rewriting it. Only type your own Action when none of the Options fit."*

3. **Pack record (`options.json`) vs `calls.jsonl`:**
   - Cycle 1: `options: []`, `failure: null`, `picked: null` (before first Narration Job).
   - Cycle 2: 3 Options, `picked: null`, `failure: null` — exact match to Options call 1 (`id=3`).
   - Cycle 3: 3 Options, `picked: null`, `failure: null` — exact match to Options call 2 (`id=6`).
   - Cycle 4: 3 Options, `picked: null`, `failure: null` — exact match to Options call 3 (`id=9`).
   - Cycle 5: 3 Options, `picked: null`, `failure: null` — exact match to Options call 4 (`id=12`).
   - Options call 5 (`id=15`) ran after Cycle 5's Narration. No Option arrived late, and none of the 15 Options started with `/`.
